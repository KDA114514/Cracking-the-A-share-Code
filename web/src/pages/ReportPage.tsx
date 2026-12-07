import { useCallback, useEffect, useRef, useState } from 'react';
import type { ReportKind } from '../api/types';
import RefreshFab from '../components/RefreshFab';
import useDocumentTheme from '../hooks/useDocumentTheme';
import useReport from '../hooks/useReport';
import applyReportTheme from '../lib/reportTheme';

interface ReportPageProps {
  kind: ReportKind;
  emptyText: string;
  hint: string;
  active?: boolean;
}

export default function ReportPage({ kind, emptyText, hint, active }: ReportPageProps) {
  const view = useReport(kind);
  const theme = useDocumentTheme();
  const frameRef = useRef<HTMLIFrameElement>(null);
  const [height, setHeight] = useState(0);

  const measure = useCallback(() => {
    const doc = frameRef.current?.contentDocument;
    if (!doc) {
      return;
    }
    const body = doc.body;
    const next = Math.max(doc.documentElement.scrollHeight, body ? body.scrollHeight : 0);
    setHeight(next ? next + 16 : 0);
  }, []);

  const paint = useCallback(() => {
    const doc = frameRef.current?.contentDocument;
    if (!doc) {
      return;
    }
    applyReportTheme(doc, theme === 'dark');
    measure();
  }, [theme, measure]);

  useEffect(() => {
    setHeight(0);
  }, [view.html]);

  useEffect(() => {
    if (!active || view.phase !== 'ready') {
      return;
    }
    measure();
    const timer = window.setTimeout(measure, 400);
    window.addEventListener('resize', measure);
    return () => {
      window.clearTimeout(timer);
      window.removeEventListener('resize', measure);
    };
  }, [active, view.phase, view.html, measure]);

  return (
    <>
      {view.items.length > 1 ? (
        <div className="card">
          <div className="datebar" role="tablist">
            {view.items.map((item) => (
              <button
                key={item.date}
                type="button"
                role="tab"
                aria-selected={view.date === item.date}
                className={view.date === item.date ? 'datechip on' : 'datechip'}
                onClick={() => view.selectDate(item.date)}
              >
                {item.label}
              </button>
            ))}
          </div>
        </div>
      ) : null}

      {view.items.length && view.phase !== 'ready' ? (
        <div className="card">
          <p className="hint">{hint}</p>
        </div>
      ) : null}

      {view.phase === 'ready' ? (
        <div className="card report">
          <iframe
            key={theme}
            ref={frameRef}
            className="report-frame"
            title="报告内容"
            srcDoc={view.html}
            scrolling="no"
            onLoad={paint}
            style={{ height: height ? height + 'px' : '75vh', colorScheme: theme }}
          />
        </div>
      ) : null}

      {view.phase === 'loading' ? (
        <div className="card empty">
          <p className="empty-title">正在加载…</p>
        </div>
      ) : null}

      {view.phase === 'empty' ? (
        <div className="card empty">
          <p className="empty-title">{emptyText}</p>
          <p className="hint">{hint}</p>
          <button type="button" className="btn-ghost" onClick={view.reload}>重试</button>
        </div>
      ) : null}

      {view.phase === 'failed' ? (
        <div className="card empty">
          <p className="empty-title">{view.failure}</p>
          <button type="button" className="btn-ghost" onClick={view.reload}>重试</button>
        </div>
      ) : null}

      <RefreshFab onClick={view.reload} disabled={view.phase === 'loading'} />
    </>
  );
}
