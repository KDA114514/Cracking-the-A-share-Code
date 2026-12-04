import { useState } from 'react';
import TabBar from './components/TabBar';
import type { TabId } from './components/TabBar';
import DiagnosisPanel from './pages/DiagnosisPanel';
import RecommendPanel from './pages/RecommendPanel';

export default function App() {
  const [tab, setTab] = useState<TabId>('rec');
  const [recommendToken, setRecommendToken] = useState(0);

  function switchTab(next: TabId) {
    setTab(next);
    if (next === 'rec') {
      setRecommendToken((token) => token + 1);
    }
  }

  return (
    <div className="wrap">
      <div className="topbar">
        <div className="brand">
          玩转A股 · 个股推荐 / 诊断系统 <small>本地程序 · 行情：新浪 / 东财 / 腾讯 · 档案：stock_kb.py</small>
        </div>
        <TabBar active={tab} onChange={switchTab} />
      </div>
      <div className={tab === 'rec' ? 'page active' : 'page'} id="page-rec">
        <RecommendPanel loadToken={recommendToken} />
      </div>
      <div className={tab === 'diag' ? 'page active' : 'page'} id="page-diag">
        <DiagnosisPanel />
      </div>
      <div className="foot">
        <b>免责声明</b>：以上内容基于公开数据和量化分析，仅供参考，不构成投资建议。市场有风险，投资需谨慎。任何投资决策应结合个人风险承受能力、资金状况和投资目标独立判断，必要时咨询持牌专业机构。过往表现不预示未来收益。
      </div>
    </div>
  );
}
