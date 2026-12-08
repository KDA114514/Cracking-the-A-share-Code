import { useCallback, useEffect, useState } from 'react';
import { getHealth } from '../api/client';
import type { HealthResponse } from '../api/types';
import type { ThemeMode, UsePreferences } from '../hooks/usePreferences';

interface SettingsPanelProps {
  prefs: UsePreferences;
}

const MODES: { id: ThemeMode; label: string }[] = [
  { id: 'dark', label: '深色' },
  { id: 'light', label: '浅色' },
  { id: 'system', label: '跟随系统' },
];

const REPORT_LABELS: [string, string][] = [
  ['close', '收盘报告'],
  ['policy', '政策雷达'],
  ['recommend', '个股推荐'],
  ['weekly', '周度策略'],
];

const OFFLINE_TEXT = '需运行「启动.bat」，且手机与电脑在同一局域网（报告也可走公网云端）。';

export default function SettingsPanel({ prefs }: SettingsPanelProps) {
  const [health, setHealth] = useState<HealthResponse | null>(null);
  const [offline, setOffline] = useState(false);
  const [notice, setNotice] = useState('');

  const loadHealth = useCallback(() => {
    getHealth()
      .then((data) => {
        setHealth(data);
        setOffline(false);
      })
      .catch(() => {
        setHealth(null);
        setOffline(true);
      });
  }, []);

  useEffect(() => {
    loadHealth();
  }, [loadHealth]);

  useEffect(() => {
    if (!notice) {
      return;
    }
    const timer = window.setTimeout(() => setNotice(''), 2000);
    return () => window.clearTimeout(timer);
  }, [notice]);

  const apply = useCallback(
    (patch: { mode?: ThemeMode; barHidden?: boolean }) => {
      const failed = patch.mode !== undefined
        ? prefs.setMode(patch.mode)
        : patch.barHidden !== undefined
          ? prefs.setBarHidden(patch.barHidden)
          : false;
      setNotice(failed ? '已生效，未能保存' : '已保存');
    },
    [prefs],
  );

  return (
    <>
      <div className="card">
        <h2>设置 / 外观</h2>
        <div className="optrow">
          <span className="opt-label">主题</span>
          <div className="seg" role="group" aria-label="主题">
            {MODES.map((mode) => (
              <button
                key={mode.id}
                type="button"
                className={prefs.mode === mode.id ? 'seg-item on' : 'seg-item'}
                aria-pressed={prefs.mode === mode.id}
                onClick={() => apply({ mode: mode.id })}
              >
                {mode.label}
              </button>
            ))}
          </div>
        </div>
        <div className="optrow">
          <span className="opt-label">标题栏</span>
          <div className="seg" role="group" aria-label="标题栏">
            <button
              type="button"
              className={prefs.barHidden ? 'seg-item' : 'seg-item on'}
              aria-pressed={!prefs.barHidden}
              onClick={() => apply({ barHidden: false })}
            >
              显示
            </button>
            <button
              type="button"
              className={prefs.barHidden ? 'seg-item on' : 'seg-item'}
              aria-pressed={prefs.barHidden}
              onClick={() => apply({ barHidden: true })}
            >
              隐藏
            </button>
          </div>
        </div>
        {notice ? (
          <p className="field-notice" role="status">{notice}</p>
        ) : null}
      </div>

      <div className="card">
        <h2>服务状态</h2>
        {offline ? <p className="field-error">{OFFLINE_TEXT}</p> : null}
        {health && health.ok ? (
          <dl className="kv">
            <div>
              <dt>版本</dt>
              <dd>{health.version || '—'}</dd>
            </div>
            <div>
              <dt>端口</dt>
              <dd>{health.port ?? '—'}</dd>
            </div>
            <div>
              <dt>运行时长</dt>
              <dd>{health.uptime_sec ?? '—'} 秒</dd>
            </div>
            <div>
              <dt>数据桥</dt>
              <dd>{health.tdx_bridge ? '已连接' : '未连接'}</dd>
            </div>
            {REPORT_LABELS.map(([key, label]) => (
              <div key={key}>
                <dt>{label}</dt>
                <dd>{health.reports && health.reports[key] != null ? health.reports[key] : '—'} 份</dd>
              </div>
            ))}
          </dl>
        ) : null}
        <button type="button" className="btn-ghost" onClick={loadHealth}>重新检测</button>
      </div>
    </>
  );
}
