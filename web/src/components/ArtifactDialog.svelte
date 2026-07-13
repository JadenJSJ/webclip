<script lang="ts">
  import Loader from '@lucide/svelte/icons/loader';
  import { HugeiconsIcon } from '@hugeicons/svelte';
  import { Archive03Icon, Cancel01Icon, CopyIcon } from '@hugeicons/core-free-icons';
  import { formatBytes } from '../lib/format';
  import { appUrl } from '../lib/url';
  import SmartFilename from './SmartFilename.svelte';

  export let tab: 'publish' | 'setup';
  export let file: File | null;
  export let title: string;
  export let description: string;
  export let selectedTTL: string;
  export let submitting: boolean;
  export let baseURL: string;
  export let onClose: () => void;
  export let onSelectFile: (files: FileList | null) => void;
  export let onPublish: () => void | Promise<void>;
  export let onCopy: (value: string) => void | Promise<void>;

  let artifactDragDepth = 0;

  $: configSnippet = JSON.stringify({ baseUrl: baseURL }, null, 2);

  function handleArtifactDragEnter(event: DragEvent) {
    if (!event.dataTransfer?.types.includes('Files')) return;
    event.preventDefault();
    event.stopPropagation();
    artifactDragDepth += 1;
  }

  function handleArtifactDragOver(event: DragEvent) {
    if (!event.dataTransfer?.types.includes('Files')) return;
    event.preventDefault();
    event.stopPropagation();
    event.dataTransfer.dropEffect = 'copy';
  }

  function handleArtifactDragLeave(event: DragEvent) {
    if (!event.dataTransfer?.types.includes('Files')) return;
    event.preventDefault();
    event.stopPropagation();
    artifactDragDepth = Math.max(0, artifactDragDepth - 1);
  }

  function handleArtifactDrop(event: DragEvent) {
    const files = event.dataTransfer?.files;
    if (!files?.length) return;
    event.preventDefault();
    event.stopPropagation();
    artifactDragDepth = 0;
    onSelectFile(files);
  }
</script>

<div class="modal-backdrop" role="presentation" tabindex="-1" on:click|self={onClose} on:keydown={(event) => event.key === 'Escape' && onClose()}>
  <div class="expiry-dialog artifact-dialog" role="dialog" aria-modal="true" aria-label="Publish artifacts" tabindex="-1" on:click|stopPropagation on:keydown|stopPropagation>
    <div class="dialog-header">
      <div>
        <h2>Publish artifacts</h2>
        <p class="dialog-subtitle">Share rich, revisioned static documents from one stable link.</p>
      </div>
      <button class="mini-btn icon-only" type="button" title="Close" aria-label="Close artifact publisher" disabled={submitting} on:click={onClose}>
        <HugeiconsIcon icon={Cancel01Icon} size={15} />
      </button>
    </div>
    <div class="artifact-tabs" role="tablist">
      <button class:selected={tab === 'publish'} role="tab" aria-selected={tab === 'publish'} on:click={() => (tab = 'publish')}>Publish</button>
      <button class:selected={tab === 'setup'} role="tab" aria-selected={tab === 'setup'} on:click={() => (tab = 'setup')}>AI setup</button>
    </div>
    {#if tab === 'publish'}
      <div class="dialog-body artifact-publish-body">
        <div class="artifact-guidance">
          <strong>HTML, Markdown, or ZIP</strong>
          <span>ZIPs with one page or a root index work automatically. Add <code>webclip.artifact.json</code> when the entry is ambiguous.</span>
        </div>
        <label
          class="artifact-file-picker"
          class:drag-active={artifactDragDepth > 0}
          on:dragenter={handleArtifactDragEnter}
          on:dragover={handleArtifactDragOver}
          on:dragleave={handleArtifactDragLeave}
          on:drop={handleArtifactDrop}
        >
          <input type="file" accept=".html,.htm,.md,.markdown,.zip" on:change={(event) => onSelectFile(event.currentTarget.files)} />
          <HugeiconsIcon icon={Archive03Icon} size={24} />
          <SmartFilename name={file ? file.name : 'Choose an artifact'} />
          <small>{file ? formatBytes(file.size) : 'Single file or static-site ZIP'}</small>
        </label>
        <div class="settings-grid">
          <label class="field">
            <span>Title</span>
            <input maxlength="512" placeholder="Defaults to the filename" bind:value={title} />
          </label>
          <div class="field">
            <span>Expiry</span>
            <div class="artifact-expiry-value">{selectedTTL === 'never' ? 'Never' : selectedTTL}</div>
          </div>
          <label class="field settings-wide">
            <span>Description</span>
            <textarea rows="3" maxlength="16384" placeholder="What does this artifact contain?" bind:value={description}></textarea>
          </label>
        </div>
      </div>
      <div class="dialog-actions artifact-dialog-actions">
        <button class="primary-btn small" disabled={!file || submitting} on:click={onPublish}>
          {#if submitting}<span class="toast-spinner"><Loader size={15} /></span>{/if}
          Publish artifact
        </button>
      </div>
    {:else}
      <div class="dialog-body artifact-setup-body">
        <div class="artifact-guidance">
          <strong>Give your agent the upload skill</strong>
          <span>The skill creates artifacts, uploads revisions, restores history, and returns the stable share link.</span>
        </div>
        <div class="setup-block">
          <span>Install</span>
          <div><code>npx skills add JadenJSJ/webclip</code><button class="mini-btn icon-only" type="button" title="Copy install command" aria-label="Copy install command" on:click={() => onCopy('npx skills add JadenJSJ/webclip')}><HugeiconsIcon icon={CopyIcon} size={15} /></button></div>
        </div>
        <div class="setup-block">
          <span>Project <code>webclip.json</code></span>
          <div><pre>{configSnippet}</pre><button class="mini-btn icon-only" type="button" title="Copy webclip.json" aria-label="Copy webclip.json" on:click={() => onCopy(configSnippet)}><HugeiconsIcon icon={CopyIcon} size={15} /></button></div>
        </div>
        <div class="setup-block">
          <span>Base URL lookup order:</span>
          <ol>
            <li>User-supplied URL</li><li><code>WEBCLIP_BASE_URL</code></li><li>Nearest <code>webclip.json</code></li><li><code>~/.config/webclip/config.json</code></li><li>Ask the user</li>
          </ol>
        </div>
        <div class="artifact-doc-links">
          <a href={appUrl('llms.txt')} target="_blank" rel="noreferrer">llms.txt</a>
          <a href={appUrl('docs/artifact-api.md')} target="_blank" rel="noreferrer">API documentation</a>
          <a href={appUrl('skills/webclip-upload/SKILL.md')} target="_blank" rel="noreferrer">Hosted skill</a>
          <a href="https://github.com/JadenJSJ/webclip" target="_blank" rel="noreferrer">GitHub</a>
        </div>
      </div>
      <div class="dialog-actions"><button class="primary-btn small" on:click={onClose}>Done</button></div>
    {/if}
  </div>
</div>
