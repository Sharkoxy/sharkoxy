<script lang="ts">
  // Home is a board that fills the window without scrolling: the connect strip (power, status, live speed, the
  // shark) on top, the big world map beside the server list, and a row of small widgets below that the user
  // can choose and reorder (kept in ui-prefs.json). A small window stacks everything and scrolls.
  // Everything shown comes from the engine's real state.
  import Card from '../components/Card.svelte';
  import Banner from '../components/Banner.svelte';
  import Button from '../components/Button.svelte';
  import Icon from '../components/Icon.svelte';
  import Mascot from '../components/Mascot.svelte';
  import Scene, { type SceneName } from '../components/Scene.svelte';
  import Dialog from '../components/Dialog.svelte';
  import Widget from '../components/Widget.svelte';
  import Spark from '../components/Spark.svelte';
  import WorldMap from '../components/WorldMap.svelte';
  import ServerList from '../components/ServerList.svelte';
  import { engine, phaseOf, toggleConnection, fmtRate, act, type Phase } from '../lib/engine.svelte';
  import { moodOf } from '../lib/mood';
  import { engineText } from '../lib/enginetext';
  import { t, tn } from '../lib/i18n.svelte';
  import { go } from '../lib/nav.svelte';
  import { theme } from '../lib/theme.svelte';
  import { reacting, prefs, setWidgets, WIDGETS, type WidgetName } from '../lib/prefs.svelte';

  const s = $derived(engine.state);
  const phase = $derived(phaseOf(s));
  const node = $derived(s?.nodes.find((n) => n.id === s.active));
  const busy = $derived(phase === 'connecting' || phase === 'reconnecting');
  const coreOk = $derived(!!s?.core.installed);
  const hasNodes = $derived(!!s && s.nodes.length > 0);
  const down = $derived(fmtRate(s?.down ?? 0));
  const up = $derived(fmtRate(s?.up ?? 0));
  const err = $derived(engine.actionError || s?.error || s?.core.error || '');

  const status = $derived(
    !engine.reachable
      ? t('dash.noSignal')
      : busy
        ? t('dash.loading')
        : s?.connected
          ? t('dash.online')
          : t('dash.offline'),
  );
  const sub = $derived.by(() => {
    if (!s) return '';
    if (busy) return node ? t('home.step.connecting', { server: node.name }) : t('dash.checking');
    if (s.connected) return node?.name ?? (s.testing ? t('dash.finding') : '');
    if (!coreOk) return t('dash.setup');
    if (!hasNodes) return t('dash.addSub');
    return t('dash.press');
  });

  // the little scene under the hero says what Sharkoxy is doing
  const scene = $derived.by((): SceneName | null => {
    if (!s || s.settings.noAnim || !reacting()) return null;
    if (err) return 'knight';
    if (s.core.downloading || (!coreOk && s.core.total > 0)) return 'build';
    if (s.update.ready) return 'parcel';
    if (s.connected) return null;
    if (!hasNodes) return 'paste';
    return 'idle';
  });

  // a short celebration when a connection you asked for comes up
  let asked = false;
  let celebrating = $state(false);
  let prev: Phase = 'offline';
  $effect(() => {
    const p = phase;
    const was = prev;
    prev = p;
    if (p !== 'connected' || was === 'connected' || !asked || !reacting()) return;
    asked = false;
    celebrating = true;
    const id = setTimeout(() => (celebrating = false), 2200);
    return () => {
      clearTimeout(id);
      celebrating = false;
    };
  });
  const mood = $derived(celebrating ? 'celebrate' : moodOf(phase, engine.reachable, !!err));

  function press(): void {
    asked = !(s?.connected || busy);
    void toggleConnection();
  }
  const pct = $derived(s && s.core.total > 0 ? Math.min(100, (s.core.done / s.core.total) * 100) : 0);

  // ---- choosing the small widgets ----
  let arranging = $state(false);
  const hidden = $derived(WIDGETS.filter((w) => !prefs.widgets.includes(w)));
  const wname = (w: WidgetName): string => t(`widget.${w}`);
  function toggleWidget(w: WidgetName): void {
    setWidgets(prefs.widgets.includes(w) ? prefs.widgets.filter((x) => x !== w) : [...prefs.widgets, w]);
  }
  function moveWidget(w: WidgetName, by: number): void {
    const l = [...prefs.widgets];
    const i = l.indexOf(w);
    l.splice(i, 1);
    l.splice(i + by, 0, w);
    setWidgets(l);
  }
  const mb = (n: number): string => `${(n / 1048576).toFixed(1)} MB`;
</script>

<h1 class="sr-only">{t('home.title')}</h1>

<div class="board">
  <Card class="hero" i={0}>
    <button
      class="power"
      class:on={s?.connected && !busy}
      class:busy={busy || engine.pending}
      aria-pressed={!!s?.connected || busy}
      aria-label={s?.connected || busy ? t('action.disconnect') : t('action.connect')}
      title={s?.connected || busy ? t('action.disconnect') : t('action.connect')}
      disabled={!s || !coreOk || !hasNodes || s.busy === 'updating'}
      onclick={press}
    >
      {#if theme.look === 'arcade'}
        <svg viewBox="0 0 11 11" fill="currentColor" shape-rendering="crispEdges" aria-hidden="true">
          <path
            d="M5 0h1v5H5zM2 2h1v1H2zM8 2h1v1H8zM1 3h1v1H1zM9 3h1v1H9zM0 4h1v3H0zM10 4h1v3h-1zM1 7h1v1H1zM9 7h1v1H9zM2 8h1v1H2zM8 8h1v1H8zM3 9h1v1H3zM7 9h1v1H7zM4 10h3v1H4z"
          />
        </svg>
      {:else}
        <Icon name="power" />
      {/if}
      <span class="ring" aria-hidden="true"></span>
    </button>
    <div aria-live="polite" class="words">
      <p class="status" class:good={s?.connected && !busy}>{status}</p>
      <p class="sub" title={sub}>{sub}</p>
      {#if s?.connected && !busy}
        <ul class="chips">
          {#if node && node.delay > 0}<li class="chip good num">{t('chip.ping', { ms: node.delay })}</li>{/if}
          {#if s.netDown}
            <li class="chip warn"><i class="pulse"></i>{t('chip.noNet')}</li>
          {:else if s.pinned}
            <li class="chip warn">
              {t('chip.pinned')}
              <button onclick={() => act('select', { id: 'auto' })}>{t('chip.goAuto')}</button>
            </li>
          {:else}
            <li class="chip good">{t('chip.auto')}</li>
          {/if}
        </ul>
      {/if}
    </div>
    <div class="meter">
      {#if s?.connected}
        <div class="speed num">
          <span class="dn"><small>{t('home.download')}</small><b>{down.value}</b> {down.unit}</span>
          <span class="upl"><small>{t('home.upload')}</small><b>{up.value}</b> {up.unit}</span>
        </div>
        <Spark hist={s.hist ?? []} height={40} />
      {:else if scene}
        <div class="slot"><Scene name={scene} width={180} height={100} /></div>
      {/if}
    </div>
    <div class="peek" aria-hidden="true"><Mascot {mood} size={104} /></div>
  </Card>

  <div class="notes">
    {#if s?.blocked}
      <Banner tone="warning">
        {t('home.blocked')}
        {#snippet action()}<Button onclick={() => act('disconnect')}>{t('home.unblock')}</Button>{/snippet}
      </Banner>
    {/if}
    {#if s && !coreOk}
      <div class="rise" style:--i={1}>
        <Banner tone="warning">
          {#if s.core.downloading}
            {t('core.downloading', {
              done: s.core.total > 0 ? `${mb(s.core.done)} / ${mb(s.core.total)}` : mb(s.core.done),
            })}
            <span class="bar2"><i style:width="{pct}%"></i></span>
          {:else}
            {t('core.need')}<br /><small class="muted">{t('core.manual', { dir: s.core.dir })}</small>
          {/if}
          {#snippet action()}
            {#if !s.core.downloading}
              <Button variant="primary" onclick={() => act('core/install')}>{t('core.download')}</Button>
              <Button onclick={() => act('core/folder')}>{t('core.folder')}</Button>
            {/if}
          {/snippet}
        </Banner>
      </div>
    {/if}
    {#if s?.update.ready}
      <div class="rise" style:--i={1}>
        <Banner tone="warning">
          {t('update.ready', { v: s.update.available })}
          {#if s.update.notes}<br /><small class="muted">{s.update.notes}</small>{/if}
          {#snippet action()}<Button variant="primary" onclick={() => act('update/apply')}>
              {t('update.apply')}
            </Button>{/snippet}
        </Banner>
      </div>
    {/if}
    {#if err}
      <div class="rise" style:--i={1}><Banner>{engineText(err)}</Banner></div>
    {/if}
  </div>

  <Card class="mapcard" i={1}>
    <WorldMap
      nodes={s?.nodes ?? []}
      active={s?.active ?? ''}
      connected={!!s?.connected}
      onpick={(id) => !s?.busy && act('select', { id })}
    />
  </Card>

  <Card class="listcard" i={2}>
    {#if s && hasNodes}
      <div class="row-h head">
        <h2 class="cap">{tn('home.servers', s.nodes.length)}</h2>
        <Button disabled={!s.connected || s.testing} busy={s.testing} onclick={() => act('test')}>
          {t('list.retest')}
        </Button>
      </div>
      <ServerList
        nodes={s.nodes}
        active={s.active}
        connected={s.connected}
        testing={s.testing}
        multi={(s.profiles ?? []).length > 1}
        pinned={s.pinned}
        busy={!!s.busy}
        onpick={(id) => act('select', { id })}
      />
    {:else if s}
      <div class="none">
        <h2>{t('home.noServerTitle')}</h2>
        <p class="hint">{t('home.noServer')}</p>
        <Button variant="primary" onclick={() => go('profiles')}>{t('prof.add')}</Button>
      </div>
    {/if}
  </Card>

  {#if s}
    <section class="widgets" aria-label={t('widget.title')}>
      {#each prefs.widgets as w, i (w)}
        <Widget name={w} {s} i={i + 3} />
      {/each}
      <button
        class="arrange"
        onclick={() => (arranging = true)}
        title={t('widget.title')}
        aria-label={t('widget.title')}
      >
        <Icon name="settings" size={16} />
      </button>
    </section>
  {/if}
</div>

<Dialog open={arranging} title={t('widget.title')} onclose={() => (arranging = false)}>
  <p class="hint">{t('widget.hint')}</p>
  <ul class="arr">
    {#each [...prefs.widgets, ...hidden] as w (w)}
      {@const at = prefs.widgets.indexOf(w)}
      <li>
        <label><input type="checkbox" checked={at >= 0} onchange={() => toggleWidget(w)} /> {wname(w)}</label>
        <Button
          disabled={at < 1}
          aria-label={t('widget.up', { name: wname(w) })}
          onclick={() => moveWidget(w, -1)}
        >
          ↑
        </Button>
        <Button
          disabled={at < 0 || at === prefs.widgets.length - 1}
          aria-label={t('widget.down', { name: wname(w) })}
          onclick={() => moveWidget(w, 1)}
        >
          ↓
        </Button>
      </li>
    {/each}
  </ul>
  {#snippet actions()}
    <Button variant="primary" onclick={() => (arranging = false)}>{t('btn.done')}</Button>
  {/snippet}
</Dialog>

<style>
  .board {
    container: board / inline-size;
    display: grid;
    flex: 1;
    min-width: 0;
    grid-template-columns: minmax(0, 1fr) clamp(270px, 31%, 380px);
    grid-template-rows: auto auto minmax(280px, 1fr) auto;
    grid-template-areas:
      'hero hero'
      'notes notes'
      'map list'
      'widgets widgets';
    gap: var(--gap);
    --gap: 14px;
  }
  .board :global(.hero) {
    grid-area: hero;
    display: flex;
    align-items: center;
    gap: 22px;
    min-height: 138px;
    padding: 14px 24px 14px 28px;
  }
  .notes {
    grid-area: notes;
    display: grid;
    gap: 10px;
  }
  .notes:not(:has(*)) {
    margin-bottom: calc(-1 * var(--gap)); /* an empty row takes no room */
  }
  .board :global(.mapcard) {
    grid-area: map;
    padding: 8px;
  }
  .board :global(.listcard) {
    grid-area: list;
    display: flex;
    flex-direction: column;
    min-height: 0;
    padding: 14px;
    /* the list decides nothing about the row's height: it scrolls inside */
    contain: size;
  }
  .none {
    display: grid;
    gap: 10px;
    justify-items: center;
    margin: auto;
    text-align: center;
  }
  .none h2 {
    font-size: 16px;
  }
  .widgets {
    grid-area: widgets;
    position: relative;
    display: flex;
    flex-wrap: wrap;
    gap: var(--gap);
    min-height: 28px;
  }
  .arrange {
    position: absolute;
    right: 6px;
    top: 6px;
    z-index: 2;
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    border: 0;
    border-radius: var(--theme-radius-control, 8px);
    background: var(--color-surface-raised);
    color: var(--color-text-muted);
    cursor: pointer;
  }
  .arrange:hover {
    background: var(--color-surface-hover);
    color: var(--color-text);
  }
  .arr {
    margin: 12px 0 0;
    padding: 0;
    list-style: none;
  }
  .arr li {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 0;
  }
  .arr label {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 10px;
    cursor: pointer;
  }
  .arr input {
    width: 16px;
    height: 16px;
    accent-color: var(--color-accent);
  }
  /* the shark stands on the strip's bottom edge: its lowest art pixel ends 8 px above the image's end */
  .peek {
    flex: none;
    align-self: flex-end;
    margin: 0 0 -22px auto;
    transform-origin: 50% 90%; /* rocks on its feet */
    animation: peek 6s ease-in-out infinite;
    pointer-events: none;
  }
  @keyframes peek {
    0%,
    100% {
      transform: translateY(0) rotate(0);
    }
    50% {
      transform: translateY(-4px) rotate(-3deg);
    }
  }

  .power {
    position: relative;
    display: grid;
    place-items: center;
    flex: none;
    width: 92px;
    height: 92px;
    border: 0;
    border-radius: var(--power-radius, 50%);
    background: var(--power-off-bg);
    color: var(--power-off-fg);
    box-shadow: var(--power-ring);
    cursor: pointer;
    transition:
      transform var(--duration-fast) var(--ease-standard),
      filter var(--duration-fast),
      background-color 400ms,
      color 400ms,
      box-shadow 400ms;
  }
  .power :global(svg) {
    width: 42px;
    height: 42px;
    position: relative;
    z-index: 1;
  }
  .power:hover:not(:disabled) {
    filter: brightness(1.1);
    transform: translateY(-2px);
  }
  .power:active:not(:disabled) {
    transform: scale(0.95);
  }
  .power.on {
    background: var(--power-on-bg);
    color: var(--power-on-fg);
    box-shadow: var(--power-ring), var(--power-glow);
    animation: beat 2.8s ease-in-out infinite;
  }
  .power.busy {
    background: var(--power-busy-bg);
    color: var(--power-busy-fg);
  }
  .power:disabled {
    opacity: 0.5;
    cursor: default;
  }
  .power:focus-visible {
    outline: 3px solid var(--color-focus);
    outline-offset: 5px;
  }
  /* a ring that spins while connecting and sends out a ripple once connected */
  .ring {
    position: absolute;
    inset: -8px;
    border-radius: inherit;
    border: 3px solid transparent;
    pointer-events: none;
  }
  .busy .ring {
    border-top-color: currentColor;
    border-right-color: currentColor;
    animation: spin 0.9s linear infinite;
  }
  .on .ring {
    border-color: var(--power-on-bg);
    animation: ripple 2.8s ease-out infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
  @keyframes ripple {
    0% {
      transform: scale(0.92);
      opacity: 0.7;
    }
    60%,
    100% {
      transform: scale(1.35);
      opacity: 0;
    }
  }
  @keyframes beat {
    0%,
    100% {
      transform: scale(1);
    }
    8% {
      transform: scale(1.03);
    }
    16% {
      transform: scale(1);
    }
  }

  .words {
    display: grid;
    flex: 0 1 230px;
    gap: 2px;
    min-width: 150px;
  }
  .status {
    font-family: var(--status-font, var(--font-display));
    font-size: var(--status-size, 24px);
    font-weight: var(--status-weight, 650);
    letter-spacing: var(--status-tracking, -0.02em);
    text-transform: var(--status-case, none);
    text-shadow: var(--status-shadow, none);
  }
  .status.good {
    color: var(--color-success);
  }
  .sub {
    display: -webkit-box;
    overflow: hidden;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    color: var(--color-text-muted);
    font-size: 15px;
    min-height: 1.4em;
  }
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin: 6px 0 0;
    padding: 0;
    list-style: none;
  }
  .chip {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 5px 11px;
    border-radius: var(--theme-radius-control, 999px);
    background: var(--color-surface-sunken);
    color: var(--color-text-muted);
    font-size: 12px;
    font-weight: 600;
    animation: chip 360ms var(--ease-decelerate) both;
  }
  .chip.good {
    color: var(--color-success);
    background: var(--color-success-surface);
  }
  .chip.warn {
    color: var(--color-warning);
    background: var(--color-warning-surface);
  }
  .chip button {
    border: 0;
    background: none;
    color: var(--color-accent-text);
    text-decoration: underline;
    font-weight: 700;
    cursor: pointer;
  }
  @keyframes chip {
    from {
      opacity: 0;
      transform: scale(0.8);
    }
  }
  .pulse {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: currentColor;
    animation: blink 0.9s steps(2) infinite;
  }
  @keyframes blink {
    50% {
      opacity: 0.2;
    }
  }
  .meter {
    display: flex;
    flex: 1 1 260px;
    align-items: center;
    gap: 22px;
    min-width: 0;
  }
  .speed {
    display: grid;
    flex: none;
    gap: 4px;
    color: var(--color-text-muted);
    font-size: 13px;
  }
  .speed small {
    display: block;
    font-size: 11px;
    line-height: 1.3;
  }
  .speed b {
    color: var(--color-text);
    font-size: 20px;
    font-weight: 650;
    line-height: 1.15;
  }
  .dn b {
    font-size: 26px;
  }
  .meter :global(.spark) {
    flex: 1;
    min-width: 0;
    max-width: none;
    margin: 0;
  }
  .slot {
    margin-inline: auto;
    animation: chip 500ms var(--ease-decelerate) both;
  }

  .hint {
    margin-top: 8px;
    font-size: 13px;
    color: var(--color-text-muted);
  }
  .row-h {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
  }
  .head {
    flex: none;
    margin-bottom: 10px;
  }
  .bar2 {
    display: block;
    height: 6px;
    margin-top: 8px;
    border-radius: 6px;
    background: var(--color-surface-sunken);
    overflow: hidden;
  }
  .bar2 i {
    display: block;
    height: 100%;
    background: var(--color-accent);
    transition: width 0.3s;
  }

  /* ---- 8-bit Arcade: the square green button, chunky chips, PS2P status ---- */
  :global([data-theme='arcade']) .power {
    box-shadow:
      inset -8px -8px 0 rgba(0, 0, 0, 0.4),
      inset 8px 8px 0 rgba(255, 255, 255, 0.2),
      0 0 0 4px #000,
      0 8px 0 4px #000;
    transition: none;
  }
  :global([data-theme='arcade']) .power:hover:not(:disabled) {
    transform: none;
  }
  :global([data-theme='arcade']) .power:active:not(:disabled) {
    transform: translateY(4px);
    box-shadow:
      inset 8px 8px 0 rgba(0, 0, 0, 0.4),
      0 0 0 4px #000,
      0 4px 0 4px #000;
  }
  :global([data-theme='arcade']) .power.busy {
    animation: blink 0.7s steps(2) infinite;
  }
  :global([data-theme='arcade']) .power.on {
    animation: none;
  }
  :global([data-theme='arcade']) .ring {
    display: none;
  }
  :global([data-theme='arcade']) .chip {
    border-radius: 0;
    background: #000;
    font:
      9px/1 'Press Start 2P',
      monospace;
    padding: 7px 10px;
    box-shadow: 0 0 0 3px #5f574f;
    animation-timing-function: steps(3, end);
  }
  :global([data-theme='arcade']) .chip.good {
    box-shadow: 0 0 0 3px #00872f;
  }
  :global([data-theme='arcade']) .chip.warn {
    box-shadow: 0 0 0 3px #8a5600;
  }
  :global([data-theme='arcade']) .status {
    text-shadow: 3px 3px 0 #000;
  }
  :global([data-theme='arcade']) .status.good {
    text-shadow: 3px 3px 0 #000;
  }
  :global([data-theme='arcade']) .sub,
  :global([data-theme='arcade']) .speed {
    font-size: 20px;
  }
  /* ---- Midnight: hairline square button, [ ONLINE ], › chips ---- */
  :global([data-theme='midnight']) .power {
    border-radius: 0;
  }
  :global([data-theme='midnight']) .power :global(svg) {
    width: 36px;
    height: 36px;
  }
  :global([data-theme='midnight']) .power.on {
    animation: none;
    background: rgba(61, 220, 132, 0.05);
  }
  :global([data-theme='midnight']) .status::before {
    content: '[ ';
  }
  :global([data-theme='midnight']) .status::after {
    content: ' ]';
  }
  :global([data-theme='midnight']) .status {
    font-size: 13px;
    letter-spacing: 0.4em;
  }
  :global([data-theme='midnight']) .chip {
    background: none;
    border-radius: 0;
    padding: 2px 0;
  }
  :global([data-theme='midnight']) .chip::before {
    content: '› ';
    color: #444;
  }
  :global([data-theme='midnight']) .peek {
    filter: grayscale(1) brightness(1.1);
  }

  /* ---- Neon Tokyo: neon tube button, flickering headline ---- */
  :global([data-theme='tokyo']) .power {
    background: radial-gradient(
      circle at 50% 40%,
      color-mix(in srgb, currentColor 18%, #140c2e),
      #0a0518 70%
    );
  }
  :global([data-theme='tokyo']) .power :global(svg) {
    filter: drop-shadow(0 0 4px currentColor) drop-shadow(0 0 10px currentColor);
  }
  :global([data-theme='tokyo']) .status {
    animation: neon 7s linear infinite;
  }
  :global([data-theme='tokyo']) .status.good {
    color: #3dffb0;
  }
  @keyframes neon {
    0%,
    18%,
    22%,
    25%,
    53%,
    57%,
    100% {
      opacity: 1;
    }
    20%,
    24%,
    55% {
      opacity: 0.35;
    }
  }
  :global([data-theme='tokyo']) .busy .ring {
    border-top-color: #ff2bd6;
    border-right-color: #29f0ff;
    filter: drop-shadow(0 0 6px #ff2bd6);
  }
  :global([data-theme='tokyo']) .chip {
    background: transparent;
    box-shadow:
      inset 0 0 0 1px currentColor,
      0 0 10px -2px currentColor;
  }
  :global([data-theme='tokyo']) .peek {
    filter: drop-shadow(0 0 6px rgba(41, 240, 255, 0.7));
  }

  /* ---- Vigilante: emblem ring, searchlight sweep on the hero ---- */
  :global([data-theme='vigilante']) .board :global(.hero) {
    overflow: hidden;
  }
  :global([data-theme='vigilante']) .board :global(.hero)::after {
    content: '';
    position: absolute;
    inset: -40% -60%;
    background: conic-gradient(
      from 200deg at 50% 0%,
      transparent 0deg,
      rgba(255, 220, 120, 0.07) 12deg,
      transparent 26deg
    );
    animation: sweep 9s ease-in-out infinite alternate;
    pointer-events: none;
  }
  @keyframes sweep {
    from {
      transform: rotate(-18deg);
    }
    to {
      transform: rotate(18deg);
    }
  }
  :global([data-theme='vigilante']) .status.good {
    color: #ffc800;
  }
  :global([data-theme='vigilante']) .chip {
    border-radius: 2px;
    letter-spacing: 0.08em;
    text-transform: uppercase;
  }

  /* a narrow window: first the shark, then the graph make room; below 860 px everything stacks */
  @media (max-width: 1060px) {
    .meter :global(.spark) {
      display: none;
    }
  }
  @media (max-width: 860px) {
    .board {
      grid-template-columns: minmax(0, 1fr);
      grid-template-rows: auto auto 320px 400px auto;
      grid-template-areas: 'hero' 'notes' 'map' 'list' 'widgets';
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .peek,
    .power.on,
    .ring,
    .busy .ring,
    .on .ring,
    .chip,
    .slot,
    .pulse,
    :global([data-theme]) .status,
    :global([data-theme]) .board :global(.hero)::after {
      animation: none !important;
    }
  }
</style>
