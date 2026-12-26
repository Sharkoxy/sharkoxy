<script lang="ts">
  import type { Snippet } from 'svelte';
  let {
    tone = 'neutral',
    children,
  }: { tone?: 'neutral' | 'success' | 'warning' | 'danger'; children: Snippet } = $props();
</script>

<span class="badge {tone}"><span class="dot" aria-hidden="true"></span>{@render children()}</span>

<style>
  .badge {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    padding: 2px var(--space-3) 2px var(--space-2);
    border-radius: var(--radius-pill);
    font-size: var(--text-caption);
    line-height: var(--leading-caption);
    font-weight: var(--weight-semibold);
    background: var(--color-surface-sunken);
    color: var(--color-text-muted);
    border: 1px solid var(--color-border);
  }
  .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: currentColor;
  }
  .success {
    background: var(--color-success-surface);
    color: var(--color-success);
    border-color: transparent;
  }
  .warning {
    background: var(--color-warning-surface);
    color: var(--color-warning);
    border-color: transparent;
  }
  .danger {
    background: var(--color-danger-surface);
    color: var(--color-danger);
    border-color: transparent;
  }
</style>
