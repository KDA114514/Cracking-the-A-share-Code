import { useCallback, useEffect, useRef, useState } from 'react';
import { getDiagnosis, getSuggestions } from '../api/client';
import type { Candidate, DiagnosisSuccess } from '../api/types';
import { htmlText } from '../components/legacyText';

export type DiagnosisPhase = 'idle' | 'loading' | 'failed' | 'ready';

export interface UseDiagnosis {
  query: string;
  candidates: Candidate[];
  phase: DiagnosisPhase;
  result: DiagnosisSuccess | null;
  failure: string;
  changeQuery: (value: string) => void;
  fill: (value: string) => void;
  hideCandidates: () => void;
  diagnose: (q: string) => void;
}

const SUGGEST_DELAY_MS = 250;

export function useDiagnosis(): UseDiagnosis {
  const [query, setQuery] = useState('');
  const [candidates, setCandidates] = useState<Candidate[]>([]);
  const [phase, setPhase] = useState<DiagnosisPhase>('idle');
  const [result, setResult] = useState<DiagnosisSuccess | null>(null);
  const [failure, setFailure] = useState('');
  const suggestTimer = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(
    () => () => {
      if (suggestTimer.current !== null) {
        clearTimeout(suggestTimer.current);
      }
    },
    [],
  );

  const hideCandidates = useCallback(() => {
    setCandidates([]);
  }, []);

  // 输入即联想：清掉上一个定时器，空输入直接收起候选，其余延迟 250ms 拉取。
  const changeQuery = useCallback((value: string) => {
    setQuery(value);
    if (suggestTimer.current !== null) {
      clearTimeout(suggestTimer.current);
      suggestTimer.current = null;
    }
    const q = value.trim();
    if (!q) {
      setCandidates([]);
      return;
    }
    suggestTimer.current = setTimeout(() => {
      suggestTimer.current = null;
      getSuggestions(q)
        .then((data) => {
          setCandidates(Array.isArray(data.candidates) ? data.candidates : []);
        })
        .catch(() => {});
    }, SUGGEST_DELAY_MS);
  }, []);

  // 只改输入框文字，不触发联想（快捷标的与候选点击都走这里）。
  const fill = useCallback((value: string) => {
    setQuery(value);
  }, []);

  const diagnose = useCallback((q: string) => {
    setPhase('loading');
    setResult(null);
    setFailure('');
    getDiagnosis({ q })
      .then((data) => {
        if (!data.ok) {
          setPhase('failed');
          setFailure(htmlText(data.msg));
          return;
        }
        setResult(data);
        setPhase('ready');
      })
      .catch((error: unknown) => {
        setPhase('failed');
        setFailure(`请求失败：${htmlText(error)}`);
      });
  }, []);

  return { query, candidates, phase, result, failure, changeQuery, fill, hideCandidates, diagnose };
}

export default useDiagnosis;
