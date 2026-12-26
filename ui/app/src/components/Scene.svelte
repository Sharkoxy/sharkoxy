<script lang="ts">
  // One of the little 1.9.1 shark scenes (knight on errors, builder while the core downloads, parcel for an
  // update, lookout when the internet is down, paste when there is no subscription, the dash on a switch).
  // The markup is our own static art from lib/classic/scenes.json, never engine or user text.
  import scenes from '../lib/classic/scenes.json';

  export type SceneName = keyof typeof scenes;
  let { name, width = 216, height = 120 }: { name: SceneName; width?: number; height?: number } = $props();
</script>

<div class="scene" style:width="{width}px" style:height="{height}px" aria-hidden="true">
  <!-- eslint-disable-next-line svelte/no-at-html-tags -->
  {@html scenes[name]}
</div>

<style>
  .scene {
    flex: none;
    image-rendering: pixelated;
  }
</style>
