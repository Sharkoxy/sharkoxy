<script lang="ts">
  // The theme cards (Settings and the first-start chooser). Each card shows a small live preview of the
  // look; picking one grows the new theme over the window from the card you clicked.
  import { t } from '../lib/i18n.svelte';
  import { theme, setTheme, type ThemeMode } from '../lib/theme.svelte';
  import type { Key } from '../lib/i18n.svelte';

  type Opt = { id: ThemeMode; name: Key; note: Key; cls: string };
  const opts: Opt[] = [
    { id: 'system', name: 'look.clean', note: 'look.cleanNote', cls: 'ap' },
    { id: 'midnight', name: 'theme.midnight', note: 'look.midnightNote', cls: 'vd' },
    { id: 'arcade', name: 'look.arcade', note: 'look.arcadeNote', cls: 'px' },
    { id: 'tokyo', name: 'look.tokyo', note: 'look.tokyoNote', cls: 'tk' },
    { id: 'vigilante', name: 'look.vigilante', note: 'look.vigilanteNote', cls: 'vg' },
    { id: 'washi', name: 'look.washi', note: 'look.washiNote', cls: 'wa' },
    { id: 'zen', name: 'look.zen', note: 'look.zenNote', cls: 'zn' },
    { id: 'contrast', name: 'theme.contrast', note: 'look.contrastNote', cls: 'hc' },
  ];
  const isClean = (m: ThemeMode): boolean => m === 'system' || m === 'light' || m === 'dark';
  const current = (o: Opt): boolean => (o.id === 'system' ? isClean(theme.mode) : theme.mode === o.id);

  function pick(o: Opt, e: MouseEvent): void {
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
    const at = { x: r.left + r.width / 2, y: r.top + r.height / 2 };
    setTheme(o.id === 'system' && isClean(theme.mode) ? theme.mode : o.id, at);
  }
</script>

<div class="looks" role="radiogroup" aria-label={t('set.look')}>
  {#each opts as o, i (o.id)}
    <button class="opt" role="radio" aria-checked={current(o)} style:--i={i} onclick={(e) => pick(o, e)}>
      <span class="prev {o.cls}" aria-hidden="true"><i></i><s></s></span>
      <b>{t(o.name)}</b>
      <small>{t(o.note)}</small>
    </button>
  {/each}
</div>

<style>
  .looks {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(190px, 1fr));
    gap: 14px;
  }
  .opt {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 10px 10px 12px;
    border: 2px solid transparent;
    border-radius: 14px;
    background: var(--color-surface-sunken);
    color: var(--color-text);
    text-align: start;
    cursor: pointer;
    transition:
      transform 200ms var(--ease-standard),
      border-color 200ms,
      box-shadow 200ms;
    animation: sx-rise 420ms var(--ease-decelerate) both;
    animation-delay: calc(var(--i) * 60ms);
  }
  .opt:hover {
    transform: translateY(-3px);
    border-color: var(--color-border-strong);
  }
  .opt[aria-checked='true'] {
    border-color: var(--color-accent);
    box-shadow: 0 0 0 3px color-mix(in srgb, var(--color-accent) 25%, transparent);
  }
  small {
    color: var(--color-text-muted);
    font-size: 12px;
    line-height: 1.35;
  }
  .prev {
    position: relative;
    display: grid;
    place-items: center;
    height: 96px;
    overflow: hidden;
    border-radius: 10px;
  }
  .prev i,
  .prev s {
    display: block;
  }
  /* Clean & Soft: soft glass and a round green button */
  .ap {
    background: linear-gradient(135deg, #f2f2f7, #dde8f6);
  }
  .ap i {
    width: 46px;
    height: 46px;
    border-radius: 50%;
    background: #34c759;
    box-shadow: 0 8px 20px rgba(52, 199, 89, 0.45);
  }
  /* Washi: a vermilion sun on paper over indigo waves, the power button as a seal */
  .wa {
    background:
      radial-gradient(circle at 80% 30%, #c0392b 0 13px, transparent 14px),
      radial-gradient(circle at 50% 100%, transparent 0 7px, rgba(43, 76, 126, 0.25) 8px 9px, transparent 10px) 0
        100% / 24px 12px repeat-x,
      #f3eee3;
    box-shadow: inset 0 0 0 1px #ddd3c1;
  }
  .wa i {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    background: #c0392b;
    box-shadow:
      0 0 0 4px #fbf8f1,
      0 0 0 5px #c0392b;
  }
  /* Zen: rings raked round a stone, a quiet moss button */
  .zn {
    background:
      radial-gradient(circle at 78% 70%, #2b302a 0 8px, transparent 9px),
      repeating-radial-gradient(circle at 78% 70%, #161816 0 6px, #2a2f29 6px 7px);
    box-shadow: inset 0 0 0 1px #333832;
  }
  .zn i {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    background: #a7c08f;
    box-shadow: 0 0 0 8px rgba(167, 192, 143, 0.1);
  }
  /* Midnight: hairline ring on black */
  .vd {
    background: #000;
    box-shadow: inset 0 0 0 1px #222;
  }
  .vd i {
    width: 40px;
    height: 40px;
    box-shadow: inset 0 0 0 2px #3ddc84;
  }
  .vd s {
    position: absolute;
    left: 10px;
    bottom: 8px;
    width: 7px;
    height: 12px;
    background: #3ddc84;
    animation: cur 1s steps(1) infinite;
  }
  @keyframes cur {
    50% {
      opacity: 0;
    }
  }
  /* 8-bit Arcade: the chunky green button on the pixel grid */
  .px {
    border-radius: 0;
    background:
      linear-gradient(rgba(131, 118, 156, 0.18) 1px, transparent 1px) 0 0 / 12px 12px,
      linear-gradient(90deg, rgba(131, 118, 156, 0.18) 1px, transparent 1px) 0 0 / 12px 12px,
      #0c0a1f;
    box-shadow: inset 0 0 0 3px #83769c;
  }
  .px i {
    width: 44px;
    height: 44px;
    background: #00e436;
    box-shadow:
      inset -5px -5px 0 rgba(0, 0, 0, 0.3),
      0 0 0 3px #000;
  }
  /* Neon Tokyo: skyline silhouette under a striped sun, neon ring */
  .tk {
    background:
      linear-gradient(transparent 62%, #110628 62%) no-repeat,
      radial-gradient(circle at 70% 64%, #ffd23f 0 14%, #ff2bd6 20%, transparent 21%),
      linear-gradient(#05021a, #5a1270);
  }
  .tk::before {
    content: '';
    position: absolute;
    inset: auto 0 34% 0;
    height: 30px;
    background: linear-gradient(
      90deg,
      #1c0b3d 0 8%,
      transparent 8% 12%,
      #1c0b3d 12% 22%,
      transparent 22% 25%,
      #1c0b3d 25% 40%,
      transparent 40% 44%,
      #1c0b3d 44% 52%,
      transparent 52% 60%,
      #1c0b3d 60% 78%,
      transparent 78% 82%,
      #1c0b3d 82%
    );
    clip-path: polygon(
      0 40%,
      8% 40%,
      8% 0,
      22% 0,
      22% 55%,
      40% 55%,
      40% 20%,
      52% 20%,
      52% 65%,
      78% 65%,
      78% 10%,
      92% 10%,
      92% 50%,
      100% 50%,
      100% 100%,
      0 100%
    );
  }
  .tk i {
    position: relative;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    box-shadow:
      inset 0 0 0 2px #3dffb0,
      0 0 12px #3dffb0,
      inset 0 0 12px #3dffb0;
    animation: flick 4s linear infinite;
  }
  @keyframes flick {
    0%,
    40%,
    44%,
    100% {
      opacity: 1;
    }
    42% {
      opacity: 0.3;
    }
  }
  /* Vigilante: dark skyline, searchlight on the clouds */
  .vg {
    background:
      radial-gradient(ellipse 22% 14% at 56% 26%, rgba(255, 226, 140, 0.8) 0 60%, transparent 62%),
      linear-gradient(#040507, #1d2430);
  }
  .vg::before {
    content: '';
    position: absolute;
    left: 56%;
    top: 26%;
    width: 60%;
    height: 90px;
    background: linear-gradient(200deg, rgba(255, 236, 170, 0.35), transparent 70%);
    transform-origin: 0 0;
    transform: rotate(32deg);
    clip-path: polygon(0 0, 100% 40%, 100% 60%, 0 30%);
  }
  .vg::after {
    content: '';
    position: absolute;
    inset: auto 0 0 0;
    height: 28px;
    background: #06080b;
    clip-path: polygon(
      0 40%,
      10% 40%,
      12% 0,
      14% 40%,
      30% 40%,
      30% 10%,
      42% 10%,
      42% 50%,
      64% 50%,
      66% 15%,
      68% 50%,
      84% 50%,
      84% 25%,
      100% 25%,
      100% 100%,
      0 100%
    );
  }
  .vg i {
    position: relative;
    z-index: 1;
    width: 40px;
    height: 40px;
    margin-top: 30px;
    border-radius: 50%;
    background: #ffc800;
    box-shadow:
      0 0 0 4px #0b0c0f,
      0 0 0 5px #ffc800;
  }
  /* High contrast */
  .hc {
    background: #000;
    box-shadow: inset 0 0 0 2px #fff;
  }
  .hc i {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    background: #ffff00;
  }
  @media (prefers-reduced-motion: reduce) {
    .opt,
    .prev *,
    .vd s {
      animation: none;
    }
  }
</style>
