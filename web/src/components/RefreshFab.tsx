import { IconRefresh } from './icons';

interface RefreshFabProps {
  onClick: () => void;
  disabled?: boolean;
}

export default function RefreshFab({ onClick, disabled }: RefreshFabProps) {
  return (
    <button type="button" className="fab" aria-label="刷新" disabled={disabled} onClick={onClick}>
      <IconRefresh size={24} />
    </button>
  );
}
