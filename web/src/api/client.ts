import { endpoints } from './endpoints';
import type {
  DiagnoseQuery,
  DiagnoseResponse,
  KnowledgeResponse,
  MarketResponse,
  RecommendResponse,
  SuggestResponse,
} from './types';

function getJson<T>(path: string, params: Record<string, string | undefined> = {}): Promise<T> {
  const query = Object.entries(params)
    .filter((entry): entry is [string, string] => entry[1] !== undefined)
    .map(([key, value]) => `${key}=${encodeURIComponent(value)}`)
    .join('&');

  return fetch(query ? `${path}?${query}` : path).then(async (response) => {
    const data: unknown = await response.json();
    return data as T;
  });
}

export function getDiagnosis({ q, code }: DiagnoseQuery = {}): Promise<DiagnoseResponse> {
  return getJson<DiagnoseResponse>(endpoints.diagnose, { q, code });
}

export function getSuggestions(q?: string): Promise<SuggestResponse> {
  return getJson<SuggestResponse>(endpoints.suggest, { q });
}

export function getRecommendation(): Promise<RecommendResponse> {
  return getJson<RecommendResponse>(endpoints.recommend);
}

export function getMarket(): Promise<MarketResponse> {
  return getJson<MarketResponse>(endpoints.market);
}

export function getKnowledge(): Promise<KnowledgeResponse> {
  return getJson<KnowledgeResponse>(endpoints.knowledge);
}
