import type { ReactNode } from 'react';
import { IconBars, IconRadar, IconSearch, IconStar, IconTrend } from './icons';

export type TabId = 'close' | 'policy' | 'rec' | 'weekly' | 'diag';

interface TabMeta {
  id: TabId;
  label: string;
  title: string;
  icon: ReactNode;
}

export const TABS: TabMeta[] = [
  { id: 'close', label: '收益', title: '收盘报告', icon: <IconBars /> },
  { id: 'policy', label: '雷达', title: '政策雷达', icon: <IconRadar /> },
  { id: 'rec', label: '推荐', title: '个股推荐', icon: <IconStar /> },
  { id: 'weekly', label: '周策略', title: '周度策略', icon: <IconTrend /> },
  { id: 'diag', label: '诊断', title: '个股诊断', icon: <IconSearch /> },
];

interface TabBarProps {
  active: TabId | 'settings';
  onChange: (tab: TabId) => void;
}

export default function TabBar({ active, onChange }: TabBarProps) {
  return (
    <nav className="tabbar" aria-label="主导航">
      <div className="tabbar-inner">
        {TABS.map((tab) => (
          <button
            key={tab.id}
            type="button"
            className={active === tab.id ? 'tabitem active' : 'tabitem'}
            aria-current={active === tab.id ? 'page' : undefined}
            onClick={() => onChange(tab.id)}
          >
            {tab.icon}
            <span>{tab.label}</span>
          </button>
        ))}
      </div>
    </nav>
  );
}
