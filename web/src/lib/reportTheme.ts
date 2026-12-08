import reportFrameScript from './reportFrame.js?raw';

export default function prepareReportDocument(html: string, theme: 'dark' | 'light'): string {
  const script = `<script data-theme="${theme}">${reportFrameScript}</script>`;
  const endOfBody = /<\/body\s*>\s*(?:<\/html\s*>)?\s*$/i;
  return endOfBody.test(html) ? html.replace(endOfBody, (end) => script + end) : html + script;
}
