<script lang="ts">
  // The window: the navigation rail on the left (logo, name, the pages beside a sliding marker), the page
  // itself (moves with the theme's own transition), the live background, and the app-wide pieces:
  // first-start terms and look chooser, "what's new", deep-link import, the connect animation and toasts.
  import Icon, { type IconName } from './components/Icon.svelte';
  import Logo from './components/Logo.svelte';
  import StatusBar from './components/StatusBar.svelte';
  import Backdrop from './components/Backdrop.svelte';
  import Dialog from './components/Dialog.svelte';
  import Button from './components/Button.svelte';
  import LookPicker from './components/LookPicker.svelte';
  import Wizard from './components/Wizard.svelte';
  import Stage from './components/Stage.svelte';
  import Scene from './components/Scene.svelte';
  import Toast, { type ToastMsg } from './components/Toast.svelte';
  import Home from './pages/Home.svelte';
  import Profiles from './pages/Profiles.svelte';
  import Activity from './pages/Activity.svelte';
  import Settings from './pages/Settings.svelte';
  import About from './pages/About.svelte';
  import { engine, startEngine, act, setSetting } from './lib/engine.svelte';
  import { t, setLang, pickLang, lang, type Key } from './lib/i18n.svelte';
  import { initTheme, theme, adoptClassicTheme, keepTheme } from './lib/theme.svelte';
  import { prefs, initPrefs, toggleMotion, finishWelcome, reacting } from './lib/prefs.svelte';
  import { nav, go, pages, type Page } from './lib/nav.svelte';
  import { engineText } from './lib/enginetext';
  import { shellInfo, type ShellInfo } from './lib/shell';
  import { awake, poke } from './lib/awake.svelte';
  import { perf, keepAnimations } from './lib/perf.svelte';
  import { toastHub } from './lib/toast.svelte';
  import { untrack } from 'svelte';
  import terms from './lib/classic/terms.json';

  const items: Record<Page, { icon: IconName; key: Key }> = {
    home: { icon: 'home', key: 'nav.home' },
    profiles: { icon: 'profiles', key: 'nav.profiles' },
    activity: { icon: 'activity', key: 'nav.activity' },
    settings: { icon: 'settings', key: 'nav.settings' },
    about: { icon: 'about', key: 'nav.about' },
  };

  const q = new URLSearchParams(location.search);
  let info = $state<ShellInfo>({ version: '', backdrop: false, sysLang: '' });
  let main: HTMLElement;
  const s = $derived(engine.state);

  $effect(() => {
    setLang(pickLang(q.get('lang') ?? s?.settings.lang ?? '', info.sysLang));
  });
  void shellInfo().then((i) => {
    info = i;
    initTheme(i.backdrop);
    void initPrefs(!!i.noAnim);
  });
  initTheme(false);
  startEngine();

  // the look picked in the classic window carries over once (not into the welcome, which asks)
  $effect(() => {
    if (s && decided && !prefs.wizard) adoptClassicTheme(s.settings.theme);
  });

  // ---- first run: the welcome opens for a new user (no ui-prefs.json, no profile); ?welcome forces it ----
  let decided = $state(false);
  $effect(() => {
    if (decided || !prefs.loaded || !s) return;
    decided = true;
    if (q.has('welcome') || (!prefs.welcomed && !(s.profiles ?? []).length)) prefs.wizard = true;
    else if (!prefs.welcomed) finishWelcome(); // an existing user upgrading: never shown
  });

  // a new page or a change in the connection is something happening: the shark moves for a moment
  $effect(() => {
    void nav.page;
    void s?.connected;
    void s?.busy;
    untrack(poke);
  });

  // ---- sliding marker beside the active page in the rail ----
  let tabEls: Record<string, HTMLButtonElement> = {};
  let ink = $state({ y: 0, h: 0 });
  function measure(): void {
    const el = tabEls[nav.page];
    if (el) ink = { y: el.offsetTop, h: el.offsetHeight };
  }
  $effect(() => {
    void nav.page;
    void lang();
    void theme.look;
    requestAnimationFrame(measure);
  });
  $effect(() => {
    addEventListener('resize', measure);
    return () => removeEventListener('resize', measure);
  });

  function open(p: Page): void {
    welcome = false;
    go(p);
    main?.focus({ preventScroll: true });
  }
  function navKey(e: KeyboardEvent): void {
    const n = Number(e.key);
    if (e.ctrlKey && n >= 1 && n <= pages.length) {
      e.preventDefault();
      open(pages[n - 1]!);
    }
  }

  // ---- unread notifications on the bell ----
  const unread = $derived.by(() => {
    void nav.page;
    const seen = Number(localStorage.getItem('sharkoxy.ntfSeen') ?? 0);
    return (s?.events ?? []).filter((e) => e.seq > seen).length;
  });

  // ---- first start: terms, then the look chooser ----
  const termsText = $derived((terms as Record<string, typeof terms.en>)[lang()] ?? terms.en);
  let agreed = $state(false);
  const needTerms = $derived(!!s && decided && !prefs.wizard && s.settings.terms !== '1');
  let lookDone = $state(false);
  const needLook = $derived(
    !!s && decided && !prefs.wizard && !needTerms && !theme.chosen && !s.settings.theme && !lookDone,
  );

  // ---- what's new after an update, deep-link import ----
  let newsDone = $state(false);
  const news = $derived(
    !prefs.wizard && !needTerms && !needLook && !newsDone && !s?.import && s?.welcomed
      ? s?.whatsNew
      : undefined,
  );

  // ---- the connect animation: the retro stage belongs to Arcade only; other looks stay clean ----
  let stageOpen = $state(false);
  let stageTimer: ReturnType<typeof setTimeout> | undefined;
  const connecting = $derived(s?.busy === 'connecting' || s?.busy === 'reconnecting');
  const stageAllowed = $derived(theme.look === 'arcade' && !s?.settings.noAnim && reacting());
  $effect(() => {
    if (!s) return;
    if (!stageAllowed) {
      if (stageOpen) closeStage();
      return;
    }
    if (!stageOpen && s.busy === 'connecting') stageOpen = true;
    if (!stageOpen) return;
    if (s.connected && !connecting && !stageTimer) stageTimer = setTimeout(closeStage, 3000);
    else if (!connecting && !s.connected) closeStage();
  });
  function closeStage(): void {
    stageOpen = false;
    clearTimeout(stageTimer);
    stageTimer = undefined;
  }

  // ---- About says thank you once, after the very first connection ----
  // It waits until nothing covers the page (welcome wizard, connect animation, a first-start dialog) and the
  // window is in use, and only then marks itself as seen, so closing to the tray early cannot lose it.
  let welcome = $state(false);
  let welcomeDue = $state(false);
  $effect(() => {
    if (s && s.connected && !s.busy && !s.welcomed && !welcomeDue && !welcome) welcomeDue = true;
  });
  $effect(() => {
    if (!welcomeDue || prefs.wizard || stageOpen || needTerms || needLook || awake.asleep) return;
    const id = setTimeout(() => {
      welcomeDue = false;
      void setSetting({ welcomed: true });
      go('about');
      welcome = true;
    }, 600);
    return () => clearTimeout(id);
  });

  // ---- the live background stepped down on a slow PC: say so once, offer to keep it ----
  $effect(() => {
    if (!perf.notice) return;
    untrack(() => {
      if (perf.notice > 1) return;
      toast = {
        id: Date.now(),
        scene: 'cozy',
        title: t('perf.slowTitle'),
        text: t('perf.slowText'),
        act: keepAnimations,
      };
    });
  });

  // ---- toasts: server switches and new errors ----
  let toast = $state<ToastMsg | null>(null);
  let lastSw = -1;
  let lastErr = '';
  $effect(() => {
    if (!s) return;
    const w = s.switch;
    if (lastSw < 0) lastSw = w?.seq ?? 0;
    else if (w && w.seq !== lastSw) {
      lastSw = w.seq;
      toast = {
        id: Date.now(),
        scene: 'switch',
        title: t('toast.switched', { name: w.to }),
        text: (w.dead ? t('toast.dead') : t('toast.faster')) + (w.ms > 0 ? ` · ${w.ms} ms` : ''),
      };
    }
    const err = engine.actionError || s.error || s.core.error || '';
    if (err && err !== lastErr && !s.settings.noAnim && nav.page !== 'home')
      toast = {
        id: Date.now(),
        scene: 'knight',
        title: t('toast.error'),
        text: engineText(err).slice(0, 120),
      };
    lastErr = err;
  });
</script>

<svelte:window onkeydown={navKey} />

<Backdrop />

<a class="skip" href="#content" onclick={(e) => (e.preventDefault(), main.focus())}>{t('a11y.skip')}</a>

<div class="shell">
  <header class="bar rail">
    <div class="brand">
      <Logo size={30} cheer={!!s?.connected && stageOpen} />
      <span class="wordmark">{t('app.name')}</span>
    </div>
    <nav aria-label={t('nav.label')}>
      <ul>
        {#each pages as p, i (p)}
          <li>
            <button
              class="tab"
              bind:this={tabEls[p]}
              aria-current={nav.page === p ? 'page' : undefined}
              title="{t(items[p].key)} (Ctrl+{i + 1})"
              onclick={() => open(p)}
            >
              <Icon name={items[p].icon} /><span class="label">{t(items[p].key)}</span>
              {#if p === 'activity' && unread && nav.page !== 'activity'}<b class="badge">
                  {unread > 9 ? '9+' : unread}
                </b>{/if}
            </button>
          </li>
        {/each}
      </ul>
      <span class="ink" style:--y="{ink.y}px" style:--h="{ink.h}px" aria-hidden="true"></span>
    </nav>
    <button
      class="spark"
      class:off={prefs.motion === 'off'}
      aria-pressed={prefs.motion !== 'off'}
      aria-label={t('motion.title')}
      title={prefs.motion === 'off' ? t('motion.isOff') : t('motion.isOn')}
      onclick={toggleMotion}
    >
      <Icon name={prefs.motion === 'off' ? 'sparkleOff' : 'sparkle'} />
    </button>
  </header>

  <main id="content" class="content" tabindex="-1" bind:this={main}>
    <div class="page page-view" class:wide={nav.page === 'home'}>
      {#if nav.page === 'home'}
        <Home />
      {:else if nav.page === 'profiles'}
        <Profiles />
      {:else if nav.page === 'activity'}
        <Activity />
      {:else if nav.page === 'settings'}
        <Settings />
      {:else}
        <About {welcome} />
      {/if}
    </div>
  </main>

  <StatusBar version={info.version} />
</div>

{#if stageOpen && stageAllowed}
  <button class="stage" onclick={closeStage} aria-label={t('btn.close')}>
    <Stage mode={connecting ? 'connecting' : s?.connected ? 'connected' : 'idle'} />
    <span class="stage-text">{connecting ? t('dash.finding') : s?.connected ? t('stage.done') : ''}</span>
  </button>
{/if}

<Toast
  msg={toastHub.current ?? toast}
  onclose={() => {
    toastHub.clear();
    toast = null;
  }}
/>

<Dialog open={needTerms} title={termsText.h}>
  <div class="langs">
    {#each [['en', 'English'], ['zh', '中文'], ['ru', 'Русский']] as [string, string][] as [v, l] (v)}
      <Button variant={lang() === v ? 'primary' : 'secondary'} onclick={() => setSetting({ lang: v })}>
        {l}
      </Button>
    {/each}
  </div>
  <p>{termsText.intro}</p>
  <ol class="terms">
    {#each termsText.pts as p (p)}<li>{p}</li>{/each}
  </ol>
  <label class="agree"><input type="checkbox" bind:checked={agreed} /> {termsText.agree}</label>
  {#snippet actions()}
    <Button onclick={() => act('quit')}>{termsText.no}</Button>
    <Button variant="primary" disabled={!agreed} onclick={() => setSetting({ terms: '1' })}>
      {termsText.ok}
    </Button>
  {/snippet}
</Dialog>

<Dialog open={needLook} title={t('look.title')} wide onclose={() => (lookDone = true)}>
  <p class="muted gap">{t('look.hint')}</p>
  <LookPicker />
  {#snippet actions()}
    <Button variant="primary" onclick={() => ((lookDone = true), keepTheme())}>
      {t('btn.continue')}
    </Button>
  {/snippet}
</Dialog>

<Wizard />

<Dialog open={!!news} title={t('news.title', { v: news?.version ?? '' })} onclose={() => (newsDone = true)}>
  <div class="cozy"><Scene name="cozy" width={288} height={128} /></div>
  <p><b>{t('news.what')}</b></p>
  <ul class="terms">
    {#each news?.notes ?? [t('news.none')] as n (n)}<li>{engineText(n)}</li>{/each}
  </ul>
  <p>{t('news.thanks')}</p>
  {#snippet actions()}
    <Button variant="primary" onclick={() => ((newsDone = true), setSetting({ seenVersion: true }))}>
      {t('news.ok')}
    </Button>
  {/snippet}
</Dialog>

<Dialog open={!!s?.import} title={t('import.title')} onclose={() => act('import', { accept: false })}>
  <p>{t('import.body')}</p>
  <p class="imp">
    <b>{s?.import?.name || t('import.new')}</b><br /><span class="muted">
      {(() => {
        try {
          return new URL(s?.import?.url ?? '').host;
        } catch {
          return '';
        }
      })()}
    </span>
  </p>
  <p class="muted">{t('import.trust')}</p>
  {#snippet actions()}
    <Button onclick={() => act('import', { accept: false })}>{t('btn.no')}</Button>
    <Button variant="primary" onclick={() => act('import', { accept: true })}>{t('import.yes')}</Button>
  {/snippet}
</Dialog>

<style>
  .shell {
    position: relative;
    z-index: 1;
    display: grid;
    grid-template-columns: var(--rail-width) minmax(0, 1fr);
    grid-template-rows: minmax(0, 1fr) var(--statusbar-height);
    height: 100%;
  }
  :global(:root) {
    --rail-width: 212px;
  }
  .shell > :global(footer) {
    grid-column: 1 / -1;
  }
  /* the navigation rail down the left side: brand, the pages, the animations switch at the foot */
  .bar {
    display: flex;
    flex-direction: column;
    gap: 22px;
    min-height: 0;
    padding: 18px 12px 14px;
    overflow: hidden auto;
    background: color-mix(in srgb, var(--color-surface-raised) 78%, transparent);
    backdrop-filter: saturate(180%) blur(20px);
    border-inline-end: 1px solid var(--color-border);
  }
  .brand {
    display: flex;
    align-items: center;
    gap: 12px;
    flex: none;
    padding: 0 8px;
  }
  .wordmark {
    font-family: var(--font-display);
    font-size: 16px;
    font-weight: 650;
    letter-spacing: -0.01em;
  }
  nav {
    position: relative;
  }
  nav ul {
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .tab {
    position: relative;
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    height: 44px;
    padding: 0 14px;
    border: 0;
    border-radius: var(--theme-radius-control, 10px);
    background: none;
    color: var(--color-text-muted);
    font-weight: 600;
    text-align: start;
    cursor: pointer;
    transition:
      color 220ms,
      background 220ms;
  }
  .tab:hover {
    color: var(--color-text);
    background: var(--color-surface-hover);
  }
  .tab[aria-current='page'] {
    color: var(--color-text);
    background: color-mix(in srgb, var(--color-accent) 12%, transparent);
  }
  .tab:focus-visible {
    outline: 2px solid var(--color-focus);
    outline-offset: -2px;
  }
  .tab :global(svg) {
    transition: transform 300ms cubic-bezier(0.3, 1.6, 0.5, 1);
  }
  .tab:hover :global(svg),
  .tab[aria-current='page'] :global(svg) {
    transform: translateY(-1px) scale(1.12);
  }
  .badge {
    position: absolute;
    top: 13px;
    right: 10px;
    min-width: 17px;
    height: 17px;
    padding: 0 4px;
    border-radius: 9px;
    background: var(--color-danger);
    color: #fff;
    font: 700 10px/17px var(--font-sans);
    text-align: center;
    animation: sx-rise 300ms var(--ease-decelerate);
  }
  .ink {
    position: absolute;
    top: 0;
    left: -12px;
    width: 3px;
    height: var(--h);
    border-radius: 0 3px 3px 0;
    background: var(--color-accent);
    transform: translateY(var(--y));
    transition:
      transform 420ms cubic-bezier(0.3, 1.35, 0.5, 1),
      height 420ms cubic-bezier(0.3, 1.35, 0.5, 1);
  }
  .spark {
    display: grid;
    place-items: center;
    flex: none;
    width: 36px;
    height: 36px;
    margin: auto 0 0 8px;
    border: 1px solid transparent;
    border-radius: 50%;
    background: color-mix(in srgb, var(--color-accent) 14%, transparent);
    color: var(--color-accent);
    cursor: pointer;
    transition:
      background 200ms,
      color 200ms;
  }
  .spark:hover {
    background: color-mix(in srgb, var(--color-accent) 24%, transparent);
  }
  .spark.off {
    background: none;
    border-color: var(--color-border);
    color: var(--color-text-muted);
  }
  .spark:focus-visible {
    outline: 2px solid var(--color-focus);
    outline-offset: 2px;
  }
  .content {
    min-height: 0;
    overflow: auto;
    scrollbar-gutter: stable;
  }
  .content:focus-visible {
    outline: none;
  }
  .page {
    max-width: 980px;
    margin: 0 auto;
    padding: 26px 28px 32px;
  }
  /* Home fills the window; only when that is too small for it does it scroll */
  .page.wide {
    display: flex;
    max-width: 1680px;
    height: 100%;
    min-height: 600px;
    padding: 16px 18px;
  }
  .skip {
    position: absolute;
    left: 8px;
    top: -100px;
    z-index: 10;
    padding: 8px 16px;
    background: var(--color-surface-raised);
    color: var(--color-text);
    border-radius: 6px;
  }
  .skip:focus {
    top: 8px;
  }

  .stage {
    position: fixed;
    top: 24px;
    left: calc(50% + var(--rail-width, 0px) / 2);
    z-index: 80;
    display: grid;
    gap: 10px;
    width: min(460px, calc(100vw - 32px));
    padding: 14px 14px 12px;
    border: 1px solid var(--color-border);
    border-radius: 18px;
    background: var(--color-surface-raised);
    color: var(--color-text);
    box-shadow: 0 24px 60px rgba(0, 0, 0, 0.45);
    transform: translateX(-50%);
    animation: drop 460ms cubic-bezier(0.3, 1.4, 0.5, 1);
    cursor: pointer;
  }
  .stage-text {
    min-height: 1.4em;
    font-weight: 600;
    text-align: center;
  }
  @keyframes drop {
    from {
      opacity: 0;
      transform: translate(-50%, -30px) scale(0.92);
    }
  }

  .langs {
    display: flex;
    gap: 8px;
    margin-bottom: 14px;
  }
  .terms {
    margin: 10px 0;
    padding-inline-start: 20px;
    font-size: 13px;
    line-height: 1.5;
  }
  .terms li + li {
    margin-top: 6px;
  }
  .agree {
    display: flex;
    gap: 8px;
    align-items: center;
    margin-top: 12px;
    cursor: pointer;
  }
  .gap {
    margin-bottom: 14px;
  }
  .cozy {
    display: flex;
    justify-content: center;
    margin-bottom: 12px;
  }
  .imp {
    margin: 12px 0;
    padding: 12px;
    border-radius: 10px;
    background: var(--color-surface-sunken);
    word-break: break-all;
  }

  /* ---- top bar per theme ---- */
  :global([data-theme='arcade']) .bar {
    background: #000;
    backdrop-filter: none;
    border-inline-end: 4px solid #83769c;
  }
  :global([data-theme='arcade']) .wordmark {
    font:
      14px 'Press Start 2P',
      monospace;
    color: #ffec27;
    letter-spacing: 1px;
    text-transform: uppercase;
    text-shadow: 3px 3px 0 #7e2553;
  }
  :global([data-theme='arcade']) .tab {
    font:
      9px 'Press Start 2P',
      monospace;
    text-transform: uppercase;
  }
  :global([data-theme='arcade']) .ink {
    width: 4px;
    border-radius: 0;
    background: #ffec27;
    transition-duration: 220ms;
    transition-timing-function: steps(5, end);
  }
  :global([data-theme='arcade']) .badge,
  :global([data-theme='arcade']) .stage {
    border-radius: 0;
  }
  :global([data-theme='arcade']) .stage {
    border: 0;
    background: #1d2b53;
    box-shadow:
      0 0 0 4px #83769c,
      0 0 0 8px #000;
    animation-duration: 240ms;
    animation-timing-function: steps(5, end);
  }
  :global([data-theme='midnight']) .bar {
    background: #000;
    backdrop-filter: none;
  }
  :global([data-theme='midnight']) .wordmark {
    font-weight: 600;
    font-size: 13px;
    letter-spacing: 0.28em;
    text-transform: uppercase;
  }
  :global([data-theme='midnight']) .tab {
    font-weight: 500;
    font-size: 13px;
  }
  :global([data-theme='midnight']) .ink {
    width: 2px;
    border-radius: 0;
    background: #e6e6e6;
  }
  :global([data-theme='midnight']) .stage {
    border-radius: 0;
  }
  :global([data-theme='tokyo']) .bar {
    background: rgba(11, 6, 31, 0.72);
    border-inline-end: 1px solid rgba(255, 43, 214, 0.35);
    box-shadow: 1px 0 24px rgba(255, 43, 214, 0.18);
  }
  :global([data-theme='tokyo']) .wordmark {
    font-weight: 800;
    letter-spacing: 0.3em;
    text-transform: uppercase;
    color: #ff7ae6;
    text-shadow:
      0 0 6px #ff2bd6,
      0 0 18px #ff2bd6,
      2px 0 0 rgba(41, 240, 255, 0.55);
    animation: sign 9s linear infinite;
  }
  @keyframes sign {
    0%,
    61%,
    63%,
    66%,
    100% {
      opacity: 1;
    }
    62%,
    65% {
      opacity: 0.4;
    }
  }
  :global([data-theme='tokyo']) .ink {
    background: linear-gradient(90deg, #ff2bd6, #29f0ff);
    box-shadow:
      0 0 10px #ff2bd6,
      0 0 20px #29f0ff;
  }
  :global([data-theme='tokyo']) .tab[aria-current='page'] {
    color: #fdf0ff;
    text-shadow: 0 0 8px rgba(255, 43, 214, 0.8);
  }
  :global([data-theme='tokyo']) .stage {
    background: rgba(20, 12, 46, 0.95);
    border-color: #ff2bd6;
    box-shadow:
      0 0 40px rgba(255, 43, 214, 0.4),
      0 24px 60px rgba(0, 0, 0, 0.6);
  }
  :global([data-theme='vigilante']) .bar {
    background: rgba(7, 8, 10, 0.86);
    border-inline-end: 1px solid #1b1f26;
  }
  :global([data-theme='vigilante']) .wordmark {
    font-family: 'Bahnschrift', var(--font-display);
    font-weight: 700;
    letter-spacing: 0.34em;
    text-transform: uppercase;
    color: #e8edf0;
  }
  :global([data-theme='vigilante']) .tab {
    font-family: 'Bahnschrift', var(--font-sans);
    letter-spacing: 0.1em;
    text-transform: uppercase;
    font-size: 13px;
  }
  :global([data-theme='vigilante']) .ink {
    width: 2px;
    border-radius: 0;
    background: #ffc800;
    box-shadow: 0 0 14px rgba(255, 200, 0, 0.6);
  }
  :global([data-theme='vigilante']) .stage {
    border-radius: 3px;
    border-top: 3px solid #ffc800;
  }

  /* a narrow window: the rail keeps only the icons (their names stay in the tooltip and for screen readers) */
  @media (max-width: 900px) {
    :global(:root) {
      --rail-width: 68px;
    }
    .label,
    .wordmark {
      display: none;
    }
    .bar {
      padding-inline: 10px;
    }
    .brand {
      justify-content: center;
      padding: 0;
    }
    .tab {
      justify-content: center;
      padding: 0;
    }
    .ink {
      left: -10px;
    }
    .badge {
      top: 4px;
      right: 2px;
    }
    .spark {
      margin-inline: auto;
    }
    .page {
      padding: 18px 16px 24px;
    }
  }
  @media (max-width: 860px) {
    .page.wide {
      height: auto;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .ink,
    .tab :global(svg),
    .stage,
    .badge,
    :global([data-theme]) .wordmark {
      transition: none;
      animation: none !important;
    }
  }
</style>
