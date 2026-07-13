import { marked } from 'marked';
import katex from 'katex';
import DOMPurify from 'dompurify';
import 'katex/dist/katex.min.css';
import 'katex/contrib/mhchem';

marked.use({ gfm: true, breaks: true });

interface MathSegment {
  source: string;
  display: boolean;
}

export function renderMarkdown(content: string): string {
  const extracted = extractMathSegments(content);
  const body = String(marked.parse(extracted.markdown, { gfm: true, breaks: true }));
  return restoreMathSegments(sanitizeHTML(body), extracted.segments);
}

export function renderTrustedMarkdown(content: string): string {
  const extracted = extractMathSegments(content);
  const body = String(marked.parse(extracted.markdown, { gfm: true, breaks: true }));
  return restoreMathSegments(body, extracted.segments);
}

function sanitizeHTML(html: string) {
  const template = document.createElement('template');
  template.innerHTML = DOMPurify.sanitize(html, { USE_PROFILES: { html: true }, FORBID_TAGS: ['form'], FORBID_ATTR: ['style'] });
  template.content.querySelectorAll('a').forEach((node) => node.setAttribute('rel', 'noopener noreferrer'));
  return template.innerHTML;
}

function extractMathSegments(content: string) {
  const segments: MathSegment[] = [];
  let markdown = '';
  let index = 0;
  while (index < content.length) {
    const char = content[index];
    const next = content[index + 1];
    if (char === '\\' && (next === '(' || next === '[')) {
      const close = next === '(' ? '\\)' : '\\]';
      const closeIndex = findMathClose(content, index + 2, close);
      if (closeIndex >= 0) {
        const display = next === '[';
        markdown += mathPlaceholder(segments.push({ source: content.slice(index + 2, closeIndex), display }) - 1, display);
        index = closeIndex + close.length;
        continue;
      }
    }
    if (char === '$' && !isEscaped(content, index)) {
      const display = next === '$';
      const delimiterLength = display ? 2 : 1;
      const closeIndex = findMathClose(content, index + delimiterLength, display ? '$$' : '$');
      if (closeIndex >= 0) {
        markdown += mathPlaceholder(segments.push({ source: content.slice(index + delimiterLength, closeIndex), display }) - 1, display);
        index = closeIndex + delimiterLength;
        continue;
      }
    }
    markdown += char;
    index += 1;
  }
  return { markdown, segments };
}

function mathPlaceholder(index: number, display: boolean) {
  return display ? `\n\n<div data-webclip-math="${index}"></div>\n\n` : `<span data-webclip-math="${index}"></span>`;
}

function findMathClose(content: string, start: number, delimiter: string) {
  for (let index = start; index < content.length; index += 1) {
    if (content.startsWith(delimiter, index) && !isEscaped(content, index)) return index;
  }
  return -1;
}

function isEscaped(content: string, index: number) {
  let count = 0;
  for (let cursor = index - 1; cursor >= 0 && content[cursor] === '\\'; cursor -= 1) count += 1;
  return count % 2 === 1;
}

function restoreMathSegments(html: string, segments: MathSegment[]) {
  const template = document.createElement('template');
  template.innerHTML = html;
  template.content.querySelectorAll<HTMLElement>('[data-webclip-math]').forEach((node) => {
    const segment = segments[Number(node.dataset.webclipMath)];
    if (!segment) {
      node.remove();
      return;
    }
    const wrapper = document.createElement(segment.display ? 'div' : 'span');
    wrapper.className = segment.display ? 'math-block' : 'math-inline';
    wrapper.innerHTML = renderMathSegment(segment);
    node.replaceWith(wrapper);
  });
  return template.innerHTML;
}

function renderMathSegment(segment: MathSegment) {
  try {
    return katex.renderToString(segment.source.trim(), { displayMode: segment.display, throwOnError: false, strict: 'ignore', trust: false });
  } catch {
    return `<code>${escapeHTML(segment.source)}</code>`;
  }
}

function escapeHTML(value: string) {
  return value.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;').replaceAll('"', '&quot;').replaceAll("'", '&#39;');
}
