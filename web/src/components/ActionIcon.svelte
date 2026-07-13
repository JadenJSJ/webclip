<script lang="ts">
  import { HugeiconsIcon } from '@hugeicons/svelte';
  import { CheckIcon } from '@hugeicons/core-free-icons';
  import type { IconSvgElement } from '@hugeicons/svelte';

  let {
    checked = false,
    icon,
    size = 15,
  }: {
    checked?: boolean;
    icon: IconSvgElement;
    size?: number;
  } = $props();
</script>

{#if checked}
  <HugeiconsIcon icon={CheckIcon} {size} />
{:else}
  <HugeiconsIcon {icon} {size} />
{/if}
