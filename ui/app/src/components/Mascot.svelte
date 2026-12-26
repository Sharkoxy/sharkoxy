<script lang="ts">
  // The original 1.9.1 pixel shark in six moods (SVGs made by tools/mkicons). Decorative: the status text
  // next to it says the same thing in words. Motion lives inside the SVGs; with Animations Off (or Reduced,
  // except for the celebrate and error reactions) the same SVG is shown as a still frame.
  import idle from '../assets/mascot/idle.svg?raw';
  import connecting from '../assets/mascot/connecting.svg?raw';
  import connected from '../assets/mascot/connected.svg?raw';
  import error from '../assets/mascot/error.svg?raw';
  import sleeping from '../assets/mascot/sleeping.svg?raw';
  import celebrate from '../assets/mascot/celebrate.svg?raw';
  import type { Mood } from '../lib/mood';
  import { prefs } from '../lib/prefs.svelte';
  import { awake } from '../lib/awake.svelte';

  let { mood = 'idle', size = 160 }: { mood?: Mood; size?: number } = $props();
  const raw: Record<Mood, string> = { idle, connecting, connected, error, sleeping, celebrate };
  const url = (svg: string): string => `data:image/svg+xml,${encodeURIComponent(svg)}`;
  const still = (svg: string): string =>
    svg.replace('</style>', '*{animation:none!important}.fb,.bl{opacity:0}</style>');
  // ...and only in the short bursts of awake.play; connecting is progress, so it moves while someone looks
  const moves = $derived(
    (prefs.motion === 'full' || (prefs.motion === 'reduced' && (mood === 'celebrate' || mood === 'error'))) &&
      (awake.play || (mood === 'connecting' && awake.active)),
  );
  const src = $derived(url(moves ? raw[mood] : still(raw[mood])));
</script>

<img
  class="mascot"
  {src}
  alt=""
  aria-hidden="true"
  draggable="false"
  width={size}
  height={Math.round(size * 0.8)}
/>

<style>
  .mascot {
    display: block;
    flex: none;
    image-rendering: pixelated;
    user-select: none;
  }
</style>
