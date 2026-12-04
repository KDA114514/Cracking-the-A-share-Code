import { htmlAttribute, htmlText } from './legacyText';

interface PartBlockProps {
  id: string;
  title: string;
  lines: string[];
  open: boolean;
  onToggle: () => void;
}

// 可折叠分区：初始只显示标题；点标题展开/收起
export default function PartBlock({ id, title, lines, open, onToggle }: PartBlockProps) {
  const paragraphs = Array.isArray(lines) ? lines : [];

  return (
    <div className={open ? 'part' : 'part closed'} id={htmlAttribute(id)}>
      <h3 onClick={onToggle}>{htmlText(title)}</h3>
      {paragraphs.length === 0 ? (
        <p className="muted">暂无内容</p>
      ) : (
        paragraphs.map((line, index) => <p key={index}>{htmlText(line)}</p>)
      )}
    </div>
  );
}
