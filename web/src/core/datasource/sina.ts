import type { DiagnosisIndices, IndexQuote, SectorMove, SinaQuote } from '../types'
import type { UpstreamCandidate } from './eastmoney'
import { HttpClient, object, parseJson, quoteParam, quotedFields, requireFloat, trim } from './http'
import { hkCode, marketOf, validCode } from './security-id'

const HQ = 'http://hq.sinajs.cn/list='
const READ_GBK = { referer: 'https://finance.sina.com.cn', encoding: 'gbk' } as const

export class Sina {
  constructor(private readonly http: HttpClient) {}

  async stock(code: string): Promise<SinaQuote | null> {
    try {
      const tdx = await this.tdxQuote(code)
      if (tdx) return tdx
    } catch {}
    try {
      const f = quotedFields(await this.http.text(HQ + marketOf(code) + code, READ_GBK), ',')
      if (f.length < 32 || !f[0]) return null
      const price = requireFloat(f[3])
      const prev_close = requireFloat(f[2])
      const chg = price - prev_close
      return {
        name: f[0], price, prev_close, open: requireFloat(f[1]),
        high: requireFloat(f[4]), low: requireFloat(f[5]),
        volume: requireFloat(f[8]), amount: requireFloat(f[9]), chg,
        chg_pct: prev_close ? chg / prev_close * 100 : 0,
        date: f[30], time: f[31],
      }
    } catch {
      return null
    }
  }

  private async tdxQuote(code: string): Promise<SinaQuote | null> {
    const base = 'http://127.0.0.1:8770'
    const d = await this.http.json(base + '/quote?codes=' + code) as { ok?: boolean; data?: Record<string, unknown>[] }
    const q = d?.ok ? d.data?.[0] : undefined
    if (!q) return null
    const price = Number(q.close ?? 0)
    const prev_close = Number(q.last_close ?? 0)
    if (!(price > 0) || !(prev_close > 0)) return null
    const name = await this.tdxName(code)
    const chg = price - prev_close
    return {
      name, price, prev_close, open: Number(q.open ?? price),
      high: Number(q.high ?? price), low: Number(q.low ?? price),
      volume: Number(q.volume ?? 0), amount: Number(q.amount ?? 0), chg,
      chg_pct: chg / prev_close * 100,
      date: '', time: '',
    }
  }

  private async tdxName(code: string): Promise<string> {
    try {
      const base = 'http://127.0.0.1:8770'
      const d = await this.http.json(base + '/suggest?q=' + code) as { ok?: boolean; candidates?: { code?: string; name?: string }[] }
      for (const it of d?.candidates ?? []) {
        if (it.code === code) return it.name ?? ''
      }
    } catch {}
    return ''
  }

  private async tdxIndices(symbols: readonly string[]): Promise<DiagnosisIndices> {
    const base = 'http://127.0.0.1:8770'
    const codes = symbols.map(s => s.slice(2)).join(',')
    const d = await this.http.json(base + '/index?codes=' + codes) as { ok?: boolean; data?: Record<string, unknown>[] }
    if (!d?.ok || !d.data) return {}
    const all = await this.http.json(base + '/codes') as { ok?: boolean; data?: { code?: string; name?: string }[] }
    const names = new Map<string, string>()
    for (const it of all?.data ?? []) {
      if (it.code) names.set(it.code, it.name ?? '')
    }
    const out: DiagnosisIndices = {}
    for (const q of d.data) {
      const code = String(q.code ?? '')
      const price = Number(q.close ?? 0)
      const prev = Number(q.last_close ?? 0)
      if (!code || !(price > 0)) continue
      const chg = prev ? price - prev : 0
      const name = names.get(code) || code
      out[name] = {
        name, price, chg,
        chg_pct: prev ? chg / prev * 100 : 0,
        amount: Number(q.amount ?? 0),
        date: '', time: '',
      }
    }
    return out
  }

  async index(symbol: string): Promise<IndexQuote | null> {
    try {
      const f = quotedFields(await this.http.text(HQ + 's_' + symbol, READ_GBK), ',')
      if (f.length < 4) return null
      return { name: f[0], price: requireFloat(f[1]), chg: requireFloat(f[2]), chg_pct: requireFloat(f[3]) }
    } catch {
      return null
    }
  }

  async indices(symbols: readonly string[]): Promise<DiagnosisIndices> {
    try {
      const tdx = await this.tdxIndices(symbols)
      if (Object.keys(tdx).length > 0) return tdx
    } catch {}
    try {
      const body = await this.http.text(HQ + symbols.join(','), READ_GBK)
      const out = new Map<string, DiagnosisIndices[string]>()
      for (const line of body.split(/\r\n|[\r\n\v\f\x1c-\x1e\x85\u2028\u2029]/)) {
        const f = /hq_str_([a-z0-9]+)="([^"]*)"/.exec(line)?.[2].split(',')
        if (!f || f.length < 32 || !f[0] || !f[3]) continue
        const prev = f[2] ? requireFloat(f[2]) : 0
        const price = requireFloat(f[3])
        const chg = prev ? price - prev : 0
        out.set(f[0], {
          name: f[0], price, chg, chg_pct: prev ? chg / prev * 100 : 0,
          amount: f[9] ? requireFloat(f[9]) : 0, date: f[30], time: f[31],
        })
      }
      if (out.size) return Object.fromEntries(out)
    } catch {
    }
    return this.simpleIndices(symbols)
  }

  async simpleIndices(symbols: readonly string[]): Promise<Record<string, IndexQuote>> {
    const out = new Map<string, IndexQuote>()
    for (const sym of symbols) {
      const index = await this.index(sym)
      if (index) out.set(index.name, index)
    }
    return Object.fromEntries(out)
  }

  async sectorRank(): Promise<{ hot: SectorMove[]; cold: SectorMove[] }> {
    const txt = await this.http.text('http://vip.stock.finance.sina.com.cn/q/view/newSinaHy.php', READ_GBK)
    const data = object(parseJson(txt.slice(txt.indexOf('{'), txt.lastIndexOf('}') + 1)))
    const rows: SectorMove[] = []
    for (const value of Object.values(data)) {
      if (typeof value !== 'string') continue
      const f = value.split(',')
      if (f.length < 6) continue
      try {
        rows.push([trim(f[1]), requireFloat(f[5])])
      } catch {
        continue
      }
    }
    rows.sort((a, b) => b[1] - a[1])
    return { hot: rows.slice(0, 5), cold: rows.slice(-5).reverse() }
  }

  async suggest(keyword: string): Promise<UpstreamCandidate[]> {
    try {
      const body = await this.http.text('https://suggest3.sinajs.cn/suggest/type=11,31&key='
        + quoteParam(keyword), READ_GBK)
      const data = /\bsuggestvalue\s*=\s*"([^"]*)"/.exec(body)?.[1] ?? ''
      const out: UpstreamCandidate[] = []
      for (const row of data.split(';')) {
        const f = row.split(',')
        const name = trim(f[4] || f[0])
        if (!name) continue
        const raw = (f[2] || f[3] || '').replace(/^(sh|sz|bj|hk)/i, '')
        if (f[1] === '11' && validCode(raw)) out.push({ name, code: raw, market: 'a' })
        if (f[1] === '31' && /^\p{Nd}{1,5}$/u.test(raw) && /^0\p{Nd}{4}$/u.test(hkCode(raw))) {
          out.push({ name, code: hkCode(raw), market: 'hk' })
        }
      }
      return out
    } catch {
      return []
    }
  }
}
