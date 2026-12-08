import { useCallback, useEffect, useState } from 'react';

export type ThemeMode = 'light' | 'dark' | 'system';

export interface UsePreferences {
  mode: ThemeMode;
  resolved: 'light' | 'dark';
  barHidden: boolean;
  setMode: (mode: ThemeMode) => void;
  setBarHidden: (hidden: boolean) => void;
}

const KEY = ['wza', 'prefs'].join('-');

interface Stored {
  mode: ThemeMode;
  barHidden: boolean;
}

const FALLBACK: Stored = { mode: 'dark', barHidden: false };

function read(): Stored {
  try {
    const raw = window.localStorage.getItem(KEY);
    if (!raw) {
      return FALLBACK;
    }
    const data = JSON.parse(raw) as Partial<Stored>;
    const mode: ThemeMode =
      data.mode === 'light' || data.mode === 'dark' || data.mode === 'system' ? data.mode : FALLBACK.mode;
    return { mode, barHidden: Boolean(data.barHidden) };
  } catch {
    return FALLBACK;
  }
}

function systemDark(): boolean {
  return Boolean(window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches);
}

export function usePreferences(): UsePreferences {
  const [stored, setStored] = useState<Stored>(read);
  const [dark, setDark] = useState<boolean>(systemDark);

  const resolved: 'light' | 'dark' = stored.mode === 'system' ? (dark ? 'dark' : 'light') : stored.mode;

  useEffect(() => {
    document.documentElement.dataset.theme = resolved;
  }, [resolved]);

  useEffect(() => {
    if (!window.matchMedia) {
      return;
    }
    const query = window.matchMedia('(prefers-color-scheme: dark)');
    const onChange = () => setDark(query.matches);
    query.addEventListener('change', onChange);
    return () => query.removeEventListener('change', onChange);
  }, []);

  // 改动即落盘：切换本身就是明确意图，不需要再点「保存」。
  // 写盘用函数式更新里算好的 next，避免读到上一帧的 stored。
  const update = useCallback((patch: Partial<Stored>) => {
    setStored((prev) => {
      const next = { ...prev, ...patch };
      try {
        window.localStorage.setItem(KEY, JSON.stringify(next));
      } catch {
        // 隐私模式等写不进去的情况：内存里的状态仍然生效，只是不持久
      }
      return next;
    });
  }, []);

  const setMode = useCallback((mode: ThemeMode) => update({ mode }), [update]);

  const setBarHidden = useCallback(
    (barHidden: boolean) => update({ barHidden }),
    [update],
  );


  return { mode: stored.mode, resolved, barHidden: stored.barHidden, setMode, setBarHidden };
}

export default usePreferences;
