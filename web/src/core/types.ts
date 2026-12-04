export type JsonValue = null | boolean | number | string | JsonValue[] | { [key: string]: JsonValue }
export type Scalar = Exclude<JsonValue, JsonValue[] | { [key: string]: JsonValue }>

export type StockMarket = 'a' | 'hk'
export type AExchange = 'sh' | 'sz' | 'bj'
export interface Candidate {
  name: string
  code: string
  market: StockMarket
  src: '本地名称库' | '港股名称库' | '东方财富在线联想' | '新浪财经在线联想'
  exact: boolean
}
export interface SuggestionResult {
  ok: true
  candidates: Candidate[]
  names: string[]
}
export type ResolveSource =
  | '港股代码直输' | '代码直输' | '文本内代码解析'
  | '本地名称库' | '本地名称库（汉字模糊）'
  | '港股名称库' | '港股名称库（汉字模糊）'
  | '东方财富在线检索' | '新浪财经在线检索'
export interface ResolvedStock {
  code: string
  matched: string
  source: ResolveSource
  market: StockMarket
}

interface QuoteBase {
  name: string
  price: number
  prev_close: number
  open: number
  high: number
  low: number
  chg: number
  chg_pct: number
  date: string
  time: string
}
export interface SinaQuote extends QuoteBase {
  amount: number
  volume: number
  code?: never
  market?: never
}
export interface EastmoneyQuote extends QuoteBase {
  amount: Scalar
  volume: Scalar
  code: string
  market: AExchange
}
export interface HongKongQuote extends QuoteBase {
  amount: number | null
  volume: number | null
  code: string
  market: 'hk'
}
export type Quote = SinaQuote | EastmoneyQuote | HongKongQuote

export interface IndexQuote {
  name: string
  price: number
  chg: number
  chg_pct: number
}
export interface FullIndexQuote extends IndexQuote {
  amount: number
  date: string
  time: string
}
export type IndexQuotes = Record<string, IndexQuote>
export type DiagnosisIndices = Record<string, IndexQuote | FullIndexQuote>

export type SectorMove = [name: string, changePct: number]
export interface SectorRanking {
  hot: SectorMove[]
  cold: SectorMove[]
  sector_src: '' | '东方财富行业板块' | '新浪行业板块'
}
export interface MarketEnvironment extends SectorRanking {
  date: string
  style: string
  note: string
}

export type PeLevel = '未知' | '亏损' | '低' | '中' | '偏高' | '高'
export type MarketCapClass = '未知市值' | '大盘股' | '中盘股' | '中小盘' | '小盘股'
export interface DiagnosisMeta {
  industry: string
  board: string
  total_mv: number | null
  float_mv: number | null
  pe: number | null
  pb: number | null
  pe_level: PeLevel
  turnover: number | null
  mv_class: MarketCapClass
  amp: number | null
}
export type DiagnosisExtra = Omit<DiagnosisMeta, 'total_mv' | 'float_mv'> & {
  total_mv: string
  float_mv: string
}

export interface DiagnoseInput {
  q?: string | null
  code?: string | null
}
export interface DiagnosisFailure {
  ok: false
  msg: string
}
export interface DiagnosisSuccess {
  ok: true
  code: string
  name: string
  deep: boolean
  kb_mode: 'local' | 'dynamic' | 'fallback'
  resolve: ResolveSource
  matched: string
  quote: Quote | null
  extra: DiagnosisExtra
  part1: string[]
  part2: string[]
  part3: string[]
  market: DiagnosisIndices
  market_env: MarketEnvironment
  asof: string
  kb_sources: readonly string[]
}
export type Diagnosis = DiagnosisSuccess | DiagnosisFailure

export interface StockKbEntry {
  readonly name: string
  readonly tag: string
  readonly one_liner: string
  readonly chain: string
  readonly profit: string
  readonly imagination: string
  readonly rigid: boolean
  readonly anchor: string
  readonly driver: readonly string[]
  readonly bright: string
  readonly elasticity: string
  readonly index_link: string
  readonly capital: string
  readonly peer: string
  readonly position: string
  readonly strategy: string
  readonly risk: readonly string[]
  readonly sources: readonly string[]
}
export interface SectorProfile {
  readonly position: string
  readonly profit: string
  readonly imagination: string
  readonly stability: string
  readonly rigid: boolean
  readonly feature: string
}
export interface MarketContext {
  readonly date: string
  readonly close_time: string
  readonly indices: string
  readonly breadth: string
  readonly style: string
  readonly mainline: string
  readonly funds: string
  readonly policy: readonly string[]
  readonly risk: readonly string[]
  readonly sources: readonly string[]
}
export type LeaderPair = readonly [industry: string, description: string]
export interface KnowledgePayload {
  asof: string
  stock_kb: Readonly<Partial<Record<string, StockKbEntry>>>
  sector_kb: Readonly<Record<string, SectorProfile>>
  name_map: Readonly<Record<string, string>>
  market_context: MarketContext
  leader_map: readonly LeaderPair[]
}

export type CategoryId = '1' | '2' | '3' | '4'
export interface RecommendationCategory {
  id: CategoryId
  data: { [key: string]: JsonValue }
  stocks: readonly JsonValue[]
}
export type RecommendationResult =
  | { ok: true; pool: JsonValue; msg?: never }
  | { ok: true; pool: null; msg: '推荐池尚未生成' }
  | DiagnosisFailure

export type ReportKind = 'close' | 'policy' | 'recommend'
export type FileResult =
  | { ok: true; bytes: Uint8Array; contentType: 'application/json; charset=utf-8' | 'text/html; charset=utf-8' }
  | { ok: false; status: 404; msg: 'not found' | '未知报告类型' | '报告目录不存在' | '报告尚未生成' }

export type KnowledgeResult =
  | { kind: 'file'; bytes: Uint8Array }
  | { kind: 'generated'; payload: KnowledgePayload }

export interface ReportSyncResult {
  ok: boolean
  messages: string[]
  status: 'ALL_OK' | 'SOME_FAILED'
}

/** Paths use forward slashes and are relative to the repository root selected by the host. */
export interface CoreFiles {
  readBytes(path: string): Promise<Uint8Array | null>
  listDirectory(path: string): Promise<readonly string[] | null>
  writeBytes?(path: string, bytes: Uint8Array): Promise<void>
  makeDirectory?(path: string): Promise<void>
}

export interface CoreClock {
  now(): Date
  sleep(ms: number): Promise<void>
}
