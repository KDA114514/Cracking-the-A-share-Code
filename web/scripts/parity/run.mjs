/**
 * Parity run: the same inputs go to the Python service on :8765 and to web/src/core,
 * then the two JSON trees are compared structurally.
 *
 * Usage:  node web/scripts/parity/run.mjs [--bundle <path>] [--baseline-only]
 */
import { execFileSync } from 'node:child_process'
import { existsSync } from 'node:fs'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { createRequire } from 'node:module'
import {
  WEB_ROOT, REPO_ROOT, transport, decode, gunzip, clock, makeFiles, suggestToken,
} from './host.mjs'

const require = createRequire(import.meta.url)
const HERE = dirname(fileURLToPath(import.meta.url))
const BUNDLE = resolve(WEB_ROOT, 'tmp-parity', 'core.mjs')
const OVERLAY = resolve(WEB_ROOT, 'tmp-parity', 'overlay')
const PY_BASE = 'http://127.0.0.1:8765'

function buildBundle() {
  const cli = join(WEB_ROOT, 'node_modules', 'rolldown', 'bin', 'cli.mjs')
  execFileSync(process.execPath, [
    cli, join(WEB_ROOT, 'src', 'core', 'index.ts'),
    '-o', BUNDLE, '-f', 'esm', '-p', 'node',
  ], { stdio: 'pipe' })
  return BUNDLE
}

async function pythonRaw(path) {
  const res = await transport({ url: PY_BASE + path, headers: {}, timeoutMs: 120000 })
  return { status: res.status, text: decode(res.body, 'utf-8', 'ignore') }
}

async function pythonGet(path) {
  const { status, text } = await pythonRaw(path)
  if (status !== 200) return { __status: status, __text: text }
  return JSON.parse(text)
}

/** Structural diff: key order and array order matter, values are compared at 6 significant digits. */
function diff(py, ts, path, out) {
  if (out.length > 60) return out
  const isObj = v => v !== null && typeof v === 'object' && !Array.isArray(v)
  if (Array.isArray(py) || Array.isArray(ts)) {
    if (!Array.isArray(py)) { out.push(`${path}: python=${typeof py} ts=${Array.isArray(ts) ? 'array' : typeof ts}`); return out }
    if (!Array.isArray(ts)) { out.push(`${path}: python=array ts=${typeof ts}`); return out }
    if (py.length !== ts.length) out.push(`${path}: length python=${py.length} ts=${ts.length}`)
    const n = Math.min(py.length, ts.length)
    for (let i = 0; i < n; i++) diff(py[i], ts[i], `${path}[${i}]`, out)
    return out
  }
  if (isObj(py) || isObj(ts)) {
    if (!isObj(py)) { out.push(`${path}: python=${typeof py} ts=object`); return out }
    if (!isObj(ts)) { out.push(`${path}: python=object ts=${typeof ts}`); return out }
    const pk = Object.keys(py), tk = Object.keys(ts)
    const missing = pk.filter(k => !(k in ts))
    const extra = tk.filter(k => !(k in py))
    if (missing.length) out.push(`${path}: missing in ts -> ${missing.join(',')}`)
    if (extra.length) out.push(`${path}: extra in ts -> ${extra.join(',')}`)
    if (!missing.length && !extra.length && pk.join('\u0000') !== tk.join('\u0000')) {
      out.push(`${path}: key order python=[${pk.join(',')}] ts=[${tk.join(',')}]`)
    }
    for (const k of pk) if (k in ts) diff(py[k], ts[k], `${path}.${k}`, out)
    return out
  }
  if (typeof py !== typeof ts) { out.push(`${path}: type python=${typeof py} ts=${typeof ts}`); return out }
  if (typeof py === 'number' && typeof ts === 'number') {
    if (!Object.is(py, ts)) out.push(`${path}: ${py} vs ${ts}`)
    return out
  }
  if (py !== ts) out.push(`${path}: ${JSON.stringify(py)?.slice(0, 200)} vs ${JSON.stringify(ts)?.slice(0, 200)}`)
  return out
}

const QUERIES = ['600519', '00700', '002156', '920110', '茅台', '腾讯控股', '不存在的名字']

/**
 * The upstreams are flaky in bursts (Eastmoney push2 drops to a 50 ms connection reset for a
 * minute at a time). Both sides call the same upstream within seconds of each other, so a
 * single failed fetch on either side turns into a phantom diff. Retry a mismatching case a
 * few times and only report it if it keeps diverging — a real code difference is stable.
 */
const ATTEMPTS = 1
const RETRY_MS = 0

/**
 * Before trusting any diff, prove Eastmoney push2 answers at all. When it is unreachable one
 * side can only produce `—` / `（未获取）` for industry, board, PE and market cap, and every
 * rendered line inherits that. A row that disagrees while push2 is down is unreadable, not
 * a behaviour difference; a row that disagrees while push2 is up is a real finding.
 */
async function eastmoneyReachable() {
  try {
    const res = await transport({
      url: 'http://push2.eastmoney.com/api/qt/stock/get?secid=1.600519&fields=f43',
      headers: { 'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36' },
      timeoutMs: 8000,
    })
    return res.status === 200
  } catch {
    return false
  }
}

/**
 * f10_dynamic.py freezes _TODAY at import time (module-level datetime.date.today()) while
 * build_market_env() reads datetime.now() live. Pass --pin-boot YYYY-MM-DDTHH:MM:SS+08:00
 * to reproduce that split: createCore()'s one construction-time now() sees the boot instant,
 * every later now() (market session phase) is live like the Python service.
 */
function makeClock(bootAt) {
  if (!bootAt) return clock
  const at = new Date(bootAt)
  if (Number.isNaN(at.getTime())) throw new Error('bad --pin-boot value: ' + bootAt)
  let booted = false
  return {
    now: () => {
      if (booted) return new Date()
      booted = true
      return at
    },
    sleep: clock.sleep,
  }
}

async function main() {
  const pinIndex = process.argv.indexOf('--pin-boot')
  const pinned = pinIndex > -1 ? process.argv[pinIndex + 1] : undefined
  const bundlePath = existsSync(BUNDLE) && process.argv.includes('--reuse') ? BUNDLE : buildBundle()
  const core = await import(pathToFileURL(bundlePath).href)
  // The live service also writes 个股推荐诊断/cache; isolate it or the TS side silently
  // reads Python's freshly written entry and never exercises dynamic assembly.
  const files = makeFiles(OVERLAY, ['个股推荐诊断/cache'])
  const handle = core.createCore({
    transport, decode, gunzip, clock: makeClock(pinned), files,
    eastmoneySuggestToken: suggestToken(),
  })
  if (pinned) console.log(`boot instant pinned to ${pinned} (later now() calls stay live)\n`)

  const rows = []

  /** Run one comparison, retrying while it disagrees so a flaky upstream cannot fake a diff. */
  const compare = async (kind, input, pyCall, tsCall) => {
    let diffs = []
    for (let attempt = 1; ; attempt++) {
      const py = await pyCall()
      const ts = await tsCall()
      diffs = diff(py, JSON.parse(JSON.stringify(ts)), '', [])
      if (!diffs.length || attempt >= ATTEMPTS) break
      await new Promise(done => setTimeout(done, RETRY_MS))
    }
    rows.push({ kind, input, diffs })
    console.log(`${diffs.length ? 'DIFF' : 'ok  '} ${kind.padEnd(10)} ${input} ${diffs.length ? '(' + diffs.length + ')' : ''}`)
  }

  for (const q of QUERIES) {
    const enc = encodeURIComponent(q)
    await compare('diagnose', q, () => pythonGet(`/api/diagnose?q=${enc}`), () => handle.diagnose(q))
    await compare('suggest', q, () => pythonGet(`/api/suggest?q=${enc}`), () => handle.suggest(q))
  }

  // Handler-level branches the query round above never touches: empty and whitespace input,
  // the legacy `code` parameter, and HK code spellings that must all land on 00700.
  const EDGE_QUERIES = ['   ', '700', 'HK.00700', 'hk 700', 'sh600519', '*ST 茅台']
  for (const q of EDGE_QUERIES) {
    await compare('diagnose', JSON.stringify(q),
      () => pythonGet(`/api/diagnose?q=${encodeURIComponent(q)}`), () => handle.diagnose(q))
  }
  await compare('diagnose', 'code=600519',
    () => pythonGet('/api/diagnose?q=&code=600519'), () => handle.diagnose({ q: '', code: '600519' }))
  await compare('diagnose', 'q="  "&code=600519',
    () => pythonGet('/api/diagnose?q=%20%20&code=600519'), () => handle.diagnose({ q: '  ', code: '600519' }))

  const pyMarket = await pythonGet('/api/market')
  rows.push({ kind: 'market', input: '(default)', diffs: diff(pyMarket, JSON.parse(JSON.stringify(await handle.market())), '', []) })

  const pyKnow = await pythonGet('/api/knowledge')
  const tsKnow = await handle.knowledge()
  const tsPayload = tsKnow.kind === 'generated' ? tsKnow.payload : JSON.parse(decode(tsKnow.bytes, 'utf-8', 'strict'))
  rows.push({ kind: 'knowledge', input: '(default)', diffs: diff(pyKnow, tsPayload, '', []) })

  const pyPool = await pythonGet('/api/pool')
  const tsPool = await handle.pool()
  if (!tsPool.ok) rows.push({ kind: 'pool', input: '(default)', diffs: [`ts returned ${tsPool.msg}`] })
  else rows.push({ kind: 'pool', input: '(default)', diffs: diff(pyPool, JSON.parse(decode(tsPool.bytes, 'utf-8', 'strict')), '', []) })

  const pyRec = await pythonGet('/api/recommend')
  const tsRec = await handle.recommend()
  const tsRecJson = tsRec.ok ? { ok: true, pool: tsRec.pool } : { ok: false, msg: tsRec.msg }
  rows.push({ kind: 'recommend', input: '(default)', diffs: diff(pyRec, tsRecJson, '', []) })

  for (const kind of ['close', 'policy', 'recommend', 'unknown']) {
    const pyReport = await pythonRaw('/report/' + kind)
    const tsReport = await handle.report(kind)
    if (kind === 'unknown') {
      rows.push({ kind: 'report', input: kind, diffs: pyReport.status === 404 && tsReport.status === 404 ? [] : ['status mismatch'] })
      continue
    }
    if (!tsReport.ok) { rows.push({ kind: 'report', input: kind, diffs: [`ts returned ${tsReport.msg}`] }); continue }
    const tsHtml = decode(tsReport.bytes, 'utf-8', 'strict')
    rows.push({
      kind: 'report', input: kind,
      diffs: pyReport.text === tsHtml ? [] : [`html differs: python ${pyReport.text.length} bytes vs ts ${tsHtml.length} bytes`],
    })
  }

  const eastmoneyUp = await eastmoneyReachable()
  let failed = 0, blocked = 0
  for (const row of rows) {
    // A disagreeing row while push2 is down is unreadable on the fields push2 supplies
    // (industry / board / PE / market cap) and unreadable in every rendered line that quotes them.
    const unreadable = row.diffs.length > 0 && !eastmoneyUp
      && (row.kind === 'diagnose' || row.kind === 'suggest')
    const status = !row.diffs.length ? 'OK' : unreadable ? 'BLOCKED' : 'DIFF'
    if (row.diffs.length && !unreadable) failed++
    if (unreadable) blocked++
    console.log(`${status.padEnd(8)} ${row.kind.padEnd(10)} ${row.input}`)
    for (const line of row.diffs) console.log('      ' + line)
  }
  const codeRows = rows.length - blocked
  console.log(`\n${codeRows - failed}/${codeRows} matched`
    + (blocked ? `, ${blocked} unreadable because push2.eastmoney.com was unreachable` : ''))
  // An outage does not excuse a run: it only means those cases must be rerun when push2 is back.
  process.exit(failed || blocked ? 1 : 0)
}

main().catch(error => {
  console.error(error)
  process.exit(2)
})
