import { htmlAttribute, htmlText } from './legacyText';

interface PartBlockProps {
  id: string;
  title: string;
  lines: string[];
  open: boolean;
  current?: boolean;
  onToggle: () => void;
}

export default function PartBlock({ id, title, lines, open, current, onToggle }: PartBlockProps) {
  const paragraphs = Array.isArray(lines) ? lines : [];
  const className = ['part', open ? '' : 'closed', current ? 'current' : '']
    .filter(Boolean)
    .join(' ');

  return (
    <section className={className} id={htmlAttribute(id)}>
      <button type="button" className="part-head" aria-expanded={open} onClick={onToggle}>
        <span className="arrow" aria-hidden="true">▸</span>
        <span>{htmlText(title)}</span>
      </button>
      <div className="part-body">
        <div className="part-inner">
          {paragraphs.length === 0 ? (
            <p className="muted">暂无内容</p>
          ) : (
            paragraphs.map((line, index) => <p key={index}>{htmlText(line)}</p>)
          )}
        </div>
      </div>
    </section>
  );
}
