import { useCallback, useEffect, useState } from 'react';
import { getReportHtml, getReportList } from '../api/client';
import type { ReportKind, ReportListItem } from '../api/types';

export type ReportPhase = 'loading' | 'ready' | 'empty' | 'failed';

export interface ReportView {
  phase: ReportPhase;
  items: ReportListItem[];
  date: string;
  html: string;
  failure: string;
  selectDate: (date: string) => void;
  reload: () => void;
}

const LIST_FAILURE = '取不到报告列表：需运行「启动.bat」，且手机与电脑在同一局域网（报告也可走公网云端）。';
const HTML_FAILURE = '日期的报告未取到，请稍后重试';
const FORMAT_FAILURE = '数据格式异常，请稍后刷新';
const HTML_PATTERN = /<\s*(html|body|div|table)/i;

export function useReport(kind: ReportKind): ReportView {
  const [phase, setPhase] = useState<ReportPhase>('loading');
  const [items, setItems] = useState<ReportListItem[]>([]);
  const [date, setDate] = useState('');
  const [html, setHtml] = useState('');
  const [failure, setFailure] = useState('');
  const [nonce, setNonce] = useState(0);

  const reload = useCallback(() => setNonce((value) => value + 1), []);
  const selectDate = useCallback((next: string) => setDate(next), []);

  useEffect(() => {
    let ignore = false;
    setPhase('loading');
    getReportList(kind)
      .then((data) => {
        if (ignore) {
          return;
        }
        const list = data.ok && Array.isArray(data.items) ? data.items : [];
        setItems(list);
        if (!list.length) {
          setDate('');
          setHtml('');
          setPhase('empty');
          return;
        }
        setDate((current) => (list.some((item) => item.date === current) ? current : list[0].date));
      })
      .catch(() => {
        if (ignore) {
          return;
        }
        setItems([]);
        setDate('');
        setHtml('');
        setFailure(LIST_FAILURE);
        setPhase('failed');
      });
    return () => {
      ignore = true;
    };
  }, [kind, nonce]);

  useEffect(() => {
    if (!items.length) {
      return;
    }
    let ignore = false;
    setPhase('loading');
    getReportHtml(kind, date || undefined)
      .then((text) => {
        if (ignore) {
          return;
        }
        if (!HTML_PATTERN.test(text)) {
          setHtml('');
          setFailure(FORMAT_FAILURE);
          setPhase('failed');
          return;
        }
        setHtml(text);
        setPhase('ready');
      })
      .catch(() => {
        if (ignore) {
          return;
        }
        setHtml('');
        setFailure(HTML_FAILURE);
        setPhase('failed');
      });
    return () => {
      ignore = true;
    };
  }, [kind, date, items, nonce]);

  return { phase, items, date, html, failure, selectDate, reload };
}

export default useReport;
