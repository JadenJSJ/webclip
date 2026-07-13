<script lang="ts">
  import Eye from '@lucide/svelte/icons/eye';
  import EyeOff from '@lucide/svelte/icons/eye-off';
  import { HugeiconsIcon } from '@hugeicons/svelte';
  import {
    Archive03Icon,
    CopyIcon,
    Download02Icon,
    Edit02Icon,
    File01Icon,
    FileCodeIcon,
    FileRemoveIcon,
    FileScriptIcon,
    HistoryIcon,
    HtmlFile01Icon,
    Image01Icon,
    Link02Icon,
    PlayIcon,
  } from '@hugeicons/core-free-icons';
  import {
    extensionLabel,
    isArtifactMarkdown,
    isAudioClip,
    isImageClip,
    isMarkdownClip,
    isMediaPreviewClip,
    isTextLikeClip,
    isVideoClip,
  } from '../lib/clip';
  import { expiryLabel, expiryProgress, isExpiryUrgent } from '../lib/expiry';
  import { formatBytes, formatDate } from '../lib/format';
  import type { Clip, Settings } from '../lib/types';
  import ActionIcon from './ActionIcon.svelte';
  import SmartFilename from './SmartFilename.svelte';

  export let clip: Clip;
  export let settings: Settings;
  export let previewText: string;
  export let previewTrimmed: boolean;
  export let markdownMode: boolean;
  export let markdownHTML: string;
  export let now: number;
  export let downloadChecked: boolean;
  export let copyChecked: boolean;
  export let linkChecked: boolean;
  export let deleteChecked: boolean;
  export let deleting: boolean;
  export let onBackground: (clip: Clip) => void | Promise<void>;
  export let onOpen: (clip: Clip) => void;
  export let onOpenPreview: (clip: Clip) => void;
  export let onFilePanelClick: (clip: Clip, event: MouseEvent) => void;
  export let onExpiry: (clip: Clip) => void;
  export let onRevise: (clip: Clip) => void;
  export let onHistory: (clip: Clip) => void | Promise<void>;
  export let onDownload: (clip: Clip) => void;
  export let onToggleMarkdown: (clip: Clip) => void | Promise<void>;
  export let onCopy: (clip: Clip) => void | Promise<void>;
  export let onCopyLink: (clip: Clip, link: string) => void | Promise<void>;
  export let onDelete: (clip: Clip) => void | Promise<void>;

  let frameLoaded = false;

  function fitPreview(node: HTMLElement, _key: string) {
    const update = () => {
      const preview = node.querySelector<HTMLElement>('.file-preview, .text-card-content');
      if (!preview) return;
      const others = Array.from(node.children).filter((child) => child !== preview);
      const otherHeight = others.reduce((total, child) => total + (child as HTMLElement).offsetHeight, 0);
      const styles = getComputedStyle(preview);
      const lineHeight = Number.parseFloat(styles.lineHeight) || 18;
      const padding = Number.parseFloat(styles.paddingTop) + Number.parseFloat(styles.paddingBottom);
      const margins = Number.parseFloat(styles.marginTop) + Number.parseFloat(styles.marginBottom);
      const available = node.clientHeight - otherHeight - margins - padding;
      node.style.setProperty('--preview-lines', String(Math.max(8, Math.min(15, Math.floor(available / lineHeight)))));
    };
    const observer = new ResizeObserver(update);
    observer.observe(node);
    const card = node.closest<HTMLElement>('.clip-card');
    if (card) observer.observe(card);
    requestAnimationFrame(update);
    return { update, destroy: () => observer.disconnect() };
  }

  function iconFor(value: Clip) {
    if (value.kind === 'artifact') return Archive03Icon;
    if (value.kind === 'image') return Image01Icon;
    if (value.kind === 'html') return HtmlFile01Icon;
    if (value.kind === 'markdown') return FileScriptIcon;
    if (value.kind === 'text') return FileCodeIcon;
    return File01Icon;
  }

  function imageSource(value: Clip) {
    if (settings.thumbnailMode === 'original') return value.links.content;
    return value.links.thumbnail || value.links.content;
  }

  function handleFrameLoad(frame: HTMLIFrameElement) {
    frameLoaded = true;
    try {
      const frameDocument = frame.contentDocument;
      if (!frameDocument?.head || frameDocument.getElementById('webclip-preview-scrollbars')) return;
      const style = frameDocument.createElement('style');
      style.id = 'webclip-preview-scrollbars';
      style.textContent = 'html,body{overflow:hidden!important;scrollbar-width:none!important}::-webkit-scrollbar{display:none!important}';
      frameDocument.head.append(style);
    } catch {
      // Cross-origin assets can still render when scrollbar styling is unavailable.
    }
  }

  $: canToggleMarkdown = isTextLikeClip(clip) || isMarkdownClip(clip);
</script>

<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
<!-- svelte-ignore a11y_no_noninteractive_element_to_interactive_role -->
<article class:artifact-clip={clip.kind === 'artifact'} class:text-clip={clip.kind === 'text'} class="clip-card overflow-hidden" role="button" tabindex="0" on:click={() => onBackground(clip)} on:keydown={(event) => (event.key === 'Enter' || event.key === ' ') && onBackground(clip)}>
  <div class:artifact-preview-main={isArtifactMarkdown(clip) && Boolean(previewText)} class:file-preview-main={clip.kind !== 'artifact' && clip.kind !== 'text' && Boolean(previewText)} class:preview-main={clip.kind === 'text'} class:image-main={isImageClip(clip) && settings.thumbnailMode !== 'off'} class="clip-main">
    {#if clip.kind === 'text'}
      <div class="text-card-button" title="Copy" use:fitPreview={`${clip.id}:${previewText.length}:${markdownMode}`}>
        {#if markdownMode}<div class="text-card-content markdown-preview">{@html markdownHTML}</div>{:else}<pre class="text-card-content">{previewText}</pre>{/if}
      </div>
    {:else if isImageClip(clip) && settings.thumbnailMode !== 'off'}
      <a class="image-card-content" href={clip.links.content} title={clip.fileName || clip.title} on:click|preventDefault|stopPropagation={() => onOpenPreview(clip)}>
        <img class="max-h-full max-w-full rounded-xl object-contain" loading="lazy" src={imageSource(clip)} alt={clip.title} />
      </a>
    {:else if clip.kind === 'artifact'}
      <a class:artifact-preview-card={isArtifactMarkdown(clip) && Boolean(previewText)} class="artifact-card-content" href={clip.links.viewer || clip.links.content} title={clip.title} use:fitPreview={`${clip.id}:${previewText.length}:${markdownMode}`} on:click|preventDefault|stopPropagation={() => onOpen(clip)}>
        <div class="artifact-heading">
          <h2 class="artifact-title"><SmartFilename name={clip.title} full={settings.showFullNames} /></h2>
          {#if clip.artifact?.description}<p class="artifact-description">{clip.artifact.description}</p>{/if}
        </div>
        {#if clip.artifact?.entryKind === 'html'}
          <div class="artifact-frame-preview" aria-hidden="true">
            <iframe title="" class:loaded={frameLoaded} src={clip.links.content} loading="lazy" tabindex="-1" on:load={(event) => handleFrameLoad(event.currentTarget as HTMLIFrameElement)} scrolling="no" sandbox="allow-forms allow-modals allow-popups allow-presentation allow-same-origin allow-scripts"></iframe>
          </div>
        {:else if isArtifactMarkdown(clip) && previewText}
          {#if markdownMode}<div class:preview-faded={previewTrimmed} class="artifact-text-preview file-preview markdown-preview">{@html markdownHTML}</div>{:else}<pre class:preview-faded={previewTrimmed} class="artifact-text-preview file-preview">{previewText}</pre>{/if}
        {/if}
      </a>
    {:else}
      <a class:has-preview={Boolean(previewText)} class:interactive-file={clip.links.viewer || isMediaPreviewClip(clip) || isTextLikeClip(clip)} class="file-card-panel" href={clip.links.download || clip.links.content} title={clip.fileName || clip.title} on:click|preventDefault|stopPropagation={(event) => onFilePanelClick(clip, event)}>
        <div class="flex items-start justify-between gap-3"><div class="file-glyph"><ActionIcon checked={downloadChecked} icon={iconFor(clip)} size={28} /></div><span class="ext-badge">{extensionLabel(clip)}</span></div>
        <div class="file-detail" use:fitPreview={`${clip.id}:${previewText.length}:${markdownMode}`}>
          <h2 class:previewable={isAudioClip(clip) || isVideoClip(clip)} class="file-title">
            {#if isAudioClip(clip) || isVideoClip(clip)}<HugeiconsIcon icon={PlayIcon} size={15} />{/if}
            <SmartFilename name={clip.fileName || clip.title} full={settings.showFullNames} />
          </h2>
          {#if previewText}
            {#if markdownMode}<div class:preview-faded={previewTrimmed} class="file-preview markdown-preview">{@html markdownHTML}</div>{:else}<pre class:preview-faded={previewTrimmed} class="file-preview">{previewText}</pre>{/if}
          {/if}
          <div class="mt-3 flex flex-wrap gap-2">
            {#if clip.fileSize}<span class="file-pill">{formatBytes(clip.fileSize)}</span>{/if}
            {#if clip.mimeType}<span class="file-pill">{clip.mimeType}</span>{/if}
          </div>
        </div>
      </a>
    {/if}
  </div>
  <div class="clip-actions">
    <div class="mr-auto flex min-w-0 items-center gap-2 text-xs text-slate-500"><span class="truncate">{formatDate(clip.createdAt)}</span></div>
    <button class:urgent={isExpiryUrgent(clip.expiresAt, now)} class="mini-btn expiry-btn" title="Change expiry" style={`--expiry-progress:${expiryProgress(clip.createdAt, clip.expiresAt, now) * 100}%`} on:click|stopPropagation={() => onExpiry(clip)}>
      <span>{expiryLabel(clip.expiresAt, now)}</span><span class="expiry-track"><span class="expiry-fill"></span></span>
    </button>
    {#if clip.kind === 'artifact'}
      <button class="mini-btn icon-only" title="Upload a new revision" aria-label="Upload a new revision" on:click|stopPropagation={() => onRevise(clip)}><HugeiconsIcon icon={Edit02Icon} size={15} /></button>
      <button class="mini-btn icon-only" title="Revision history" aria-label="Revision history" on:click|stopPropagation={() => onHistory(clip)}><HugeiconsIcon icon={HistoryIcon} size={15} /></button>
    {/if}
    <a class="mini-btn icon-only" href={clip.links.download || clip.links.content} title="Download" on:click|stopPropagation={() => onDownload(clip)}><ActionIcon checked={downloadChecked} icon={Download02Icon} /></a>
    {#if canToggleMarkdown}
      <button class:icon-only={isArtifactMarkdown(clip)} class:selected={markdownMode} class="mini-btn" title={markdownMode ? 'Disable Markdown preview' : 'Enable Markdown preview'} aria-label={markdownMode ? 'Disable Markdown preview' : 'Enable Markdown preview'} on:click|stopPropagation={() => onToggleMarkdown(clip)}>
        {#if markdownMode}<EyeOff size={15} />{:else}<Eye size={15} />{/if}{#if !isArtifactMarkdown(clip)} MD{/if}
      </button>
    {/if}
    {#if isTextLikeClip(clip) || isImageClip(clip)}
      <button class="mini-btn" title={isImageClip(clip) ? 'Copy image' : 'Copy'} on:click|stopPropagation={() => onCopy(clip)}><ActionIcon checked={copyChecked} icon={CopyIcon} /> Copy</button>
      {#if isImageClip(clip)}
        <a class="mini-btn" href={clip.links.content} title="Copy link" on:click|preventDefault|stopPropagation={() => onCopyLink(clip, clip.links.content)}><ActionIcon checked={linkChecked} icon={Link02Icon} /> <span class="copy-link-full">Copy link</span><span class="copy-link-compact">Copy</span></a>
      {/if}
    {:else}
      <a class="mini-btn" href={clip.links.viewer || clip.links.content} title="Copy link" on:click|preventDefault|stopPropagation={() => onCopyLink(clip, clip.links.viewer || clip.links.content)}><ActionIcon checked={linkChecked} icon={Link02Icon} /> <span class="copy-link-full">Copy link</span><span class="copy-link-compact">Copy</span></a>
    {/if}
    <button class="mini-btn icon-only danger" title="Delete" disabled={deleting} on:click|stopPropagation={() => onDelete(clip)}><ActionIcon checked={deleteChecked} icon={FileRemoveIcon} /></button>
  </div>
</article>
