export type TabId = 'rec' | 'diag';

interface TabBarProps {
  active: TabId;
  onChange: (tab: TabId) => void;
}

export default function TabBar({ active, onChange }: TabBarProps) {
  return (
    <div className="tabs">
      <div className={active === 'rec' ? 'tab active' : 'tab'} onClick={() => onChange('rec')}>
        推荐系统
      </div>
      <div className={active === 'diag' ? 'tab active' : 'tab'} onClick={() => onChange('diag')}>
        诊断系统
      </div>
    </div>
  );
}
