<script lang="ts">
  // One small widget of the Home board. Which ones show, and their order, is the user's choice (prefs.widgets).
  import Card from './Card.svelte';
  import Button from './Button.svelte';
  import Segmented from './Segmented.svelte';
  import Switch from './Switch.svelte';
  import { act, setSetting, fmtBytes } from '../lib/engine.svelte';
  import type { EngineState } from '../lib/api';
  import type { WidgetName } from '../lib/prefs.svelte';
  import { engineText } from '../lib/enginetext';
  import { t, lang, fmtNumber } from '../lib/i18n.svelte';

  let { name, s, i }: { name: WidgetName; s: EngineState; i: number } = $props();

  const CHECKS = ['Google', 'YouTube', 'GitHub', 'ChatGPT', 'Telegram', 'Baidu'];
  const mb = (n: number): string => `${(n / 1048576).toFixed(1)} MB`;

  // recomputed with every poll of the engine (once a second while the window is open)
  const lasted = $derived.by((): string => {
    if (!s.connected || !s.session?.since) return '—';
    const d = Math.max(0, Math.floor(Date.now() / 1000) - s.session.since);
    const p = (n: number): string => String(n).padStart(2, '0');
    return `${Math.floor(d / 3600)}:${p(Math.floor(d / 60) % 60)}:${p(d % 60)}`;
  });
  const country = $derived.by((): string => {
    if (!s.connected || !s.exit?.loc) return '—';
    try {
      return new Intl.DisplayNames([lang()], { type: 'region' }).of(s.exit.loc) ?? s.exit.loc;
    } catch {
      return s.exit.loc; // not a country, e.g. T1 for Tor
    }
  });
  const tor = $derived.by((): string => {
    const v = s.tor;
    if (!s.settings.tor || !v) return t('tor.short');
    if (v.phase === 'download')
      return t('tor.downloading', { done: mb(v.done), total: v.total > 0 ? mb(v.total) : '?' });
    if (v.phase === 'start') return t('tor.starting', { p: v.progress });
    if (v.phase === 'ready') return s.settings.bypass ? t('tor.smartNote') : t('tor.ready');
    return v.error ? engineText(v.error) : t('tor.onConnect');
  });
</script>

<Card class="widget w-{name}" {i}>
  {#if name === 'details'}
    <h2 class="cap">{t('widget.details')}</h2>
    <dl>
      <div>
        <dt>{t('det.exit')}</dt>
        <dd title={country}>{country}</dd>
      </div>
      <div>
        <dt>{t('det.ip')}</dt>
        <dd class="num ip" title={s.exit?.ip}>{(s.connected && s.exit?.ip) || '—'}</dd>
      </div>
      <div>
        <dt>{t('det.time')}</dt>
        <dd class="num">{lasted}</dd>
      </div>
      <div>
        <dt>{t('det.data')}</dt>
        <dd class="num">{s.connected && s.session ? fmtBytes(s.session.down + s.session.up) : '—'}</dd>
      </div>
    </dl>
  {:else if name === 'routing'}
    <h2 class="cap">{t('route.title')}</h2>
    <div class="seg-wrap">
      <Segmented
        label={t('route.title')}
        value={s.settings.bypass ? 'smart' : 'global'}
        options={[
          { value: 'smart', label: t('route.smart') },
          { value: 'global', label: t('route.global') },
        ]}
        onchange={(v) => setSetting({ bypass: v === 'smart' })}
      />
    </div>
    <p class="hint">{s.settings.bypass ? t('route.smartHint') : t('route.globalHint')}</p>
  {:else if name === 'tor'}
    <h2 class="cap">{t('tor.title')}</h2>
    <Switch
      label={t('tor.switch')}
      checked={!!s.settings.tor}
      disabled={!!s.busy}
      onchange={(v) => setSetting({ tor: v })}
    />
    <p class="hint" aria-live="polite" title={t('tor.hint')}>{tor}</p>
  {:else}
    <div class="row-h">
      <h2 class="cap">{t('check.title')}</h2>
      <Button disabled={!s.connected || s.checking} busy={s.checking} onclick={() => act('check')}>
        {s.checking ? t('check.running') : t('check.run')}
      </Button>
    </div>
    <ul>
      {#each CHECKS as site (site)}
        {@const ms = (s.checks ?? []).find((c) => c.name === site)?.ms ?? 0}
        <li>
          <i class:g={ms > 0 && ms < 400} class:y={ms >= 400} class:r={ms < 0}></i>
          <span>{site}</span>
          <em class="num">{s.checking ? '…' : ms > 0 ? fmtNumber(ms) : ms < 0 ? t('check.blocked') : '—'}</em>
        </li>
      {/each}
    </ul>
  {/if}
</Card>

<style>
  :global(.widgets .widget) {
    flex: 1 1 170px;
    min-width: 0;
    padding: 12px 14px;
  }
  :global(.widgets .w-checks),
  :global(.widgets .w-details) {
    flex: 1.5 1 235px;
  }
  .cap {
    margin-bottom: 8px;
    padding-inline-end: 24px;
  }
  .row-h {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 8px;
    margin: -4px 32px 4px 0;
  }
  .row-h .cap {
    margin: 0;
    padding: 0;
  }
  dl {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 5px 14px;
    margin: 0;
  }
  dl div {
    min-width: 0;
  }
  dt {
    color: var(--color-text-muted);
    font-size: 11px;
    line-height: 1.3;
  }
  dd {
    margin: 0;
    overflow: hidden;
    font-size: 13px;
    font-weight: 600;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .ip {
    user-select: text;
  }
  .hint {
    display: -webkit-box;
    margin-top: 6px;
    overflow: hidden;
    color: var(--color-text-muted);
    font-size: 12px;
    line-height: 1.35;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 3;
    line-clamp: 3;
  }
  .seg-wrap :global(.seg) {
    display: flex;
    flex-wrap: nowrap;
  }
  .seg-wrap :global(.seg button) {
    flex: 1;
    min-width: 0;
    padding: 0 6px;
  }
  ul {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 3px 16px;
    margin: 0;
    padding: 0;
    list-style: none;
    font-size: 13px;
  }
  li {
    display: flex;
    align-items: center;
    gap: 7px;
    min-width: 0;
  }
  li i {
    flex: none;
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--color-border-strong);
    transition: background-color 400ms;
  }
  li i.g {
    background: var(--color-success);
  }
  li i.y {
    background: var(--color-warning);
  }
  li i.r {
    background: var(--color-danger);
  }
  li span {
    flex: 1;
  }
  li em {
    color: var(--color-text-muted);
    font-size: 12px;
    font-style: normal;
  }
  :global([data-theme='arcade']) li i {
    border-radius: 0;
  }
  :global([data-theme='arcade']) .seg-wrap :global(.seg) {
    gap: 6px;
    padding: 3px;
    border: 0;
    background: none;
  }
  :global([data-theme='arcade']) .seg-wrap :global(.seg button) {
    border-radius: 0;
    background: #16204a;
    box-shadow: 0 0 0 3px #5f574f;
    font:
      9px 'Press Start 2P',
      monospace;
    text-transform: uppercase;
  }
  :global([data-theme='arcade']) .seg-wrap :global(.seg button[aria-checked='true']) {
    background: #ffec27;
    color: #000;
    box-shadow: 0 0 0 3px #000;
  }
  :global([data-theme='arcade']) .hint,
  :global([data-theme='arcade']) ul,
  :global([data-theme='arcade']) dd {
    font-size: 16px;
    line-height: 1.15;
  }
</style>
