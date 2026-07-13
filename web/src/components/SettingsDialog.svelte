<script lang="ts">
  import { HugeiconsIcon } from '@hugeicons/svelte';
  import { Cancel01Icon } from '@hugeicons/core-free-icons';
  import { ttlOptions } from '../lib/expiry';
  import type { Config, Settings } from '../lib/types';

  export let settings: Settings;
  export let selectedTTL: string;
  export let maxPageLimit = 100;
  export let config: Config | null = null;
  export let onClose: () => void;
  export let onRefresh: () => void | Promise<void>;
  export let onResetIdle: () => void;
  export let onPumpUploads: () => void;
</script>

<div class="modal-backdrop" role="presentation" tabindex="-1" on:click|self={onClose} on:keydown={(event) => event.key === 'Escape' && onClose()}>
  <div class="expiry-dialog settings-dialog" role="dialog" aria-modal="true" aria-label="Settings" tabindex="-1" on:click|stopPropagation on:keydown|stopPropagation>
    <div class="dialog-header">
      <h2>Settings</h2>
      <button class="mini-btn icon-only" type="button" title="Close" aria-label="Close settings" on:click={onClose}>
        <HugeiconsIcon icon={Cancel01Icon} size={15} />
      </button>
    </div>
    <div class="dialog-body">
      <div class="settings-grid">
        <label class="field settings-wide">
          <span>Default expiry</span>
          <select bind:value={selectedTTL}>
          {#each ttlOptions as ttl}
              <option value={ttl.value}>{ttl.label}</option>
          {/each}
          </select>
        </label>
        <label class="field">
          <span>Realtime idle close</span>
          <select bind:value={settings.idleClose} on:change={onResetIdle}>
            <option value="off">Off</option>
            <option value="2m">2 minutes</option>
          </select>
        </label>
        <label class="field">
          <span>Thumbnail preview</span>
          <select bind:value={settings.thumbnailMode}>
            <option value="compressed">Compressed</option>
            <option value="original">Original</option>
            <option value="off">Off</option>
          </select>
        </label>
        <label class="field">
          <span>Hide older than</span>
          <select bind:value={settings.olderThan} on:change={onRefresh}>
            <option value="off">Off</option>
            <option value="1h">1 hour</option>
            <option value="24h">24 hours</option>
            <option value="7d">7 days</option>
            <option value="30d">30 days</option>
            <option value="custom">Custom ISO date</option>
          </select>
        </label>
        <label class="field">
          <span>Page size</span>
          <input type="number" min="10" max={maxPageLimit} bind:value={settings.pageSize} on:change={onRefresh} />
        </label>
        <label class="field">
          <span>Parallel uploads</span>
          <input type="number" min="1" max="6" bind:value={settings.uploadConcurrency} on:change={onPumpUploads} />
        </label>
        <label class="field">
          <span>Upload progress</span>
          <label class="toggle-field"><input type="checkbox" bind:checked={settings.showUploadProgress} /><span>Show dock</span></label>
        </label>
        <label class="field">
          <span>File names</span>
          <label class="toggle-field"><input type="checkbox" bind:checked={settings.showFullNames} /><span>Show full</span></label>
        </label>
        <label class="field settings-wide">
          <span>Web app updates</span>
          <label class="toggle-field"><input type="checkbox" bind:checked={settings.autoReloadUpdates} /><span>Reload automatically after an update is installed</span></label>
        </label>
        {#if config}
          <div class="field settings-wide">
            <span>Server release</span>
            <div class="settings-value">
              {config.version || 'unknown'}{config.commit && config.commit !== 'unknown' ? ` (${config.commit.slice(0, 8)})` : ''}
              · binary auto-update {config.autoUpdate ? 'enabled' : 'disabled'}
            </div>
          </div>
        {/if}
        {#if settings.olderThan === 'custom'}
          <label class="field settings-wide">
            <span>Custom cutoff</span>
            <input placeholder="2026-07-07T00:00:00Z" bind:value={settings.customOlderThan} on:change={onRefresh} />
          </label>
        {/if}
      </div>
    </div>
    <div class="dialog-actions"><button class="primary-btn small" type="button" on:click={onClose}>Done</button></div>
  </div>
</div>
