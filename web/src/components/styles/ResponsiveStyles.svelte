<script lang="ts"></script>

<style>
  @media (max-width: 720px) {
    :global(.clip-grid) {
      grid-template-columns: 1fr;
    }
    :global(.action-dock) {
      border-radius: 1.25rem;
      overflow: visible;
    }
    :global(.settings-grid) {
      grid-template-columns: 1fr;
    }
    :global(.artifacts-dock-button),
    :global(.desktop-settings-button) {
      display: none;
    }
    :global(.mobile-overflow) {
      display: block;
    }
    :global(.modal-backdrop),
    :global(.preview-backdrop) {
      padding: 0;
    }
    :global(.expiry-dialog),
    :global(.artifact-dialog),
    :global(.artifact-history-dialog),
    :global(.settings-dialog),
    :global(.preview-dialog) {
      height: 100dvh;
      width: 100%;
      max-height: 100%;
      max-width: 100%;
      border: 0;
      border-radius: 0;
    }
    :global(.dialog-header),
    :global(.preview-bar) {
      padding-top: max(0.7rem, env(safe-area-inset-top));
    }
    :global(.dialog-actions) {
      padding-bottom: max(0.85rem, env(safe-area-inset-bottom));
    }
    :global(.artifact-doc-links) {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      width: 100%;
    }
    :global(.artifact-doc-links a) {
      display: flex;
      min-height: 38px;
      align-items: center;
      justify-content: center;
      box-sizing: border-box;
      padding: 0.45rem 0.6rem;
      text-align: center;
    }
    :global(.artifact-dialog .dialog-actions .primary-btn) {
      width: 100%;
    }
    :global(.preview-stage) {
      padding-bottom: max(1rem, env(safe-area-inset-bottom));
    }
    :global(.preview-bar) {
      gap: 0.45rem;
    }
    :global(.preview-action) {
      min-height: 32px;
      width: 32px;
      padding: 0;
    }
    :global(.preview-action-label) {
      display: none;
    }
  }
  @media (max-width: 480px) {
    /* Match the Upload control's natural width instead of reserving desktop space. */
    :global(.dock-primary) {
      min-width: 0;
    }
  }
  @media (max-width: 340px) {
    :global(.artifact-doc-links) {
      grid-template-columns: 1fr;
    }
  }
  @media (max-width: 420px) {
    /* The status is secondary when the dock needs room for its actions. */
    :global(.dock-status) {
      display: none;
    }
    :global(.copy-link-full) {
      display: none;
    }
    :global(.copy-link-compact) {
      display: inline;
    }
    :global(.artifact-action-label) {
      display: none;
    }
  }
</style>
