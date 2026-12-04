import type { EastmoneyQuote, SectorMove, StockMarket } from '../types'
import { HttpClient, floatOrNull, object, quoteParam, rows, scalar, str, trim } from './http'
import { hkCode, marketOf, secidOf, validCode } from './security-id'

const STOCK_URL = 'http://push2.eastmoney.com/api/qt/stock/get?secid='
const NOISE = new Set([
  'HKSTOCKF', 'OTCBB', 'OTCFUND', 'BK', 'BC', 'CFF', 'SF', 'EF',
  'FF', 'ZS', 'ZQ', 'HJ', 'WH', 'FUND', 'ETF', 'TRUST', '34', 'INDEX',
])

export interface UpstreamCandidate {
  name: string
  code: string
  market: StockMarket
}

export interface EastmoneyCandidate extends UpstreamCandidate {
  classify: string
}

export interface EastmoneyMeta {
  total_mv?: number | null
  float_mv?: number | null
  industry?: string
  board?: string
  pe?: number | null
  pb?: number | null
  name?: string
  turnover?: number | null
  amount?: number | null
}

function hundredth(value: unknown): number | null {
  const n = floatOrNull(value)
  return n === null ? null : n / 100
}

export class Eastmoney {
  constructor(
    private readonly http: HttpClient,
    private readonly sleep: (ms: number) => Promise<void>,
    private readonly suggestToken?: string,
  ) {}

  async suggest(keyword: string, count = 20): Promise<EastmoneyCandidate[]> {
    if (!this.suggestToken) return []
    try {
      const url = 'https://searchapi.eastmoney.com/api/suggest/get?input=' + quoteParam(keyword)
        + '&type=14&token=' + quoteParam(this.suggestToken) + '&count=' + count
      const data = object(await this.http.json(url, { referer: 'https://www.eastmoney.com/' }))
      const out: EastmoneyCandidate[] = []
      const seen = new Set<string>()
      for (const row of rows(object(data.QuotationCodeTable).Data)) {
        const classify = str(row.Classify)
        const name = trim(str(row.Name))
        const rawCode = trim(typeof row.Code === 'number' && row.Code ? String(row.Code) : str(row.Code))
        if (!name || NOISE.has(classify)) continue
        const padded = hkCode(rawCode)
        const market = validCode(rawCode) ? 'a'
          : classify === 'HK' && /^0\p{Nd}{4}$/u.test(padded) ? 'hk' : null
        if (market === null) continue
        const code = market === 'a' ? rawCode : padded
        const key = market + ':' + code
        if (seen.has(key)) continue
        seen.add(key)
        out.push({ name, code, market, classify })
      }
      return out
    } catch {
      return []
    }
  }

  async stock(code: string, hongKong = false, tries = hongKong ? 2 : 3): Promise<EastmoneyMeta> {
    const secid = hongKong ? '116.' + hkCode(code) : secidOf(code)
    const fields = 'f43,f57,f58,f116,f117,f127,f128,f162,f167' + (hongKong ? ',f168,f48' : '')
    for (let i = 0; i < tries; i++) {
      try {
        const data = object(object(await this.http.json(STOCK_URL + secid + '&fields=' + fields)).data)
        const pe = hundredth(data.f162)
        return {
          total_mv: hongKong ? floatOrNull(data.f116) : asMarketCap(data.f116),
          float_mv: hongKong ? floatOrNull(data.f117) : asMarketCap(data.f117),
          industry: str(data.f127), board: str(data.f128), name: str(data.f58),
          pe: hongKong ? pe || null : pe, pb: hundredth(data.f167),
          ...(hongKong ? { turnover: hundredth(data.f168), amount: floatOrNull(data.f48) } : {}),
        }
      } catch {
        await this.sleep(500)
      }
    }
    return {}
  }

  async quote(code: string, tries = 2): Promise<EastmoneyQuote | null> {
    for (let i = 0; i < tries; i++) {
      try {
        const data = object(object(await this.http.json(STOCK_URL + secidOf(code)
          + '&fields=f43,f44,f45,f46,f47,f48,f57,f58,f60')).data)
        const price = hundredth(data.f43)
        const prev_close = hundredth(data.f60)
        if (price === null || prev_close === null || price <= 0 || prev_close <= 0) continue
        const chg = price - prev_close
        return {
          name: str(data.f58), code: str(data.f57) || code, price, prev_close,
          open: hundredth(data.f46) || price,
          high: hundredth(data.f44) || price,
          low: hundredth(data.f45) || price,
          volume: scalar(data.f47), amount: scalar(data.f48),
          chg, chg_pct: chg / prev_close * 100, date: '', time: '', market: marketOf(code),
        }
      } catch {
        await this.sleep(400)
      }
    }
    return null
  }

  async sectorPage(po: 0 | 1, pz = 10): Promise<SectorMove[]> {
    const url = 'http://push2.eastmoney.com/api/qt/clist/get?pn=1&pz=' + pz + '&po=' + po
      + '&np=1&fltt=2&invt=2&fid=f3&fs=m:90+t:2&fields=f3,f12,f14'
    const data = object(object(await this.http.json(url)).data)
    const out: SectorMove[] = []
    for (const row of rows(data.diff)) {
      const name = str(row.f14)
      if (name && (typeof row.f3 === 'number' || typeof row.f3 === 'boolean')) {
        out.push([trim(name), Number(row.f3)])
      }
    }
    return out.sort((a, b) => po === 1 ? b[1] - a[1] : a[1] - b[1])
  }
}

/**
 * `em_stock` keeps f116/f117 raw (no /100, no type check) and Python's json turns both
 * ints and numeric strings into a number. Restricting this to `typeof === 'number'` would
 * silently drop a string-valued field that the Python side keeps.
 */
function asMarketCap(value: unknown): number | null {
  if (typeof value === 'number') return Number.isFinite(value) ? value : null
  if (typeof value === 'boolean') return Number(value)
  return floatOrNull(value)
}
