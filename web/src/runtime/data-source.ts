import type { StockMarketCore } from '../core'
import { buildCore } from './create-core'
import { getDiagnosis, getSuggestions, getRecommendation } from '../api/client'
import type { Candidate, DiagnosisSuccess, RecommendResponse } from '../api/types'

export const isTauri = '__TAURI_INTERNALS__' in window

let corePromise: Promise<StockMarketCore> | null = null
function getCore(): Promise<StockMarketCore> {
  if (!corePromise) corePromise = buildCore()
  return corePromise
}

export async function fetchSuggest(q: string): Promise<Candidate[]> {
  if (isTauri) {
    const core = await getCore()
    const data = await core.suggest(q)
    return data.candidates as unknown as Candidate[]
  }
  const data = await getSuggestions(q)
  return Array.isArray(data.candidates) ? data.candidates : []
}

export async function fetchDiagnose(q: string): Promise<DiagnosisSuccess> {
  if (isTauri) {
    const core = await getCore()
    const data = await core.diagnose(q)
    if (!data.ok) throw new Error(data.msg)
    return data as unknown as DiagnosisSuccess
  }
  const data = await getDiagnosis({ q })
  if (!data.ok) throw new Error(data.msg)
  return data
}

export async function fetchRecommend(): Promise<RecommendResponse> {
  if (isTauri) {
    const core = await getCore()
    const data = await core.recommend()
    return data as unknown as RecommendResponse
  }
  return getRecommendation()
}
