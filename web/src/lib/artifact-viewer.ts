export function artifactMarkdownDocument(body: string, resourceBase: string, title: string) {
  const stylesheetLinks = Array.from(document.querySelectorAll<HTMLLinkElement>('link[rel="stylesheet"]'))
    .map((stylesheet) => `<link rel="stylesheet" href="${escapeHTMLAttribute(stylesheet.href)}">`)
    .join('');
  const theme = (name: string, fallback: string) => getComputedStyle(document.documentElement).getPropertyValue(name).trim() || fallback;
  const page = theme('--app-page', '#020617');
  const surface = theme('--app-surface', '#0f172a');
  const border = theme('--app-border', '#1e293b');
  const text = theme('--app-text', '#dbe4f0');
  const muted = theme('--app-muted', '#94a3b8');
  const link = theme('--app-link', '#7dd3fc');
  return `<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><base href="${escapeHTMLAttribute(resourceBase)}"><title>${escapeHTMLText(title)}</title>${stylesheetLinks}<style>
    :root{color-scheme:dark}html,body{max-width:100%;overflow-x:hidden}body{margin:0;background:${page};color:${text};font:16px/1.65 system-ui,-apple-system,Segoe UI,sans-serif}article{width:min(920px,calc(100% - 32px));box-sizing:border-box;margin:28px auto;padding:clamp(22px,5vw,58px);overflow-x:hidden;background:${surface};border:1px solid ${border};border-radius:18px;box-shadow:0 22px 70px -50px ${page}}img,video{max-width:100%;height:auto}pre{overflow:auto;padding:16px;border-radius:10px;background:${page};color:${text}}code{font-family:ui-monospace,SFMono-Regular,Menlo,monospace}table{display:block;max-width:100%;overflow:auto;border-collapse:collapse}th,td{border:1px solid ${border};padding:7px 10px}blockquote{margin-left:0;padding-left:16px;border-left:4px solid ${link};color:${muted}}a{color:${link}}.math-block,.katex-display{max-width:100%;overflow-x:auto;overflow-y:hidden}@media(max-width:600px){article{width:100%;margin:0;border:0;border-radius:0;min-height:100vh;padding:20px}}
  </style></head><body><article class="viewer-markdown markdown-preview">${body}</article></body></html>`;
}

function escapeHTMLAttribute(value: string) {
  return escapeHTMLText(value).replaceAll('`', '&#96;');
}

function escapeHTMLText(value: string) {
  return value.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;').replaceAll('"', '&quot;').replaceAll("'", '&#39;');
}
