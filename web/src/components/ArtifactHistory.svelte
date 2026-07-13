<script lang="ts">
  import Loader from '@lucide/svelte/icons/loader';
  import { HugeiconsIcon } from '@hugeicons/svelte';
  import { Cancel01Icon } from '@hugeicons/core-free-icons';
  import SmartFilename from './SmartFilename.svelte';
  import { formatBytes, formatDate } from '../lib/format';
  import type { ArtifactRevision, Clip } from '../lib/types';

  export let clip: Clip;
  export let revisions: ArtifactRevision[];
  export let loading: boolean;
  export let restoringRevision: number | null;
  export let onClose: () => void;
  export let onOpen: (url: string) => void;
  export let onRestore: (revision: ArtifactRevision) => void | Promise<void>;
  export let onUpload: (clip: Clip) => void;
</script>

<div class="modal-backdrop" role="presentation" tabindex="-1" on:click|self={onClose} on:keydown={(event) => event.key === 'Escape' && onClose()}>
  <div class="expiry-dialog artifact-history-dialog" role="dialog" aria-modal="true" aria-label="Artifact revision history" tabindex="-1" on:click|stopPropagation on:keydown|stopPropagation>
    <div class="dialog-header">
      <div><h2><SmartFilename name={clip.title} /></h2><p class="dialog-subtitle">Immutable revision history</p></div>
      <button class="mini-btn icon-only" title="Close" aria-label="Close history" on:click={onClose}><HugeiconsIcon icon={Cancel01Icon} size={15} /></button>
    </div>
    <div class="dialog-body revision-list">
      {#if loading}
        <div class="revision-loading"><Loader size={18} /> Loading revisions…</div>
      {:else}
        {#each revisions as revision (revision.revision)}
          <article class:latest={revision.revision === clip.artifact?.latestRevision} class="revision-row">
            <div class="revision-heading"><strong>Revision {revision.revision}</strong>{#if revision.revision === clip.artifact?.latestRevision}<span>Latest</span>{/if}</div>
            <div class="revision-meta"><SmartFilename name={revision.sourceName} /> · {revision.fileCount} {revision.fileCount === 1 ? 'file' : 'files'} · {formatBytes(revision.sourceSize)} · {formatDate(revision.createdAt)}</div>
            <div class="revision-actions">
              <button class="mini-btn" on:click={() => onOpen(revision.links.viewer)}>Open</button>
              <a class="mini-btn" href={revision.links.download}>Download</a>
              <button class="mini-btn" disabled={revision.revision === clip.artifact?.latestRevision || restoringRevision !== null} on:click={() => onRestore(revision)}>
                {restoringRevision === revision.revision ? 'Restoring…' : 'Restore'}
              </button>
            </div>
          </article>
        {/each}
        {#if !revisions.length}<div class="revision-loading">No revisions found.</div>{/if}
      {/if}
    </div>
    <div class="dialog-actions">
      <button class="secondary-btn" on:click={() => onUpload(clip)}>Upload revision</button>
      <button class="primary-btn small" on:click={onClose}>Done</button>
    </div>
  </div>
</div>
