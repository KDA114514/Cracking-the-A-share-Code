import { useState } from 'react';
import TabBar from './components/TabBar';
import type { TabId } from './components/TabBar';
import { IconGear } from './components/icons';
import usePreferences from './hooks/usePreferences';
import DiagnosisPanel from './pages/DiagnosisPanel';
import RecommendPanel from './pages/RecommendPanel';
import ReportPage from './pages/ReportPage';
import SettingsPanel from './pages/SettingsPanel';

type PageId = TabId | 'settings';

const TITLES: Record<PageId, string> = {
  close: '收盘报告',
  policy: '政策雷达',
  rec: '个股推荐',
  weekly: '周度策略',
  diag: '个股诊断',
  settings: '设置',
};

export default function App() {
  const [tab, setTab] = useState<PageId>('close');
  const prefs = usePreferences();

  return (
    <div className="app">
      {prefs.barHidden ? (
        <button
          type="button"
          className="bar-handle"
          aria-label="显示标题栏"
          title="显示标题栏"
          onClick={() => prefs.setBarHidden(false)}
        />
      ) : (
        <header className="appbar">
          <h1 className="appbar-title">{TITLES[tab]}</h1>
          <button
            type="button"
            className="appbar-btn"
            aria-label="设置"
            aria-current={tab === 'settings' ? 'page' : undefined}
            onClick={() => setTab('settings')}
          >
            <IconGear />
          </button>
        </header>
      )}

      <main className="contentwrap">
        <div className="content">
        <section className={tab === 'close' ? 'page active' : 'page'} id="page-close">
          <ReportPage
            kind="close"
            emptyText="暂无收盘报告。"
            hint="每个交易日 19:00 自动更新，点右下角刷新重试。"
            active={tab === 'close'}
          />
        </section>
        <section className={tab === 'policy' ? 'page active' : 'page'} id="page-policy">
          <ReportPage
            kind="policy"
            emptyText="暂无政策舆情。"
            hint="每天 19:15 自动更新，点右下角刷新重试。"
            active={tab === 'policy'}
          />
        </section>
        <section className={tab === 'rec' ? 'page active' : 'page'} id="page-rec">
          <RecommendPanel active={tab === 'rec'} />
        </section>
        <section className={tab === 'weekly' ? 'page active' : 'page'} id="page-weekly">
          <ReportPage
            kind="weekly"
            emptyText="下周策略还没生成。"
            hint="每周日 19:45 自动生成，生成后这里会显示。"
            active={tab === 'weekly'}
          />
        </section>
        <section className={tab === 'diag' ? 'page active' : 'page'} id="page-diag">
          <DiagnosisPanel active={tab === 'diag'} />
        </section>
        <section className={tab === 'settings' ? 'page active' : 'page'} id="page-settings">
          <SettingsPanel prefs={prefs} />
        </section>
        <div className="foot">
          <b>免责声明</b>：以上内容基于公开数据和量化分析，仅供参考，不构成投资建议。市场有风险，投资需谨慎。任何投资决策应结合个人风险承受能力、资金状况和投资目标独立判断，必要时咨询持牌专业机构。过往表现不预示未来收益。
        </div>
        </div>
      </main>

      <TabBar active={tab} onChange={setTab} />
    </div>
  );
}
