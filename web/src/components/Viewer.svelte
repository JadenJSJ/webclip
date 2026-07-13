<script lang="ts">
  import { HugeiconsIcon } from '@hugeicons/svelte';
  import { ArrowLeft01Icon, Download02Icon, HistoryIcon } from '@hugeicons/core-free-icons';
  import SmartFilename from './SmartFilename.svelte';
  import { appUrl } from '../lib/url';
  import type { Clip } from '../lib/types';

  export let clip: Clip | null;
  export let mode: 'loading' | 'error' | 'frame' | 'markdown' | 'artifact-markdown' | 'text';
  export let html = '';
  export let text = '';
  export let srcdoc = '';
  export let src = '';
  export let download = '';
  export let onClose: () => void;
  export let onHistory: (clip: Clip) => void | Promise<void>;

  let loaded = false;
  let loadedSource = '';
  $: {
    const source = src || srcdoc;
    if (source !== loadedSource) {
      loadedSource = source;
      loaded = false;
    }
  }
</script>

<main class="viewer-shell">
  <header class="viewer-header">
    <a class="viewer-back" href={appUrl('')} aria-label="Back to clips" on:click|preventDefault={onClose}>
      <HugeiconsIcon icon={ArrowLeft01Icon} size={17} /> Back
    </a>
    {#if clip}
      <span class="viewer-title"><SmartFilename name={clip.fileName || clip.title} /></span>
      <span class="viewer-header-actions">
        {#if clip.kind === 'artifact'}
          <button class="viewer-download" on:click={() => clip && onHistory(clip)}>
            <HugeiconsIcon icon={HistoryIcon} size={15} /> History
          </button>
        {/if}
        <a class="viewer-download" href={download || clip.links.download}>
          <HugeiconsIcon icon={Download02Icon} size={15} /> Download
        </a>
      </span>
    {:else}
      <span class="viewer-title">Loading...</span>
    {/if}
  </header>
  {#if clip}
    {#if mode === 'loading'}
      <div class="viewer-loading">Loading preview...</div>
    {:else if mode === 'error'}
      <div class="viewer-loading">Unable to load preview</div>
    {:else if mode === 'markdown'}
      <section class="viewer-content"><article class="viewer-paper viewer-markdown markdown-preview">{@html html}</article></section>
    {:else if mode === 'text'}
      <section class="viewer-content"><pre class="viewer-paper viewer-text">{text}</pre></section>
    {:else if mode === 'artifact-markdown'}
      <iframe
        title={clip.title}
        class:loaded
        class="viewer-frame"
        {srcdoc}
        on:load={() => (loaded = true)}
        sandbox="allow-downloads allow-forms allow-modals allow-popups allow-popups-to-escape-sandbox allow-presentation allow-same-origin allow-scripts allow-top-navigation-by-user-activation"
      ></iframe>
    {:else}
      <iframe
        title={clip.title}
        class:loaded
        class="viewer-frame"
        {src}
        on:load={() => (loaded = true)}
        sandbox="allow-downloads allow-forms allow-modals allow-popups allow-popups-to-escape-sandbox allow-presentation allow-same-origin allow-scripts allow-top-navigation-by-user-activation"
      ></iframe>
    {/if}
  {:else}
    <div class="viewer-loading">{mode === 'error' ? 'Unable to load preview' : 'Loading...'}</div>
  {/if}
</main>
