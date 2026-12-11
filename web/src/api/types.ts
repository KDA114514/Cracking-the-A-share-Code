type JsonValue = null | boolean | number | string | JsonValue[] | JsonObject;

interface JsonObject {
  [key: string]: JsonValue | undefined;
}

interface ApiFailure {
  ok: false;
  msg: string;
}

export type RecommendationCategoryId = '1' | '2' | '3' | '4';

export interface RecommendationBasis extends JsonObject {
  closeReport: string;
  policyRadar: string;
  note: string;
  quoteSource: string;
  research: string;
}

export interface RecommendationStock extends JsonObject {
  name: string;
  code: string;
  price?: string | null;
  chg?: string | null;
  tag?: string | null;
  logic: string;
  catalyst?: string | null;
  risk?: string | null;
  source?: string | null;
}

export interface RecommendationCategory extends JsonObject {
  label?: string | null;
  updatedAt?: string | null;
  rule?: string | null;
  definition?: string | null;
  stocks?: RecommendationStock[] | null;
}

export interface RemovedStock extends JsonObject {
  name: string;
  code: string;
  reason?: string | null;
  note?: string | null;
  removedAt?: string | null;
  cat?: string | null;
}

export type RecommendationCategories = Partial<
  Record<RecommendationCategoryId, RecommendationCategory | null>
>;

export interface RecommendationPool extends JsonObject {
  updatedAt?: string | null;
  asof?: string | null;
  basis?: RecommendationBasis | null;
  categories?: RecommendationCategories | null;
  removed?: RemovedStock[] | null;
  sources?: string[];
}

export type RecommendResponse = { ok: true; pool: JsonValue; msg?: string } | ApiFailure;

export interface Candidate {
  name: string;
  code: string;
  /** idx 是指数：code 为带前缀符号（sh000001 / sz399001 / HSI），避免与个股 6 位代码混淆 */
  market: 'a' | 'hk' | 'idx';
  src: string;
  exact: boolean;
}

export interface SuggestResponse {
  ok: true;
  candidates: Candidate[];
  names: string[];
}

export interface DiagnoseQuery {
  q?: string;
  code?: string;
}

export interface StockQuote {
  name: string;
  price: number;
  prev_close: number;
  open: number;
  high: number;
  low: number;
  volume: number | null;
  amount: number | null;
  chg: number;
  chg_pct: number;
  date: string;
  time: string;
  code?: string;
  market?: 'sh' | 'sz' | 'bj' | 'hk';
}

export interface DiagnosisExtra {
  industry: string;
  board: string;
  total_mv: string;
  float_mv: string;
  pe: number | null;
  pb: number | null;
  pe_level: string;
  turnover: number | null;
  amp: number | null;
  mv_class: string;
  /** 指数专用：滚动市盈率与 5 年分位（0~1），个股不返回 */
  pe_quantile?: number | null;
  pe_window_years?: number | null;
  /** 指数专用：股息率(%)。中证 indicator.xls 只给约 21 个交易日滚动窗口，
   *  分位要本地按日滚存满 250 天才给，不够时 div_quantile 为 null。 */
  div?: number | null;
  div_quantile?: number | null;
  div_date?: string | null;
  div_samples?: number | null;
}

export interface MarketIndex {
  name: string;
  price: number;
  chg: number;
  chg_pct: number;
}

export type MarketResponse = Record<string, MarketIndex>;

interface DiagnosisMarketIndex extends MarketIndex {
  amount?: number;
  date?: string;
  time?: string;
}

interface MarketEnvironment {
  date: string;
  style: string;
  note: string;
  hot: [string, number][];
  cold: [string, number][];
  sector_src: string;
}

export interface DiagnosisSuccess {
  ok: true;
  code: string;
  name: string;
  deep: boolean;
  kb_mode: 'local' | 'dynamic' | 'fallback' | 'f10' | '指数';
  resolve: string;
  matched: string;
  quote: StockQuote | null;
  extra: DiagnosisExtra;
  part1: string[];
  part2: string[];
  part3: string[];
  /** 指数有四段（③ 估值分位 ④ 相对大盘），个股只有三段 */
  part4?: string[];
  /** 段标题由后端给：个股三段，指数四段；前端按长度渲染，别写死 */
  part_titles?: string[];
  market: Record<string, DiagnosisMarketIndex>;
  market_env: MarketEnvironment;
  asof: string;
  kb_sources: string[];
}

export type DiagnoseResponse = DiagnosisSuccess | ApiFailure;

interface StockKbEntry {
  name: string;
  tag: string;
  one_liner: string;
  chain: string;
  profit: string;
  imagination: string;
  rigid: boolean;
  anchor: string;
  driver: string[];
  bright: string;
  elasticity: string;
  index_link: string;
  capital: string;
  peer: string;
  position: string;
  strategy: string;
  risk: string[];
  sources: string[];
}

interface SectorKbEntry {
  position: string;
  profit: string;
  imagination: string;
  stability: string;
  rigid: boolean;
  feature: string;
}

interface MarketContext {
  date: string;
  close_time: string;
  indices: string;
  breadth: string;
  style: string;
  mainline: string;
  funds: string;
  policy: string[];
  risk: string[];
  sources: string[];
}

export interface KnowledgeResponse {
  asof: string;
  stock_kb: Record<string, StockKbEntry>;
  sector_kb: Record<string, SectorKbEntry>;
  name_map: Record<string, string>;
  market_context: MarketContext;
  leader_map: [string, string][];
}

export type ReportKind = 'close' | 'policy' | 'recommend' | 'weekly';

export interface ReportListItem {
  date: string;
  label: string;
  file: string;
}

export type ReportListResponse =
  | { ok: true; type: string; items: ReportListItem[] }
  | { ok: false; msg: string };

export interface HealthResponse {
  ok: boolean;
  service?: string;
  version?: string;
  pid?: number;
  port?: number;
  uptime_sec?: number;
  reports?: Record<string, number>;
  tdx_bridge?: boolean;
}
