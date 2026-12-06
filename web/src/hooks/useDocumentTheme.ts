import { useEffect, useState } from 'react';

export type DocumentTheme = 'light' | 'dark';

function readTheme(): DocumentTheme {
  return document.documentElement.dataset.theme === 'light' ? 'light' : 'dark';
}

export default function useDocumentTheme(): DocumentTheme {
  const [theme, setTheme] = useState<DocumentTheme>(readTheme);

  useEffect(() => {
    const root = document.documentElement;
    const update = () => setTheme(readTheme());
    const observer = new MutationObserver(update);
    observer.observe(root, { attributes: true, attributeFilter: ['data-theme'] });
    update();
    return () => observer.disconnect();
  }, []);

  return theme;
}
