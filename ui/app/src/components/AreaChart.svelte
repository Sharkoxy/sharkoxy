<script lang="ts">
  // Small hand-drawn SVG chart: filled area for the first series, a line for the second. No library.
  let { a, b, label, height = 120 }: { a: number[]; b: number[]; label: string; height?: number } = $props();

  const W = 600;
  const max = $derived(Math.max(1, ...a, ...b) * 1.15);
  const pts = (s: number[]): string =>
    s
      .map(
        (v, i) =>
          `${((i / Math.max(1, s.length - 1)) * W).toFixed(1)},${(height - (v / max) * height).toFixed(1)}`,
      )
      .join(' ');
  const area = $derived(a.length > 1 ? `0,${height} ${pts(a)} ${W},${height}` : '');
</script>

<svg
  viewBox="0 0 {W} {height}"
  preserveAspectRatio="none"
  role="img"
  aria-label={label}
  style:height="{height}px"
>
  {#each [0.25, 0.5, 0.75] as g (g)}
    <line x1="0" x2={W} y1={height * g} y2={height * g} class="grid" />
  {/each}
  {#if area}
    <polygon points={area} class="area" />
    <polyline points={pts(a)} class="line-a" />
    <polyline points={pts(b)} class="line-b" />
  {/if}
</svg>

<style>
  svg {
    display: block;
    width: 100%;
    overflow: visible;
  }
  .grid {
    stroke: var(--color-border);
    stroke-width: 1;
    vector-effect: non-scaling-stroke;
  }
  .area {
    fill: var(--color-chart-down);
    fill-opacity: 0.16;
  }
  .line-a,
  .line-b {
    fill: none;
    stroke-width: 2;
    vector-effect: non-scaling-stroke;
    stroke-linejoin: round;
  }
  .line-a {
    stroke: var(--color-chart-down);
  }
  .line-b {
    stroke: var(--color-chart-up);
    stroke-dasharray: 4 3;
  }
</style>
