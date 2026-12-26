<script lang="ts">
  // The 1.9.1 server list: signal bars, ping, IN USE tag; click a server to use it (offline: to connect to it).
  // The first row is the automatic choice. The list scrolls inside its card.
  import { moving } from '../lib/prefs.svelte';
  import type { NodeView } from '../lib/api';
  import { t, fmtNumber } from '../lib/i18n.svelte';
  import { flip } from 'svelte/animate';

  let {
    nodes,
    active,
    connected,
    testing,
    multi,
    pinned,
    busy,
    onpick,
  }: {
    nodes: NodeView[];
    active: string;
    connected: boolean;
    testing: boolean;
    multi: boolean;
    pinned: boolean;
    busy: boolean;
    onpick: (id: string) => void;
  } = $props();

  let query = $state('');
  const reduce = $derived(!moving());
  const rank = (n: NodeView): number => (n.delay > 0 ? n.delay : n.delay === 0 ? 1e6 : 2e6);
  const sorted = $derived(
    [...nodes]
      .filter((n) => !query || `${n.name} ${n.place} ${n.type}`.toLowerCase().includes(query.toLowerCase()))
      .sort((a, b) => (a.id === active ? -1 : b.id === active ? 1 : 0) || rank(a) - rank(b)),
  );
  const cls = (d: number): string => (d < 0 ? 'r' : d <= 0 ? '' : d < 150 ? 'g' : d < 400 ? 'y' : 'r');
  const bars = (d: number): number => (d <= 0 ? 0 : d < 80 ? 5 : d < 150 ? 4 : d < 250 ? 3 : d < 400 ? 2 : 1);
</script>

{#if nodes.length > 8}
  <input
    class="search"
    type="search"
    placeholder={t('list.search')}
    aria-label={t('list.search')}
    bind:value={query}
    spellcheck="false"
  />
{/if}
<ul class="list">
  {#if !query}
    <li>
      <button
        class="node auto"
        class:act={connected && !pinned}
        disabled={busy}
        onclick={() => onpick('auto')}
      >
        <span class="bolt" aria-hidden="true">
          <svg viewBox="0 0 20 20" fill="currentColor"><path d="M11.5 2 4 11.5h5L8 18l8-10h-5.2z" /></svg>
        </span>
        <span class="nm">
          <span class="name">{t('list.auto')}</span>
          <small>{t('list.autoNote')}</small>
        </span>
      </button>
    </li>
  {/if}
  {#each sorted as n (n.id)}
    {@const c = cls(n.delay)}
    {@const isAct = connected && n.id === active}
    <li animate:flip={{ duration: reduce ? 0 : 320 }}>
      <button
        class="node num"
        class:act={isAct}
        disabled={busy}
        title={connected ? undefined : t('map.clickConnect')}
        onclick={() => onpick(n.id)}
        aria-current={isAct ? 'true' : undefined}
      >
        <span class="sig {c}" aria-hidden="true">
          {#each [1, 2, 3, 4, 5] as i (i)}<i class:f={i <= bars(n.delay)}></i>{/each}
        </span>
        <span class="nm">
          <span class="name">
            {n.name}
          </span>
          <small>
            {#if isAct}<span class="tag">{t('list.inUse')}</span>{/if}{n.type.toUpperCase()}{n.place ? ` · ${n.place}` : ''}{n.mbps
              ? ` · ${fmtNumber(n.mbps)} ${t('unit.mbpsLabel')}`
              : ''}{multi && n.src ? ` · ${n.src}` : ''}
          </small>
        </span>
        <span class="ms {c}">
          {n.delay > 0
            ? t('unit.ms', { value: fmtNumber(n.delay) })
            : n.delay < 0
              ? t('list.timeout')
              : connected && testing
                ? '…'
                : '—'}
        </span>
      </button>
    </li>
  {:else}
    <li class="none muted">{t('list.none')}</li>
  {/each}
</ul>

<style>
  .search {
    width: 100%;
    flex: none;
    margin-bottom: var(--space-2);
    padding: 7px 11px;
    border: var(--theme-outline-width, 1px) solid var(--color-border);
    border-radius: var(--theme-radius-control, 8px);
    background: var(--color-surface-sunken);
    color: var(--color-text);
  }
  .list {
    flex: 1;
    min-height: 0;
    margin: 0 -6px 0 0;
    padding: 0 6px 0 0;
    list-style: none;
    overflow: hidden auto;
    overscroll-behavior: contain;
    scrollbar-width: thin;
  }
  .bolt {
    display: grid;
    place-items: center;
    flex: none;
    width: 30px;
    color: var(--color-accent-text, var(--color-accent));
  }
  .bolt svg {
    width: 20px;
    height: 20px;
  }
  li + li {
    border-top: 1px solid var(--color-border);
  }
  .node {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    width: 100%;
    padding: 7px 8px;
    border: 0;
    border-radius: var(--theme-radius-control, 10px);
    background: transparent;
    color: var(--color-text);
    text-align: start;
    cursor: pointer;
    transition:
      background-color var(--duration-fast),
      transform var(--duration-fast);
  }
  .node:disabled {
    cursor: default;
    color: var(--color-text);
  }
  .node:hover:not(:disabled) {
    background: var(--color-surface-hover);
    transform: translateX(3px);
  }
  .node.act {
    background: color-mix(in srgb, var(--color-chart-up) 16%, transparent);
    box-shadow: inset 4px 0 0 var(--color-accent);
  }
  .sig {
    display: flex;
    gap: 2px;
    align-items: flex-end;
    flex: none;
    width: 30px;
    height: 18px;
  }
  .sig i {
    flex: 1;
    background: var(--color-border);
    border-radius: 1px;
  }
  .sig i:nth-child(1) {
    height: 20%;
  }
  .sig i:nth-child(2) {
    height: 40%;
  }
  .sig i:nth-child(3) {
    height: 60%;
  }
  .sig i:nth-child(4) {
    height: 80%;
  }
  .sig i:nth-child(5) {
    height: 100%;
  }
  .sig.g i.f {
    background: var(--color-success);
  }
  .sig.y i.f {
    background: var(--color-warning);
  }
  .sig.r i.f {
    background: var(--color-danger);
  }
  .nm {
    flex: 1;
    min-width: 0;
  }
  .name,
  small {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  small {
    font-size: var(--text-caption);
    color: var(--color-text-muted);
  }
  .ms {
    min-width: 64px;
    text-align: end;
    color: var(--color-text-muted);
  }
  .ms.g {
    color: var(--color-success);
  }
  .ms.y {
    color: var(--color-warning);
  }
  .ms.r {
    color: var(--color-danger);
  }
  .tag {
    display: inline-block;
    margin-inline-end: 8px;
    padding: 2px 6px;
    border-radius: 6px;
    background: var(--color-accent);
    color: var(--color-on-accent);
    font-size: 10px;
    font-weight: 700;
    vertical-align: 2px;
  }
  .none {
    padding: var(--space-4);
    text-align: center;
  }
  :global([data-theme='arcade']) li + li {
    border-top: 2px dashed rgba(131, 118, 156, 0.35);
  }
  :global([data-theme='arcade']) .node {
    border-radius: 0;
  }
  :global([data-theme='arcade']) .node.act {
    background: rgba(41, 173, 255, 0.22);
    box-shadow: inset 4px 0 0 #ffec27;
  }
  :global([data-theme='arcade']) .tag {
    border-radius: 0;
    font:
      8px/1 'Press Start 2P',
      monospace;
    padding: 3px 5px;
  }
  :global([data-theme='arcade']) .sig i {
    background: #2d3566;
    border-radius: 0;
  }
  :global([data-theme='midnight']) .node {
    border-radius: 0;
  }
  :global([data-theme='midnight']) .node.act {
    background: #111;
    box-shadow: inset 2px 0 0 var(--color-success);
  }
  :global([data-theme='tokyo']) .node.act {
    background: linear-gradient(90deg, rgba(255, 43, 214, 0.2), rgba(41, 240, 255, 0.08));
    box-shadow:
      inset 3px 0 0 #ff2bd6,
      0 0 18px rgba(255, 43, 214, 0.18);
  }
  :global([data-theme='tokyo']) .sig.g i.f {
    box-shadow: 0 0 4px var(--color-success);
  }
  :global([data-theme='vigilante']) .node.act {
    background: rgba(255, 200, 0, 0.08);
    box-shadow: inset 3px 0 0 #ffc800;
  }
</style>
