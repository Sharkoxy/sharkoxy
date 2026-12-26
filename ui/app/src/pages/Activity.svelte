<script lang="ts">
  // Live speed graph, the notification center (each event with its shark scene) and diagnostics.
  import Card from '../components/Card.svelte';
  import Button from '../components/Button.svelte';
  import AreaChart from '../components/AreaChart.svelte';
  import Scene, { type SceneName } from '../components/Scene.svelte';
  import { engine, act, fmtRate } from '../lib/engine.svelte';
  import { api } from '../lib/api';
  import { engineText } from '../lib/enginetext';
  import { t } from '../lib/i18n.svelte';

  const s = $derived(engine.state);
  const hist = $derived((s?.hist ?? []).slice(-90));
  const down = $derived(fmtRate(s?.down ?? 0));
  const up = $derived(fmtRate(s?.up ?? 0));
  const events = $derived(s?.events ?? []);
  const KIND: Record<string, SceneName> = {
    error: 'knight',
    warn: 'look',
    ok: 'idle',
    info: 'idle',
    switch: 'switch',
  };

  let diag = $state('');
  let diagBusy = $state(false);
  let copied = $state(false);

  // the bell badge counts events after this
  $effect(() => {
    if (s) localStorage.setItem('sharkoxy.ntfSeen', String(s.evSeq));
  });

  function ago(sec: number): string {
    const d = Math.max(0, Math.floor(Date.now() / 1000) - sec);
    if (d < 60) return t('ago.now');
    if (d < 3600) return t('ago.min', { n: Math.floor(d / 60) });
    if (d < 86400) return t('ago.hour', { n: Math.floor(d / 3600) });
    return t('ago.day', { n: Math.floor(d / 86400) });
  }
  function title(e: { title: string }): string {
    return e.title.startsWith('Switched to ')
      ? t('toast.switched', { name: e.title.slice(12) })
      : engineText(e.title);
  }
  async function runDiag(): Promise<void> {
    diagBusy = true;
    try {
      diag = (await api.post<{ text: string }>('diag', {})).text;
    } catch (e) {
      diag = e instanceof Error ? e.message : String(e);
    } finally {
      diagBusy = false;
    }
  }
  async function copy(): Promise<void> {
    try {
      await navigator.clipboard.writeText(diag);
      copied = true;
      setTimeout(() => (copied = false), 1500);
    } catch {
      /* the text stays selectable in the box */
    }
  }
</script>

<h1 class="text-title rise" style:--i={0}>{t('nav.activity')}</h1>

<Card i={1}>
  <div class="row-h">
    <h2 class="cap">{t('act.graph')}</h2>
    {#if s?.connected}
      <div class="rates num">
        <span><i class="sw down"></i>↓ <b>{down.value}</b> {down.unit}</span>
        <span><i class="sw up"></i>↑ <b>{up.value}</b> {up.unit}</span>
        {#if s.live > 0}<span>{t('chip.ping', { ms: s.live })}</span>{/if}
      </div>
    {/if}
  </div>
  {#if s?.connected && hist.length > 1}
    <AreaChart
      a={hist.map((p) => p.d)}
      b={hist.map((p) => p.u)}
      height={150}
      label="{t('act.graph')}: ↓ {down.value} {down.unit}, ↑ {up.value} {up.unit}"
    />
  {:else}
    <p class="muted empty">{t('act.offline')}</p>
  {/if}
</Card>

<Card i={2}>
  <div class="row-h">
    <h2 class="cap">{t('act.events')}</h2>
    {#if events.length}<Button onclick={() => act('events/clear')}>{t('btn.clear')}</Button>{/if}
  </div>
  {#if events.length}
    <ul class="events">
      {#each events as e, i (e.seq)}
        <li class="ev {e.kind}" style:--i={Math.min(i, 8)}>
          <Scene name={KIND[e.kind] ?? 'idle'} width={66} height={e.kind === 'switch' ? 21 : 37} />
          <div class="txt">
            <b>{title(e)}</b>{#if e.text}<span>{engineText(e.text)}</span>{/if}
          </div>
          <time class="muted">{ago(e.t)}</time>
        </li>
      {/each}
    </ul>
  {:else}
    <div class="none">
      <Scene name="idle" width={180} height={100} />
      <p class="muted">{t('act.empty')}</p>
    </div>
  {/if}
</Card>

<Card i={3}>
  <div class="row-h">
    <div>
      <h2 class="cap">{t('act.diag')}</h2>
      <p class="muted small">{t('act.diagHint')}</p>
    </div>
    <Button busy={diagBusy} disabled={diagBusy} onclick={runDiag}>{t('act.diag')}</Button>
  </div>
  {#if diag}
    <textarea class="diag" readonly aria-label={t('act.diag')}>{diag}</textarea>
    <div class="right"><Button onclick={copy}>{copied ? t('btn.copied') : t('btn.copy')}</Button></div>
  {/if}
</Card>

<style>
  h1 {
    margin-bottom: 20px;
  }
  :global(.page-view) > :global(.card) + :global(.card) {
    margin-top: 16px;
  }
  .row-h {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 12px;
    margin-bottom: 12px;
  }
  .rates {
    display: flex;
    flex-wrap: wrap;
    gap: 18px;
    color: var(--color-text-muted);
  }
  .rates b {
    color: var(--color-text);
  }
  .sw {
    display: inline-block;
    width: 12px;
    height: 3px;
    margin-inline-end: 6px;
    vertical-align: middle;
    border-radius: 2px;
  }
  .sw.down {
    background: var(--color-chart-down);
  }
  .sw.up {
    background: var(--color-chart-up);
  }
  .empty {
    padding: 30px 0;
    text-align: center;
  }
  .events {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .ev {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 0;
    border-bottom: 1px solid var(--color-border);
    animation: sx-rise 420ms var(--ease-decelerate) both;
    animation-delay: calc(var(--i) * 50ms);
  }
  .ev:last-child {
    border: 0;
  }
  .txt {
    flex: 1;
    min-width: 0;
  }
  .txt b,
  .txt span {
    display: block;
    word-break: break-word;
  }
  .txt span {
    font-size: 12px;
    color: var(--color-text-muted);
  }
  .ev.error b {
    color: var(--color-danger);
  }
  .ev.warn b {
    color: var(--color-warning);
  }
  .ev.ok b {
    color: var(--color-success);
  }
  time {
    align-self: flex-start;
    font-size: 11px;
    white-space: nowrap;
  }
  .none {
    display: grid;
    justify-items: center;
    gap: 8px;
    padding-bottom: 10px;
  }
  .small {
    font-size: var(--text-caption);
  }
  .diag {
    width: 100%;
    height: 200px;
    padding: 10px;
    border: 1px solid var(--color-border);
    border-radius: var(--theme-radius-control, 8px);
    background: var(--color-surface-sunken);
    color: var(--color-text);
    font: 11px/1.4 var(--font-mono);
    resize: vertical;
    user-select: text;
  }
  .right {
    display: flex;
    justify-content: flex-end;
    margin-top: 8px;
  }
  @media (prefers-reduced-motion: reduce) {
    .ev {
      animation: none;
    }
  }
</style>
