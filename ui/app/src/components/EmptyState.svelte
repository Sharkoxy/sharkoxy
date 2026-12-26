<script lang="ts">
  import Icon, { type IconName } from './Icon.svelte';
  let { icon, title, body }: { icon: IconName; title: string; body: string } = $props();
</script>

<div class="empty">
  <span class="icon"><Icon name={icon} size={32} /></span>
  <h2 class="text-subtitle">{title}</h2>
  <p class="muted">{body}</p>
</div>

<style>
  .empty {
    display: grid;
    justify-items: center;
    gap: var(--space-2);
    padding: var(--space-10) var(--space-6);
    text-align: center;
    max-width: 440px;
    margin: var(--space-10) auto;
  }
  .icon {
    display: grid;
    place-items: center;
    width: 64px;
    height: 64px;
    margin-bottom: var(--space-2);
    border-radius: var(--radius-xl);
    background: var(--color-surface-raised);
    border: 1px solid var(--color-border);
    color: var(--color-accent-text);
  }
</style>
