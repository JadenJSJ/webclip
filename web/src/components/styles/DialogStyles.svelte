<script lang="ts"></script>

<style>
  :global(.field) {
    display: grid;
    gap: 5px;
    font-size: 12px;
    color: #94a3b8;
  }
  :global(.field select),
  :global(.field > input) {
    min-height: 36px;
    border-radius: 0.75rem;
    border: 1px solid rgba(51, 65, 85, 0.95);
    background: rgba(2, 6, 23, 0.55);
    padding: 0 9px;
    color: #e2e8f0;
  }
  :global(.toggle-field) {
    display: inline-flex;
    min-height: 36px;
    align-items: center;
    gap: 0.55rem;
    border-radius: 0.75rem;
    border: 1px solid rgba(51, 65, 85, 0.95);
    background: rgba(2, 6, 23, 0.55);
    padding: 0 0.7rem;
    color: #e2e8f0;
  }
  :global(.toggle-field input) {
    accent-color: #0ea5e9;
  }
  :global(.settings-dialog) {
    width: min(94vw, 560px);
  }
  :global(.artifact-dialog) {
    width: min(94vw, 680px);
    max-height: min(92dvh, 800px);
    grid-template-rows: auto auto minmax(0, 1fr) auto;
  }
  :global(.artifact-history-dialog) {
    width: min(94vw, 640px);
    max-height: min(92dvh, 760px);
  }
  :global(.dialog-subtitle) {
    margin: 0.2rem 0 0;
    color: #64748b;
    font-size: 0.76rem;
  }
  :global(.artifact-tabs) {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.3rem;
    border-bottom: 1px solid rgba(30, 41, 59, 0.95);
    padding: 0.5rem 0.85rem;
  }
  :global(.artifact-tabs button) {
    min-height: 36px;
    border-radius: 0.7rem;
    color: #94a3b8;
    font-size: 0.83rem;
    font-weight: 700;
  }
  :global(.artifact-tabs button.selected) {
    background: rgba(14, 165, 233, 0.16);
    color: #bae6fd;
  }
  :global(.artifact-guidance) {
    display: grid;
    gap: 0.3rem;
    border: 1px solid rgba(14, 165, 233, 0.25);
    border-radius: 0.85rem;
    background: rgba(14, 165, 233, 0.07);
    padding: 0.8rem;
    color: #94a3b8;
    font-size: 0.8rem;
  }
  :global(.artifact-guidance strong) {
    color: #e0f2fe;
    font-size: 0.87rem;
  }
  :global(.artifact-guidance code),
  :global(.artifact-setup-body code) {
    color: #7dd3fc;
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  }
  :global(.artifact-file-picker) {
    display: grid;
    box-sizing: border-box;
    width: 100%;
    min-width: 0;
    grid-template-columns: minmax(0, 1fr);
    grid-auto-rows: max-content;
    place-content: center;
    justify-items: center;
    gap: 0.45rem;
    min-height: 126px;
    cursor: pointer;
    border: 1px dashed rgba(100, 116, 139, 0.9);
    border-radius: 0.95rem;
    background: rgba(15, 23, 42, 0.55);
    padding: 1.25rem;
    color: #cbd5e1;
    text-align: center;
  }
  :global(.artifact-file-picker:hover),
  :global(.artifact-file-picker.drag-active) {
    border-color: #38bdf8;
    background: rgba(14, 165, 233, 0.07);
  }
  :global(.artifact-file-picker .smart-filename) {
    justify-self: stretch;
    max-width: 100%;
    text-align: center;
  }
  :global(.artifact-file-picker input) {
    position: absolute;
    height: 1px;
    width: 1px;
    overflow: hidden;
    opacity: 0;
  }
  :global(.artifact-file-picker small) {
    color: #64748b;
  }
  :global(.field textarea) {
    resize: vertical;
    min-height: 82px;
    border-radius: 0.75rem;
    border: 1px solid rgba(51, 65, 85, 0.95);
    background: rgba(2, 6, 23, 0.55);
    padding: 9px;
    color: #e2e8f0;
  }
  :global(.artifact-expiry-value) {
    display: flex;
    min-height: 36px;
    align-items: center;
    border: 1px solid rgba(51, 65, 85, 0.95);
    border-radius: 0.75rem;
    background: rgba(2, 6, 23, 0.55);
    padding: 0 9px;
    color: #e2e8f0;
  }
  :global(.artifact-dialog-actions) {
    justify-content: flex-end;
  }
  :global(.setup-block) {
    display: grid;
    gap: 0.4rem;
    color: #94a3b8;
    font-size: 0.78rem;
  }
  :global(.setup-block > div) {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 0.65rem;
    border: 1px solid rgba(51, 65, 85, 0.9);
    border-radius: 0.8rem;
    background: rgba(15, 23, 42, 0.65);
    padding: 0.65rem;
  }
  :global(.setup-block pre) {
    margin: 0;
    white-space: pre-wrap;
    color: #bae6fd;
  }
  :global(.setup-block ol) {
    margin: 0;
    padding-left: 1.2rem;
    list-style: decimal;
  }
  :global(.setup-block li) {
    padding-left: 0.2rem;
    overflow-wrap: anywhere;
  }
  :global(.setup-block li + li) {
    margin-top: 0.35rem;
  }
  :global(.artifact-doc-links) {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
  }
  :global(.artifact-doc-links a) {
    border: 1px solid rgba(51, 65, 85, 0.95);
    border-radius: 999px;
    padding: 0.35rem 0.65rem;
    color: #7dd3fc;
    font-size: 0.76rem;
  }
  :global(.revision-list) {
    max-height: 60vh;
    overflow-y: auto;
  }
  :global(.revision-row) {
    display: grid;
    gap: 0.48rem;
    border: 1px solid rgba(51, 65, 85, 0.9);
    border-radius: 0.85rem;
    padding: 0.75rem;
  }
  :global(.revision-row.latest) {
    border-color: rgba(14, 165, 233, 0.55);
    background: rgba(14, 165, 233, 0.07);
  }
  :global(.revision-heading),
  :global(.revision-actions) {
    display: flex;
    align-items: center;
    gap: 0.45rem;
  }
  :global(.revision-heading) {
    justify-content: space-between;
    color: #e2e8f0;
    font-size: 0.86rem;
  }
  :global(.revision-heading span) {
    border-radius: 999px;
    background: rgba(14, 165, 233, 0.18);
    padding: 0.2rem 0.5rem;
    color: #7dd3fc;
    font-size: 0.67rem;
    font-weight: 700;
    text-transform: uppercase;
  }
  :global(.revision-meta),
  :global(.revision-loading) {
    color: #64748b;
    font-size: 0.75rem;
  }
  :global(.revision-loading) {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    min-height: 100px;
  }
  :global(.settings-group) {
    display: grid;
    gap: 0.5rem;
  }
  :global(.settings-label) {
    color: #94a3b8;
    font-size: 0.78rem;
    font-weight: 650;
  }
  :global(.settings-grid) {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.75rem;
  }
  :global(.settings-wide) {
    grid-column: 1 / -1;
  }
  :global(.settings-value) {
    min-height: 2.55rem;
    box-sizing: border-box;
    border: 1px solid rgba(51, 65, 85, 0.9);
    border-radius: 0.75rem;
    background: rgba(15, 23, 42, 0.7);
    color: #cbd5e1;
    padding: 0.7rem 0.8rem;
    font-size: 0.8rem;
  }
  :global(.modal-backdrop) {
    position: fixed;
    inset: 0;
    z-index: 60;
    display: flex;
    align-items: center;
    justify-content: center;
    box-sizing: border-box;
    height: 100dvh;
    width: 100vw;
    overflow: hidden;
    overscroll-behavior: none;
    background: rgba(2, 6, 23, 0.78);
    padding: 1rem;
  }
  :global(.expiry-dialog) {
    display: grid;
    box-sizing: border-box;
    min-height: 0;
    max-height: min(92dvh, 760px);
    width: min(94vw, 430px);
    grid-template-rows: auto minmax(0, 1fr) auto;
    overflow: hidden;
    border-radius: 1.1rem;
    border: 1px solid rgba(51, 65, 85, 0.95);
    background: #020617;
    box-shadow: 0 30px 90px -38px rgba(0, 0, 0, 0.9);
  }
  :global(.expiry-dialog.artifact-dialog) {
    grid-template-rows: auto auto minmax(0, 1fr) auto;
  }
  :global(.dialog-header),
  :global(.dialog-actions) {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    padding: 0.85rem;
  }
  :global(.dialog-header) {
    border-bottom: 1px solid rgba(30, 41, 59, 0.95);
  }
  :global(.dialog-header h2) {
    margin: 0;
    color: #f8fafc;
    font-size: 0.95rem;
    font-weight: 700;
  }
  :global(.dialog-body) {
    display: grid;
    min-height: 0;
    gap: 0.85rem;
    overflow-y: auto;
    overscroll-behavior: contain;
    padding: 0.95rem;
  }
  :global(.dialog-actions) {
    justify-content: flex-end;
    border-top: 1px solid rgba(30, 41, 59, 0.95);
  }
  :global(.segmented-control) {
    display: grid;
    grid-auto-columns: minmax(0, 1fr);
    grid-auto-flow: column;
    gap: 0.25rem;
    border-radius: 0.9rem;
    border: 1px solid rgba(51, 65, 85, 0.95);
    background: rgba(15, 23, 42, 0.78);
    padding: 0.25rem;
  }
  :global(.segmented-control button),
  :global(.ttl-picker button) {
    min-height: 34px;
    border-radius: 0.68rem;
    color: #94a3b8;
    font-size: 0.82rem;
    font-weight: 650;
    transition:
      background 150ms ease,
      color 150ms ease;
  }
  :global(.segmented-control button:hover),
  :global(.ttl-picker button:hover) {
    color: #e2e8f0;
  }
  :global(.segmented-control button.selected),
  :global(.ttl-picker button.selected) {
    background: rgba(14, 165, 233, 0.2);
    color: #bae6fd;
  }
  :global(.ttl-picker) {
    display: flex;
    flex-wrap: wrap;
    gap: 0.4rem;
  }
  :global(.ttl-picker button) {
    min-width: 56px;
    border: 1px solid rgba(51, 65, 85, 0.95);
    padding: 0 0.7rem;
  }
  :global(.custom-expiry-row) {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1.2fr);
    gap: 0.65rem;
  }
  :global(.dialog-field) {
    display: grid;
    gap: 0.45rem;
    color: #94a3b8;
    font-size: 0.78rem;
    font-weight: 650;
  }
  :global(.custom-expiry-row input),
  :global(.custom-expiry-row select),
  :global(.dialog-field input) {
    min-height: 38px;
    min-width: 0;
    border-radius: 0.75rem;
    border: 1px solid rgba(51, 65, 85, 0.95);
    background: rgba(15, 23, 42, 0.86);
    padding: 0 0.72rem;
    color: #e2e8f0;
    outline: none;
  }
  :global(.custom-expiry-row input:focus),
  :global(.custom-expiry-row select:focus),
  :global(.dialog-field input:focus) {
    border-color: rgba(56, 189, 248, 0.65);
  }
  :global(.preview-backdrop) {
    position: fixed;
    inset: 0;
    z-index: 50;
    display: flex;
    align-items: center;
    justify-content: center;
    box-sizing: border-box;
    height: 100dvh;
    width: 100vw;
    overflow: hidden;
    background: rgba(2, 6, 23, 0.82);
    padding: 1rem;
  }
  :global(.preview-dialog) {
    display: grid;
    box-sizing: border-box;
    min-height: 0;
    min-width: 0;
    max-height: 100%;
    max-width: 100%;
    width: min(100%, 1040px);
    grid-template-rows: auto minmax(0, 1fr);
    overflow: hidden;
    border-radius: 1.25rem;
    border: 1px solid rgba(51, 65, 85, 0.95);
    background: #020617;
    box-shadow: 0 30px 90px -38px rgba(0, 0, 0, 0.9);
  }
  :global(.preview-bar) {
    display: grid;
    grid-template-columns: minmax(0, 1fr) max-content;
    align-items: center;
    gap: 1rem;
    border-bottom: 1px solid rgba(30, 41, 59, 0.95);
    padding: 0.7rem 0.85rem;
    color: #e2e8f0;
    font-size: 0.85rem;
    font-weight: 650;
  }
  :global(.preview-filename) {
    display: block;
    width: 100%;
    min-width: 0;
    overflow: hidden;
  }
  :global(.preview-actions) {
    display: flex;
    min-width: max-content;
    align-items: center;
    gap: 0.5rem;
  }
  :global(.preview-stage) {
    display: flex;
    min-height: 0;
    align-items: center;
    justify-content: center;
    overflow: auto;
    overscroll-behavior: contain;
    padding: 1rem;
  }
  :global(.preview-stage img) {
    max-height: 100%;
    max-width: 100%;
    object-fit: contain;
  }
  :global(.preview-stage video) {
    max-height: 100%;
    max-width: 100%;
    border-radius: 0.8rem;
    background: #000;
  }
  :global(.preview-stage audio) {
    width: min(100%, 720px);
  }
  :global(.drop-overlay) {
    pointer-events: none;
    position: fixed;
    inset: 0.75rem;
    z-index: 70;
    border-radius: 1.25rem;
    border: 3px solid rgba(250, 204, 21, 0.78);
    background: rgba(250, 204, 21, 0.08);
    box-shadow: 0 0 0 9999px rgba(2, 6, 23, 0.34);
  }
</style>
