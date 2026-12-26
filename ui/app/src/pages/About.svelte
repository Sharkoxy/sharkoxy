<script lang="ts">
  // About, written as the owner (first person). Also shown once as "Welcome aboard!" after the first connection.
  import Card from '../components/Card.svelte';
  import Button from '../components/Button.svelte';
  import Logo from '../components/Logo.svelte';
  import { engine } from '../lib/engine.svelte';
  import { t } from '../lib/i18n.svelte';
  import { openExternal } from '../lib/shell';
  import { prefs } from '../lib/prefs.svelte';
  import { api } from '../lib/api';
  import { toastHub } from '../lib/toast.svelte';

  let { welcome = false }: { welcome?: boolean } = $props();
  const EMAIL = 'bookcollectionforcloud@gmail.com';
  const s = $derived(engine.state);
  let copied = $state(false);
  let saving = $state(false);

  async function saveDiagnostics(): Promise<void> {
    if (saving) return;
    saving = true;
    try {
      const { path } = await api.post<{ path: string }>('diagnostics/save');
      toastHub.show(t('about.diagSaved'), path);
    } catch (e) {
      toastHub.show(t('about.diagError'), e instanceof Error ? e.message : String(e), 'knight');
    } finally {
      saving = false;
    }
  }

  async function copy(): Promise<void> {
    try {
      await navigator.clipboard.writeText(EMAIL);
      copied = true;
      setTimeout(() => (copied = false), 1500);
    } catch {
      /* the address stays selectable */
    }
  }
</script>

<div class="about">
  <div class="hero rise" style:--i={0}>
    <Logo size={112} cheer={welcome} />
    <h1>{welcome ? t('about.welcome') : 'SHARKOXY'}</h1>
    <p class="muted num">
      {s?.version ? t('set.version', { v: s.version }) : ''}{s?.core.version
        ? ` · sing-box ${s.core.version}`
        : ''}
    </p>
  </div>
  <Card i={1}>
    <p>{t('about.thanks')}</p>
    <p>{t('about.care')}</p>
  </Card>
  <Card i={2}>
    <h2 class="cap">{t('about.by')}</h2>
    <p class="who">SHAHRIAR RAHMAN</p>
    <p class="muted">{t('about.ask')}</p>
    <p class="mail">{EMAIL}</p>
    <div class="row">
      <Button onclick={copy}>{copied ? t('btn.copied') : t('about.copy')}</Button>
      <Button variant="primary" onclick={() => openExternal(`mailto:${EMAIL}`)}>{t('about.write')}</Button>
    </div>
  </Card>
  <p class="muted small rise" style:--i={3}>{t('about.license')}<br />{t('about.notAff')}</p>
  <div class="row rise" style:--i={4}>
    <Button onclick={() => (prefs.wizard = true)}>{t('about.rerun')}</Button>
    <Button onclick={saveDiagnostics} disabled={saving}>
      {saving ? t('about.diagBusy') : t('about.diag')}
    </Button>
  </div>
</div>

<style>
  .about {
    display: grid;
    gap: 16px;
    max-width: 620px;
    margin: 0 auto;
    text-align: center;
  }
  .hero {
    display: grid;
    justify-items: center;
    gap: 8px;
    padding: 10px 0;
  }
  h1 {
    font-family: var(--font-display);
    font-size: 26px;
    font-weight: 700;
    letter-spacing: 0.04em;
  }
  p + p {
    margin-top: 10px;
  }
  .who {
    margin-top: 8px;
    font-size: 17px;
    font-weight: 700;
    color: var(--color-success);
  }
  .mail {
    color: var(--color-accent-text);
    user-select: text;
    word-break: break-all;
  }
  .row {
    display: flex;
    justify-content: center;
    gap: 10px;
    margin-top: 12px;
  }
  .small {
    font-size: 12px;
  }
  :global([data-theme='arcade']) h1 {
    font:
      18px/1.6 'Press Start 2P',
      monospace;
    color: #ffec27;
    text-shadow: 3px 3px 0 #7e2553;
  }
  :global([data-theme='tokyo']) h1 {
    letter-spacing: 0.3em;
    color: #ff7ae6;
    text-shadow:
      0 0 10px #ff2bd6,
      0 0 30px #ff2bd6;
  }
  :global([data-theme='vigilante']) h1 {
    font-family: 'Bahnschrift', var(--font-display);
    letter-spacing: 0.3em;
    color: #ffc800;
  }
</style>
