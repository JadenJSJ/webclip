<script lang="ts">
  import { HugeiconsIcon } from '@hugeicons/svelte';
  import { Cancel01Icon, Download02Icon, Link02Icon } from '@hugeicons/core-free-icons';
  import { isAudioClip, isVideoClip } from '../lib/clip';
  import type { Clip } from '../lib/types';
  import ActionIcon from './ActionIcon.svelte';
  import SmartFilename from './SmartFilename.svelte';

  export let clip: Clip;
  export let linkCopied: boolean;
  export let onClose: () => void;
  export let onCopyLink: () => void | Promise<void>;
</script>

<div class="preview-backdrop" role="presentation" tabindex="-1" on:click|self={onClose} on:keydown={(event) => event.key === 'Escape' && onClose()}>
  <div class="preview-dialog" role="dialog" aria-modal="true" aria-label={clip.title} tabindex="-1" on:click|stopPropagation on:keydown|stopPropagation>
    <div class="preview-bar">
      <span class="preview-filename"><SmartFilename name={clip.fileName || clip.title} /></span>
      <div class="preview-actions">
        <a class="mini-btn preview-action" href={clip.links.download} title="Download" aria-label="Download">
          <HugeiconsIcon icon={Download02Icon} size={15} /> <span class="preview-action-label">Download</span>
        </a>
        <a class="mini-btn preview-action" href={clip.links.content} title="Copy link" aria-label="Copy link" on:click|preventDefault={onCopyLink}>
          <ActionIcon checked={linkCopied} icon={Link02Icon} /> <span class="preview-action-label">Copy link</span>
        </a>
        <button class="mini-btn icon-only danger" type="button" title="Close" aria-label="Close preview" on:click={onClose}>
          <HugeiconsIcon icon={Cancel01Icon} size={15} />
        </button>
      </div>
    </div>
    <div class="preview-stage">
      {#if isVideoClip(clip)}
        <!-- svelte-ignore a11y_media_has_caption -->
        <video src={clip.links.content} controls autoplay playsinline></video>
      {:else if isAudioClip(clip)}
        <audio src={clip.links.content} controls autoplay></audio>
      {:else}
        <img src={clip.links.content} alt={clip.title} />
      {/if}
    </div>
  </div>
</div>
