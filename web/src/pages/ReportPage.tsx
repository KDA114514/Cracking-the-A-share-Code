import { useEffect, useMemo, useRef, useState } from 'react';
import type { ReportKind } from '../api/types';
import RefreshFab from '../components/RefreshFab';
import useDocumentTheme from '../hooks/useDocumentTheme';
import useReport from '../hooks/useReport';
import prepareReportDocument from '../lib/reportTheme';

const MAX_REPORT_HEIGHT = 50_000;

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
  // 主题不进 srcDoc/key：切主题时靠 postMessage 让文档自己换肤，避免整篇重解析。
  const srcDoc = useMemo(() => prepareReportDocument(view.html, 'light'), [view.html]);
  const [size, setSize] = useState<{ doc: string; height: number }>();
  const height = size?.doc === srcDoc ? size.height : undefined;
  // 非当前页不挂 iframe：三个报告页常驻时会有三份完整文档同时占内存。
  const mounted = Boolean(active);

  useEffect(() => {
    if (!mounted || view.phase !== 'ready') return;
    frameRef.current?.contentWindow?.postMessage({ type: 'wza-report-theme', dark: theme === 'dark' }, '*');
  }, [mounted, view.phase, theme, srcDoc]);

  useEffect(() => {
    if (!mounted || view.phase !== 'ready') return;
    const receiveHeight = (event: MessageEvent) => {
      if (event.origin !== 'null' || event.source !== frameRef.current?.contentWindow) return;
      const { type, height: next } = event.data ?? {};
      // 子文档加载完成时的握手：此刻它的监听器才装好，首次主题在这时补发。
      if (type === 'wza-report-ready') {
        event.source?.postMessage({ type: 'wza-report-theme', dark: theme === 'dark' }, '*');
        return;
      }
      if (type !== 'wza-report-height' || !Number.isSafeInteger(next) || next <= 0) return;
      setSize({ doc: srcDoc, height: Math.min(next + 16, MAX_REPORT_HEIGHT) });
    };
    window.addEventListener('message', receiveHeight);
    return () => window.removeEventListener('message', receiveHeight);
  }, [mounted, view.phase, srcDoc, theme]);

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

      {view.phase === 'ready' && mounted ? (
        <div className="card report">
          <iframe
            key={view.date}
            ref={frameRef}
            className="report-frame"
            title="报告内容"
            sandbox="allow-scripts allow-popups"
            srcDoc={srcDoc}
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
