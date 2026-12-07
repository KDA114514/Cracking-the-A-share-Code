import { useCallback, useEffect, useRef, useState } from 'react';
import type { Candidate, DiagnosisSuccess } from '../api/types';
import { htmlText } from '../components/legacyText';
import { fetchSuggest, fetchDiagnose } from '../runtime/data-source';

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
  const suggestId = useRef(0);
  const requestId = useRef(0);

  useEffect(
    () => () => {
      if (suggestTimer.current !== null) {
        clearTimeout(suggestTimer.current);
      }
    },
    [],
  );

  const hideCandidates = useCallback(() => {
    suggestId.current += 1;
    setCandidates([]);
  }, []);

  const changeQuery = useCallback((value: string) => {
    setQuery(value);
    if (suggestTimer.current !== null) {
      clearTimeout(suggestTimer.current);
      suggestTimer.current = null;
    }
    const q = value.trim();
    suggestId.current += 1;
    const id = suggestId.current;
    if (!q) {
      setCandidates([]);
      return;
    }
    suggestTimer.current = setTimeout(() => {
      suggestTimer.current = null;
      fetchSuggest(q)
        .then((cands) => {
          if (id === suggestId.current) {
            setCandidates(cands);
          }
        })
        .catch(() => {});
    }, SUGGEST_DELAY_MS);
  }, []);

  const fill = useCallback((value: string) => {
    setQuery(value);
  }, []);

  const diagnose = useCallback((q: string) => {
    requestId.current += 1;
    const id = requestId.current;
    setPhase('loading');
    setFailure('');
    fetchDiagnose(q)
      .then((data) => {
        if (id !== requestId.current) {
          return;
        }
        setResult(data);
        setPhase('ready');
      })
      .catch((error: unknown) => {
        if (id !== requestId.current) {
          return;
        }
        setResult(null);
        setPhase('failed');
        setFailure(`请求失败：${htmlText(error)}`);
      });
  }, []);

  return { query, candidates, phase, result, failure, changeQuery, fill, hideCandidates, diagnose };
}

export default useDiagnosis;
