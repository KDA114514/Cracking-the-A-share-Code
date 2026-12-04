import type { Eastmoney } from '../datasource/eastmoney'
import { trim } from '../datasource/http'
import type { Sina } from '../datasource/sina'
import { MARKET_CONTEXT } from '../knowledge'
import type { DiagnosisIndices, IndexQuote, FullIndexQuote, Quote, SectorMove, SectorRanking, MarketEnvironment } from '../types'
import { fixed } from './format'

export const MARKET_SYMBOLS = ['sh000001', 'sz399001', 'sz399006'] as const
export const DIAGNOSIS_SYMBOLS = [...MARKET_SYMBOLS, 'sh000905', 'sh000852', 'sh000300'] as const

const ownIndex = (indices: DiagnosisIndices, name: string): IndexQuote | FullIndexQuote | undefined =>
  Object.hasOwn(indices, name) ? indices[name] : undefined

export async function rankSectors(eastmoney: Eastmoney, sina: Sina, sleep: (ms: number) => Promise<void>): Promise<SectorRanking> {
  for (let i = 0; i < 2; i++) {
    try {
      const hot = (await eastmoney.sectorPage(1)).slice(0, 5)
      const cold = (await eastmoney.sectorPage(0)).slice(0, 5)
      if (hot.length) return { hot, cold, sector_src: '东方财富行业板块' }
    } catch {
      // Retry both pages together before falling back to Sina.
    }
    if (i === 0) await sleep(300)
  }
  try {
    const { hot, cold } = await sina.sectorRank()
    if (hot.length || cold.length) return { hot, cold, sector_src: '新浪行业板块' }
  } catch {
    return { hot: [], cold: [], sector_src: '' }
  }
  return { hot: [], cold: [], sector_src: '' }
}

function dateLabel(value: string): string {
  const date = /^(\d{4})-(\d{1,2})-(\d{1,2})$/.exec(value)
  if (!date || Number(date[1]) === 0) return value
  const y = Number(date[1]), m = Number(date[2]), d = Number(date[3])
  const day = new Date(0)
  day.setUTCFullYear(y, m - 1, d)
  if (day.getUTCFullYear() !== y || day.getUTCMonth() !== m - 1 || day.getUTCDate() !== d) return value
  return value + '（' + ['周日', '周一', '周二', '周三', '周四', '周五', '周六'][day.getUTCDay()] + '）'
}

const isFullIndex = (v: IndexQuote | FullIndexQuote | undefined): v is FullIndexQuote =>
  v !== undefined && typeof (v as Partial<FullIndexQuote>).date === 'string'

const amountOf = (v: IndexQuote | FullIndexQuote | undefined): number =>
  isFullIndex(v) ? v.amount || 0 : 0

const textField = (v: IndexQuote | FullIndexQuote | undefined, key: 'date' | 'time'): string =>
  isFullIndex(v) ? v[key] : ''

export function marketEnvironment(
  market: DiagnosisIndices, quote: Quote | null, now: Date,
): Pick<MarketEnvironment, 'date' | 'style' | 'note'> {
  const first = ownIndex(market, '上证指数') ?? Object.values(market).at(0)
  if (!first) return {
    date: MARKET_CONTEXT.date, style: MARKET_CONTEXT.style,
    note: '指数行情未获取，以下沿用最近收盘报告语境',
  }
  const d = textField(first, 'date') || quote?.date || ''
  const t = textField(first, 'time') || quote?.time || ''
  const beijing = new Date(now.getTime() + 8 * 3_600_000).toISOString()
  const today = beijing.slice(0, 10)
  let phase = '最近收盘'
  if (d === today) {
    const hm = t ? t.slice(0, 5) : beijing.slice(11, 16)
    phase = hm < '09:30' ? '盘前'
      : hm <= '11:30' || (hm >= '13:00' && hm <= '15:00') ? '盘中实时'
        : hm < '13:00' ? '午间休市' : '收盘'
  }
  let note = Object.entries(market).map(([name, v]) => name + ' ' + fixed(v.chg_pct, 2, true) + '%').join('，')
  const amount = amountOf(ownIndex(market, '上证指数')) + amountOf(ownIndex(market, '深证成指'))
  if (amount > 0) note += '；两市成交约 ' + fixed(amount / 1e12, 2) + ' 万亿'
    + (phase === '盘中实时' || phase === '午间休市' ? '（当日累计）' : '')
  note += '（' + phase + '）'
  const a = ownIndex(market, '沪深300')?.chg_pct, b = ownIndex(market, '中证500')?.chg_pct, c = ownIndex(market, '中证1000')?.chg_pct
  let style = '风格分化以指数涨跌幅为准'
  if (a != null && b != null && c != null) {
    style = c > b && b > a ? '小盘强于大盘（中证1000 > 中证500 > 沪深300），小盘/题材相对活跃'
      : a > b && b > c ? '大盘权重相对抗跌（沪深300 > 中证500 > 中证1000），小盘成长承压'
        : '大小盘分化不明显（按上述指数涨跌幅排序）'
  }
  return { date: dateLabel(d || today), style, note }
}

export function sectorHit(industry: string, moves: readonly SectorMove[]): SectorMove | undefined {
  const ind = trim(industry)
  if (!ind || ind === '未获取' || ind === '—') return undefined
  const direct = moves.find(([name]) => name.includes(ind) || ind.includes(name))
  if (direct) return direct
  const chars = Array.from(ind)
  return moves.find(([name]) => chars.slice(1).some((ch, i) => name.includes(chars[i] + ch)))
}

export function sectorNote({ hot, cold, sector_src }: SectorRanking): string {
  const format = (moves: SectorMove[], count: number) =>
    moves.slice(0, count).map(([name, change]) => name + ' ' + fixed(change, 2, true) + '%').join('、')
  if (!hot.length && !cold.length) return '板块排行未获取'
  const segments = []
  if (hot.length) segments.push('领涨 ' + format(hot, 3))
  if (cold.length) segments.push('领跌 ' + format(cold, 2))
  return segments.join('；') + (sector_src ? '（' + sector_src + '，最新时点）' : '')
}
