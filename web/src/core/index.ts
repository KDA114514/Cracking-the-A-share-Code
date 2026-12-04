import { Eastmoney } from './datasource/eastmoney'
import { F10 } from './datasource/f10'
import { HttpClient, type ByteDecoder, type Gunzip, type HttpTransport } from './datasource/http'
import { Sina } from './datasource/sina'
import { Tencent } from './datasource/tencent'
import { readKnowledge } from './knowledge'
import { diagnose } from './logic/diagnose'
import { DynamicKnowledge } from './logic/dynamic-kb'
import { localDate } from './logic/format'
import { MARKET_SYMBOLS } from './logic/market'
import { readPool, readRecommendation } from './logic/recommend'
import { readReport, syncReports } from './logic/reports'
import { Resolver } from './logic/resolve'
import type {
  CoreClock, CoreFiles, DiagnoseInput, Diagnosis, FileResult, IndexQuotes, KnowledgeResult,
  RecommendationResult, ReportSyncResult, ResolvedStock, SuggestionResult,
} from './types'

export type * from './types'
export type { ByteDecoder, Gunzip, HttpRequest, HttpResponse, HttpTransport } from './datasource/http'
export { knowledgePayload } from './knowledge'
export { recommendationCategories } from './logic/recommend'

export interface CoreOptions {
  transport: HttpTransport
  decode: ByteDecoder
  clock: CoreClock
  gunzip?: Gunzip
  files?: CoreFiles
  eastmoneySuggestToken?: string
  /** Opt in to the additional Sina name lookup only if Eastmoney has no candidates. */
  sinaSuggestFallback?: boolean
}

export interface StockMarketCore {
  diagnose(input: string | DiagnoseInput): Promise<Diagnosis>
  resolve(input: string): Promise<ResolvedStock | null>
  suggest(input?: string): Promise<SuggestionResult>
  market(): Promise<IndexQuotes>
  knowledge(): Promise<KnowledgeResult>
  recommend(): Promise<RecommendationResult>
  pool(): Promise<FileResult>
  report(kind: string): Promise<FileResult>
  syncReports(cloudBaseUrl: string): Promise<ReportSyncResult>
}

export function createCore(options: CoreOptions): StockMarketCore {
  const { files, clock, decode } = options
  const http = new HttpClient(options.transport, decode, options.gunzip)
  const eastmoney = new Eastmoney(http, ms => clock.sleep(ms), options.eastmoneySuggestToken)
  const sina = new Sina(http)
  const tencent = new Tencent(http)
  const f10 = new F10(http)
  const resolver = new Resolver(eastmoney, sina, options.sinaSuggestFallback)
  const dynamic = new DynamicKnowledge(f10, localDate(clock.now()), decode, files)
  const diagnosis = { resolver, eastmoney, sina, tencent, f10, dynamic, clock }

  return {
    diagnose: input => diagnose(input, diagnosis),
    resolve: input => resolver.resolve(input),
    suggest: input => resolver.suggest(input),
    market: () => sina.simpleIndices(MARKET_SYMBOLS),
    knowledge: () => readKnowledge(files),
    recommend: () => readRecommendation(decode, files),
    pool: () => readPool(files),
    report: kind => readReport(kind, files),
    syncReports: cloudBaseUrl => syncReports(cloudBaseUrl, http, () => clock.now(), files),
  }
}
