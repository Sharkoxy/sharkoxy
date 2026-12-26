<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { HTMLButtonAttributes } from 'svelte/elements';

  type Props = HTMLButtonAttributes & {
    variant?: 'primary' | 'secondary' | 'subtle' | 'danger';
    size?: 'md' | 'lg';
    busy?: boolean;
    children: Snippet;
  };
  let { variant = 'secondary', size = 'md', busy = false, children, ...rest }: Props = $props();
</script>

<button class="btn {variant} {size}" aria-busy={busy} {...rest}>
  {#if busy}<span class="spinner" aria-hidden="true"></span>{/if}
  {@render children()}
</button>

<style>
  .btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: var(--space-2);
    min-height: var(--control-height);
    padding: 0 var(--space-4);
    border-radius: var(--theme-radius-control, var(--radius-md));
    border: var(--theme-outline-width, 1px) solid var(--color-border);
    box-shadow: var(--theme-button-bevel, none);
    font-weight: var(--weight-semibold);
    white-space: nowrap;
    transition:
      background-color var(--duration-fast) var(--ease-standard),
      border-color var(--duration-fast) var(--ease-standard),
      transform var(--duration-fast) var(--ease-standard);
  }
  .btn:active:not(:disabled) {
    transform: scale(0.98);
  }
  .btn:disabled {
    color: var(--color-text-disabled);
    background: var(--color-surface-sunken);
    border-color: var(--color-border);
  }
  .lg {
    min-height: var(--control-height-lg);
    padding: 0 var(--space-6);
    font-size: var(--text-body);
  }
  .primary {
    background: var(--color-accent);
    border-color: var(--color-accent);
    color: var(--color-on-accent);
  }
  .primary:hover:not(:disabled) {
    background: var(--color-accent-hover);
  }
  .secondary {
    background: var(--color-surface-raised);
    color: var(--color-text);
  }
  .secondary:hover:not(:disabled) {
    background: var(--color-surface-hover);
  }
  .subtle {
    background: transparent;
    border-color: transparent;
    color: var(--color-text);
  }
  .subtle:hover:not(:disabled) {
    background: var(--color-surface-hover);
  }
  .danger {
    background: var(--color-surface-raised);
    color: var(--color-danger);
    border-color: var(--color-danger);
  }
  .danger:hover:not(:disabled) {
    background: var(--color-danger-surface);
  }
  .spinner {
    width: 14px;
    height: 14px;
    border-radius: 50%;
    border: 2px solid currentColor;
    border-right-color: transparent;
    animation: spin 0.8s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .spinner {
      animation-duration: 2.4s;
    }
  }
</style>
