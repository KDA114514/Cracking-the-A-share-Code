import type { HongKongQuote } from '../types'
import { HttpClient, floatOrNull, quotedFields, requireFloat } from './http'
import { hkCode, marketOf } from './security-id'

export interface TencentMetrics {
  pe?: number | null
  pb?: number | null
  float_mv?: number | null
  total_mv?: number | null
  turnover?: number | null
  amp?: number | null
  vol_ratio?: number | null
}

export class Tencent {
  constructor(private readonly http: HttpClient) {}

  private async fields(symbol: string): Promise<string[]> {
    for (let attempt = 0; attempt < 3; attempt++) {
      try {
        const f = quotedFields(await this.http.text('http://qt.gtimg.cn/q=' + symbol, {
          referer: 'https://gu.qq.com/', encoding: 'gbk',
        }), '~')
        if (f.length >= 35 && f[1]) return f
      } catch {}
    }
    return []
  }

  async hkStock(code: string): Promise<HongKongQuote | null> {
    try {
      const c = hkCode(code)
      const f = await this.fields('hk' + c)
      if (f.length < 35 || !f[1]) return null
      const price = requireFloat(f[3])
      const prev_close = requireFloat(f[4])
      if (!prev_close) return null
      const high = f[33] ? requireFloat(f[33]) : 0
      const low = f[34] ? requireFloat(f[34]) : 0
      const chg = price - prev_close
      const stamp = (f[30] ?? '').trim().replace(/\//g, '-')
      const gap = stamp.indexOf(' ')
      const date = gap > 0 ? stamp.slice(0, gap) : ''
      const time = gap > 0 ? stamp.slice(gap + 1) : ''
      return {
        name: f[1], code: c, market: 'hk', price, prev_close,
        open: f[5] ? requireFloat(f[5]) : price,
        high: high > 0 ? high : price, low: low > 0 ? low : price,
        volume: f[6] ? requireFloat(f[6]) : null,
        amount: null, date, time, chg, chg_pct: chg / prev_close * 100,
        pe: f[39] ? requireFloat(f[39]) || null : null,
        total_mv: f[45] ? requireFloat(f[45]) * 1e8 || null : null,
      }
    } catch {
      return null
    }
  }

  async stock(code: string): Promise<TencentMetrics> {
    try {
      const f = await this.fields(marketOf(code) + code)
      if (f.length < 50) return {}
      const num = (i: number) => floatOrNull(f[i])
      const floatMv = num(44)
      const totalMv = num(45)
      return {
        pe: num(39), pb: num(46),
        float_mv: floatMv === null ? null : floatMv * 1e8,
        total_mv: totalMv === null ? null : totalMv * 1e8,
        turnover: num(38), amp: num(43), vol_ratio: num(49),
      }
    } catch {
      return {}
    }
  }
}
