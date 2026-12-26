<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icon from './Icon.svelte';
  let {
    tone = 'danger',
    children,
    action,
  }: { tone?: 'danger' | 'warning'; children: Snippet; action?: Snippet } = $props();
</script>

<div class="banner {tone}" role="alert">
  <Icon name="alert" />
  <div class="body">{@render children()}</div>
  {#if action}{@render action()}{/if}
</div>

<style>
  .banner {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-lg);
    border: 1px solid currentColor;
  }
  .body {
    flex: 1;
    color: var(--color-text);
    user-select: text;
  }
  .danger {
    background: var(--color-danger-surface);
    color: var(--color-danger);
  }
  .warning {
    background: var(--color-warning-surface);
    color: var(--color-warning);
  }
</style>
