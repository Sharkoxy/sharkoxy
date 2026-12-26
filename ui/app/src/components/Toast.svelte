<script lang="ts">
  // One short message at the bottom of the window with a little shark scene (server switch, errors).
  import Scene, { type SceneName } from './Scene.svelte';

  export type ToastMsg = { id: number; scene: SceneName; title: string; text: string; act?: () => void };
  let { msg, onclose }: { msg: ToastMsg | null; onclose: () => void } = $props();

  $effect(() => {
    if (!msg) return;
    const id = setTimeout(onclose, 6500);
    return () => clearTimeout(id);
  });
</script>

{#if msg}
  {#key msg.id}
    <div class="wrap" role="status">
      <button
        class="toast"
        onclick={() => {
          msg.act?.();
          onclose();
        }}
      >
        <Scene name={msg.scene} width={msg.scene === 'switch' ? 192 : 108} height={60} />
        <span><b>{msg.title}</b><span>{msg.text}</span></span>
      </button>
    </div>
  {/key}
{/if}

<style>
  .toast {
    position: fixed;
    left: 50%;
    bottom: calc(var(--statusbar-height) + 14px);
    z-index: 70;
    display: flex;
    align-items: center;
    gap: 12px;
    max-width: calc(100vw - 24px);
    padding: 10px 16px 10px 10px;
    border: 1px solid var(--color-border);
    border-radius: 14px;
    background: var(--color-surface-raised);
    color: var(--color-text);
    text-align: start;
    box-shadow: 0 10px 34px rgba(0, 0, 0, 0.4);
    transform: translateX(-50%);
    animation: up 420ms var(--ease-decelerate);
    cursor: pointer;
  }
  b {
    display: block;
    font-size: 14px;
  }
  span span {
    display: block;
    margin-top: 2px;
    font-size: 12px;
    color: var(--color-text-muted);
  }
  @keyframes up {
    from {
      opacity: 0;
      transform: translate(-50%, 28px) scale(0.96);
    }
  }
  :global([data-theme='arcade']) .toast {
    border: 3px solid #5f574f;
    border-radius: 0;
    background: #0a0f2e;
    box-shadow: 4px 4px 0 #000;
    animation-timing-function: steps(4, end);
  }
  :global([data-theme='midnight']) .toast {
    border-radius: 0;
  }
  :global([data-theme='tokyo']) .toast {
    border-color: #ff2bd6;
    box-shadow: 0 0 26px rgba(255, 43, 214, 0.35);
  }
  :global([data-theme='vigilante']) .toast {
    border-radius: 3px;
    border-top: 2px solid #ffc800;
  }
  @media (prefers-reduced-motion: reduce) {
    .toast {
      animation: none;
    }
  }
</style>
