<script lang="ts">
  // Subscriptions (profiles): list, update, turn off, remove, and add a new one by pasting a link.
  import Card from '../components/Card.svelte';
  import Button from '../components/Button.svelte';
  import Scene from '../components/Scene.svelte';
  import Dialog from '../components/Dialog.svelte';
  import { engine, act } from '../lib/engine.svelte';
  import { api } from '../lib/api';
  import { t, tn } from '../lib/i18n.svelte';

  const s = $derived(engine.state);
  const P = $derived(s?.profiles ?? []);
  const fetching = $derived(s?.busy === 'updating');
  let adding = $state(false);
  let name = $state('');
  let input = $state('');
  let hint = $state('');

  async function paste(): Promise<void> {
    try {
      const r = await api.post<{ text: string }>('clipboard', {});
      if (r.text) input = r.text;
      else hint = t('prof.clipEmpty');
    } catch {
      hint = t('prof.clipEmpty');
    }
  }
  async function save(): Promise<void> {
    const v = input.trim();
    if (!v) return;
    if (await act('profile', { action: 'add', input: v, name: name.trim() })) {
      adding = false;
      input = name = hint = '';
    }
  }
  // removing asks first, in the app's own themed dialog
  let removing = $state<string | null>(null);
  function remove(id: string): void {
    removing = id;
  }
  function confirmRemove(): void {
    if (removing) void act('profile', { action: 'remove', id: removing });
    removing = null;
  }
</script>

<header class="head rise" style:--i={0}>
  <h1 class="text-title">{t('nav.profiles')}</h1>
  <div class="acts">
    {#if P.length > 1}<Button disabled={!!s?.busy} onclick={() => act('profile', { action: 'updateAll' })}>
        {t('prof.updateAll')}
      </Button>{/if}
    {#if P.length && !adding}<Button variant="primary" onclick={() => (adding = true)}>
        {t('prof.add')}
      </Button>{/if}
  </div>
</header>

{#if !P.length || adding}
  <Card i={1}>
    <div class="edit">
      {#if !P.length}<div class="art"><Scene name="paste" /></div>{/if}
      <h2 class="cap">{P.length ? t('prof.another') : t('prof.new')}</h2>
      <p class="muted">{t('prof.help')}</p>
      <input
        type="text"
        placeholder={t('prof.name')}
        aria-label={t('prof.name')}
        maxlength="40"
        spellcheck="false"
        bind:value={name}
      />
      <textarea
        rows="4"
        placeholder="https://… vless://… trojan://…"
        aria-label={t('prof.input')}
        spellcheck="false"
        bind:value={input}></textarea>
      {#if hint}<p class="muted small">{hint}</p>{/if}
      <div class="row">
        <Button onclick={paste}>{t('prof.paste')}</Button>
        {#if P.length}<Button onclick={() => (adding = false)}>{t('btn.cancel')}</Button>{/if}
        <Button variant="primary" busy={fetching} disabled={fetching || !input.trim()} onclick={save}>
          {fetching ? t('prof.saving') : t('prof.save')}
        </Button>
      </div>
    </div>
  </Card>
{/if}

<ul class="profiles">
  {#each P as p, i (p.id)}
    <li class="rise" style:--i={i + 2}>
      <Card>
        <div class="prof" class:off={p.off}>
          <span class="ico" aria-hidden="true">{p.name.slice(0, 1).toUpperCase()}</span>
          <div class="meta">
            <b>{p.name}</b>
            <span class="muted">
              {p.off ? t('prof.off') : tn('home.servers', p.count)}{p.updated ? ` · ${p.updated}` : ''}
            </span>
          </div>
          <div class="acts">
            {#if p.refreshable}
              <Button disabled={!!s?.busy} onclick={() => act('profile', { action: 'update', id: p.id })}>
                {t('prof.update')}
              </Button>
            {/if}
            <Button disabled={!!s?.busy} onclick={() => act('profile', { action: 'toggle', id: p.id })}>
              {p.off ? t('prof.turnOn') : t('prof.off')}
            </Button>
            <Button
              variant="danger"
              disabled={!!s?.busy}
              onclick={() => remove(p.id)}
              aria-label={t('prof.remove')}
              title={t('prof.remove')}
            >
              ✕
            </Button>
          </div>
        </div>
      </Card>
    </li>
  {/each}
</ul>

<Dialog open={removing !== null} title={t('prof.confirmTitle')} onclose={() => (removing = null)}>
  <p>{t('prof.confirm')}</p>
  <p class="muted">{P.find((p) => p.id === removing)?.name ?? ''}</p>
  {#snippet actions()}
    <Button onclick={() => (removing = null)}>{t('btn.cancel')}</Button>
    <Button variant="danger" onclick={confirmRemove}>{t('prof.remove')}</Button>
  {/snippet}
</Dialog>

<style>
  .head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 20px;
  }
  .acts,
  .row {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  .row {
    justify-content: flex-end;
  }
  .edit {
    display: grid;
    gap: 12px;
  }
  .art {
    display: flex;
    justify-content: center;
  }
  input,
  textarea {
    width: 100%;
    padding: 10px 12px;
    border: var(--theme-outline-width, 1px) solid var(--color-border);
    border-radius: var(--theme-radius-control, 10px);
    background: var(--color-surface-sunken);
    color: var(--color-text);
    resize: vertical;
  }
  input:focus,
  textarea:focus {
    outline: 2px solid var(--color-accent);
    outline-offset: 1px;
  }
  .small {
    font-size: var(--text-caption);
  }
  .profiles {
    display: grid;
    gap: 12px;
    margin: 16px 0 0;
    padding: 0;
    list-style: none;
  }
  .prof {
    display: flex;
    align-items: center;
    gap: 14px;
    transition: opacity 300ms;
  }
  .prof.off {
    opacity: 0.55;
  }
  .ico {
    display: grid;
    place-items: center;
    flex: none;
    width: 40px;
    height: 40px;
    border-radius: var(--theme-radius-control, 10px);
    background: var(--color-accent);
    color: var(--color-on-accent);
    font-weight: 700;
    font-size: 18px;
  }
  .meta {
    flex: 1;
    min-width: 0;
  }
  .meta b,
  .meta span {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .meta span {
    font-size: var(--text-caption);
  }
  :global([data-theme='arcade']) .ico {
    border-radius: 0;
    font-family: 'Press Start 2P', monospace;
    font-size: 14px;
    box-shadow: 0 0 0 3px #000;
  }
  :global([data-theme='tokyo']) .ico {
    box-shadow: 0 0 14px rgba(255, 43, 214, 0.6);
  }
</style>
