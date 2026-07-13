<script lang="ts"></script>

<style>
  :global(.action-dock) {
    display: flex;
    width: min(100%, 860px);
    align-items: center;
    gap: 0.45rem;
    overflow-x: auto;
    border-radius: 1.9rem;
    border: 1px solid rgba(51, 65, 85, 0.9);
    background: rgba(15, 23, 42, 0.88);
    padding: 0.85rem;
    box-shadow:
      0 24px 60px -42px rgba(14, 165, 233, 0.55),
      0 0 0 1px rgba(148, 163, 184, 0.06) inset;
    scrollbar-width: none;
  }
  :global(.action-dock::-webkit-scrollbar) {
    display: none;
  }
  :global(.dock-spacer) {
    min-width: 1rem;
    flex: 1 1 auto;
  }
  :global(.dock-primary),
  :global(.dock-button),
  :global(.dock-chip),
  :global(.dock-icon),
  :global(.dock-status) {
    display: inline-flex;
    min-height: 38px;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    gap: 0.45rem;
    border-radius: 0.82rem;
    border: 1px solid rgba(71, 85, 105, 0.95);
    padding: 0 1rem;
    color: #dbeafe;
    font-size: 0.86rem;
    font-weight: 650;
    transition:
      background 150ms ease,
      border-color 150ms ease,
      color 150ms ease,
      transform 150ms ease;
  }
  :global(.mobile-overflow) {
    position: relative;
    display: none;
  }
  :global(.overflow-menu) {
    position: absolute;
    top: calc(100% + 0.55rem);
    right: 0;
    z-index: 55;
    display: grid;
    min-width: 190px;
    overflow: hidden;
    border: 1px solid rgba(51, 65, 85, 0.95);
    border-radius: 0.85rem;
    background: #0f172a;
    padding: 0.35rem;
    box-shadow: 0 24px 60px -34px #000;
  }
  :global(.overflow-menu button) {
    display: flex;
    align-items: center;
    gap: 0.65rem;
    min-height: 39px;
    border-radius: 0.62rem;
    padding: 0 0.75rem;
    color: #cbd5e1;
    font-size: 0.84rem;
    text-align: left;
  }
  :global(.overflow-menu button:hover) {
    background: rgba(14, 165, 233, 0.12);
    color: #e0f2fe;
  }
  :global(.dock-primary) {
    min-width: 132px;
    border-color: rgba(14, 165, 233, 0.95);
    background: #0ea5e9;
    color: white;
  }
  :global(.dock-primary.small) {
    min-width: 76px;
  }
  :global(.dock-button),
  :global(.dock-chip),
  :global(.dock-icon),
  :global(.dock-status) {
    background: rgba(15, 23, 42, 0.82);
  }
  :global(.dock-chip) {
    min-width: 58px;
    padding: 0 0.8rem;
  }
  :global(.dock-chip.selected) {
    border-color: rgba(14, 165, 233, 0.95);
    background: #0ea5e9;
    color: #fff;
  }
  :global(.dock-icon),
  :global(.dock-status) {
    width: 38px;
    padding: 0;
  }
  :global(.dock-primary:hover),
  :global(.dock-button:hover),
  :global(.dock-chip:hover),
  :global(.dock-icon:hover) {
    border-color: rgba(56, 189, 248, 0.9);
    background: rgba(14, 165, 233, 0.22);
    color: #f8fafc;
    transform: translateY(-1px);
  }
  :global(.clip-card) {
    border: 1px solid rgba(30, 41, 59, 0.98);
    background: rgba(15, 23, 42, 0.9);
    border-radius: 1.25rem;
    box-shadow:
      0 24px 60px -42px rgba(14, 165, 233, 0.38),
      0 1px 0 rgba(148, 163, 184, 0.08) inset;
    backdrop-filter: blur(10px);
  }
  :global(.clip-grid) {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.65rem;
  }
  :global(.clip-card) {
    display: flex;
    min-height: 238px;
    flex-direction: column;
    cursor: pointer;
    transition:
      transform 150ms ease,
      border-color 150ms ease,
      box-shadow 150ms ease;
  }
  :global(.clip-card:focus-visible) {
    outline: 2px solid rgba(125, 211, 252, 0.75);
    outline-offset: 2px;
  }
  :global(.clip-card.text-clip) {
    cursor: copy;
  }
  :global(.clip-card:hover) {
    border-color: rgba(51, 65, 85, 0.95);
    box-shadow:
      0 28px 72px -42px rgba(14, 165, 233, 0.46),
      0 1px 0 rgba(148, 163, 184, 0.1) inset;
    transform: translateY(-1px);
  }
  :global(.skeleton-card) {
    cursor: default;
    pointer-events: none;
  }
  :global(.skeleton-card:hover) {
    border-color: rgba(30, 41, 59, 0.98);
    box-shadow:
      0 24px 60px -42px rgba(14, 165, 233, 0.38),
      0 1px 0 rgba(148, 163, 184, 0.08) inset;
    transform: none;
  }
  :global(.skeleton-block) {
    display: block;
    border-radius: 999px;
    background: linear-gradient(90deg, #1e293b 25%, #334155 50%, #1e293b 75%);
    background-size: 200% 100%;
    animation: skeleton-shimmer 1.4s ease-in-out infinite;
  }
  :global(.skeleton-title) {
    width: 44%;
    height: 1rem;
  }
  :global(.skeleton-line) {
    width: 92%;
    height: 0.72rem;
    margin-top: 1rem;
  }
  :global(.skeleton-line.short) {
    width: 64%;
    margin-top: 0.55rem;
  }
  :global(.skeleton-meta) {
    width: 4rem;
    height: 0.65rem;
    margin-right: auto;
  }
  :global(.skeleton-action) {
    width: 1.75rem;
    height: 1.75rem;
  }
  :global(.clip-main) {
    min-height: 176px;
    flex: 1 1 auto;
    padding: 1rem;
  }
  :global(.clip-main.preview-main) {
    position: relative;
    display: flex;
    overflow: hidden;
  }
  :global(.clip-main.preview-main::after) {
    position: absolute;
    right: 0;
    bottom: 0;
    left: 0;
    z-index: 1;
    height: 3.5rem;
    pointer-events: none;
    background: linear-gradient(to bottom, rgba(15, 23, 42, 0), rgba(15, 23, 42, 0.96) 76%, #0f172a 100%);
    content: '';
  }
  :global(.clip-main.image-main) {
    display: flex;
    min-height: 0;
    align-items: stretch;
    justify-content: center;
    padding: 0.95rem;
  }
  :global(.clip-main.media-main) {
    display: flex;
    min-height: 0;
    align-items: stretch;
    justify-content: center;
    padding: 0.95rem;
  }
  :global(.text-card-content) {
    margin: 0;
    max-height: calc(var(--preview-lines, 8) * 1.55em);
    overflow: hidden;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    font-family: inherit;
    font-size: 0.92rem;
    line-height: 1.55;
    color: #dbe4f0;
  }
  :global(.text-card-button) {
    display: block;
    width: 100%;
    min-height: calc(8 * 1.55em);
    flex: 1 1 auto;
    border: 0;
    padding: 0;
    text-align: left;
    color: inherit;
    cursor: copy;
  }
  :global(.text-card-button:hover .text-card-content) {
    color: #f1f5f9;
  }
  :global(.text-card-content.markdown-preview) {
    max-height: calc(var(--preview-lines, 8) * 1.55em);
  }
  :global(.file-card-panel) {
    display: flex;
    width: 100%;
    min-height: 158px;
    flex-direction: column;
    text-align: left;
    border-radius: 1rem;
    border: 0;
    background: rgba(2, 6, 23, 0.72);
    padding: 1rem;
    color: inherit;
    transition: background 150ms ease;
  }
  :global(.file-card-panel.has-preview) {
    min-height: 0;
  }
  :global(.clip-main.file-preview-main) {
    display: flex;
    min-height: 0;
  }
  :global(.file-preview-main .file-card-panel.has-preview) {
    min-height: 0;
    flex: 1 1 auto;
  }
  :global(.file-preview-main .file-detail) {
    display: flex;
    min-height: 0;
    flex: 1 1 auto;
    flex-direction: column;
  }
  :global(.file-preview-main .file-preview) {
    height: calc(var(--preview-lines, 8) * 1.45em + 1.36rem);
    min-height: 0;
    flex: 0 1 auto;
  }
  :global(.image-card-content) {
    display: flex;
    width: 100%;
    min-height: 142px;
    flex: 1 1 auto;
    align-items: center;
    justify-content: center;
    overflow: visible;
    border-radius: 0.95rem;
    border: 0;
    background: rgba(2, 6, 23, 0.34);
    color: #94a3b8;
    cursor: zoom-in;
    padding: 0.35rem;
  }
  :global(.image-card-content > img) {
    display: block;
    height: auto;
    max-height: 20rem;
    width: auto;
    max-width: 100%;
    object-fit: contain;
  }
  :global(.file-title.previewable) {
    display: inline-flex;
    align-items: center;
    max-width: 100%;
    gap: 0.38rem;
    color: #f8fafc;
  }
  :global(.file-title.previewable svg) {
    flex: 0 0 auto;
    color: #7dd3fc;
  }
  :global(.file-title.previewable > .smart-filename) {
    min-width: 0;
    overflow: hidden;
  }
  :global(.file-title) {
    color: #f1f5f9;
    font-size: 0.875rem;
    font-weight: 650;
    line-height: 1.35;
  }
  :global(.file-detail) {
    margin-top: 1rem;
    min-width: 0;
  }
  :global(.wrap-name) {
    white-space: normal;
    overflow-wrap: anywhere;
  }
  :global(.file-preview) {
    position: relative;
    margin: 0.7rem 0 0;
    max-height: calc(var(--preview-lines, 8) * 1.45em + 1.36rem);
    overflow: hidden;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    border-radius: 0.65rem;
    border: 1px solid rgba(51, 65, 85, 0.75);
    background: rgba(15, 23, 42, 0.82);
    padding: 0.68rem 0.78rem;
    color: #dbe4f0;
    font-family: inherit;
    font-size: 0.78rem;
    line-height: 1.45;
  }
  :global(.file-preview.markdown-preview) {
    font-size: 0.78rem;
    line-height: 1.45;
  }
  :global(.file-preview.preview-faded) {
    -webkit-mask-image: linear-gradient(to bottom, #000 0, #000 calc(100% - 2.6rem), transparent 100%);
    mask-image: linear-gradient(to bottom, #000 0, #000 calc(100% - 2.6rem), transparent 100%);
  }
  :global(.file-preview-button) {
    display: block;
    width: 100%;
    border: 0;
    background: transparent;
    padding: 0;
    text-align: left;
    color: inherit;
    cursor: zoom-in;
  }
  :global(.markdown-preview) {
    overflow: hidden;
    overflow-wrap: anywhere;
    color: #dbe4f0;
    font-size: 0.86rem;
    line-height: 1.55;
  }
  :global(.markdown-preview :where(h1, h2, h3, h4, h5, h6, p, ul, ol, blockquote, pre, table, hr)) {
    margin: 0.45rem 0;
  }
  :global(.markdown-preview :where(h1:first-child, h2:first-child, h3:first-child, h4:first-child, h5:first-child, h6:first-child, p:first-child, ul:first-child, ol:first-child, blockquote:first-child, pre:first-child, table:first-child, hr:first-child)) {
    margin-top: 0;
  }
  :global(.markdown-preview :where(h1:last-child, h2:last-child, h3:last-child, h4:last-child, h5:last-child, h6:last-child, p:last-child, ul:last-child, ol:last-child, blockquote:last-child, pre:last-child, table:last-child, hr:last-child)) {
    margin-bottom: 0;
  }
  :global(.markdown-preview :where(h1, h2, h3, h4, h5, h6)) {
    color: #f8fafc;
    font-weight: 750;
    line-height: 1.22;
  }
  :global(.markdown-preview h1) {
    font-size: 1.18rem;
  }
  :global(.markdown-preview h2) {
    font-size: 1.06rem;
  }
  :global(.markdown-preview h3) {
    font-size: 0.98rem;
  }
  :global(.markdown-preview :where(h4, h5, h6)) {
    font-size: 0.9rem;
  }
  :global(.markdown-preview hr) {
    height: 1px;
    border: 0;
    background: rgba(71, 85, 105, 0.85);
  }
  :global(.markdown-preview strong) {
    color: #f8fafc;
    font-weight: 750;
  }
  :global(.markdown-preview code) {
    border-radius: 0.35rem;
    background: rgba(2, 6, 23, 0.65);
    padding: 0.1rem 0.28rem;
    color: #bfdbfe;
    font-size: 0.8em;
  }
  :global(.markdown-preview pre) {
    overflow: hidden;
    border-radius: 0.55rem;
    background: rgba(2, 6, 23, 0.65);
    padding: 0.6rem;
  }
  :global(.markdown-preview pre code) {
    background: transparent;
    padding: 0;
  }
  :global(.markdown-preview ul),
  :global(.markdown-preview ol) {
    padding-left: 1.15rem;
  }
  :global(.markdown-preview blockquote) {
    border-left: 3px solid rgba(56, 189, 248, 0.65);
    padding-left: 0.75rem;
    color: #cbd5e1;
  }
  :global(.markdown-preview table) {
    display: block;
    max-width: 100%;
    overflow-x: auto;
    border-collapse: collapse;
    border-spacing: 0;
  }
  :global(.markdown-preview :where(th, td)) {
    border: 1px solid rgba(71, 85, 105, 0.9);
    padding: 0.38rem 0.55rem;
    vertical-align: top;
  }
  :global(.markdown-preview th) {
    background: rgba(30, 41, 59, 0.92);
    color: #f8fafc;
    font-weight: 700;
  }
  :global(.markdown-preview tr:nth-child(even) td) {
    background: rgba(15, 23, 42, 0.52);
  }
  :global(.markdown-preview a) {
    color: #7dd3fc;
  }
  :global(.viewer-markdown.markdown-preview) {
    overflow: visible;
    color: #dbe4f0;
    font-size: 0.97rem;
    line-height: 1.68;
  }
  :global(.viewer-markdown.markdown-preview :where(h1, h2, h3, h4, h5, h6, p, ul, ol, blockquote, pre, table, hr, .math-block)) {
    margin: 0.85rem 0;
  }
  :global(.viewer-markdown.markdown-preview h1) {
    font-size: clamp(1.45rem, 4vw, 2rem);
  }
  :global(.viewer-markdown.markdown-preview h2) {
    margin-top: 1.7rem;
    font-size: 1.28rem;
  }
  :global(.viewer-markdown.markdown-preview h3) {
    margin-top: 1.25rem;
    font-size: 1.08rem;
  }
  :global(.viewer-markdown.markdown-preview pre),
  :global(.viewer-markdown.markdown-preview .math-block),
  :global(.viewer-markdown.markdown-preview .katex-display) {
    max-width: 100%;
    overflow-x: auto;
    overflow-y: hidden;
  }
  :global(.viewer-markdown.markdown-preview table) {
    display: block;
    width: max-content;
    max-width: 100%;
    overflow-x: auto;
  }
  :global(.file-glyph) {
    display: flex;
    height: 48px;
    width: 48px;
    align-items: center;
    justify-content: center;
    border-radius: 1rem;
    background: rgba(30, 41, 59, 0.95);
    color: #94a3b8;
    box-shadow: 0 12px 30px -22px rgba(15, 23, 42, 0.6);
  }
  :global(.ext-badge) {
    border-radius: 999px;
    border: 1px solid rgba(14, 165, 233, 0.35);
    background: rgba(14, 165, 233, 0.13);
    padding: 0.35rem 0.75rem;
    color: #bae6fd;
    font-size: 0.7rem;
    font-weight: 700;
    letter-spacing: 0.18em;
  }
  :global(.file-pill) {
    border-radius: 999px;
    background: rgba(51, 65, 85, 0.72);
    padding: 0.32rem 0.62rem;
    color: #94a3b8;
    font-size: 0.72rem;
    line-height: 1;
  }
  :global(.artifact-card-content) {
    display: grid;
    width: 100%;
    min-height: 176px;
    gap: 0.85rem;
    color: inherit;
    text-align: left;
    text-decoration: none;
  }
  :global(.artifact-heading) {
    min-width: 0;
  }
  :global(.artifact-title) {
    margin: 0;
    color: #f8fafc;
    font-size: 0.96rem;
    font-weight: 750;
    line-height: 1.35;
  }
  :global(.artifact-description) {
    display: -webkit-box;
    margin: 0.35rem 0 0;
    overflow: hidden;
    color: #94a3b8;
    font-size: 0.8rem;
    line-height: 1.45;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
  }
  :global(.artifact-frame-preview) {
    height: 11rem;
    overflow: hidden;
    border: 1px solid rgba(51, 65, 85, 0.75);
    border-radius: 0.7rem;
    background: var(--app-page, #020617);
  }
  :global(.artifact-frame-preview iframe) {
    display: block;
    width: 200%;
    height: 22rem;
    border: 0;
    pointer-events: none;
    background: var(--app-page, #020617);
    opacity: 0;
    transform: scale(0.5);
    transform-origin: top left;
    transition: opacity 140ms ease;
  }
  :global(.artifact-frame-preview iframe.loaded) {
    opacity: 1;
  }
  :global(.artifact-text-preview) {
    margin-top: 0;
  }
  :global(.artifact-card-content.artifact-preview-card) {
    display: flex;
    min-height: 0;
    flex: 1 1 auto;
    flex-direction: column;
  }
  :global(.clip-main.artifact-preview-main) {
    display: flex;
    min-height: 0;
  }
  :global(.artifact-preview-card .file-preview) {
    height: calc(var(--preview-lines, 8) * 1.45em + 1.36rem);
    min-height: 0;
    flex: 0 1 auto;
  }
  :global(.clip-actions) {
    display: flex;
    min-height: 44px;
    margin-top: auto;
    align-items: center;
    gap: 0.35rem;
    border-top: 1px solid rgba(30, 41, 59, 0.95);
    padding: 0.4rem 0.65rem;
  }
  :global(.expiry-btn) {
    width: 40px;
    min-width: 40px;
    flex-direction: column;
    gap: 0.22rem;
    padding: 0.22rem 0.24rem;
    line-height: 1;
    font-variant-numeric: tabular-nums;
  }
  :global(.expiry-btn:hover) {
    color: #f8fafc;
  }
  :global(.expiry-btn.urgent) {
    color: #facc15;
  }
  :global(.expiry-track) {
    display: block;
    height: 5px;
    width: 30px;
    overflow: hidden;
    border-radius: 999px;
    background: rgba(71, 85, 105, 0.82);
  }
  :global(.expiry-fill) {
    display: block;
    height: 100%;
    width: var(--expiry-progress, 0%);
    border-radius: inherit;
    background: #38bdf8;
    transition: width 1s linear;
  }
  :global(.expiry-btn.urgent .expiry-fill) {
    background: #facc15;
  }
  :global(.status-dot) {
    height: 0.45rem;
    width: 0.45rem;
    border-radius: 999px;
    background: #64748b;
  }
  :global(.status-dot.live) {
    background: #10b981;
    box-shadow: 0 0 0 4px rgba(16, 185, 129, 0.14);
  }
  :global(.status-dot.busy) {
    background: #facc15;
    box-shadow: 0 0 0 4px rgba(250, 204, 21, 0.14);
  }
</style>
