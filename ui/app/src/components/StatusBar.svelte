<script lang="ts">
  import { engine, phaseOf, fmtRate, retryNow } from '../lib/engine.svelte';
  import { t, fmtNumber } from '../lib/i18n.svelte';
  import Icon from './Icon.svelte';

  let { version }: { version: string } = $props();
  const s = $derived(engine.state);
  const phase = $derived(phaseOf(s));
  const node = $derived(s?.nodes.find((n) => n.id === s.active));
  const down = $derived(fmtRate(s?.down ?? 0));
  const up = $derived(fmtRate(s?.up ?? 0));
  const text = $derived(
    {
      connected: t('status.connected'),
      offline: t('status.disconnected'),
      connecting: t('status.connecting'),
      reconnecting: t('status.reconnecting'),
      netDown: t('status.netDown'),
    }[phase],
  );
</script>

<footer class="bar" aria-label="Status">
  {#if !engine.reachable}
    <span class="item danger" role="status">
      <span class="dot"></span>{t('status.engineOffline', { seconds: engine.retryIn })}
    </span>
    <button class="link" onclick={retryNow}>{t('action.retry')}</button>
  {:else}
    <span class="item {phase}" role="status">
      <span class="dot"></span>{text}{#if phase === 'connected' && node}<span class="muted">
          &nbsp;· {node.name}{#if s?.live}&nbsp;· {t('unit.ms', { value: fmtNumber(s.live) })}{/if}
        </span>{/if}
    </span>
    {#if s?.connected}
      <span class="item num muted"><Icon name="down" size={14} />{down.value} {down.unit}</span>
      <span class="item num muted"><Icon name="up" size={14} />{up.value} {up.unit}</span>
    {/if}
  {/if}
  <span class="spacer"></span>
  <span class="item muted num">
    Sharkoxy {version || s?.version || ''}{#if s?.core.version}&nbsp;· sing-box {s.core.version}{/if}
  </span>
</footer>

<style>
  .bar {
    grid-column: 1 / -1;
    display: flex;
    align-items: center;
    gap: var(--space-4);
    height: var(--statusbar-height);
    padding: 0 var(--space-4);
    font-size: var(--text-caption);
    line-height: var(--leading-caption);
    color: var(--color-text);
    border-top: 1px solid var(--color-border);
    background: var(--color-surface);
    white-space: nowrap;
    overflow: hidden;
  }
  .item {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
  }
  .spacer {
    flex: 1;
  }
  .dot {
    width: 8px;
    height: 8px;
    margin-inline-end: var(--space-1);
    border-radius: 50%;
    background: var(--color-text-disabled);
  }
  .connected .dot {
    background: var(--color-success);
  }
  .connecting .dot,
  .reconnecting .dot,
  .netDown .dot {
    background: var(--color-warning);
  }
  .danger {
    color: var(--color-danger);
  }
  .danger .dot {
    background: var(--color-danger);
  }
  .link {
    border: 0;
    background: none;
    padding: 0;
    color: var(--color-accent-text);
    text-decoration: underline;
    cursor: pointer;
  }
  @media (max-width: 720px) {
    .num.muted:not(:last-child) {
      display: none;
    }
  }
</style>
