/**
 * Fault-injection parity: the happy-path round in run.mjs can only reach branches the live
 * service happens to be in. These cases drive both sides into the failure paths the Python
 * source defines, using a temp copy of the repository root that has no reports, no pool,
 * and a deliberately broken pool file.
 */
import { mkdirSync, writeFileSync } from 'node:fs'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { REPO_ROOT, decode, gunzip, clock, transport, suggestToken } from './host.mjs'

const HERE = dirname(fileURLToPath(import.meta.url))
const WEB_ROOT = resolve(HERE, '..', '..')
const BUNDLE = resolve(WEB_ROOT, 'tmp-parity', 'core.mjs')

/** A files-backed core over an in-memory map, so the missing/corrupt branches are reachable. */
function memoryFiles(initial = {}) {
  const store = new Map(Object.entries(initial))
  return {
    store,
    async readBytes(path) {
      const value = store.get(path)
      return value === undefined ? null : Uint8Array.from(Buffer.from(value, 'utf8'))
    },
    async listDirectory(path) {
      const prefix = path + '/'
      const names = [...store.keys()]
        .filter(key => key.startsWith(prefix))
        .map(key => key.slice(prefix.length))
        .filter(name => name && !name.includes('/'))
      return names.length ? names : null
    },
    async writeBytes(path, bytes) {
      store.set(path, Buffer.from(bytes).toString('utf8'))
    },
    async makeDirectory() {},
  }
}

const expect = (label, actual, wanted) => {
  const got = JSON.stringify(actual), want = JSON.stringify(wanted)
  if (got === want) return { label, ok: true }
  return { label, ok: false, detail: `got ${got} want ${want}` }
}

async function main() {
  const core = await import(pathToFileURL(BUNDLE).href)
  const results = []

  // --- report() branches -----------------------------------------------------
  const empty = memoryFiles()
  const emptyCore = core.createCore({ transport, decode, gunzip, clock, files: empty, eastmoneySuggestToken: suggestToken() })
  for (const kind of ['close', 'policy', 'recommend']) {
    results.push(expect(`report/${kind} no directory`, await emptyCore.report(kind), { ok: false, status: 404, msg: '报告目录不存在' }))
  }
  results.push(expect('report/unknown', await emptyCore.report('nope'), { ok: false, status: 404, msg: '未知报告类型' }))

  const emptyDir = memoryFiles({ '收盘报告/.keep': '' })
  const emptyDirCore = core.createCore({ transport, decode, gunzip, clock, files: emptyDir, eastmoneySuggestToken: suggestToken() })
  results.push(expect('report/close empty directory', await emptyDirCore.report('close'), { ok: false, status: 404, msg: '报告尚未生成' }))

  // Python picks max() by plain string sort, not by numeric date.
  const sorted = memoryFiles({
    '收盘报告/收盘简报-2026-12-03.html': '<p>older</p>',
    '收盘报告/收盘简报-2026-12-09.html': '<p>newer</p>',
    '收盘报告/收盘简报-2026-12-10.html': '<p>newest</p>',
    '收盘报告/收盘简报-2026-12-04.html': '<p>middle</p>',
  })
  const sortedCore = core.createCore({ transport, decode, gunzip, clock, files: sorted, eastmoneySuggestToken: suggestToken() })
  const picked = await sortedCore.report('close')
  results.push(expect('report/close picks lexicographic max', decode(picked.bytes, 'utf-8', 'strict'), '<p>newest</p>'))

  // --- recommend() and pool() branches --------------------------------------
  results.push(expect('recommend missing pool', await emptyCore.recommend(), { ok: true, pool: null, msg: '推荐池尚未生成' }))
  results.push(expect('pool missing', await emptyCore.pool(), { ok: false, status: 404, msg: 'not found' }))

  const broken = memoryFiles({ '个股推荐诊断/推荐池.json': '{"a": 1,,}' })
  const brokenCore = core.createCore({ transport, decode, gunzip, clock, files: broken, eastmoneySuggestToken: suggestToken() })
  const brokenRec = await brokenCore.recommend()
  results.push(expect('recommend corrupt json ok:false', brokenRec.ok, false))
  results.push(expect('recommend corrupt json prefix', String(brokenRec.msg).startsWith('推荐池读取失败：'), true))

  // Python's json.load accepts BOM-less UTF-8 only; a BOM surfaces as a JSONDecodeError.
  const bom = memoryFiles({ '个股推荐诊断/推荐池.json': '\ufeff{"ok":true}' })
  const bomCore = core.createCore({ transport, decode, gunzip, clock, files: bom, eastmoneySuggestToken: suggestToken() })
  const bomRec = await bomCore.recommend()
  results.push(expect('recommend BOM ok:false', bomRec.ok, false))
  results.push(expect('recommend BOM says BOM', String(bomRec.msg).includes('UTF-8 BOM'), true))

  // --- knowledge() branch ----------------------------------------------------
  const knowEmpty = await emptyCore.knowledge()
  results.push(expect('knowledge generated kind', knowEmpty.kind, 'generated'))

  const knowFile = memoryFiles({ 'stock_diagnose/assets/knowledge.json': '{"asof":"x"}' })
  const knowFileCore = core.createCore({ transport, decode, gunzip, clock, files: knowFile, eastmoneySuggestToken: suggestToken() })
  const knowPicked = await knowFileCore.knowledge()
  results.push(expect('knowledge file kind', knowPicked.kind, 'file'))

  // --- diagnostics input branches --------------------------------------------
  const diagEmpty = await emptyCore.diagnose('')
  results.push(expect('diagnose empty msg', diagEmpty, { ok: false, msg: '请输入股票名称或 6 位 A 股代码' }))
  const diagWs = await emptyCore.diagnose({ q: '   ', code: '600519' })
  results.push(expect('diagnose whitespace q falls through to code', diagWs.ok, false))

  let failed = 0
  for (const r of results) {
    if (!r.ok) failed++
    console.log(`${r.ok ? 'OK  ' : 'FAIL'} ${r.label}${r.ok ? '' : ' — ' + r.detail}`)
  }
  console.log(`\n${results.length - failed}/${results.length} fault branches matched`)
  process.exit(failed ? 1 : 0)
}

main().catch(error => {
  console.error(error)
  process.exit(2)
})
