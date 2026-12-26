<script lang="ts">
  // The old hero speed graph: download as a filled line, upload as a line, ping as a faint dotted line.
  import type { HistPoint } from '../lib/api';
  import { fmtRate } from '../lib/engine.svelte';
  import { t } from '../lib/i18n.svelte';

  let { hist, height = 44 }: { hist: HistPoint[]; height?: number } = $props();
  const W = 340;
  const pts = $derived(hist.slice(-90));
  const max = $derived(Math.max(1, ...pts.map((p) => Math.max(p.d, p.u))) * 1.1);
  const pmax = $derived(Math.max(1, ...pts.map((p) => p.p)) * 1.25);
  const line = (vals: number[], m: number): string =>
    vals
      .map(
        (v, i) =>
          `${((i / Math.max(1, vals.length - 1)) * W).toFixed(1)},${(height - (v / m) * height).toFixed(1)}`,
      )
      .join(' ');
  const down = $derived(
    line(
      pts.map((p) => p.d),
      max,
    ),
  );
  const up = $derived(
    line(
      pts.map((p) => p.u),
      max,
    ),
  );
  const ping = $derived(
    line(
      pts.map((p) => p.p),
      pmax,
    ),
  );
  const live = $derived(pts.filter((p) => p.p > 0));
  const avg = $derived(live.length ? Math.round(live.reduce((s, p) => s + p.p, 0) / live.length) : 0);
  const peak = $derived(fmtRate(Math.max(0, ...pts.map((p) => p.d))));
</script>

{#if pts.length > 1}
  <div class="spark">
    <svg viewBox="0 0 {W} {height}" preserveAspectRatio="none" style:height="{height}px" aria-hidden="true">
      <polygon class="fill" points="0,{height} {down} {W},{height}" />
      <polyline class="ping" points={ping} />
      <polyline class="up" points={up} />
      <polyline class="down" points={down} />
    </svg>
    <div class="labels num">
      <span>{t('chart.last')}</span>
      {#if avg}<span>{t('chart.avg', { ms: avg })}</span>{/if}
      <span>{t('chart.peak', { rate: `${peak.value} ${peak.unit}` })}</span>
    </div>
  </div>
{/if}

<style>
  .spark {
    width: 100%;
    max-width: 340px;
    margin: var(--space-3) auto 0;
  }
  svg {
    display: block;
    width: 100%;
  }
  polyline {
    fill: none;
    stroke-width: 2;
    vector-effect: non-scaling-stroke;
    stroke-linejoin: round;
  }
  .fill {
    fill: var(--color-success);
    opacity: 0.15;
  }
  .down {
    stroke: var(--color-success);
  }
  .up {
    stroke: var(--color-chart-up);
  }
  .ping {
    stroke: var(--color-warning);
    stroke-width: 1.5;
    stroke-dasharray: 2 3;
    opacity: 0.7;
  }
  .labels {
    display: flex;
    justify-content: space-between;
    gap: var(--space-2);
    margin-top: 2px;
    font-size: var(--text-caption);
    color: var(--color-text-muted);
    white-space: nowrap;
    flex-wrap: wrap;
  }
  :global([data-theme='arcade']) polyline {
    stroke-linejoin: miter;
    shape-rendering: crispEdges;
  }
  :global([data-theme='tokyo']) .down {
    filter: drop-shadow(0 0 3px var(--color-success));
  }
  :global([data-theme='tokyo']) .up {
    filter: drop-shadow(0 0 3px var(--color-chart-up));
  }
</style>
