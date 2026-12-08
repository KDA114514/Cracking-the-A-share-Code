import { useCallback, useEffect, useRef, useState } from 'react';

export type ThemeMode = 'light' | 'dark' | 'system';

export interface UsePreferences {
  mode: ThemeMode;
  resolved: 'light' | 'dark';
  barHidden: boolean;
  saveFailed: boolean;
  setMode: (mode: ThemeMode) => boolean;
  setBarHidden: (hidden: boolean) => boolean;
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
  const latest = useRef(stored);
  const [saveFailed, setSaveFailed] = useState(false);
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

  const update = useCallback((patch: Partial<Stored>) => {
    const next = { ...latest.current, ...patch };
    latest.current = next;
    setStored(next);
    try {
      window.localStorage.setItem(KEY, JSON.stringify(next));
      setSaveFailed(false);
      return false;
    } catch {
      setSaveFailed(true);
      return true;
    }
  }, []);

  const setMode = useCallback((mode: ThemeMode) => update({ mode }), [update]);

  const setBarHidden = useCallback(
    (barHidden: boolean) => update({ barHidden }),
    [update],
  );

  return { mode: stored.mode, resolved, barHidden: stored.barHidden, saveFailed, setMode, setBarHidden };
}

export default usePreferences;
