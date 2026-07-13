<script lang="ts"></script>

<style>
  :global(.toast-stack) {
    position: fixed;
    right: 1rem;
    bottom: 1rem;
    z-index: 90;
    display: flex;
    width: min(22rem, calc(100vw - 2rem));
    flex-direction: column;
    gap: 0.5rem;
    pointer-events: none;
  }
  :global(.toast-item) {
    display: flex;
    align-items: center;
    gap: 0.65rem;
    border-radius: 0.75rem;
    border: 0;
    background: rgba(8, 47, 73, 0.94);
    padding: 0.65rem 0.65rem 0.65rem 0.9rem;
    color: #e0f2fe;
    font-size: 0.875rem;
    font-weight: 600;
    box-shadow: 0 16px 38px -24px rgba(0, 0, 0, 0.85);
    pointer-events: auto;
    touch-action: pan-y;
    transition:
      opacity 0.15s ease,
      transform 0.15s ease;
  }
  :global(.toast-text) {
    min-width: 0;
    flex: 1 1 auto;
  }
  :global(.toast-spinner) {
    display: inline-flex;
    flex: 0 0 auto;
    animation: toast-spin 0.9s linear infinite;
  }
  :global(.load-more-sentinel) {
    width: 100%;
    height: 1px;
  }
  :global(.toast-close) {
    display: inline-flex;
    width: 1.75rem;
    height: 1.75rem;
    flex: 0 0 auto;
    align-items: center;
    justify-content: center;
    border-radius: 0.55rem;
    color: inherit;
    opacity: 0.72;
  }
  :global(.toast-close:hover) {
    background: rgba(255, 255, 255, 0.12);
    opacity: 1;
  }
  :global(.toast-action) {
    flex: 0 0 auto;
    border-radius: 0.55rem;
    border: 0;
    background: rgba(255, 255, 255, 0.12);
    padding: 0.28rem 0.58rem;
    color: #f0f9ff;
    font-size: 0.78rem;
    font-weight: 700;
  }
  :global(.toast-action:hover) {
    background: rgba(255, 255, 255, 0.22);
  }
  :global(.toast-item.success) {
    background: rgba(6, 78, 59, 0.94);
    color: #d1fae5;
  }
  :global(.toast-item.error) {
    background: rgba(76, 5, 25, 0.94);
    color: #ffe4e6;
  }
  @keyframes toast-spin {
    to {
      transform: rotate(360deg);
    }
  }
  @keyframes skeleton-shimmer {
    to {
      background-position: -200% 0;
    }
  }
  :global(.upload-card) {
    min-height: 238px;
    cursor: default;
  }
  :global(.upload-main) {
    display: flex;
    align-items: center;
  }
  :global(.upload-job) {
    display: flex;
    min-height: 100%;
    width: 100%;
    flex-direction: column;
    justify-content: center;
    color: #dbeafe;
  }
  :global(.upload-card.completed) {
    border-color: rgba(16, 185, 129, 0.55);
  }
  :global(.upload-card.failed) {
    border-color: rgba(244, 63, 94, 0.55);
  }
  :global(.upload-job-header) {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 0.75rem;
  }
  :global(.upload-job-title) {
    overflow: hidden;
    color: #f8fafc;
    font-size: 0.86rem;
    font-weight: 700;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  :global(.upload-job-status),
  :global(.upload-job-meta),
  :global(.upload-job-error) {
    color: #94a3b8;
    font-size: 0.74rem;
  }
  :global(.upload-progress-track) {
    height: 0.45rem;
    overflow: hidden;
    margin-top: 0.75rem;
    border-radius: 999px;
    background: rgba(51, 65, 85, 0.82);
  }
  :global(.upload-progress-track span) {
    display: block;
    height: 100%;
    border-radius: inherit;
    background: linear-gradient(90deg, #0ea5e9, #22c55e);
    transition: width 120ms ease;
  }
  :global(.upload-job-meta) {
    display: flex;
    justify-content: space-between;
    gap: 0.75rem;
    margin-top: 0.55rem;
  }
  :global(.upload-job-error) {
    margin-top: 0.45rem;
    color: #fda4af;
  }
  :global(.icon-btn) {
    display: inline-flex;
    height: 36px;
    min-width: 36px;
    align-items: center;
    justify-content: center;
    gap: 6px;
    border-radius: 8px;
    border: 1px solid #d7dde7;
    background: #fff;
    color: #263449;
    transition:
      color 150ms ease,
      background 150ms ease,
      border-color 150ms ease,
      transform 150ms ease;
  }
  :global(.icon-btn:hover) {
    background: #f1f5f9;
    border-color: #bae6fd;
    color: #0369a1;
    transform: translateY(-1px);
  }
  :global(.icon-btn.raised) {
    box-shadow: 0 10px 24px -18px rgba(15, 23, 42, 0.55);
  }
  :global(.icon-btn.danger) {
    color: #b42318;
  }
  :global(.primary-btn),
  :global(.secondary-btn) {
    display: inline-flex;
    min-height: 40px;
    align-items: center;
    justify-content: center;
    gap: 8px;
    border-radius: 0.9rem;
    padding: 0 14px;
    font-weight: 600;
    white-space: nowrap;
    transition:
      transform 150ms ease,
      box-shadow 150ms ease,
      border-color 150ms ease,
      background 150ms ease;
  }
  :global(.primary-btn:hover),
  :global(.secondary-btn:hover) {
    transform: translateY(-1px);
  }
  :global(.primary-btn) {
    background: linear-gradient(180deg, #0ea5e9, #0284c7);
    color: white;
    box-shadow: 0 14px 28px -20px rgba(2, 132, 199, 0.85);
  }
  :global(.primary-btn.small),
  :global(.secondary-btn.small) {
    min-height: 34px;
    border-radius: 0.75rem;
    padding: 0 1rem;
    font-size: 0.82rem;
  }
  :global(.secondary-btn) {
    border: 1px solid rgba(71, 85, 105, 0.9);
    background: rgba(15, 23, 42, 0.92);
    color: #cbd5e1;
    box-shadow: 0 12px 24px -20px rgba(0, 0, 0, 0.72);
  }
  :global(.secondary-btn:hover) {
    border-color: #64748b;
    background: #1e293b;
    color: #f1f5f9;
  }
  :global(.mini-btn) {
    display: inline-flex;
    min-height: 28px;
    align-items: center;
    justify-content: center;
    gap: 0.3rem;
    border-radius: 0.65rem;
    border: 1px solid transparent;
    padding: 0 0.42rem;
    color: #94a3b8;
    font-size: 0.75rem;
    font-weight: 650;
    text-decoration: none;
    transition:
      background 150ms ease,
      border-color 150ms ease,
      color 150ms ease;
  }
  :global(.copy-link-compact) {
    display: none;
  }
  :global(.mini-btn.icon-only) {
    width: 28px;
    padding: 0;
  }
  :global(.mini-btn:hover) {
    border-color: rgba(56, 189, 248, 0.45);
    background: rgba(14, 165, 233, 0.11);
    color: #7dd3fc;
  }
  :global(.mini-btn:disabled) {
    cursor: not-allowed;
    opacity: 0.42;
  }
  :global(.mini-btn:disabled:hover) {
    border-color: transparent;
    background: transparent;
    color: #94a3b8;
  }
  :global(.mini-btn.selected) {
    border-color: rgba(14, 165, 233, 0.45);
    background: rgba(14, 165, 233, 0.16);
    color: #bae6fd;
  }
  :global(.mini-btn.danger:hover) {
    border-color: rgba(251, 113, 133, 0.45);
    background: rgba(244, 63, 94, 0.12);
    color: #fb7185;
  }
</style>
