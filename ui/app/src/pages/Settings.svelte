<script lang="ts">
  // Settings in four tabs that slide sideways: Look, Connection, App, Advanced. Every switch writes the
  // engine setting at once; text fields save when you leave them.
  import { fly } from 'svelte/transition';
  import Card from '../components/Card.svelte';
  import Button from '../components/Button.svelte';
  import Segmented from '../components/Segmented.svelte';
  import Switch from '../components/Switch.svelte';
  import LookPicker from '../components/LookPicker.svelte';
  import { engine, setSetting, act } from '../lib/engine.svelte';
  import { t } from '../lib/i18n.svelte';
  import { theme, setTheme, type ThemeMode } from '../lib/theme.svelte';
  import { prefs, setMotion, setLive, setBattery, type Motion } from '../lib/prefs.svelte';
  import type { Settings } from '../lib/api';

  type Tab = 'look' | 'connection' | 'app' | 'advanced';
  const tabs: Tab[] = ['look', 'connection', 'app', 'advanced'];
  let tab = $state<Tab>('look');
  let dir = $state(1);
  const reduce = $derived(prefs.motion !== 'full');
  const s = $derived(engine.state);
  const st = $derived(s?.settings);

  function open(next: Tab): void {
    dir = tabs.indexOf(next) > tabs.indexOf(tab) ? 1 : -1;
    tab = next;
  }
  function tabKey(e: KeyboardEvent, i: number): void {
    const step = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0;
    if (!step) return;
    e.preventDefault();
    const next = tabs[(i + step + tabs.length) % tabs.length]!;
    open(next);
    queueMicrotask(() => document.getElementById(`tab-${next}`)?.focus());
  }
  const tabName: Record<Tab, () => string> = {
    look: () => t('set.look'),
    connection: () => t('set.connection'),
    app: () => t('set.app'),
    advanced: () => t('set.advanced'),
  };
  const clean = $derived(theme.mode === 'system' || theme.mode === 'light' || theme.mode === 'dark');
  const save = (k: keyof Settings) => (e: Event) =>
    setSetting({ [k]: (e.currentTarget as HTMLInputElement).value });
  const updStatus = $derived.by(() => {
    const u = s?.update;
    if (!u) return '';
    if (u.checking) return t('update.checking');
    if (u.ready) return t('update.ready', { v: u.available });
    if (u.err) return t('update.failed', { why: u.err });
    if (u.checked) return t('update.ok', { when: u.checked });
    return t('update.auto');
  });
  function quit(): void {
    void act('quit');
  }
</script>

<header class="head rise" style:--i={0}>
  <h1 class="text-title">{t('settings.title')}</h1>
</header>

<div class="tabs rise" style:--i={1} role="tablist" aria-label={t('settings.title')}>
  {#each tabs as id, i (id)}
    <button
      id="tab-{id}"
      role="tab"
      aria-selected={tab === id}
      aria-controls="panel"
      tabindex={tab === id ? 0 : -1}
      onclick={() => open(id)}
      onkeydown={(e) => tabKey(e, i)}
    >
      {tabName[id]()}
    </button>
  {/each}
  <span class="ink" style:--n={tabs.indexOf(tab)} aria-hidden="true"></span>
</div>

<div class="panels" id="panel" role="tabpanel" aria-labelledby="tab-{tab}">
  {#key tab}
    <div class="panel" in:fly={{ x: dir * 60, duration: reduce ? 0 : 320, opacity: 0 }}>
      {#if tab === 'look'}
        <Card>
          <h2 class="cap">{t('look.title')}</h2>
          <p class="muted lead">{t('look.hint')}</p>
          <LookPicker />
          {#if clean}
            <div class="set">
              <span>{t('look.mode')}</span>
              <Segmented
                label={t('look.mode')}
                value={theme.mode}
                options={(['system', 'light', 'dark'] as ThemeMode[]).map((m) => ({
                  value: m,
                  label: t(`theme.${m}` as 'theme.system'),
                }))}
                onchange={(m) => setTheme(m)}
              />
            </div>
          {/if}
          <div class="set">
            <span>{t('motion.title')}</span>
            <Segmented
              label={t('motion.title')}
              value={prefs.motion}
              options={(['full', 'reduced', 'off'] as Motion[]).map((m) => ({
                value: m,
                label: t(`motion.${m}`),
              }))}
              onchange={setMotion}
            />
          </div>
          <p class="note">{t('motion.note')}</p>
          <div class="set"><Switch label={t('look.live')} checked={prefs.live} onchange={setLive} /></div>
          <p class="note">{t('look.liveNote')}</p>
          <div class="set">
            <Switch label={t('look.battery')} checked={prefs.battery} onchange={setBattery} />
          </div>
          {#if st}
            <div class="set">
              <Switch
                label={t('set.anim')}
                checked={!st.noAnim}
                onchange={(v) => setSetting({ noAnim: !v })}
              />
            </div>
            <p class="note">{t('set.animNote')}</p>
          {/if}
        </Card>
        {#if st}
          <Card>
            <h2 class="cap">{t('set.language')}</h2>
            <div class="set">
              <Segmented
                label={t('set.language')}
                value={st.lang || 'auto'}
                options={[
                  { value: 'auto', label: t('set.langAuto') },
                  { value: 'en', label: 'English' },
                  { value: 'zh', label: '中文' },
                  { value: 'ru', label: 'Русский' },
                ]}
                onchange={(v) => setSetting({ lang: v })}
              />
            </div>
          </Card>
        {/if}
      {:else if !st}
        <Card><p class="muted">{t('status.engineOffline', { seconds: engine.retryIn })}</p></Card>
      {:else if tab === 'connection'}
        <Card>
          <h2 class="cap">{t('set.fastest')}</h2>
          <p class="muted lead">{t('set.fastestNote')}</p>
          <div class="set">
            <span>{t('set.recheck')}</span>
            <Segmented
              label={t('set.recheck')}
              value={String(st.checkSecs)}
              options={[
                { value: '30', label: '30 s' },
                { value: '60', label: '1 min' },
                { value: '120', label: '2 min' },
                { value: '300', label: '5 min' },
              ]}
              onchange={(v) => setSetting({ checkSecs: Number(v) })}
            />
          </div>
          <div class="set">
            <Switch
              label={t('set.sysProxy')}
              checked={st.sysProxy}
              onchange={(v) => setSetting({ sysProxy: v })}
            />
          </div>
          <p class="note">{t('set.sysProxyNote')}</p>
          <div class="set">
            <Switch label={t('set.block')} checked={!!st.block} onchange={(v) => setSetting({ block: v })} />
          </div>
          <p class="note">{t('set.blockNote')}</p>
          <div class="set">
            <Switch label={t('set.lan')} checked={st.lan} onchange={(v) => setSetting({ lan: v })} />
          </div>
          <p class="note">
            {s?.proxy && st.lan ? t('set.lanNote') + ` (${s.proxy.split(':')[1]})` : t('set.lanNote')}
          </p>
        </Card>
        <Card>
          <h2 class="cap">{t('route.title')}</h2>
          <label class="field">
            {t('set.direct')}<textarea
              spellcheck="false"
              placeholder="school.edu.cn&#10;company.com"
              value={st.directList}
              onchange={save('directList')}></textarea><span>{t('set.directNote')}</span>
          </label>
          <label class="field">
            {t('set.proxied')}<textarea
              spellcheck="false"
              placeholder="example.cn"
              value={st.proxyList}
              onchange={save('proxyList')}></textarea><span>{t('set.proxiedNote')}</span>
          </label>
        </Card>
      {:else if tab === 'app'}
        <Card>
          <div class="set">
            <Switch
              label={t('set.autoStart')}
              checked={st.autoStart}
              onchange={(v) => setSetting({ autoStart: v })}
            />
          </div>
          <p class="note">{t('set.autoStartNote')}</p>
          <div class="set">
            <Switch
              label={t('set.autoConnect')}
              checked={st.autoConnect}
              onchange={(v) => setSetting({ autoConnect: v })}
            />
          </div>
          <p class="note">{t('set.autoConnectNote')}</p>
          <div class="set">
            <Switch
              label={t('set.autoUpdate')}
              checked={st.autoUpdate}
              onchange={(v) => setSetting({ autoUpdate: v })}
            />
          </div>
          <p class="note">{t('set.autoUpdateNote')}</p>
          <div class="set">
            <Switch
              label={t('set.linkAll')}
              checked={st.linkAll}
              onchange={(v) => setSetting({ linkAll: v })}
            />
          </div>
          <p class="note">{t('set.linkAllNote')}</p>
          <div class="set">
            <Switch
              label={t('set.selfUpdate')}
              checked={st.selfUpdate}
              onchange={(v) => setSetting({ selfUpdate: v })}
            />
          </div>
          <p class="note">{t('set.selfUpdateNote')}</p>
          <div class="set">
            <span>
              <b>{t('set.version', { v: s?.version ?? '' })}</b><br /><small class="muted">{updStatus}</small>
            </span>
            <Button disabled={s?.update.checking} onclick={() => act('update/check')}>
              {t('update.check')}
            </Button>
          </div>
        </Card>
      {:else}
        <Card>
          <h2 class="cap">{t('set.clash')}</h2>
          <p class="muted lead">{t('set.clashNote')}</p>
          {#if s?.controller}
            <label class="field">
              {t('set.controller')}<input type="text" readonly value={s.controller} />
            </label>
            <label class="field">{t('set.secret')}<input type="text" readonly value={s.secret} /></label>
          {:else}
            <p class="muted">{t('set.clashOff')}</p>
          {/if}
        </Card>
        <Card>
          <label class="field">
            {t('set.testUrl')}<input
              type="text"
              spellcheck="false"
              value={st.testUrl}
              onchange={save('testUrl')}
            /><span>{t('set.testUrlNote')}</span>
          </label>
          <label class="field">
            {t('set.mirror')}<input
              type="text"
              spellcheck="false"
              placeholder="https://your-mirror.example"
              value={st.mirror}
              onchange={save('mirror')}
            /><span>{t('set.mirrorNote')}</span>
          </label>
        </Card>
        <div class="foot">
          <span class="muted">
            Sharkoxy {s?.version}{s?.core.version ? ` · sing-box ${s.core.version}` : ''}
          </span>
          <Button variant="danger" onclick={quit}>{t('set.quit')}</Button>
        </div>
      {/if}
    </div>
  {/key}
</div>

<style>
  .head {
    margin-bottom: 16px;
  }
  .tabs {
    position: relative;
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    max-width: 560px;
    margin-bottom: 18px;
    padding: 3px;
    border-radius: calc(var(--theme-radius-control, 10px) + 3px);
    background: var(--color-surface-sunken);
    border: 1px solid var(--color-border);
  }
  .tabs button {
    position: relative;
    z-index: 1;
    min-height: 34px;
    border: 0;
    background: none;
    color: var(--color-text-muted);
    font-weight: 600;
    cursor: pointer;
    transition: color 250ms;
  }
  .tabs button[aria-selected='true'] {
    color: var(--color-text);
  }
  .ink {
    position: absolute;
    top: 3px;
    bottom: 3px;
    left: 3px;
    width: calc((100% - 6px) / 4);
    border-radius: var(--theme-radius-control, 10px);
    background: var(--color-surface-raised);
    box-shadow: var(--elevation-1, 0 1px 3px rgba(0, 0, 0, 0.2));
    transform: translateX(calc(var(--n) * 100%));
    transition: transform 380ms cubic-bezier(0.3, 1.4, 0.5, 1);
  }
  .panels {
    display: grid;
    overflow: hidden;
    padding: 6px 10px 14px;
    margin: -6px -10px 0;
  }
  .panel {
    grid-area: 1 / 1;
    display: grid;
    gap: 16px;
    align-content: start;
  }
  .lead {
    margin: 6px 0 14px;
    font-size: 13px;
  }
  .set {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 12px;
    margin-top: 14px;
    padding-top: 12px;
    border-top: 1px solid var(--color-border);
  }
  .set :global(.switch) {
    flex: 1;
  }
  .note {
    margin-top: 2px;
    font-size: 12px;
    color: var(--color-text-muted);
  }
  .field {
    display: grid;
    gap: 6px;
    margin-top: 12px;
  }
  .field span {
    font-size: 12px;
    color: var(--color-text-muted);
  }
  .field input,
  .field textarea {
    width: 100%;
    padding: 9px 11px;
    border: var(--theme-outline-width, 1px) solid var(--color-border);
    border-radius: var(--theme-radius-control, 8px);
    background: var(--color-surface-sunken);
    color: var(--color-text);
    user-select: text;
  }
  .field textarea {
    min-height: 76px;
    resize: vertical;
  }
  .foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }
  :global([data-theme='arcade']) .tabs,
  :global([data-theme='arcade']) .ink {
    border-radius: 0;
  }
  :global([data-theme='arcade']) .tabs button {
    font:
      9px 'Press Start 2P',
      monospace;
    text-transform: uppercase;
  }
  :global([data-theme='arcade']) .ink {
    background: #ffec27;
    transition-timing-function: steps(4, end);
  }
  :global([data-theme='arcade']) .tabs button[aria-selected='true'] {
    color: #000;
  }
  :global([data-theme='midnight']) .tabs,
  :global([data-theme='midnight']) .ink {
    border-radius: 0;
  }
  :global([data-theme='tokyo']) .ink {
    background: linear-gradient(90deg, rgba(255, 43, 214, 0.35), rgba(41, 240, 255, 0.25));
    box-shadow:
      0 0 16px rgba(255, 43, 214, 0.45),
      inset 0 0 0 1px #ff2bd6;
  }
  :global([data-theme='vigilante']) .ink {
    border-radius: 2px;
    background: #ffc800;
  }
  :global([data-theme='vigilante']) .tabs button {
    text-transform: uppercase;
    letter-spacing: 0.12em;
    font-family: 'Bahnschrift', var(--font-sans);
  }
  :global([data-theme='vigilante']) .tabs button[aria-selected='true'] {
    color: #0a0a0a;
  }
  @media (prefers-reduced-motion: reduce) {
    .ink {
      transition: none;
    }
  }
</style>
