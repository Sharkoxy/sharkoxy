<script lang="ts">
  // The first-run welcome: language (with the terms), look, animations, and the subscription link.
  // It opens by itself only for a new user (no ui-prefs.json and no profile yet); About can run it again.
  // Every step applies at once, so Back and Next only move between steps.
  import Dialog from './Dialog.svelte';
  import Button from './Button.svelte';
  import Mascot from './Mascot.svelte';
  import LookPicker from './LookPicker.svelte';
  import { engine, act, setSetting } from '../lib/engine.svelte';
  import { api } from '../lib/api';
  import { t, tn, lang, fmtNumber, type Key } from '../lib/i18n.svelte';
  import { keepTheme } from '../lib/theme.svelte';
  import { prefs, setMotion, finishWelcome } from '../lib/prefs.svelte';
  import { go } from '../lib/nav.svelte';
  import { engineText } from '../lib/enginetext';
  import terms from '../lib/classic/terms.json';

  const steps: Key[] = ['wiz.lang', 'wiz.look', 'wiz.anim', 'wiz.link'];
  // ?welcome=3 opens on step 3 (screenshots and testing)
  const startAt = Number(new URLSearchParams(location.search).get('welcome')) - 1;
  let step = $state(startAt > 0 && startAt < 4 ? startAt : 0);
  let showTerms = $state(false);
  const termsText = $derived((terms as Record<string, typeof terms.en>)[lang()] ?? terms.en);
  const s = $derived(engine.state);
  let body: HTMLDivElement | undefined = $state();

  // ---- step 3: what this PC can comfortably run ----
  function detect(): { cores: number; mem: number | undefined; gpu: boolean | null; rec: 'full' | 'off' } {
    const cores = navigator.hardwareConcurrency || 0;
    const mem = (navigator as Navigator & { deviceMemory?: number }).deviceMemory;
    let gpu: boolean | null = null;
    try {
      const gl = document.createElement('canvas').getContext('webgl');
      if (!gl) gpu = false;
      else {
        const ext = gl.getExtension('WEBGL_debug_renderer_info');
        const r = ext ? String(gl.getParameter(ext.UNMASKED_RENDERER_WEBGL)) : '';
        gpu = !/swiftshader|basic render|llvmpipe|software/i.test(r);
        gl.getExtension('WEBGL_lose_context')?.loseContext();
      }
    } catch {
      gpu = null;
    }
    const weak = (cores > 0 && cores <= 4) || (mem !== undefined && mem <= 4) || gpu === false;
    return { cores, mem, gpu, rec: weak ? 'off' : 'full' };
  }
  const pc = detect();
  let animPicked = false;

  // ---- step 4: the link ----
  let input = $state('');
  let error = $state('');
  let adding = $state(false);
  let found = $state<number | null>(null);
  const linkLike =
    /^(https?|vmess|vless|trojan|ss|ssr|hysteria2?|hy2|tuic|anytls|wireguard|socks5?|sharkoxy):\/\//i;

  async function paste(): Promise<void> {
    error = '';
    try {
      const r = await api.post<{ text: string }>('clipboard', {});
      if (r.text) input = r.text.trim();
      else error = t('prof.clipEmpty');
    } catch {
      error = t('prof.clipEmpty');
    }
  }
  async function add(): Promise<void> {
    const v = input.trim();
    error = '';
    if (!linkLike.test(v) && !/proxies\s*:/.test(v)) {
      error = t('wiz.bad');
      return;
    }
    adding = true;
    const before = new Set((s?.profiles ?? []).map((p) => p.id));
    const ok = await act('profile', { action: 'add', input: v, name: '' });
    adding = false;
    if (!ok) {
      error = engineText(engine.actionError);
      return;
    }
    const all = engine.state?.profiles ?? [];
    const p = all.find((x) => !before.has(x.id)) ?? all[all.length - 1];
    const n = p?.count ?? engine.state?.nodes.length ?? 0;
    if (!n) {
      error = t('wiz.empty');
      return;
    }
    input = '';
    found = n;
  }

  function show(n: number): void {
    if (step === 0 && s && s.settings.terms !== '1') void setSetting({ terms: '1' });
    if (step === 1) keepTheme();
    step = n;
    error = '';
    if (n === 2 && !animPicked) {
      animPicked = true;
      setMotion(pc.rec);
    }
    queueMicrotask(() => body?.querySelector<HTMLElement>('[data-first]')?.focus());
  }
  function finish(): void {
    if (step === 1) keepTheme();
    finishWelcome();
    go('home');
  }

  const langs: [string, string, string][] = [
    ['en', 'English', 'Aa'],
    ['zh', '中文', '文'],
    ['ru', 'Русский', 'Я'],
  ];
  const gb = (m?: number): string => (m ? `${fmtNumber(m)} GB` : t('wiz.unknown'));
</script>

<Dialog open={prefs.wizard} title={t('wiz.title')} wide>
  <ol class="stepper" aria-label={t('wiz.steps')}>
    {#each steps as k, i (k)}
      <li class:done={i < step || found !== null} aria-current={i === step ? 'step' : undefined}>
        <span class="dot">{i + 1}</span><span class="name">{t(k)}</span>
      </li>
    {/each}
  </ol>
  <p class="sr-only" aria-live="polite">{t('wiz.step', { n: step + 1, total: steps.length })}</p>

  <div class="body" bind:this={body}>
    {#key `${step}-${found !== null}`}
      <div class="pane rise" style:--i={0}>
        {#if step === 0}
          <p class="muted">{t('wiz.langHint')}</p>
          <div class="cards three" role="radiogroup" aria-label={t('wiz.lang')}>
            {#each langs as [v, name, glyph], i (v)}
              <button
                class="big"
                role="radio"
                aria-checked={lang() === v}
                data-first={i === 0 ? '' : undefined}
                onclick={() => setSetting({ lang: v })}
              >
                <span class="glyph" aria-hidden="true">{glyph}</span><b>{name}</b>
              </button>
            {/each}
          </div>
          <button class="link" aria-expanded={showTerms} onclick={() => (showTerms = !showTerms)}>
            {t('wiz.terms')}
          </button>
          {#if showTerms}
            <div class="terms">
              <p>{termsText.intro}</p>
              <ol>
                {#each termsText.pts as p (p)}<li>{p}</li>{/each}
              </ol>
            </div>
          {/if}
        {:else if step === 1}
          <p class="muted">{t('look.hint')}</p>
          <LookPicker />
        {:else if step === 2}
          <div class="cards two" role="radiogroup" aria-label={t('wiz.anim')}>
            {#each [['full', 'wiz.animFull', 'wiz.animFullNote'], ['off', 'wiz.animOff', 'wiz.animOffNote']] as [m, name, note], i (m)}
              <button
                class="big"
                role="radio"
                aria-checked={prefs.motion === m || (m === 'full' && prefs.motion === 'reduced')}
                data-first={i === 0 ? '' : undefined}
                onclick={() => setMotion(m as 'full' | 'off')}
              >
                <span class="art" aria-hidden="true">
                  <Mascot mood={m === 'full' ? 'celebrate' : 'sleeping'} size={84} />
                </span>
                <b>{t(name as Key)}</b>
                <small>{t(note as Key)}</small>
                {#if pc.rec === m}<span class="rec">{t('wiz.rec')}</span>{/if}
              </button>
            {/each}
          </div>
          <p class="muted small">
            {t('wiz.pc', {
              cores: pc.cores || t('wiz.unknown'),
              mem: gb(pc.mem),
              gpu: pc.gpu === null ? t('wiz.unknown') : pc.gpu ? t('wiz.yes') : t('wiz.no'),
            })}
          </p>
          <p class="later">{t('wiz.animLater')}</p>
        {:else if found === null}
          <p class="muted">{t('wiz.linkHint')}</p>
          <label class="sr-only" for="wiz-link">{t('prof.input')}</label>
          <input
            id="wiz-link"
            type="text"
            autocomplete="off"
            spellcheck="false"
            placeholder="https://…"
            data-first=""
            bind:value={input}
            aria-invalid={!!error}
            aria-describedby={error ? 'wiz-err' : undefined}
            onkeydown={(e) => e.key === 'Enter' && input.trim() && void add()}
          />
          <div class="row">
            <Button onclick={paste}>{t('prof.paste')}</Button>
          </div>
          {#if error}<p id="wiz-err" class="err" role="alert">{error}</p>{/if}
        {:else}
          <div class="ready">
            <Mascot mood="celebrate" size={150} />
            <h3>{t('wiz.ready')}</h3>
            <p><b>{tn('wiz.found', found)}</b></p>
            <p class="muted">{t('wiz.readyNote')}</p>
          </div>
        {/if}
      </div>
    {/key}
  </div>

  {#snippet actions()}
    {#if found !== null}
      <Button variant="primary" onclick={finish}>{t('wiz.go')}</Button>
    {:else}
      <Button disabled={step === 0} onclick={() => show(step - 1)}>{t('btn.back')}</Button>
      {#if step < steps.length - 1}
        <Button variant="primary" onclick={() => show(step + 1)}>{t('btn.next')}</Button>
      {:else}
        <Button onclick={finish}>{t('wiz.skip')}</Button>
        <Button variant="primary" busy={adding} disabled={!input.trim() || adding} onclick={add}>
          {t('wiz.add')}
        </Button>
      {/if}
    {/if}
  {/snippet}
</Dialog>

<style>
  .stepper {
    display: flex;
    gap: 6px;
    margin: 0 0 18px;
    padding: 0;
    list-style: none;
    counter-reset: none;
  }
  .stepper li {
    flex: 1;
    display: flex;
    align-items: center;
    gap: 8px;
    padding-bottom: 8px;
    border-bottom: 3px solid var(--color-border);
    color: var(--color-text-muted);
    font-size: 13px;
    font-weight: 600;
    min-width: 0;
  }
  .stepper li.done {
    border-color: color-mix(in srgb, var(--color-accent) 45%, transparent);
  }
  .stepper li[aria-current='step'] {
    border-color: var(--color-accent);
    color: var(--color-text);
  }
  .dot {
    display: grid;
    place-items: center;
    flex: none;
    width: 22px;
    height: 22px;
    border-radius: 50%;
    background: var(--color-surface-sunken, var(--color-border));
    font-size: 12px;
  }
  [aria-current='step'] .dot,
  .done .dot {
    background: var(--color-accent);
    color: var(--color-on-accent);
  }
  .name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .body {
    min-height: 300px;
  }
  .pane {
    display: grid;
    gap: 14px;
  }
  .cards {
    display: grid;
    gap: 12px;
  }
  .three {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
  .two {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .big {
    position: relative;
    display: grid;
    justify-items: center;
    align-content: start;
    gap: 6px;
    padding: 20px 14px 16px;
    border: 2px solid var(--color-border);
    border-radius: var(--theme-radius-card, 12px);
    background: var(--color-surface);
    color: var(--color-text);
    font: inherit;
    text-align: center;
    cursor: pointer;
    transition:
      border-color var(--duration-fast),
      transform var(--duration-fast);
  }
  .big:hover {
    border-color: color-mix(in srgb, var(--color-accent) 50%, var(--color-border));
  }
  .big[aria-checked='true'] {
    border-color: var(--color-accent);
    box-shadow: 0 0 0 3px color-mix(in srgb, var(--color-accent) 22%, transparent);
  }
  .big:focus-visible {
    outline: 3px solid var(--color-focus);
    outline-offset: 2px;
  }
  .big b {
    font-size: 17px;
  }
  .big small {
    color: var(--color-text-muted);
    font-size: 13px;
  }
  .glyph {
    font: 650 34px/1.1 var(--font-display);
    color: var(--color-accent);
  }
  .rec {
    margin-top: 4px;
    padding: 2px 10px;
    border-radius: 999px;
    background: var(--color-accent);
    color: var(--color-on-accent);
    font-size: 12px;
    font-weight: 700;
  }
  .link {
    justify-self: start;
    padding: 0;
    border: 0;
    background: none;
    color: var(--color-text-muted);
    font: inherit;
    font-size: 13px;
    text-decoration: underline;
    cursor: pointer;
  }
  .link:focus-visible {
    outline: 2px solid var(--color-focus);
    outline-offset: 2px;
  }
  .terms {
    max-height: 160px;
    overflow: auto;
    padding: 10px 14px;
    border: 1px solid var(--color-border);
    border-radius: 8px;
    font-size: 13px;
  }
  .terms ol {
    margin: 6px 0 0;
    padding-inline-start: 20px;
  }
  .small {
    font-size: 13px;
  }
  .later {
    font-weight: 600;
  }
  input {
    width: 100%;
    padding: 10px 12px;
    border: 1px solid var(--color-border);
    border-radius: 8px;
    background: var(--color-surface);
    color: var(--color-text);
    font: inherit;
  }
  input:focus-visible {
    outline: 2px solid var(--color-focus);
    outline-offset: 1px;
  }
  .row {
    display: flex;
    gap: 8px;
  }
  .err {
    color: var(--color-danger);
    font-weight: 600;
  }
  .ready {
    display: grid;
    justify-items: center;
    gap: 6px;
    padding-top: 10px;
    text-align: center;
  }
  .ready h3 {
    font: 700 24px var(--font-display);
  }
  @media (max-width: 640px) {
    .three,
    .two {
      grid-template-columns: minmax(0, 1fr);
    }
    .name {
      display: none;
    }
  }
</style>
