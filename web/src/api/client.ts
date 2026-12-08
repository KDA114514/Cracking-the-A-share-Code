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

// 同一个 key 的在途请求合并成一份，短时间内重复调用直接复用结果。
// 这一层用来抵消两个来源：StrictMode 下 effect 双执行，以及多个组件各自取同一份数据。
const inflight = new Map<string, Promise<unknown>>();
const CACHE_MS = 1500;
const cached = new Map<string, { at: number; value: unknown }>();

function getJson<T>(path: string, params: Record<string, string | undefined> = {}): Promise<T> {
  const query = Object.entries(params)
    .filter((entry): entry is [string, string] => entry[1] !== undefined)
    .map(([key, value]) => `${key}=${encodeURIComponent(value)}`)
    .join('&');
  const url = query ? `${path}?${query}` : path;

  const hit = cached.get(url);
  if (hit && Date.now() - hit.at < CACHE_MS) {
    return Promise.resolve(hit.value as T);
  }
  const running = inflight.get(url);
  if (running) {
    return running as Promise<T>;
  }

  const task = fetch(url)
    .then(async (response) => {
      const data: unknown = await response.json();
      cached.set(url, { at: Date.now(), value: data });
      return data as T;
    })
    .finally(() => {
      inflight.delete(url);
    });
  inflight.set(url, task);
  return task;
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
