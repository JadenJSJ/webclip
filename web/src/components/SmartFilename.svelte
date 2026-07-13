<script context="module" lang="ts">
  let sharedMeasurementContext: CanvasRenderingContext2D | null = null;

  function measurementContext() {
    if (!sharedMeasurementContext) sharedMeasurementContext = document.createElement('canvas').getContext('2d');
    return sharedMeasurementContext;
  }
</script>

<script lang="ts">
  import { onDestroy, onMount } from 'svelte';

  export let name: string;
  export let full = false;
  export let className = '';

  let element: HTMLSpanElement;
  let displayName = name;
  let observer: ResizeObserver | null = null;
  let updateFrame = 0;

  $: {
    name;
    full;
    scheduleUpdate();
  }

  onMount(() => {
    observer = new ResizeObserver(scheduleUpdate);
    observer.observe(element);
    void document.fonts?.ready.then(scheduleUpdate);
    scheduleUpdate();
  });

  onDestroy(() => {
    observer?.disconnect();
    if (updateFrame) cancelAnimationFrame(updateFrame);
  });

  function scheduleUpdate() {
    if (typeof requestAnimationFrame === 'undefined') return;
    if (updateFrame) cancelAnimationFrame(updateFrame);
    updateFrame = requestAnimationFrame(() => {
      updateFrame = 0;
      updateDisplayName();
    });
  }

  function updateDisplayName() {
    if (full || !element) {
      displayName = name;
      return;
    }
    const available = element.clientWidth;
    if (available <= 0) {
      displayName = name;
      return;
    }

    const style = getComputedStyle(element);
    const context = measurementContext();
    if (!context) {
      displayName = name;
      return;
    }
    context.font = style.font;
    const letterSpacing = Number.parseFloat(style.letterSpacing) || 0;
    const measure = (value: string) => context.measureText(value).width + Math.max(0, value.length - 1) * letterSpacing;
    if (measure(name) <= available) {
      displayName = name;
      return;
    }

    const ellipsis = '…';
    const ellipsisWidth = measure(ellipsis);
    const minimumHeadWidth = Math.min(available * 0.3, measure(name.slice(0, 10)));
    const tailBudget = Math.max(0, Math.min(available * 0.48, available - ellipsisWidth - minimumHeadWidth));
    let tailStart = name.length;
    while (tailStart > 0 && measure(name.slice(tailStart - 1)) <= tailBudget) tailStart -= 1;
    tailStart = moveToUsefulBoundary(name, tailStart);
    let tail = name.slice(tailStart).replace(/^\s+/, '');

    const headBudget = Math.max(0, available - ellipsisWidth - measure(tail));
    let low = 0;
    let high = Math.max(0, tailStart);
    while (low < high) {
      const middle = Math.ceil((low + high) / 2);
      if (measure(name.slice(0, middle).trimEnd()) <= headBudget) low = middle;
      else high = middle - 1;
    }
    const head = name.slice(0, low).trimEnd();

    if (!head) {
      while (tail.length > 1 && measure(ellipsis + tail) > available) tail = tail.slice(1);
      displayName = ellipsis + tail;
      return;
    }
    displayName = `${head}${ellipsis}${tail}`;
  }

  function moveToUsefulBoundary(value: string, start: number) {
    if (start <= 0 || start >= value.length) return start;
    const nearby = value.slice(start, Math.min(value.length, start + 10));
    const offset = nearby.search(/[\s._-]/);
    if (offset < 0 || start + offset >= value.length - 7) return start;
    const boundary = value[start + offset];
    return start + offset + (/\s|\./.test(boundary) ? 1 : 0);
  }
</script>

<span bind:this={element} class:full class="smart-filename {className}" title={name} aria-label={name}>{displayName}</span>

<style>
  .smart-filename {
    display: block;
    width: 100%;
    min-width: 0;
    max-width: 100%;
    overflow: hidden;
    text-overflow: clip;
    white-space: nowrap;
  }
  .smart-filename.full {
    overflow: visible;
    white-space: normal;
    overflow-wrap: anywhere;
  }
</style>
