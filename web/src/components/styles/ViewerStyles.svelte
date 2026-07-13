<script lang="ts"></script>

<style>
  :global(.viewer-shell) {
    min-height: 100vh;
    background: #020617;
    color: #dbe4f0;
  }
  :global(.viewer-header) {
    position: sticky;
    top: 0;
    z-index: 20;
    display: grid;
    min-height: 56px;
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: center;
    gap: 0.75rem;
    border-bottom: 1px solid rgba(30, 41, 59, 0.95);
    background: rgba(2, 6, 23, 0.94);
    padding: 0.55rem 0.85rem;
    backdrop-filter: blur(14px);
  }
  :global(.viewer-back),
  :global(.viewer-download) {
    display: inline-flex;
    min-height: 36px;
    align-items: center;
    justify-content: center;
    gap: 0.4rem;
    border-radius: 0.75rem;
    border: 1px solid rgba(51, 65, 85, 0.95);
    background: rgba(15, 23, 42, 0.86);
    padding: 0 0.82rem;
    color: #dbeafe;
    font-size: 0.84rem;
    font-weight: 650;
    text-decoration: none;
    transition:
      background 150ms ease,
      border-color 150ms ease,
      color 150ms ease;
  }
  :global(.viewer-back:hover),
  :global(.viewer-download:hover) {
    border-color: rgba(56, 189, 248, 0.65);
    background: rgba(14, 165, 233, 0.16);
    color: #f8fafc;
  }
  :global(.viewer-title) {
    display: block;
    min-width: 0;
    overflow: hidden;
    color: #f8fafc;
    font-size: 0.9rem;
    font-weight: 700;
    text-align: center;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  :global(.viewer-content) {
    padding: clamp(0.85rem, 2.5vw, 1.5rem);
  }
  :global(.viewer-paper) {
    width: min(100%, 960px);
    margin: 0 auto;
    border-radius: 1.05rem;
    border: 1px solid rgba(30, 41, 59, 0.98);
    background: rgba(15, 23, 42, 0.9);
    box-shadow:
      0 24px 60px -42px rgba(14, 165, 233, 0.38),
      0 1px 0 rgba(148, 163, 184, 0.08) inset;
  }
  :global(.viewer-markdown) {
    overflow: visible;
    padding: clamp(1rem, 2.8vw, 2rem);
    color: #dbe4f0;
    font-size: 0.97rem;
    line-height: 1.68;
  }
  :global(.viewer-markdown :where(h1, h2, h3, h4, h5, h6, p, ul, ol, blockquote, pre, table, hr, .math-block)) {
    margin: 0.85rem 0;
  }
  :global(.viewer-markdown :where(h1:first-child, h2:first-child, h3:first-child, h4:first-child, h5:first-child, h6:first-child, p:first-child, ul:first-child, ol:first-child, blockquote:first-child, pre:first-child, table:first-child, hr:first-child, .math-block:first-child)) {
    margin-top: 0;
  }
  :global(.viewer-markdown :where(h1:last-child, h2:last-child, h3:last-child, h4:last-child, h5:last-child, h6:last-child, p:last-child, ul:last-child, ol:last-child, blockquote:last-child, pre:last-child, table:last-child, hr:last-child, .math-block:last-child)) {
    margin-bottom: 0;
  }
  :global(.viewer-markdown h1) {
    font-size: clamp(1.45rem, 4vw, 2rem);
  }
  :global(.viewer-markdown h2) {
    margin-top: 1.7rem;
    font-size: 1.28rem;
  }
  :global(.viewer-markdown h3) {
    margin-top: 1.25rem;
    font-size: 1.08rem;
  }
  :global(.viewer-markdown img) {
    max-width: 100%;
    height: auto;
    border-radius: 0.85rem;
  }
  :global(.viewer-markdown pre) {
    overflow-x: auto;
  }
  :global(.viewer-markdown table) {
    display: block;
    width: max-content;
    max-width: 100%;
    overflow-x: auto;
  }
  :global(.viewer-markdown .math-inline) {
    overflow-wrap: normal;
  }
  :global(.viewer-markdown .math-block),
  :global(.viewer-markdown .katex-display) {
    max-width: 100%;
    overflow-x: auto;
    overflow-y: hidden;
  }
  :global(.viewer-markdown .math-block) {
    padding: 0.15rem 0;
  }
  :global(.viewer-markdown .katex-display) {
    margin: 0;
    padding: 0.25rem 0;
  }
  :global(.viewer-markdown .katex) {
    color: #f8fafc;
    font-size: 1.04em;
  }
  :global(.viewer-text) {
    overflow: auto;
    min-height: calc(100vh - 56px - 3rem);
    padding: clamp(1rem, 2.4vw, 1.5rem);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    color: #dbe4f0;
    font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", monospace;
    font-size: 0.88rem;
    line-height: 1.62;
  }
  :global(.viewer-frame) {
    display: block;
    height: calc(100vh - 56px);
    width: 100%;
    border: 0;
    background: var(--app-page, #020617);
    opacity: 0;
    transition: opacity 140ms ease;
  }
  :global(.viewer-frame.loaded) {
    opacity: 1;
  }
  :global(.viewer-loading) {
    padding: 1.5rem;
    color: #94a3b8;
    font-size: 0.9rem;
  }
  :global(.viewer-header-actions) {
    display: inline-flex;
    align-items: center;
    gap: 0.45rem;
  }
  :global(button.viewer-download) {
    cursor: pointer;
  }
</style>
