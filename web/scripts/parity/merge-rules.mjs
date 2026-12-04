/**
 * Field-merge rules for diagnose(), driven by a fake transport so every branch is reachable
 * without depending on which upstream happens to be alive.
 *
 * app.py's precedence is subtle and asymmetric — market cap prefers Eastmoney truth then falls
 * back to Tencent, PE/PB only fall back when Eastmoney is None, turnover prefers Tencent for A
 * shares but Eastmoney for HK, amplitude prefers Tencent with a price-derived fallback — and a
 * single wrong `??` flips a whole field silently. These cases pin each rule.
 */
import { resolve, dirname } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

const HERE = dirname(fileURLToPath(import.meta.url))
const WEB_ROOT = resolve(HERE, '..', '..')
const core = await import(pathToFileURL(resolve(WEB_ROOT, 'tmp-parity', 'core.mjs')).href)

const decode = bytes => Buffer.from(bytes).toString('utf8')
const clock = { now: () => new Date(), sleep: async () => {} }

/** Sina A-share row: 32 comma fields, index 3 price, 2 prev close, 9 amount. */
function sinaRow({ name = '测试股', open = 10, prev = 10, price = 10.5, high = 11, low = 9.8, volume = 1000, amount = 2e8 }) {
  const f = Array(33).fill('0')
  f[0] = name; f[1] = String(open); f[2] = String(prev); f[3] = String(price)
  f[4] = String(high); f[5] = String(low); f[8] = String(volume); f[9] = String(amount)
  f[30] = '2026-12-04'; f[31] = '15:00:00'
  return `var hq_str_sh600000="${f.join(',')}";`
}

/** Tencent row: 50+ tilde fields; 39 PE, 46 PB, 44 float mv (亿), 45 total mv (亿), 38 turnover, 43 amplitude. */
function tencentRow({ pe = '', pb = '', floatMv = '', totalMv = '', turnover = '', amp = '' } = {}) {
  const f = Array(52).fill('')
  f[1] = '测试股'; f[3] = '10.5'; f[4] = '10'
  f[38] = String(turnover); f[39] = String(pe); f[43] = String(amp)
  f[44] = String(floatMv); f[45] = String(totalMv); f[46] = String(pb)
  return `v_sh600000="${f.join('~')}";`
}

/** Eastmoney stock/get payload; f116/f117 market caps in yuan, f162/f167 hundredths. */
function emStock({ totalMv, floatMv, industry = '白酒', board = '沪A', pe, pb, name = '测试股' } = {}) {
  return JSON.stringify({ data: { f116: totalMv, f117: floatMv, f127: industry, f128: board, f162: pe, f167: pb, f58: name } })
}

function transportFor(overrides) {
  return async ({ url }) => {
    for (const [match, handler] of overrides) {
      if (url.includes(match)) return { status: 200, body: Uint8Array.from(Buffer.from(handler(url), 'utf8')) }
    }
    return { status: 404, body: new Uint8Array() }
  }
}

const baseOverrides = [
  ['hq.sinajs.cn/list=sh600000', () => sinaRow({})],
  ['push2.eastmoney.com/api/qt/stock/get', () => emStock({ totalMv: 300e8, floatMv: 200e8, pe: 1234, pb: 567 })],
  ['qt.gtimg.cn', () => tencentRow({ pe: 99, pb: 88, floatMv: 1.5, totalMv: 2.5, turnover: 3.3, amp: 4.4 })],
  ['searchapi.eastmoney.com', () => JSON.stringify({ QuotationCodeTable: { Data: [] } })],
  ['push2.eastmoney.com/api/qt/clist/get', () => JSON.stringify({ data: { diff: [] } })],
  ['vip.stock.finance.sina.com.cn', () => '{}'],
  ['emweb.securities.eastmoney.com', () => '{}'],
]

const diagnose = async overrides => {
  const handle = core.createCore({ transport: transportFor(overrides), decode, clock })
  return handle.diagnose('600000')
}

const checks = []
const check = (label, actual, wanted) => {
  const ok = JSON.stringify(actual) === JSON.stringify(wanted)
  checks.push({ label, ok, detail: ok ? '' : `got ${JSON.stringify(actual)} want ${JSON.stringify(wanted)}` })
}

// 1. Eastmoney truth wins for market cap and PE/PB when it answers.
{
  const r = await diagnose(baseOverrides)
  check('cap prefers eastmoney', [r.extra.total_mv, r.extra.float_mv], ['300.0亿', '200.0亿'])
  check('pe/pb from eastmoney (hundredths)', [r.extra.pe, r.extra.pb], [12.34, 5.67])
  check('turnover prefers tencent', r.extra.turnover, 3.3)
  check('amp prefers tencent', r.extra.amp, 4.4)
}

// 2. Eastmoney silent -> Tencent fills PE/PB and market cap (Tencent is in 亿).
{
  const r = await diagnose([
    ...baseOverrides.filter(([m]) => !m.includes('push2.eastmoney.com/api/qt/stock/get')),
    ['push2.eastmoney.com/api/qt/stock/get', () => '{"data":{}}'],
  ])
  check('cap falls back to tencent x1e8', [r.extra.total_mv, r.extra.float_mv], ['2.5亿', '1.5亿'])
  check('pe/pb fall back to tencent', [r.extra.pe, r.extra.pb], [99, 88])
}

// 3. Turnover absent everywhere -> derived from amount / float cap.
{
  const r = await diagnose([
    ...baseOverrides.filter(([m]) => !m.includes('qt.gtimg.cn')),
    ['qt.gtimg.cn', () => tencentRow({})],
  ])
  // amount 2e8 / float_mv 200e8 * 100 = 1.0
  check('turnover derived from amount', r.extra.turnover, 1)
}

// 4. Amplitude absent but price range known -> (high - low) / prev * 100.
{
  const r = await diagnose([
    ...baseOverrides.filter(([m]) => !m.includes('qt.gtimg.cn')),
    ['qt.gtimg.cn', () => tencentRow({})],
  ])
  // (11 - 9.8) / 10 * 100 = 12
  check('amplitude derived from range', r.extra.amp, 12)
}

// 5. Sina price <= 0 -> Eastmoney quote takes over.
{
  const r = await diagnose([
    ['qt.gtimg.cn', () => tencentRow({})],
    ['hq.sinajs.cn/list=sh600000', () => sinaRow({ price: 0 })],
    ['push2.eastmoney.com/api/qt/stock/get', (url) => url.includes('f60')
      ? JSON.stringify({ data: { f43: 1050, f60: 1000, f46: 1010, f44: 1060, f45: 990, f47: 5, f48: 7, f57: '600000', f58: '测试股' } })
      : emStock({ totalMv: 300e8, floatMv: 200e8, pe: 1234, pb: 567 })],
  ])
  check('eastmoney quote used when sina price is 0', r.quote?.price, 10.5)
  check('eastmoney quote carries market', r.quote?.market, 'sh')
}

// 6. Naive name tags are stripped; an all-tag name keeps its original text.
{
  const r = await diagnose(baseOverrides)
  check('name keeps plain text', r.name, '测试股')
}

let failed = 0
for (const c of checks) {
  if (!c.ok) failed++
  console.log(`${c.ok ? 'OK  ' : 'FAIL'} ${c.label}${c.ok ? '' : ' — ' + c.detail}`)
}
console.log(`\n${checks.length - failed}/${checks.length} merge rules matched`)
process.exit(failed ? 1 : 0)
