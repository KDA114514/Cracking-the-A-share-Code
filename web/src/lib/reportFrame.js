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

  // 手机端内容层排版。报告 HTML 由仓外生成器产出，只带 1024/720 两个断点，
  // 且 720 那档只改列数与表格滚动，正文仍是桌面字号与留白，390 宽下一行只剩
  // 十几个字。这里补一套窄屏字号阶梯，正文与各级标题各自取值，不再由桌面
  // 尺寸逐级缩 padding 硬凑。
  const phoneCss = `
    @media (max-width: 640px) {
      :root {
        --fs-body: 13.5px;
        --lh-body: 1.75;
        --fs-h1: 17px;
        --lh-h1: 1.45;
        --fs-h2: 15px;
        --fs-h3: 13.5px;
        --fs-meta: 12px;
        --lh-meta: 1.7;
        --fs-table: 12px;
        --pad-page: 10px;
        --pad-card: 12px;
        --pad-block: 10px 12px;
      }
      body { font-size: var(--fs-body); line-height: var(--lh-body); }
      .wrap { padding: var(--pad-page); }
      .masthead { padding: 14px; border-radius: 10px; margin-bottom: 12px; }
      .masthead h1 { font-size: var(--fs-h1); line-height: var(--lh-h1); letter-spacing: 0; }
      .concl { padding: var(--pad-block); margin-top: 10px; font-size: var(--fs-body); line-height: var(--lh-body); }
      .card { padding: var(--pad-card); }
      .muted, .note { font-size: var(--fs-meta); line-height: var(--lh-meta); }
      .idx-grid { gap: 8px; }
      h2 { font-size: var(--fs-h2); }
      h3 { font-size: var(--fs-h3); }
      table { font-size: var(--fs-table); }
      th, td { padding: 6px 5px; }
    }
  `;

  function applyPhoneLayout() {
    const style = document.createElement('style');
    style.textContent = phoneCss;
    (document.head || document.documentElement).appendChild(style);
  }

  // 主题由父页面用 postMessage 通知，不再靠改 React key 重建 iframe。
  // 记录改过的内联样式，切回浅色时能原样还原，文档本身不重新解析。
  const touched = [];
  function applyDarkTheme() {
    if (document.getElementById('wza-report-dark')) return;
    const style = document.createElement('style');
    style.id = 'wza-report-dark';
    style.textContent = darkVars;
    (document.head || document.documentElement).appendChild(style);

    for (const element of [document.body, ...document.body.querySelectorAll('*')]) {
      if (!(element instanceof HTMLElement) || skipTags.has(element.tagName)) continue;
      const computed = getComputedStyle(element);
      const backgroundColor = computed.backgroundColor;
      const foreground = computed.color;
      const background = parseColor(backgroundColor);
      const borderColors = borderSides.map((side) => computed[`border${side}Color`]);
      touched.push({ element, background: element.style.backgroundColor, color: element.style.color,
        borders: borderSides.map((side) => element.style[`border${side}Color`]) });
      if (background && background.a > 0.6) {
        const [hue, saturation, lightness] = toHsl(background);
        if (lightness > 0.72) {
          element.style.backgroundColor = saturation < 0.12
            ? (lightness > 0.985 ? '#171c22' : '#12171d')
            : `hsl(${Math.round(hue)} ${Math.round(Math.min(saturation, 0.7) * 100)}% 18%)`;
        }
      }
      const ink = parseColor(foreground);
      if (ink) {
        const [hue, saturation, lightness] = toHsl(ink);
        if (lightness < 0.5) {
          const level = Math.min(Math.max(saturation, 0.35), 0.85);
          element.style.color = saturation < 0.12
            ? '#eaeff5'
            : `hsl(${Math.round(hue)} ${Math.round(level * 100)}% 74%)`;
        }
      }
      borderSides.forEach((side, index) => {
        if (!parseFloat(computed[`border${side}Width`])) return;
        const border = parseColor(borderColors[index]);
        if (border && border.a > 0.3) {
          const [hue, saturation, lightness] = toHsl(border);
          if (lightness > 0.6) {
            element.style[`border${side}Color`] = saturation < 0.15
              ? '#262c33'
              : `hsl(${Math.round(hue)} ${Math.round(Math.min(saturation, 0.6) * 100)}% 28%)`;
          }
        }
      });
    }
  }

  function clearDarkTheme() {
    for (const record of touched) {
      record.element.style.backgroundColor = record.background;
      record.element.style.color = record.color;
      borderSides.forEach((side, index) => {
        record.element.style[`border${side}Color`] = record.borders[index];
      });
    }
    touched.length = 0;
    document.getElementById('wza-report-dark')?.remove();
  }

  function start() {
    const body = document.body;
    let themedDark = script.dataset.theme === 'dark';
    if (themedDark) applyDarkTheme();
    applyPhoneLayout();
    window.addEventListener('message', (event) => {
      const data = event.data || {};
      if (data.type !== 'wza-report-theme' || typeof data.dark !== 'boolean') return;
      if (data.dark === themedDark) return;
      themedDark = data.dark;
      if (themedDark) applyDarkTheme();
      else clearDarkTheme();
    });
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
    // 子文档就绪后主动握手：父页的 postMessage 可能早于这里注册监听器，
    // postMessage 不会重放，首投就丢了。由这边发起，父页收到后再回主题。
    window.parent.postMessage({ type: 'wza-report-ready' }, '*');
  }

  if (document.readyState === 'complete') start();
  else window.addEventListener('load', start, { once: true });
})();
