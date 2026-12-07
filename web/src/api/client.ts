import { endpoints } from './endpoints';
import type {
  DiagnoseQuery,
  DiagnoseResponse,
  HealthResponse,
  KnowledgeResponse,
  MarketResponse,
  RecommendResponse,
  ReportKind,
  ReportListResponse,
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

export function getReportList(kind: ReportKind): Promise<ReportListResponse> {
  return getJson<ReportListResponse>(endpoints.reportList, { type: kind });
}

export function getReportHtml(kind: ReportKind, date?: string): Promise<string> {
  const query = date ? `?date=${encodeURIComponent(date)}` : '';
  return fetch(`${endpoints.report}/${kind}${query}`).then((response) => {
    if (!response.ok) {
      throw new Error(`report ${response.status}`);
    }
    return response.text();
  });
}

export function getHealth(): Promise<HealthResponse> {
  return getJson<HealthResponse>(endpoints.health);
}
