<script lang="ts">
  import type { Snippet } from 'svelte';
  let {
    title,
    children,
    class: cls = '',
    i,
  }: { title?: string; children: Snippet; class?: string; i?: number } = $props();
</script>

<section class="card {cls}" class:rise={i !== undefined} style:--i={i} aria-label={title}>
  {#if title}<h2 class="title">{title}</h2>{/if}
  {@render children()}
</section>

<style>
  .card {
    position: relative;
    background: var(--color-surface-raised);
    border: var(--theme-border-width, 1px) solid var(--theme-card-edge, var(--color-border));
    border-radius: var(--theme-radius-card, var(--radius-lg));
    padding: var(--space-5);
    box-shadow: var(--theme-shadow, var(--elevation-1));
  }
  .title {
    font-size: var(--text-body);
    font-weight: var(--weight-semibold);
    margin-bottom: var(--space-3);
  }
</style>
