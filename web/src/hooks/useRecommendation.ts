import { useCallback, useEffect, useState } from 'react';
import { fetchRecommend } from '../runtime/data-source';

import type {
  RecommendResponse,
  RecommendationBasis,
  RecommendationCategoryId,
  RecommendationPool,
  RecommendationStock,
  RemovedStock,
} from '../api/types';
import { htmlText } from '../components/legacyText';

const CATEGORY_IDS: RecommendationCategoryId[] = ['1', '2', '3', '4'];

export const LOADING_TEXT = '正在加载推荐池…';
export const EMPTY_POOL_TEXT = '推荐池尚未生成（等周日/交易日定时任务生成后自动展示）。';

export interface RecommendationCategoryView {
  id: RecommendationCategoryId;
  updatedAt: string;
  rule: string;
  definition: string;
  stocks: RecommendationStock[];
}

export type RecommendationBody =
  | { kind: 'message'; text: string }
  | { kind: 'pool'; categories: RecommendationCategoryView[]; removed: RemovedStock[] };

export interface RecommendationView {
  updatedText: string;
  basis: RecommendationBasis | null;
  body: RecommendationBody | null;
  reload: () => void;
}

interface RecommendationState {
  updatedText: string;
  basis: RecommendationBasis | null;
  body: RecommendationBody | null;
}

interface RecommendationPatch {
  updatedText: string | null;
  basis: RecommendationBasis | null;
  body: RecommendationBody;
}

function hasCategories(value: unknown): value is RecommendationPool {
  return typeof value === 'object' && value !== null && Boolean((value as { categories?: unknown }).categories);
}

function buildPatch(data: RecommendResponse): RecommendationPatch {
  if (!data.ok) {
    return { updatedText: null, basis: null, body: { kind: 'message', text: htmlText(data.msg) } };
  }
  const pool = data.pool;
  if (!hasCategories(pool)) {
    return { updatedText: null, basis: null, body: { kind: 'message', text: EMPTY_POOL_TEXT } };
  }
  const categories: RecommendationCategoryView[] = [];
  for (const id of CATEGORY_IDS) {
    const category = pool.categories?.[id];
    if (!category) {
      continue;
    }
    categories.push({
      id,
      updatedAt: category.updatedAt || '—',
      rule: category.rule || '',
      definition: category.definition || '',
      stocks: category.stocks || [],
    });
  }
  return {
    updatedText: '最近更新：' + (pool.updatedAt || '—') + '　|　数据截至：' + (pool.asof || '—'),
    basis: pool.basis || null,
    body: { kind: 'pool', categories, removed: pool.removed || [] },
  };
}

export function useRecommendation(): RecommendationView {
  const [state, setState] = useState<RecommendationState>({
    updatedText: LOADING_TEXT,
    basis: null,
    body: null,
  });
  const [nonce, setNonce] = useState(0);

  const reload = useCallback(() => setNonce((value) => value + 1), []);

  useEffect(() => {
    let ignore = false;
    fetchRecommend()
      .then((data: RecommendResponse) => {
        if (ignore) {
          return;
        }
        const patch = buildPatch(data);
        setState((prev) => ({
          updatedText: patch.updatedText ?? prev.updatedText,
          basis: patch.basis ?? prev.basis,
          body: patch.body,
        }));
      })
      .catch((error: unknown) => {
        if (ignore) {
          return;
        }
        setState((prev) => ({
          ...prev,
          body: { kind: 'message', text: '加载失败：' + htmlText(error) },
        }));
      });
    return () => {
      ignore = true;
    };
  }, [nonce]);

  return { updatedText: state.updatedText, basis: state.basis, body: state.body, reload };
}
