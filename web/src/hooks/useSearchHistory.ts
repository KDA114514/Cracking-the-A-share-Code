import { useCallback, useEffect, useState } from 'react';
import type { Candidate } from '../api/types';

/** 最近搜索记录：聚焦空输入时展示，诊断成功才写入。 */
export interface HistoryItem {
  name: string;
  code: string;
  market: 'a' | 'hk' | 'idx';
}

const KEY = ['wza', 'diag-history'].join('-');
const LIMIT = 8;

function read(): HistoryItem[] {
  try {
    const raw = window.localStorage.getItem(KEY);
    if (!raw) {
      return [];
    }
    const parsed: unknown = JSON.parse(raw);
    if (!Array.isArray(parsed)) {
      return [];
    }
    return parsed.filter((item): item is HistoryItem =>
      Boolean(item) && typeof item === 'object'
      && typeof (item as HistoryItem).code === 'string'
      && typeof (item as HistoryItem).name === 'string');
  } catch {
    return [];
  }
}

function write(items: HistoryItem[]) {
  try {
    window.localStorage.setItem(KEY, JSON.stringify(items));
  } catch {
    // 隐私模式等写不进去的情况：内存里仍可用，只是不持久
  }
}

export function useSearchHistory() {
  const [items, setItems] = useState<HistoryItem[]>(read);

  useEffect(() => {
    setItems(read());
  }, []);

  const push = useCallback((candidate: Pick<Candidate, 'name' | 'code' | 'market'>) => {
    setItems((prev) => {
      // 按 market + code 去重，同一个 601318 不出现两次；重复项提到最前
      const rest = prev.filter((item) => !(item.market === candidate.market && item.code === candidate.code));
      const next = [{ name: candidate.name, code: candidate.code, market: candidate.market }, ...rest].slice(0, LIMIT);
      write(next);
      return next;
    });
  }, []);

  const remove = useCallback((target: HistoryItem) => {
    setItems((prev) => {
      const next = prev.filter((item) => !(item.market === target.market && item.code === target.code));
      write(next);
      return next;
    });
  }, []);

  const clear = useCallback(() => {
    setItems([]);
    write([]);
  }, []);

  return { items, push, remove, clear };
}

export default useSearchHistory;
