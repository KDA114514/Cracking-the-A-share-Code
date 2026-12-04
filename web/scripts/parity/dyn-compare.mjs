/**
 * Dynamic-profile parity for a list of codes.
 *
 * `build_dynamic_kb` is the largest and least linear piece of the port: five F10 sources, a
 * tag classifier, three fallbacks and a cache write. The generic round in run.mjs only covers
 * one such stock, so this drives several and compares the generated 18-key profile field by
 * field against what the live Python service produced for the same code.
 *
 * Requires the Python service on :8765 and a fresh `tmp-parity/core.mjs`.
 * Usage: node web/scripts/parity/dyn-compare.mjs 600036 000001 600030
 */
import { existsSync, rmSync } from 'node:fs'
import { resolve, dirname } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { REPO_ROOT, transport, decode, gunzip, clock, suggestToken } from './host.mjs'

const HERE = dirname(fileURLToPath(import.meta.url))
const WEB_ROOT = resolve(HERE, '..', '..')
const core = await import(pathToFileURL(resolve(WEB_ROOT, 'tmp-parity', 'core.mjs')).href)

const codes = process.argv.slice(2)
if (!codes.length) {
  console.error('usage: node web/scripts/parity/dyn-compare.mjs <code> [code...]')
  process.exit(2)
}

function memoryFiles() {
  const store = new Map()
  return {
    store,
    async readBytes(path) {
      return store.has(path) ? Uint8Array.from(Buffer.from(store.get(path), 'utf8')) : null
    },
    async listDirectory() { return null },
    async writeBytes(path, bytes) { store.set(path, Buffer.from(bytes).toString('utf8')) },
    async makeDirectory() {},
  }
}

async function pythonDiagnose(code) {
  const res = await transport({
    url: 'http://127.0.0.1:8765/api/diagnose?q=' + encodeURIComponent(code),
    headers: {}, timeoutMs: 120_000,
  })
  return JSON.parse(decode(res.body, 'utf-8', 'ignore'))
}

let failed = 0
for (const code of codes) {
  // Both sides must rebuild: a leftover cache on either side would hide the assembly entirely.
  const cacheFile = resolve(REPO_ROOT, '个股推荐诊断', 'cache', code + '.json')
  if (existsSync(cacheFile)) rmSync(cacheFile)

  const py = await pythonDiagnose(code)
  const files = memoryFiles()
  const handle = core.createCore({ transport, decode, gunzip, clock, files, eastmoneySuggestToken: suggestToken() })
  const ts = await handle.diagnose(code)
  const tsCache = files.store.get('个股推荐诊断/cache/' + code + '.json')

  const pyKb = py.kb_mode === 'dynamic' && existsSync(cacheFile)
    ? JSON.parse(Buffer.from(await import('node:fs').then(fs => fs.readFileSync(cacheFile))).toString('utf8')).kb
    : null
  const tsKb = tsCache ? JSON.parse(tsCache).kb : null

  if (!pyKb || !tsKb) {
    // Not every code reaches dynamic assembly (local KB hits and F10 gaps both short-circuit).
    const note = py.kb_mode !== 'dynamic' ? `python mode=${py.kb_mode}` : 'python wrote no cache'
    console.log(`SKIP ${code} (${note})`)
    continue
  }

  const keys = Object.keys(pyKb)
  const missing = keys.filter(k => !(k in tsKb))
  const extra = Object.keys(tsKb).filter(k => !(k in pyKb))
  const orderOk = keys.join('\u0000') === Object.keys(tsKb).join('\u0000')
  const valueDiffs = keys.filter(k => k in tsKb && JSON.stringify(pyKb[k]) !== JSON.stringify(tsKb[k]))
  const ok = !missing.length && !extra.length && orderOk && !valueDiffs.length
  if (!ok) failed++

  console.log(`${ok ? 'OK  ' : 'DIFF'} ${code} ${py.name ?? ''} | fields ${keys.length} | order ${orderOk ? 'same' : 'DIFF'}`)
  if (missing.length) console.log('      missing in ts:', missing.join(','))
  if (extra.length) console.log('      extra in ts:', extra.join(','))
  for (const k of valueDiffs) {
    console.log('      ' + k + '\n        py: ' + JSON.stringify(pyKb[k]).slice(0, 220)
      + '\n        ts: ' + JSON.stringify(tsKb[k]).slice(0, 220))
  }
}

console.log(failed ? `\n${failed} code(s) differ` : '\nall compared codes matched')
process.exit(failed ? 1 : 0)
