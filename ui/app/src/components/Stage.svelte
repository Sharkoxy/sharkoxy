<script lang="ts">
  // The 1.9.1 connect animation: the shark-costume hero runs at a brick wall while Sharkoxy connects,
  // bonks, backs off, tries again, and leaps over the wall once connected. Each theme repaints the stage
  // (neon street, rooftop at night, the original pixel hills).
  import { untrack } from 'svelte';
  import { theme } from '../lib/theme.svelte';
  import { awake } from '../lib/awake.svelte';

  let { mode }: { mode: 'connecting' | 'connected' | 'idle' } = $props();

  const W = 112,
    H = 44,
    G = 40,
    WW = 8,
    WH = 14,
    FW = 12;
  const PAL: Record<string, string> = {
    F: '#3b5a8c',
    G: '#6d8fc7',
    W: '#fff1e8',
    K: '#000000',
    S: '#ffccaa',
    R: '#ff004d',
    Y: '#ffec27',
    B: '#29adff',
  };
  const A: Record<string, string[]> = {
    stand: [
      '.....FF.....',
      '....FFF.....',
      '...GGGGGG...',
      '..GGGGGGGG..',
      '..GKGGGGKG..',
      '..GWWWWWWG..',
      '..GWSSSSWG..',
      '...GSKSKSG..',
      '..GGGGGGGG..',
      '.GGWWWWWWGG.',
      '.GGWWWWWWGG.',
      '.SGWWWWWWGS.',
      '...GGGGGG...',
      '...GG..GG...',
      '...GG..GG...',
      '..KKK..KKK..',
    ],
    run1: [
      '.....FF.....',
      '....FFF.....',
      '...GGGGGG...',
      '..GGGGGGGG..',
      '..GKGGGGKG..',
      '..GWWWWWWG..',
      '..GWSSSSWG..',
      '...GSKSKSG..',
      '..GGGGGGGG..',
      '..GWWWWWWGG.',
      '.GGWWWWWWGS.',
      '.SGWWWWWWG..',
      '...GGGGGG...',
      '..GG....GG..',
      '.GG......GG.',
      '.KK......KK.',
    ],
    run2: [
      '.....FF.....',
      '....FFF.....',
      '...GGGGGG...',
      '..GGGGGGGG..',
      '..GKGGGGKG..',
      '..GWWWWWWG..',
      '..GWSSSSWG..',
      '...GSKSKSG..',
      '..GGGGGGGG..',
      '.GGWWWWWWG..',
      '.SGWWWWWWGG.',
      '..GWWWWWWGS.',
      '...GGGGGG...',
      '....GGGG....',
      '....GGGG....',
      '....KKKK....',
    ],
    jump: [
      '.....FF.....',
      '....FFF.....',
      '...GGGGGG...',
      '..GGGGGGGG..',
      '..GKGGGGKG..',
      '..GWWWWWWG..',
      '.SGWSSSSWGS.',
      '.GG.SKSK.GG.',
      '.GGGGGGGGGG.',
      '..GWWWWWWG..',
      '..GWWWWWWG..',
      '...GGGGGG...',
      '...GGGGGG...',
      '..GG....GG..',
      '..KK....KK..',
      '............',
    ],
    bonk: [
      '............',
      '.....FF.....',
      '....FFF.....',
      '...GGGGGG...',
      '..GGGGGGGG..',
      '..GKGGGGKG..',
      '..GWWWWWWG..',
      '..GWRRRRWG..',
      '..GGGGGGGG..',
      '.GGWWWWWWGG.',
      'GG.WWWWWWG.G',
      '.S.WWWWWWG.S',
      '...GGGGGG...',
      '...GG..GG...',
      '...GG..GG...',
      '..KKK..KKK..',
    ],
  };
  // sky, hills, hill bumps, cloud, ground, ground top, grass, brick, brick top, mortar, wall cap
  const STAGES: Record<string, string[]> = {
    arcade: [
      '#0a0f2e',
      '#1d2b53',
      '#29365f',
      '#5f6a9c',
      '#008751',
      '#00e436',
      '#00b85f',
      '#ab5236',
      '#c2c3c7',
      '#5f574f',
      '#7e2553',
    ],
    tokyo: [
      '#0b061f',
      '#1f0a44',
      '#3a1a6e',
      '#5a1270',
      '#110628',
      '#ff2bd6',
      '#29f0ff',
      '#3a2470',
      '#ff7ae6',
      '#140c2e',
      '#29f0ff',
    ],
    vigilante: [
      '#05060a',
      '#0e1219',
      '#161c25',
      '#1d2430',
      '#0b0d11',
      '#ffc800',
      '#3a4250',
      '#2a2f38',
      '#6b7681',
      '#111418',
      '#ffc800',
    ],
    midnight: [
      '#000000',
      '#0b0b0b',
      '#161616',
      '#2a2a2a',
      '#111111',
      '#3ddc84',
      '#2a2a2a',
      '#2a2a2a',
      '#555555',
      '#161616',
      '#3ddc84',
    ],
    washi: [
      '#f3eee3',
      '#ddd3c1',
      '#c9bda6',
      '#fffdf8',
      '#857a67',
      '#5b5244',
      '#4f6b4a',
      '#c0392b',
      '#e07a5f',
      '#7a2a1f',
      '#1f1a14',
    ],
    zen: [
      '#161816',
      '#222622',
      '#2a2f2a',
      '#3a3f39',
      '#3a3d35',
      '#7f8275',
      '#6f8a5c',
      '#5e5f57',
      '#aaa699',
      '#333832',
      '#a7c08f',
    ],
    light: [
      '#dde8f6',
      '#c9dcf0',
      '#b7cde6',
      '#ffffff',
      '#a9c9a0',
      '#34c759',
      '#8fb88a',
      '#d98b5f',
      '#f0d0b8',
      '#b87050',
      '#ff9500',
    ],
  };

  let cv: HTMLCanvasElement;
  const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;

  $effect(() => {
    const ctx = cv.getContext('2d')!;
    const m0 = untrack(() => mode);
    let phase = m0 === 'connected' ? 'cruise' : m0 === 'connecting' ? 'run' : 'stand';
    let x = m0 === 'connected' ? 44 : 14,
      lift = 0,
      vy = 0,
      wallX = m0 === 'connected' ? -30 : 70;
    let scroll = 0,
      shake = 0,
      cloud = 0,
      bump = 0,
      t = 0,
      pt = 0,
      target = m0;
    let last = performance.now(),
      raf = 0;
    const set = (m: typeof mode): void => {
      if (m === target) return;
      target = m;
      if (m === 'connecting') {
        if (phase === 'cruise') {
          x = 14;
          wallX = 70;
          lift = 0;
        }
        phase = 'run';
        pt = 0;
      } else if (m === 'connected') {
        if (phase === 'stand') {
          x = 14;
          wallX = 70;
        }
        phase = 'approach';
        pt = 0;
      } else {
        phase = 'stand';
        x = 14;
        wallX = 70;
        lift = 0;
      }
    };
    api = set;
    const px = (r: number, c: number, color: string): void => {
      ctx.fillStyle = color;
      ctx.fillRect(c, r, 1, 1);
    };
    const sprite = (rows: string[], sx: number, sy: number): void => {
      for (let r = 0; r < rows.length; r++)
        for (let c = 0; c < FW; c++) {
          const ch = rows[r]![c]!;
          if (ch !== '.') px(Math.round(sy) + r, Math.round(sx) + c, PAL[ch]!);
        }
    };
    const step = (dt: number): void => {
      t += dt;
      pt += dt;
      cloud = (cloud + dt * 6) % 160;
      if (phase === 'cruise') {
        scroll += dt * 40;
        if (wallX > -20) wallX -= dt * 40;
        x += (44 - x) * Math.min(1, dt * 3);
      } else if (phase === 'run') {
        x += 50 * dt;
        if (x + 10 >= wallX) {
          x = wallX - 10;
          phase = 'bonk';
          pt = 0;
          shake = 0.25;
          bump = 1;
        }
      } else if (phase === 'bonk') {
        if (bump) {
          x -= 40 * dt;
          if (pt > 0.15) bump = 0;
        }
        if (pt > 0.7) {
          phase = 'back';
          pt = 0;
        }
      } else if (phase === 'back') {
        x -= 22 * dt;
        if (x <= 14 || pt > 0.7) {
          phase = 'run';
          pt = 0;
          if (x < 14) x = 14;
        }
      } else if (phase === 'approach') {
        x += 60 * dt;
        if (x >= wallX - 26) {
          phase = 'leap';
          pt = 0;
          vy = 93.8;
          lift = 0;
          x = Math.min(x, wallX - 26);
        }
      } else if (phase === 'leap') {
        x += 50 * dt;
        vy -= 200 * dt;
        lift += vy * dt;
        if (lift <= 0 && vy < 0) {
          lift = 0;
          phase = 'cruise';
          pt = 0;
        }
      }
      if (shake > 0) shake -= dt;
    };
    const draw = (): void => {
      const P = STAGES[theme.look] ?? (theme.look === 'clean-light' ? STAGES.light! : STAGES.arcade!);
      const [sky, hills, bumps, cl, ground, gtop, grass, brick, btop, mortar, cap] = P as [
        string,
        string,
        string,
        string,
        string,
        string,
        string,
        string,
        string,
        string,
        string,
      ];
      ctx.fillStyle = sky;
      ctx.fillRect(0, 0, W, H);
      ctx.fillStyle = hills;
      ctx.fillRect(0, 26, W, 14);
      ctx.fillStyle = bumps;
      for (let i = 0; i < 8; i++) {
        const hx = ((((i * 17 - scroll * 0.3) % 136) + 136) % 136) - 12;
        ctx.fillRect(hx, 23, 9, 3);
        ctx.fillRect(hx + 2, 21, 5, 2);
      }
      ctx.fillStyle = '#fff1e8';
      for (const [a, b] of [
        [8, 6],
        [40, 10],
        [77, 5],
        [102, 12],
        [60, 18],
        [24, 15],
      ] as const)
        ctx.fillRect(a, b, 1, 1);
      ctx.fillStyle = cl;
      for (let i = 0; i < 2; i++) {
        const cx = ((((i * 70 - cloud) % 160) + 160) % 160) - 24;
        ctx.fillRect(cx + 3, 9, 14, 2);
        ctx.fillRect(cx, 11, 20, 2);
        ctx.fillRect(cx + 6, 7, 6, 2);
      }
      ctx.fillStyle = ground;
      ctx.fillRect(0, G, W, 4);
      ctx.fillStyle = gtop;
      ctx.fillRect(0, G, W, 1);
      ctx.fillStyle = grass;
      for (let i = 0; i < 9; i++) ctx.fillRect(((((i * 14 - scroll) % 126) + 126) % 126) - 6, G + 2, 3, 1);
      if (wallX > -WW) {
        const sh = shake > 0 ? (Math.floor(t * 40) % 2 ? 1 : -1) : 0,
          wx = Math.round(wallX) + sh;
        for (let r = 0; r < WH; r++) {
          const y = G - WH + r,
            odd = Math.floor(r / 3) % 2;
          for (let c = 0; c < WW; c++) {
            ctx.fillStyle = r % 3 === 2 || (c + (odd ? 2 : 0)) % 4 === 3 ? mortar : r < 3 ? btop : brick;
            ctx.fillRect(wx + c, y, 1, 1);
          }
        }
        ctx.fillStyle = cap;
        ctx.fillRect(wx, G - WH - 1, WW, 1);
      }
      const f = Math.floor(t * 10) % 2;
      let rows = A.stand!;
      if (phase === 'run' || phase === 'approach' || phase === 'cruise') rows = f ? A.run1! : A.run2!;
      if (phase === 'leap') rows = A.jump!;
      if (phase === 'bonk') rows = A.bonk!;
      const sy = G - 16 - lift + (phase === 'cruise' && Math.floor(t * 5) % 2 ? -1 : 0);
      sprite(rows, x, sy);
      if (phase === 'bonk')
        for (let i = 0; i < 3; i++) {
          const a = t * 9 + i * 2.1;
          px(
            Math.round(sy - 1 + Math.sin(a) * 2),
            Math.round(x + 6 + Math.cos(a) * 6),
            i % 2 ? PAL.Y! : PAL.W!,
          );
        }
      if (target === 'connected' && phase === 'cruise' && Math.floor(t * 1.2) % 4 === 0) {
        px(Math.round(sy + 2), Math.round(x + 13), PAL.B!);
        px(Math.round(sy + 1), Math.round(x + 14), PAL.W!);
      }
    };
    const loop = (now: number): void => {
      const dt = Math.min(0.05, (now - last) / 1000);
      last = now;
      if (!awake.asleep) {
        step(dt);
        draw(); // nobody sees it in the tray: no drawing (the window closes the stage when it comes back)
      }
      raf = requestAnimationFrame(loop);
    };
    if (reduce) draw();
    else raf = requestAnimationFrame(loop);
    return () => cancelAnimationFrame(raf);
  });

  let api: ((m: typeof mode) => void) | undefined;
  $effect(() => {
    api?.(mode);
  });
</script>

<canvas bind:this={cv} width={W} height={H} aria-hidden="true"></canvas>

<style>
  canvas {
    display: block;
    width: 100%;
    aspect-ratio: 112 / 44;
    image-rendering: pixelated;
    border-radius: var(--theme-radius-control, 10px);
    box-shadow: 0 0 0 1px var(--color-border);
  }
  :global([data-theme='arcade']) canvas {
    border-radius: 0;
    box-shadow: 0 0 0 4px #000;
  }
  :global([data-theme='tokyo']) canvas {
    box-shadow:
      0 0 0 1px #ff2bd6,
      0 0 24px rgba(255, 43, 214, 0.35);
  }
</style>
