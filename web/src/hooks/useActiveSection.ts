import { useEffect, useRef, useState } from 'react';

export function useActiveSection(ids: string[], enabled: boolean) {
  const [current, setCurrent] = useState(ids[0] ?? '');
  const target = useRef<HTMLElement | null>(null);
  const key = ids.join('|');

  function jump(id: string) {
    const section = document.getElementById(id);
    if (!enabled || !section) return;
    target.current = section;
    requestAnimationFrame(async () => {
      // 折叠面板展开前，浏览器会把跳转距离截到原来的页面底部。
      const transitions = section.getAnimations({ subtree: true }).filter((a) => a instanceof CSSTransition);
      await Promise.allSettled(transitions.map((a) => a.finished));
      if (section !== target.current || !section.isConnected) return;
      setCurrent(id);
      section.scrollIntoView({ behavior: 'smooth', block: 'start' });
    });
  }

  useEffect(() => {
    if (!enabled || !key) {
      setCurrent('');
      return;
    }
    const sections = key.split('|')
      .map((id) => document.getElementById(id))
      .filter((el): el is HTMLElement => el !== null);
    const scroller = sections[0]?.closest('main');
    if (!scroller) {
      setCurrent('');
      return;
    }

    let frame = 0;
    let previousTop = scroller.scrollTop;
    const update = () => {
      frame = 0;
      const { scrollTop, clientHeight, scrollHeight } = scroller;
      if (scrollTop < previousTop) target.current = null;
      previousTop = scrollTop;
      const top = scroller.getBoundingClientRect().top;
      const atEnd = scrollHeight - clientHeight - scrollTop <= 1;
      // 多个短章节可能共用同一个滚动终点，此时保留用户点选的章节。
      if (atEnd && target.current && target.current.getBoundingClientRect().top >= top - 1) {
        setCurrent(target.current.id);
        return;
      }
      let active = sections[0];
      if (atEnd && scrollTop > 0 && scrollHeight > clientHeight) {
        active = sections[sections.length - 1];
      } else {
        for (const section of sections) {
          if (section.getBoundingClientRect().top > top + 1) break;
          active = section;
        }
      }
      setCurrent(active.id);
    };
    const schedule = () => {
      if (!frame) frame = requestAnimationFrame(update);
    };

    update();
    scroller.addEventListener('scroll', schedule, { passive: true });
    const observer = new ResizeObserver(schedule);
    observer.observe(scroller);
    sections.forEach((section) => observer.observe(section));
    return () => {
      target.current = null;
      scroller.removeEventListener('scroll', schedule);
      observer.disconnect();
      if (frame) cancelAnimationFrame(frame);
    };
  }, [key, enabled]);

  return { current, jump };
}

export default useActiveSection;
