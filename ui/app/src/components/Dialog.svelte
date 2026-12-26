<script lang="ts">
  // A modal sheet on the native <dialog>: focus stays inside, Escape closes (when allowed), it opens with
  // the theme's own entrance (zoom, pixel steps, neon flicker or a shadow sweep).
  import type { Snippet } from 'svelte';

  let {
    open,
    title,
    onclose,
    wide = false,
    children,
    actions,
  }: {
    open: boolean;
    title: string;
    onclose?: () => void;
    wide?: boolean;
    children: Snippet;
    actions?: Snippet;
  } = $props();

  let el: HTMLDialogElement;
  $effect(() => {
    if (open && !el.open) el.showModal();
    else if (!open && el.open) el.close();
  });
</script>

<dialog
  bind:this={el}
  class:wide
  aria-label={title}
  oncancel={(e) => {
    e.preventDefault();
    onclose?.();
  }}
>
  <header><h2>{title}</h2></header>
  <div class="body">{@render children()}</div>
  {#if actions}<footer>{@render actions()}</footer>{/if}
</dialog>

<style>
  dialog {
    width: min(560px, calc(100vw - 40px));
    max-height: calc(100vh - 40px);
    padding: 0;
    border: var(--theme-border-width, 1px) solid var(--theme-card-edge, var(--color-border));
    border-radius: calc(var(--theme-radius-card, 12px) + 2px);
    background: var(--color-surface-raised);
    color: var(--color-text);
    box-shadow: 0 24px 70px rgba(0, 0, 0, 0.45);
    overflow: auto;
  }
  dialog.wide {
    width: min(720px, calc(100vw - 40px));
  }
  dialog[open] {
    animation: in 300ms var(--ease-decelerate);
  }
  dialog::backdrop {
    background: rgba(0, 0, 0, 0.45);
    backdrop-filter: blur(6px);
    animation: fade 260ms ease;
  }
  @keyframes in {
    from {
      opacity: 0;
      transform: translateY(16px) scale(0.96);
    }
  }
  @keyframes fade {
    from {
      opacity: 0;
    }
  }
  header {
    position: sticky;
    top: 0;
    z-index: 2;
    padding: var(--space-5) var(--space-6) var(--space-3);
    background: var(--color-surface-raised);
  }
  h2 {
    font-family: var(--font-display);
    font-size: 18px;
    font-weight: 650;
  }
  .body {
    padding: 0 var(--space-6) var(--space-4);
  }
  footer {
    display: flex;
    justify-content: flex-end;
    flex-wrap: wrap;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-6) var(--space-5);
  }
  :global([data-theme='arcade']) dialog {
    border: 0;
    border-radius: 0;
    background: #1d2b53;
    box-shadow:
      0 0 0 4px #83769c,
      0 0 0 8px #000;
  }
  :global([data-theme='arcade']) dialog[open] {
    animation: in-px 320ms steps(4, end);
  }
  :global([data-theme='arcade']) header {
    background: #1d2b53;
  }
  :global([data-theme='arcade']) h2 {
    font:
      14px/1.5 'Press Start 2P',
      monospace;
    color: #ffec27;
    text-shadow: 3px 3px 0 #7e2553;
  }
  @keyframes in-px {
    from {
      clip-path: inset(50% 0 50% 0);
    }
  }
  :global([data-theme='midnight']) dialog {
    border-radius: 0;
    background: #0b0b0b;
  }
  :global([data-theme='midnight']) header {
    background: #0b0b0b;
  }
  :global([data-theme='tokyo']) dialog {
    background: rgba(20, 12, 46, 0.96);
    box-shadow:
      0 0 0 1px #ff2bd6,
      0 0 40px rgba(255, 43, 214, 0.35),
      0 24px 70px rgba(0, 0, 0, 0.6);
  }
  :global([data-theme='tokyo']) dialog[open] {
    animation: in-neon 520ms linear;
  }
  :global([data-theme='tokyo']) header {
    background: transparent;
  }
  :global([data-theme='tokyo']) h2 {
    letter-spacing: 0.16em;
    text-transform: uppercase;
    text-shadow: 0 0 8px #ff2bd6;
  }
  @keyframes in-neon {
    0% {
      opacity: 0;
      transform: scaleY(0.03);
    }
    25% {
      opacity: 1;
      transform: none;
    }
    35% {
      opacity: 0.3;
    }
    50%,
    100% {
      opacity: 1;
    }
  }
  :global([data-theme='vigilante']) dialog {
    border-top: 3px solid #ffc800;
    border-radius: 3px;
  }
  :global([data-theme='vigilante']) dialog[open] {
    animation: in-shade 460ms var(--ease-decelerate);
  }
  :global([data-theme='vigilante']) h2 {
    font-family: 'Bahnschrift', var(--font-display);
    letter-spacing: 0.16em;
    text-transform: uppercase;
  }
  @keyframes in-shade {
    from {
      clip-path: polygon(0 0, 0 0, 0 100%, 0 100%);
    }
    to {
      clip-path: polygon(0 0, 100% 0, 100% 100%, 0 100%);
    }
  }
  @media (prefers-reduced-motion: reduce) {
    dialog[open],
    dialog::backdrop,
    :global([data-theme]) dialog[open] {
      animation: none;
    }
  }
</style>
