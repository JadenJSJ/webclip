<script lang="ts">
  import { HugeiconsIcon } from '@hugeicons/svelte';
  import { Cancel01Icon } from '@hugeicons/core-free-icons';
  import { ttlOptions, type ExpiryUnit } from '../lib/expiry';

  export let mode: 'relative' | 'exact';
  export let relativeMode: 'preset' | 'custom';
  export let preset: string;
  export let customAmount: number;
  export let customUnit: ExpiryUnit;
  export let exact: string;
  export let submitting: boolean;
  export let onClose: () => void;
  export let onSubmit: () => void | Promise<void>;
</script>

<div class="modal-backdrop" role="presentation" tabindex="-1" on:click|self={onClose} on:keydown={(event) => event.key === 'Escape' && onClose()}>
  <div class="expiry-dialog" role="dialog" aria-modal="true" aria-label="Change expiry" tabindex="-1" on:click|stopPropagation on:keydown|stopPropagation>
    <div class="dialog-header">
      <h2>Change expiry</h2>
      <button class="mini-btn icon-only" type="button" title="Close" aria-label="Close expiry editor" disabled={submitting} on:click={onClose}>
        <HugeiconsIcon icon={Cancel01Icon} size={15} />
      </button>
    </div>
    <div class="dialog-body">
      <div class="segmented-control">
        <button class:selected={mode === 'relative'} type="button" on:click={() => (mode = 'relative')}>Relative</button>
        <button class:selected={mode === 'exact'} type="button" on:click={() => (mode = 'exact')}>Exact</button>
      </div>
      {#if mode === 'relative'}
        <div class="segmented-control">
          <button class:selected={relativeMode === 'preset'} type="button" on:click={() => (relativeMode = 'preset')}>Quick</button>
          <button class:selected={relativeMode === 'custom'} type="button" on:click={() => (relativeMode = 'custom')}>Custom</button>
        </div>
        {#if relativeMode === 'preset'}
          <div class="ttl-picker">
            {#each ttlOptions as ttl}
              <button class:selected={preset === ttl.value} type="button" on:click={() => (preset = ttl.value)}>{ttl.label}</button>
            {/each}
          </div>
        {:else}
          <div class="custom-expiry-row">
            <input aria-label="Amount" type="number" min="1" bind:value={customAmount} />
            <select aria-label="Unit" bind:value={customUnit}>
              <option value="m">Minutes</option><option value="h">Hours</option><option value="d">Days</option>
            </select>
          </div>
        {/if}
      {:else}
        <label class="dialog-field"><span>Expire at</span><input type="datetime-local" bind:value={exact} /></label>
      {/if}
    </div>
    <div class="dialog-actions">
      <button class="mini-btn" type="button" disabled={submitting} on:click={onClose}>Cancel</button>
      <button class="primary-btn small" type="button" disabled={submitting} on:click={onSubmit}>{submitting ? 'Saving...' : 'Save'}</button>
    </div>
  </div>
</div>
