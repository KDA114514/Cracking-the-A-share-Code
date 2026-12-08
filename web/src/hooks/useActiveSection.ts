import { useEffect, useState } from 'react';

export function useActiveSection(ids: string[], enabled: boolean): string {
  const [active, setActive] = useState(ids[0] ?? '');
  const key = ids.join('|');

  useEffect(() => {
    const list = key ? key.split('|') : [];
    if (!enabled) {
      setActive('');
      return;
    }
    let frame = 0;

    // 页面滚动发生在 .content 内部（.app 定高、overflow 在里面），
    // 所以量视口高度和滚动位置都要取这个容器，而不是 window。
    const scroller = document.querySelector<HTMLElement>('.app > main.content');

    const update = () => {
      frame = 0;
      const viewport = scroller ? scroller.clientHeight : window.innerHeight;
      const limit = Math.max(96, viewport * 0.3);
      let current = list[0] ?? '';
      for (const id of list) {
        const element = document.getElementById(id);
        if (element && element.getBoundingClientRect().top <= limit) {
          current = id;
        }
      }
      const scrolled = scroller
        ? scroller.scrollTop + scroller.clientHeight
        : window.innerHeight + window.scrollY;
      const total = scroller ? scroller.scrollHeight : document.documentElement.scrollHeight;
      if (scrolled >= total - 8) {
        current = list[list.length - 1] ?? current;
      }
      setActive(current);
    };

    const onScroll = () => {
      if (!frame) {
        frame = requestAnimationFrame(update);
      }
    };

    update();
    const target: HTMLElement | Window = scroller ?? window;
    target.addEventListener('scroll', onScroll, { passive: true });
    window.addEventListener('resize', onScroll);
    return () => {
      if (frame) {
        cancelAnimationFrame(frame);
      }
      target.removeEventListener('scroll', onScroll);
      window.removeEventListener('resize', onScroll);
    };
  }, [key, enabled]);

  return active;
}

export default useActiveSection;
