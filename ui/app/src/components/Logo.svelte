<script lang="ts">
  // The 1.9.1 pixel shark logo, alive: it blinks, its thumb wiggles now and then, and each theme dresses
  // it (neon glow in Tokyo, a dark plate in Vigilante, grey in Midnight). Decorative only.
  import raw from '../lib/classic/logo.svg?raw';

  let { size = 28, cheer = false }: { size?: number; cheer?: boolean } = $props();

  type Run = { x: number; y: number; w: number; c: string };
  const runs: Run[] = [
    ...raw.matchAll(/<rect x="(\d+)" y="(\d+)" width="(\d+)" height="1" fill="(#[0-9a-f]+)"/g),
  ].map((m) => ({ x: +m[1]!, y: +m[2]!, w: +m[3]!, c: m[4]! }));
  const body = runs.filter((r) => r.x < 21);
  const thumb = runs.filter((r) => r.x >= 21);
</script>

<svg
  class="logo"
  class:cheer
  viewBox="0 0 32 32"
  width={size}
  height={size}
  shape-rendering="crispEdges"
  aria-hidden="true"
  focusable="false"
>
  <rect class="plate" width="32" height="32" />
  <g class="body">
    {#each body as r, i (i)}<rect x={r.x} y={r.y} width={r.w} height="1" fill={r.c} />{/each}
    <!-- eyelids: body-coloured bars that close over both eyes for a moment -->
    <g class="lids">
      <rect x="6" y="16" width="2" height="3" fill="#29adff" /><rect
        x="16"
        y="16"
        width="2"
        height="3"
        fill="#29adff"
      />
    </g>
  </g>
  <g class="thumb">
    {#each thumb as r, i (i)}<rect x={r.x} y={r.y} width={r.w} height="1" fill={r.c} />{/each}
  </g>
</svg>

<style>
  .logo {
    display: block;
    flex: none;
    image-rendering: pixelated;
    overflow: visible;
  }
  .plate {
    fill: var(--shark-backdrop, #7e2553);
  }
  .lids {
    opacity: 0;
    animation: lid 5.2s steps(1) infinite;
  }
  .thumb {
    transform-origin: 24px 28px;
    animation: thumb 7s ease-in-out infinite;
  }
  .body {
    animation: bob 3.4s steps(2) infinite;
  }
  .cheer .thumb {
    animation: thumb-cheer 0.5s ease-in-out 4;
  }
  @keyframes lid {
    0%,
    93% {
      opacity: 0;
    }
    94%,
    97% {
      opacity: 1;
    }
  }
  @keyframes thumb {
    0%,
    86%,
    100% {
      transform: rotate(0);
    }
    90% {
      transform: rotate(-10deg);
    }
    94% {
      transform: rotate(6deg);
    }
  }
  @keyframes thumb-cheer {
    50% {
      transform: rotate(-14deg) translateY(-1px);
    }
  }
  @keyframes bob {
    50% {
      transform: translateY(0.5px);
    }
  }
  :global([data-theme='clean-light']) .logo,
  :global([data-theme='clean-dark']) .logo {
    border-radius: 22%;
    clip-path: inset(0 round 22%);
  }
  :global([data-theme='midnight']) .logo {
    filter: grayscale(1) contrast(1.1);
  }
  :global([data-theme='tokyo']) .logo {
    filter: drop-shadow(0 0 3px #ff2bd6) drop-shadow(0 0 8px rgba(41, 240, 255, 0.6));
    border-radius: 20%;
    clip-path: inset(0 round 20%);
  }
  :global([data-theme='vigilante']) .logo {
    filter: drop-shadow(0 0 0 #000) drop-shadow(0 0 6px rgba(255, 200, 0, 0.35));
  }
  @media (prefers-reduced-motion: reduce) {
    .lids,
    .thumb,
    .body {
      animation: none;
    }
  }
</style>
