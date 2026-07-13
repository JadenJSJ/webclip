<script lang="ts">
  import Loader from '@lucide/svelte/icons/loader';
  import { HugeiconsIcon } from '@hugeicons/svelte';
  import { Cancel01Icon } from '@hugeicons/core-free-icons';
  import type { Toast } from '../lib/toast';

  export let toasts: Toast[];
  export let onDismiss: (id: string) => void;
  export let onActionError: () => void;

  function handleSwipe(id: string, event: PointerEvent) {
    const element = event.currentTarget;
    if (!(element instanceof HTMLElement) || event.pointerType === 'mouse') return;
    const startX = event.clientX;
    const pointerId = event.pointerId;
    element.setPointerCapture(pointerId);
    const handleMove = (moveEvent: PointerEvent) => {
      const delta = moveEvent.clientX - startX;
      element.style.transform = `translateX(${delta}px)`;
      element.style.opacity = String(Math.max(0.35, 1 - Math.abs(delta) / 180));
    };
    const finish = (upEvent: PointerEvent) => {
      element.releasePointerCapture(pointerId);
      element.removeEventListener('pointermove', handleMove);
      element.removeEventListener('pointerup', finish);
      element.removeEventListener('pointercancel', finish);
      if (Math.abs(upEvent.clientX - startX) > 72) onDismiss(id);
      else {
        element.style.transform = '';
        element.style.opacity = '';
      }
    };
    element.addEventListener('pointermove', handleMove);
    element.addEventListener('pointerup', finish, { once: true });
    element.addEventListener('pointercancel', finish, { once: true });
  }
</script>

<div class="toast-stack" aria-live="polite">
  {#each toasts as toast (toast.id)}
    <div class:success={toast.kind === 'success'} class:error={toast.kind === 'error'} class:info={toast.kind === 'info'} class="toast-item" role="group" on:pointerdown={(event) => handleSwipe(toast.id, event)}>
      {#if toast.loading}<span class="toast-spinner" aria-hidden="true"><Loader size={16} /></span>{/if}
      <span class="toast-text">{toast.text}</span>
      {#if toast.actionLabel && toast.action}
        <button class="toast-action" type="button" on:click={async () => {
          try {
            await toast.action?.();
            onDismiss(toast.id);
          } catch {
            onActionError();
          }
        }}>{toast.actionLabel}</button>
      {/if}
      <button class="toast-close" type="button" title="Dismiss" aria-label="Dismiss notification" on:click={() => onDismiss(toast.id)}>
        <HugeiconsIcon icon={Cancel01Icon} size={14} />
      </button>
    </div>
  {/each}
</div>
