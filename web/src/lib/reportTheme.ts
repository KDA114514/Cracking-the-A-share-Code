interface Rgb {
  r: number;
  g: number;
  b: number;
  a: number;
}

const SKIP_TAGS = new Set([
  'SCRIPT',
  'STYLE',
  'LINK',
  'META',
  'TITLE',
  'HEAD',
  'BR',
  'IMG',
  'SVG',
  'IFRAME',
  'NOSCRIPT',
  'TEMPLATE',
]);

const BORDER_SIDES = ['Top', 'Right', 'Bottom', 'Left'] as const;

const DARK_VARS = [
  ':root{color-scheme:dark',
  '--bg:#10151b',
  '--card:#171c22',
  '--ink:#eaeff5',
  '--ink2:#c3cad6',
  '--ink3:#9aa3b2',
  '--sub:#9aa3b2',
  '--line:#262c33',
  '--flat:#9aa3b2',
  '--accent:#5e9ffd',
  '--accent-soft:rgba(94,159,253,.16)',
  '--accent-bg:rgba(94,159,253,.16)',
  '--tag-bg:#1d212a',
  '--up:#ff6b6b',
  '--upbg:rgba(229,72,77,.16)',
  '--down:#3ddc97',
  '--downbg:rgba(47,182,124,.16)',
  '--warn:#f0b429',
  '--warn-bg:rgba(240,180,41,.14)',
  '--warnbg:rgba(240,180,41,.14)',
  '--grey:#9aa3b2',
  '--greybg:#1d212a',
  '--navy:#8fb8ff',
  '--navy2:#6ea2f0',
].join(';') + '}html,body{background:var(--bg);color:var(--ink)}';

function parse(value: string): Rgb | null {
  const match = value.match(/rgba?\(([^)]+)\)/);
  if (!match) {
    return null;
  }
  const parts = match[1].split(/[\s,/]+/).filter(Boolean).map(Number);
  if (parts.length < 3 || parts.slice(0, 3).some((part) => Number.isNaN(part))) {
    return null;
  }
  return { r: parts[0], g: parts[1], b: parts[2], a: parts.length > 3 ? parts[3] : 1 };
}

function toHsl({ r, g, b }: Rgb): [number, number, number] {
  const rn = r / 255;
  const gn = g / 255;
  const bn = b / 255;
  const max = Math.max(rn, gn, bn);
  const min = Math.min(rn, gn, bn);
  const lightness = (max + min) / 2;
  const delta = max - min;
  if (!delta) {
    return [0, 0, lightness];
  }
  const saturation = delta / (1 - Math.abs(2 * lightness - 1));
  let hue = 0;
  if (max === rn) {
    hue = ((gn - bn) / delta) % 6;
  } else if (max === gn) {
    hue = (bn - rn) / delta + 2;
  } else {
    hue = (rn - gn) / delta + 4;
  }
  hue *= 60;
  if (hue < 0) {
    hue += 360;
  }
  return [hue, saturation, lightness];
}

function surface(color: Rgb): string {
  const [hue, saturation, lightness] = toHsl(color);
  if (saturation < 0.12) {
    return lightness > 0.985 ? '#171c22' : '#12171d';
  }
  return `hsl(${Math.round(hue)} ${Math.round(Math.min(saturation, 0.7) * 100)}% 18%)`;
}

function ink(color: Rgb): string {
  const [hue, saturation] = toHsl(color);
  if (saturation < 0.12) {
    return '#eaeff5';
  }
  const level = Math.min(Math.max(saturation, 0.35), 0.85);
  return `hsl(${Math.round(hue)} ${Math.round(level * 100)}% 74%)`;
}

function edge(color: Rgb): string {
  const [hue, saturation] = toHsl(color);
  if (saturation < 0.15) {
    return '#262c33';
  }
  return `hsl(${Math.round(hue)} ${Math.round(Math.min(saturation, 0.6) * 100)}% 28%)`;
}

export default function applyReportTheme(doc: Document, dark: boolean): void {
  const existing = doc.getElementById('wza-report-theme');
  if (existing) {
    existing.remove();
  }
  if (!dark || !doc.body) {
    return;
  }
  const style = doc.createElement('style');
  style.id = 'wza-report-theme';
  style.textContent = DARK_VARS;
  (doc.head || doc.documentElement).appendChild(style);

  const view = doc.defaultView;
  if (!view) {
    return;
  }
  const nodes: Element[] = [doc.body, ...Array.from(doc.body.querySelectorAll('*'))];
  for (const node of nodes) {
    if (node.nodeType !== 1 || SKIP_TAGS.has(node.tagName)) {
      continue;
    }
    const element = node as HTMLElement;
    const computed = view.getComputedStyle(element);
    const background = parse(computed.backgroundColor);
    if (background && background.a > 0.6 && toHsl(background)[2] > 0.72) {
      element.style.backgroundColor = surface(background);
    }
    const foreground = parse(computed.color);
    if (foreground && toHsl(foreground)[2] < 0.5) {
      element.style.color = ink(foreground);
    }
    for (const side of BORDER_SIDES) {
      if (!parseFloat(computed[`border${side}Width`])) {
        continue;
      }
      const colorKey = `border${side}Color` as const;
      const border = parse(computed[colorKey]);
      if (border && border.a > 0.3 && toHsl(border)[2] > 0.6) {
        element.style[colorKey] = edge(border);
      }
    }
  }
}
