(() => {
  const script = document.currentScript;
  const skipTags = new Set([
    'SCRIPT', 'STYLE', 'LINK', 'META', 'TITLE', 'HEAD', 'BR',
    'IMG', 'SVG', 'IFRAME', 'NOSCRIPT', 'TEMPLATE',
  ]);
  const borderSides = ['Top', 'Right', 'Bottom', 'Left'];
  const darkVars = `
    :root {
      color-scheme: dark;
      --bg: #10151b;
      --card: #171c22;
      --ink: #eaeff5;
      --ink2: #c3cad6;
      --ink3: #9aa3b2;
      --sub: #9aa3b2;
      --line: #262c33;
      --flat: #9aa3b2;
      --accent: #5e9ffd;
      --accent-soft: rgba(94,159,253,.16);
      --accent-bg: rgba(94,159,253,.16);
      --tag-bg: #1d212a;
      --up: #ff6b6b;
      --upbg: rgba(229,72,77,.16);
      --down: #3ddc97;
      --downbg: rgba(47,182,124,.16);
      --warn: #f0b429;
      --warn-bg: rgba(240,180,41,.14);
      --warnbg: rgba(240,180,41,.14);
      --grey: #9aa3b2;
      --greybg: #1d212a;
      --navy: #8fb8ff;
      --navy2: #6ea2f0;
    }
    html, body { background: var(--bg); color: var(--ink); }
  `;

  function parseColor(value) {
    const match = value.match(/rgba?\(([^)]+)\)/);
    if (!match) return null;
    const [r, g, b, a = 1] = match[1].split(/[\s,/]+/).filter(Boolean).map(Number);
    return [r, g, b].every(Number.isFinite) ? { r, g, b, a } : null;
  }

  function toHsl({ r, g, b }) {
    const rn = r / 255;
    const gn = g / 255;
    const bn = b / 255;
    const max = Math.max(rn, gn, bn);
    const min = Math.min(rn, gn, bn);
    const lightness = (max + min) / 2;
    const delta = max - min;
    if (!delta) return [0, 0, lightness];
    const saturation = delta / (1 - Math.abs(2 * lightness - 1));
    let hue;
    if (max === rn) hue = (gn - bn) / delta;
    else if (max === gn) hue = (bn - rn) / delta + 2;
    else hue = (rn - gn) / delta + 4;
    return [(hue * 60 + 360) % 360, saturation, lightness];
  }

  function applyDarkTheme() {
    const style = document.createElement('style');
    style.textContent = darkVars;
    document.head.appendChild(style);

    for (const element of [document.body, ...document.body.querySelectorAll('*')]) {
      if (!(element instanceof HTMLElement) || skipTags.has(element.tagName)) continue;
      const computed = getComputedStyle(element);
      const background = parseColor(computed.backgroundColor);
      if (background && background.a > 0.6) {
        const [hue, saturation, lightness] = toHsl(background);
        if (lightness > 0.72) {
          element.style.backgroundColor = saturation < 0.12
            ? (lightness > 0.985 ? '#171c22' : '#12171d')
            : `hsl(${Math.round(hue)} ${Math.round(Math.min(saturation, 0.7) * 100)}% 18%)`;
        }
      }
      const foreground = parseColor(computed.color);
      if (foreground) {
        const [hue, saturation, lightness] = toHsl(foreground);
        if (lightness < 0.5) {
          const level = Math.min(Math.max(saturation, 0.35), 0.85);
          element.style.color = saturation < 0.12
            ? '#eaeff5'
            : `hsl(${Math.round(hue)} ${Math.round(level * 100)}% 74%)`;
        }
      }
      for (const side of borderSides) {
        if (!parseFloat(computed[`border${side}Width`])) continue;
        const colorKey = `border${side}Color`;
        const border = parseColor(computed[colorKey]);
        if (border && border.a > 0.3) {
          const [hue, saturation, lightness] = toHsl(border);
          if (lightness > 0.6) {
            element.style[colorKey] = saturation < 0.15
              ? '#262c33'
              : `hsl(${Math.round(hue)} ${Math.round(Math.min(saturation, 0.6) * 100)}% 28%)`;
          }
        }
      }
    }
  }

  // 手机端内容层排版。报告 HTML 由仓外生成器产出，只带 1024/720 两个断点，
  // 且 720 那档只改列数与表格滚动，正文仍是桌面字号与留白，390 宽下一行只剩
  // 十几个字。这里按 iframe 实测宽度补一套窄屏规则，不动桌面。
  const phoneCss = `
    @media (max-width: 640px) {
      body { font-size: 13.5px; line-height: 1.75; }
      .wrap { padding: 10px; }
      .masthead { padding: 14px 14px; border-radius: 10px; margin-bottom: 12px; }
      .masthead h1 { font-size: 17px; line-height: 1.45; letter-spacing: 0; }
      .concl { padding: 10px 12px; margin-top: 10px; font-size: 13.5px; line-height: 1.75; }
      .card { padding: 12px 12px; }
      .muted, .note { font-size: 12px; line-height: 1.7; }
      .idx-grid { gap: 8px; }
      h2 { font-size: 15px; }
      h3 { font-size: 13.5px; }
      table { font-size: 12px; }
      th, td { padding: 6px 5px; }
    }
  `;

  function applyPhoneLayout() {
    const style = document.createElement('style');
    style.textContent = phoneCss;
    (document.head || document.documentElement).appendChild(style);
  }

  function start() {
    const body = document.body;
    if (script.dataset.theme === 'dark') applyDarkTheme();
    applyPhoneLayout();
    let previousHeight = 0;
    const measure = () => {
      if (!document.documentElement.clientWidth) return;
      const margin = parseFloat(getComputedStyle(body).marginBottom) || 0;
      const bodyBottom = body.getBoundingClientRect().bottom + window.scrollY + margin;
      const overflow = document.documentElement.scrollHeight;
      const height = Math.ceil(Math.max(bodyBottom, overflow > window.innerHeight ? overflow : 0));
      if (height <= 0 || height === previousHeight) return;
      previousHeight = height;
      window.parent.postMessage({ type: 'wza-report-height', height }, '*');
    };
    new ResizeObserver(measure).observe(body);
    window.addEventListener('resize', measure);
    measure();
  }

  if (document.readyState === 'complete') start();
  else window.addEventListener('load', start, { once: true });
})();
