<script lang="ts">
  // The living background behind the window. Neon Tokyo and Vigilante are pixel-art cities drawn on a
  // small canvas (1 art pixel = 3 screen pixels, so it stays cheap); Washi a koi pond under falling cherry
  // petals; Arcade gets twinkling stars; Clean &
  // Soft gets slow soft colour; Midnight and High contrast stay still. The scene follows the connection:
  // the city lights come on and the searchlight locks onto the clouds once you are connected.
  // It stops while nobody can see the window, when Animations is Off, when "Live background" is off, or on
  // battery (a setting, on by default), and while nobody uses the window (awake.active: a still picture, no
  // cost at all); Reduced draws it at a few frames a second. If drawing is too slow for this PC for 5 s it
  // steps down (half speed, then still) and says so.
  import { theme } from '../lib/theme.svelte';
  import { prefs } from '../lib/prefs.svelte';
  import { engine } from '../lib/engine.svelte';
  import { awake } from '../lib/awake.svelte';
  import { perf, onBattery, sampleFrame } from '../lib/perf.svelte';
  import logoRaw from '../lib/classic/logo.svg?raw';

  const S = 3; // screen pixels per art pixel
  const canvasLooks = ['tokyo', 'vigilante', 'arcade', 'washi'];
  const look = $derived(theme.look);
  const connected = $derived(!!engine.state?.connected);
  const busy = $derived(!!engine.state?.busy);

  let cv: HTMLCanvasElement | undefined = $state();
  const running = $derived(
    prefs.live &&
      prefs.motion !== 'off' &&
      awake.active &&
      !(prefs.battery && onBattery()) &&
      perf.step < 2,
  );
  const slow = $derived(prefs.motion === 'reduced');

  // the 1.9.1 logo sprite as pixel runs, for the hologram billboard
  type Run = { x: number; y: number; w: number; c: string };
  const logo: Run[] = [
    ...logoRaw.matchAll(/<rect x="(\d+)" y="(\d+)" width="(\d+)" height="1" fill="(#[0-9a-f]+)"/g),
  ].map((m) => ({ x: +m[1]!, y: +m[2]!, w: +m[3]!, c: m[4]! }));

  function rng(seed: number): () => number {
    return () => {
      seed |= 0;
      seed = (seed + 0x6d2b79f5) | 0;
      let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
      t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
      return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
  }

  type Scene = { draw(ctx: CanvasRenderingContext2D, t: number, dt: number): void };
  let W = 0;
  let H = 0;
  let scene: Scene | null = null;
  let level = 0.6; // how lit the city is: eases towards 1 when connected
  let shown = 5; // the scene time last drawn, so a stopped background holds that picture

  function layer(draw: (c: CanvasRenderingContext2D) => void): HTMLCanvasElement {
    const l = document.createElement('canvas');
    l.width = W;
    l.height = H;
    draw(l.getContext('2d')!);
    return l;
  }

  type Drop = { x: number; y: number; v: number; l: number };
  function rain(n: number, r: () => number): Drop[] {
    return Array.from({ length: n }, () => ({
      x: r() * W,
      y: r() * H,
      v: 140 + r() * 120,
      l: 2 + Math.floor(r() * 4),
    }));
  }
  function drawRain(
    ctx: CanvasRenderingContext2D,
    drops: Drop[],
    dt: number,
    wind: number,
    color: string,
  ): void {
    ctx.fillStyle = color;
    for (const d of drops) {
      d.y += d.v * dt;
      d.x += wind * d.v * dt;
      if (d.y > H) {
        d.y = -d.l;
        d.x = Math.random() * W;
      }
      if (d.x > W) d.x -= W;
      if (d.x < 0) d.x += W;
      ctx.fillRect(d.x | 0, d.y | 0, 1, d.l);
    }
  }

  function tokyo(): Scene {
    const r = rng(7);
    const horizon = Math.round(H * 0.86);
    const signs: { x: number; y: number; w: number; h: number; c: string; off: number }[] = [];
    const flick: { x: number; y: number; c: string; p: number }[] = [];
    let board = { x: 0, y: 0 };
    const neon = ['#ff2bd6', '#29f0ff', '#ffd23f', '#3dffb0'];
    const win = ['#ffd23f', '#29f0ff', '#ff7ae6', '#fdf0ff'];
    const bg = layer((c) => {
      const g = c.createLinearGradient(0, 0, 0, horizon);
      g.addColorStop(0, '#05021a');
      g.addColorStop(0.6, '#1f0a44');
      g.addColorStop(1, '#5a1270');
      c.fillStyle = g;
      c.fillRect(0, 0, W, H);
      for (let i = 0; i < W * H * 0.0015; i++) {
        c.fillStyle = r() < 0.5 ? '#3a2470' : '#6f5f93';
        c.fillRect((r() * W) | 0, (r() * H * 0.45) | 0, 1, 1);
      }
      // striped neon sun sinking behind the city
      const sx = W * 0.7,
        sy = H * 0.6,
        sr = Math.max(18, H * 0.2);
      const sg = c.createLinearGradient(0, sy - sr, 0, sy + sr);
      sg.addColorStop(0, '#ffd23f');
      sg.addColorStop(1, '#ff2bd6');
      c.fillStyle = sg;
      c.beginPath();
      c.arc(sx, sy, sr, 0, Math.PI * 2);
      c.fill();
      c.fillStyle = '#2a0b4a';
      for (let k = 0; k < 7; k++) c.fillRect(sx - sr, sy + k * k * 0.6 + k * 2, sr * 2, 1 + (k >> 1));
      // far towers
      for (let x = -4; x < W;) {
        const w = 7 + ((r() * 14) | 0),
          h = H * (0.22 + r() * 0.36);
        c.fillStyle = '#1c0b3d';
        c.fillRect(x, horizon - h, w, h);
        c.fillStyle = '#3d2470';
        for (let y = horizon - h + 3; y < horizon - 2; y += 3)
          for (let wx = x + 2; wx < x + w - 1; wx += 2) if (r() < 0.25) c.fillRect(wx, y, 1, 1);
        x += w + ((r() * 3) | 0);
      }
      // near towers with lit windows, signs and a hologram billboard
      let tallest = 0;
      for (let x = -2; x < W;) {
        const w = 10 + ((r() * 18) | 0),
          h = H * (0.14 + r() * 0.34);
        const top = Math.round(horizon - h);
        c.fillStyle = '#110628';
        c.fillRect(x, top, w, H - top);
        if (r() < 0.5) {
          c.fillRect(x + (w >> 1), top - 5, 1, 5);
          flick.push({ x: x + (w >> 1), y: top - 6, c: '#ff3b5c', p: r() * 6 });
        }
        for (let y = top + 3; y < horizon; y += 3)
          for (let wx = x + 2; wx < x + w - 1; wx += 2) {
            const q = r();
            if (q < 0.32) {
              c.fillStyle = win[(r() * win.length) | 0]!;
              c.globalAlpha = 0.35 + r() * 0.5;
              c.fillRect(wx, y, 1, 1);
              c.globalAlpha = 1;
              if (q < 0.012) flick.push({ x: wx, y, c: win[0]!, p: r() * 9 });
            }
          }
        if (h > tallest && x > W * 0.08 && x < W * 0.55 && w >= 14) {
          tallest = h;
          board = { x: x + (w >> 1) - 18, y: top - 40 };
        }
        if (r() < 0.45 && h > H * 0.2)
          signs.push({
            x: x + (r() < 0.5 ? 1 : w - 5),
            y: top + 6 + ((r() * 8) | 0),
            w: 4,
            h: 12 + ((r() * 12) | 0),
            c: neon[(r() * neon.length) | 0]!,
            off: r() * 20,
          });
        x += w + 1 + ((r() * 2) | 0);
      }
      if (!board.x) board = { x: (W * 0.3) | 0, y: (H * 0.25) | 0 };
      // elevated track
      c.fillStyle = '#1a0d33';
      c.fillRect(0, horizon - 1, W, 2);
      for (let x = 6; x < W; x += 28) c.fillRect(x, horizon, 2, H - horizon);
      // street front
      c.fillStyle = '#06020f';
      c.fillRect(0, horizon + 5, W, H);
      for (let x = 0; x < W; x += 3 + ((r() * 30) | 0)) {
        c.fillStyle = neon[(r() * neon.length) | 0]!;
        c.globalAlpha = 0.55;
        c.fillRect(x, horizon + 8 + ((r() * 4) | 0), 4 + ((r() * 10) | 0), 1);
        c.globalAlpha = 1;
      }
    });
    const drops = rain(Math.round((W * H) / 700), r);
    let train = -1;
    let trainDir = 1;
    let nextTrain = 3;
    let blimp = -60;
    return {
      draw(ctx, t, dt) {
        ctx.drawImage(bg, 0, 0);
        // city dimmer while not connected
        if (level < 0.99) {
          ctx.fillStyle = `rgba(5,2,20,${((1 - level) * 0.55).toFixed(3)})`;
          ctx.fillRect(0, 0, W, horizon + 4);
        }
        for (const f of flick) {
          if (Math.sin(t * 2 + f.p) > 0.3) {
            ctx.fillStyle = f.c;
            ctx.fillRect(f.x, f.y, 1, 1);
          }
        }
        // neon signs with a soft glow; each one sputters now and then
        for (const s of signs) {
          const on = (t + s.off) % 11 > 0.35 || Math.sin(t * 40) > 0;
          if (!on) continue;
          ctx.globalAlpha = 0.22 * level + 0.08;
          ctx.fillStyle = s.c;
          ctx.fillRect(s.x - 2, s.y - 2, s.w + 4, s.h + 4);
          ctx.globalAlpha = 0.9;
          ctx.fillRect(s.x, s.y, s.w, 1);
          ctx.fillRect(s.x, s.y + s.h - 1, s.w, 1);
          ctx.fillRect(s.x, s.y, 1, s.h);
          ctx.fillRect(s.x + s.w - 1, s.y, 1, s.h);
          for (let y = s.y + 2; y < s.y + s.h - 2; y += 3)
            ctx.fillRect(s.x + 1 + (((y * 7) >> 2) & 1), y, 2, 2);
          ctx.globalAlpha = 1;
        }
        // hologram shark on the billboard
        const bx = board.x,
          by = board.y;
        ctx.fillStyle = '#0a0518';
        ctx.fillRect(bx - 2, by - 2, 40, 38);
        ctx.fillStyle = '#29f0ff';
        ctx.globalAlpha = 0.5;
        ctx.fillRect(bx - 2, by - 2, 40, 1);
        ctx.fillRect(bx - 2, by + 35, 40, 1);
        ctx.fillRect(bx + 17, by + 36, 2, 6);
        const glitch = Math.sin(t * 13) > 0.97 ? ((Math.random() * 6) | 0) - 3 : 0;
        const scan = Math.floor(t * 12) % 4;
        const holo = connected ? 0.9 : busy ? 0.55 + 0.35 * Math.sin(t * 9) : 0.35;
        for (const p of logo) {
          if ((p.y + scan) % 4 === 0) continue;
          ctx.globalAlpha = holo * (p.c === '#1d2b53' ? 0.45 : p.c === '#7e2553' ? 0 : 0.95);
          ctx.fillStyle = p.c === '#ff004d' ? '#ff2bd6' : p.c === '#fff1e8' ? '#e8ffff' : '#29f0ff';
          ctx.fillRect(bx + 2 + p.x + (p.y % 7 === 0 ? glitch : 0), by + 1 + p.y, p.w, 1);
        }
        ctx.globalAlpha = 1;
        // blimp drifting across the sky
        blimp += dt * 6;
        if (blimp > W + 60) blimp = -60;
        const yb = H * 0.14;
        ctx.fillStyle = '#241650';
        ctx.fillRect(blimp, yb, 26, 6);
        ctx.fillRect(blimp + 2, yb - 1, 22, 8);
        ctx.fillStyle = '#ff2bd6';
        ctx.fillRect(blimp + 4 + (Math.floor(t * 8) % 18), yb + 2, 4, 2);
        if (Math.floor(t * 2) % 2) {
          ctx.fillStyle = '#ff3b5c';
          ctx.fillRect(blimp + 26, yb + 3, 1, 1);
        }
        // train
        nextTrain -= dt;
        if (train < 0 && nextTrain <= 0) {
          train = 0;
          trainDir = -trainDir;
        }
        if (train >= 0) {
          train += dt * 130;
          const len = 76,
            ty = horizon - 7;
          const x = trainDir > 0 ? train - len : W - train;
          ctx.fillStyle = '#2c1b5e';
          ctx.fillRect(x, ty, len, 6);
          ctx.fillStyle = '#ffd23f';
          for (let k = 3; k < len - 3; k += 4) ctx.fillRect(x + k, ty + 2, 2, 2);
          ctx.fillStyle = '#29f0ff';
          ctx.fillRect(trainDir > 0 ? x + len : x - 1, ty + 1, 1, 4);
          if (train > W + len) {
            train = -1;
            nextTrain = 9 + Math.random() * 8;
          }
        }
        drawRain(ctx, drops, dt, 0.12, 'rgba(170,190,255,0.32)');
      },
    };
  }

  const EMBLEM = [
    '..........#..........',
    '.........##..........',
    '........###..........',
    '#......#######.......',
    '##..###############..',
    '.###################.',
    '##..###############..',
    '#......##.....##.....',
  ];
  // a plain shark on the rooftop, side view, looking over the city (two frames: the tail flicks)
  const ROOF_SHARK = [
    ['........#.........', '........#.........'],
    ['.......##.........', '.......##.........'],
    ['......###.........', '......###.........'],
    ['##...#########....', '.#...#########....'],
    ['.##############Y#.', '###############Y#.'],
    ['..################', '..################'],
    ['.##..############.', '##...############.'],
    ['##.....##...##....', '#......##...##....'],
  ];

  function vigilante(): Scene {
    const r = rng(11);
    const horizon = Math.round(H * 0.88);
    const ledgeY = Math.round(H * 0.84);
    const bg = layer((c) => {
      const g = c.createLinearGradient(0, 0, 0, horizon);
      g.addColorStop(0, '#040507');
      g.addColorStop(0.7, '#10151d');
      g.addColorStop(1, '#1d2430');
      c.fillStyle = g;
      c.fillRect(0, 0, W, H);
      for (let x = -4; x < W;) {
        const w = 8 + ((r() * 16) | 0),
          h = H * (0.25 + r() * 0.35);
        const top = horizon - h;
        c.fillStyle = '#0b0e13';
        c.fillRect(x, top, w, h + 20);
        if (r() < 0.55) {
          // gothic spire
          for (let k = 0; k < 8; k++)
            c.fillRect(x + (w >> 1) - ((8 - k) >> 2), top - 8 + k, ((8 - k) >> 1) + 1, 1);
        }
        for (let y = top + 4; y < horizon; y += 4)
          for (let wx = x + 2; wx < x + w - 1; wx += 3)
            if (r() < 0.07) {
              c.fillStyle = r() < 0.7 ? 'rgba(200,150,60,0.55)' : 'rgba(255,200,0,0.75)';
              c.fillRect(wx, y, 1, 2);
              c.fillStyle = '#0b0e13';
            }
        x += w + ((r() * 4) | 0);
      }
      c.fillStyle = '#06080b';
      for (let x = 0; x < W;) {
        const w = 14 + ((r() * 22) | 0),
          h = H * (0.08 + r() * 0.14);
        c.fillRect(x, horizon - h, w, H);
        x += w;
      }
      // the rooftop the shark stands on
      c.fillStyle = '#020304';
      c.fillRect(0, ledgeY, Math.round(W * 0.34), H - ledgeY);
      c.fillRect(Math.round(W * 0.3), ledgeY - 6, 6, 6);
      c.fillRect(Math.round(W * 0.3) - 2, ledgeY - 8, 10, 2);
      // the searchlight's roof
      c.fillRect(Math.round(W * 0.78), Math.round(H * 0.87), Math.round(W * 0.22), H);
    });
    type Cloud = { x: number; y: number; rx: number; ry: number; v: number; c: string };
    const clouds: Cloud[] = Array.from({ length: Math.max(18, (W / 12) | 0) }, () => {
      const far = r() < 0.5;
      return {
        x: r() * W,
        y: H * (far ? 0.12 : 0.24) + r() * H * 0.1,
        rx: 16 + r() * 34,
        ry: 4 + r() * 7,
        v: far ? 2 : 4,
        c: far ? '#141a22' : '#1b222c',
      };
    });
    const drops = rain(Math.round((W * H) / 500), r);
    const base = { x: W * 0.86, y: H * 0.87 };
    const target = { x: W * 0.58, y: H * 0.22 };
    let ang = -Math.PI / 2;
    let flash = 0;
    let bolt: number[] = [];
    let nextFlash = 14 + r() * 12;
    return {
      draw(ctx, t, dt) {
        ctx.drawImage(bg, 0, 0);
        for (const cl of clouds) {
          cl.x += cl.v * dt;
          if (cl.x - cl.rx > W) cl.x = -cl.rx;
          ctx.fillStyle = cl.c;
          ctx.beginPath();
          ctx.ellipse(cl.x | 0, cl.y | 0, cl.rx, cl.ry, 0, 0, Math.PI * 2);
          ctx.fill();
        }
        // the searchlight sweeps while looking for a connection and locks on the clouds once connected
        const lock = Math.atan2(target.y - base.y, target.x - base.x);
        const want = connected ? lock : lock + Math.sin(t * (busy ? 1.4 : 0.4)) * 0.55;
        ang += (want - ang) * Math.min(1, dt * (connected ? 2.5 : 4));
        const dist = Math.hypot(target.x - base.x, target.y - base.y);
        const ex = base.x + Math.cos(ang) * dist,
          ey = base.y + Math.sin(ang) * dist;
        const nx = -Math.sin(ang),
          ny = Math.cos(ang);
        const g = ctx.createLinearGradient(base.x, base.y, ex, ey);
        g.addColorStop(0, 'rgba(255,236,170,0.35)');
        g.addColorStop(1, 'rgba(255,236,170,0.06)');
        ctx.fillStyle = g;
        ctx.beginPath();
        ctx.moveTo(base.x - nx * 1.5, base.y - ny * 1.5);
        ctx.lineTo(ex - nx * 24, ey - ny * 24);
        ctx.lineTo(ex + nx * 24, ey + ny * 24);
        ctx.lineTo(base.x + nx * 1.5, base.y + ny * 1.5);
        ctx.fill();
        const glow = connected ? 0.75 : 0.45;
        ctx.fillStyle = `rgba(255,226,140,${glow})`;
        ctx.beginPath();
        ctx.ellipse(ex, ey, 27, 15, 0, 0, Math.PI * 2);
        ctx.fill();
        ctx.fillStyle = '#0a0c10';
        const ox = Math.round(ex - 10),
          oy = Math.round(ey - 4);
        EMBLEM.forEach((row, y) => {
          for (let x = 0; x < row.length; x++) if (row[x] === '#') ctx.fillRect(ox + x, oy + y, 1, 1);
        });
        ctx.fillStyle = '#ffc800';
        ctx.fillRect(base.x - 3, base.y - 2, 6, 3);
        // the shark on watch
        const hx = Math.round(W * 0.16) - 9,
          hy = ledgeY - ROOF_SHARK.length;
        const f = Math.floor(t / 2) % 5 === 0 ? 1 : 0;
        ROOF_SHARK.forEach((rows, y) => {
          const row = rows[f]!;
          for (let x = 0; x < row.length; x++) {
            const ch = row[x];
            if (ch === '#') {
              ctx.fillStyle = '#010102';
              ctx.fillRect(hx + x, hy + y, 1, 1);
            } else if (ch === 'Y') {
              ctx.fillStyle = Math.floor(t) % 6 === 0 && t % 1 < 0.15 ? '#010102' : '#ffc800';
              ctx.fillRect(hx + x, hy + y, 1, 1);
            }
          }
        });
        drawRain(ctx, drops, dt, -0.18, 'rgba(150,165,185,0.33)');
        // a soft, slow lightning flash (no strobing)
        nextFlash -= dt;
        if (nextFlash <= 0) {
          flash = 1;
          nextFlash = 18 + Math.random() * 20;
          bolt = [];
          let x = W * (0.2 + Math.random() * 0.6);
          for (let y = 0; y < H * 0.5; y += 4) bolt.push((x += (Math.random() - 0.5) * 6), y);
        }
        if (flash > 0) {
          ctx.fillStyle = `rgba(190,205,255,${(flash * 0.16).toFixed(3)})`;
          ctx.fillRect(0, 0, W, H);
          if (flash > 0.7) {
            ctx.fillStyle = '#e8edf0';
            for (let k = 0; k < bolt.length; k += 2) ctx.fillRect(bolt[k]! | 0, bolt[k + 1]!, 1, 4);
          }
          flash -= dt * 1.6;
        }
      },
    };
  }

  function arcade(): Scene {
    const r = rng(3);
    const stars = Array.from({ length: Math.round((W * H) / 260) }, () => ({
      x: (r() * W) | 0,
      y: (r() * H) | 0,
      p: r() * 6,
      c: r() < 0.7 ? '#fff1e8' : r() < 0.5 ? '#29adff' : '#ffec27',
    }));
    let fish = -40;
    return {
      draw(ctx, t, dt) {
        ctx.clearRect(0, 0, W, H);
        for (const s of stars) {
          const on = Math.sin(t * 1.5 + s.p);
          if (on < -0.2) continue;
          ctx.globalAlpha = on > 0.8 ? 0.8 : 0.35;
          ctx.fillStyle = s.c;
          ctx.fillRect(s.x, s.y, 1, 1);
          if (on > 0.95) {
            ctx.fillRect(s.x - 1, s.y, 3, 1);
            ctx.fillRect(s.x, s.y - 1, 1, 3);
          }
        }
        ctx.globalAlpha = 0.5;
        // a little pixel shark crosses the bottom of the screen now and then
        fish += dt * 14;
        if (fish > W + 400) fish = -40;
        const fy = H - 14 + (Math.floor(t * 3) % 2);
        ctx.fillStyle = '#29adff';
        ctx.fillRect(fish, fy, 9, 3);
        ctx.fillRect(fish + 3, fy - 2, 2, 2);
        ctx.fillRect(fish - 2, fy - 1 + (Math.floor(t * 4) % 2), 2, 5);
        ctx.fillStyle = '#fff1e8';
        ctx.fillRect(fish + 7, fy, 1, 1);
        ctx.globalAlpha = 1;
      },
    };
  }

  // Washi: a koi pond under falling cherry petals. Smooth shapes at half resolution (not pixel art). The sun and
  // the wave arcs are drawn once into a layer; each frame only blits it and draws a few koi and petals.
  function washi(): Scene {
    const r = rng(11);
    const still = layer((c) => {
      const m = Math.min(W, H);
      c.fillStyle = 'rgba(192, 57, 43, 0.5)';
      c.beginPath();
      c.arc(W * 0.88, H * 0.14, m * 0.09, 0, Math.PI * 2);
      c.fill();
      // seigaiha: rows of overlapping concentric arcs along the bottom, fading upwards
      c.lineWidth = 1;
      const top = H * 0.68;
      for (let row = 0, y = H + 6; y > top; row++, y -= 6) {
        c.strokeStyle = `rgba(43, 76, 126, ${(0.12 * (y - top)) / (H - top)})`;
        for (let x = row % 2 ? 6 : 0; x < W + 12; x += 12) {
          for (const rad of [4, 7, 10]) {
            c.beginPath();
            c.arc(x, y, rad, Math.PI, 0);
            c.stroke();
          }
        }
      }
    });
    type Koi = {
      x: number;
      y: number;
      a: number;
      v: number;
      seed: number;
      len: number;
      body: string;
      spots: [number, string][];
    };
    const koi: Koi[] = Array.from({ length: 4 }, (_, i) => ({
      x: r() * W,
      y: H * (0.3 + r() * 0.6),
      a: r() * Math.PI * 2,
      v: 9 + r() * 7,
      seed: r() * 100,
      len: 40 + r() * 14,
      body: ['#fffdf8', '#ee8a3a', '#fffdf8', '#f1b347'][i]!,
      spots:
        i % 2
          ? [
              [2, '#fffdf8'],
              [5, '#1f1a14'],
            ]
          : [
              [1, '#c0392b'],
              [4, '#1f1a14'],
              [6, '#d9481f'],
            ],
    }));
    const pinks = ['#f4b6c2', '#f7cbd4', '#eaa0b3', '#fbdde3'];
    const petals = Array.from({ length: Math.round((W * H) / 9000) + 12 }, () => ({
      x: r() * W,
      y: r() * H,
      v: 7 + r() * 8,
      s: 2.2 + r() * 2,
      p: r() * 6.3,
      rot: r() * 6.3,
      spin: (r() - 0.5) * 2,
      c: pinks[(r() * pinks.length) | 0]!,
    }));
    const N = 9;
    function fish(ctx: CanvasRenderingContext2D, k: Koi, t: number): void {
      const seg = k.len / N;
      const pts: [number, number, number][] = []; // x, y, half width
      for (let i = 0; i <= N; i++) {
        const sway = Math.sin(t * 3.2 + k.seed - i * 0.55) * (i / N) * 3.2;
        const bx = k.x - Math.cos(k.a) * seg * i - Math.sin(k.a) * sway;
        const by = k.y - Math.sin(k.a) * seg * i + Math.cos(k.a) * sway;
        pts.push([bx, by, Math.max(0.6, k.len * 0.16 * Math.sin((Math.PI * (i + 1.4)) / (N + 2)))]);
      }
      // shadow on the pond floor, then the body, the spots, the fins and the tail
      ctx.fillStyle = 'rgba(31, 26, 20, 0.08)';
      for (const [x, y, w] of pts) {
        ctx.beginPath();
        ctx.arc(x + 3, y + 4, w, 0, Math.PI * 2);
        ctx.fill();
      }
      ctx.fillStyle = 'rgba(31, 26, 20, 0.3)'; // a fine ink outline, so a white koi shows on paper
      for (const [x, y, w] of pts) {
        ctx.beginPath();
        ctx.arc(x, y, w + 0.7, 0, Math.PI * 2);
        ctx.fill();
      }
      ctx.fillStyle = k.body;
      for (const [x, y, w] of pts) {
        ctx.beginPath();
        ctx.arc(x, y, w, 0, Math.PI * 2);
        ctx.fill();
      }
      for (const [i, c] of k.spots) {
        const [x, y, w] = pts[i]!;
        ctx.fillStyle = c;
        ctx.globalAlpha = 0.8;
        ctx.beginPath();
        ctx.ellipse(x, y, w * 0.9, w * 0.7, k.a, 0, Math.PI * 2);
        ctx.fill();
      }
      ctx.globalAlpha = 0.6;
      ctx.fillStyle = k.body;
      const [hx, hy, hw] = pts[2]!;
      const flap = Math.sin(t * 4 + k.seed) * 0.35;
      for (const side of [-1, 1]) {
        ctx.beginPath();
        ctx.ellipse(
          hx + Math.cos(k.a + side * 1.9) * hw * 1.3,
          hy + Math.sin(k.a + side * 1.9) * hw * 1.3,
          hw * 0.9,
          hw * 0.4,
          k.a + side * (1.1 + flap),
          0,
          Math.PI * 2,
        );
        ctx.fill();
      }
      const [tx, ty] = pts[N]!;
      const ta = k.a + Math.sin(t * 3.2 + k.seed - N * 0.55) * 0.5;
      ctx.beginPath();
      ctx.moveTo(tx, ty);
      ctx.lineTo(tx - Math.cos(ta - 0.5) * k.len * 0.28, ty - Math.sin(ta - 0.5) * k.len * 0.28);
      ctx.lineTo(tx - Math.cos(ta + 0.5) * k.len * 0.28, ty - Math.sin(ta + 0.5) * k.len * 0.28);
      ctx.closePath();
      ctx.fill();
      ctx.globalAlpha = 1;
    }
    return {
      draw(ctx, t, dt) {
        ctx.clearRect(0, 0, W, H);
        ctx.drawImage(still, 0, 0);
        for (const k of koi) {
          // wander slowly; turn back towards the middle near the edges
          k.a += Math.sin(t * 0.25 + k.seed) * 0.35 * dt;
          const edge = k.x < W * 0.06 || k.x > W * 0.94 || k.y < H * 0.08 || k.y > H * 0.94;
          if (edge) {
            const want = Math.atan2(H / 2 - k.y, W / 2 - k.x);
            const d = Math.atan2(Math.sin(want - k.a), Math.cos(want - k.a));
            k.a += Math.sign(d) * Math.min(Math.abs(d), 0.9 * dt);
          }
          k.x += Math.cos(k.a) * k.v * dt;
          k.y += Math.sin(k.a) * k.v * dt;
          fish(ctx, k, t);
        }
        for (const p of petals) {
          p.y += p.v * dt;
          p.x += (Math.sin(t * 0.8 + p.p) * 6 + 3) * dt;
          p.rot += p.spin * dt;
          if (p.y > H + 4) {
            p.y = -4;
            p.x = Math.random() * W;
          }
          if (p.x > W + 4) p.x = -4;
          ctx.fillStyle = p.c;
          ctx.globalAlpha = 0.85;
          ctx.beginPath();
          ctx.ellipse(p.x, p.y, p.s, p.s * 0.55 * Math.abs(Math.cos(t * 1.3 + p.p)) + 0.4, p.rot, 0, Math.PI * 2);
          ctx.fill();
        }
        ctx.globalAlpha = 1;
      },
    };
  }

  function build(): void {
    if (!cv) return;
    const scale = look === 'washi' ? 2 : S;
    W = Math.ceil(innerWidth / scale);
    H = Math.ceil(innerHeight / scale);
    cv.width = W;
    cv.height = H;
    scene =
      look === 'tokyo'
        ? tokyo()
        : look === 'vigilante'
          ? vigilante()
          : look === 'arcade'
            ? arcade()
            : look === 'washi'
              ? washi()
              : null;
  }

  // (re)build the scene when the look changes or the window is resized
  $effect(() => {
    void look;
    void cv;
    build();
    let timer: ReturnType<typeof setTimeout> | undefined;
    const onResize = (): void => {
      clearTimeout(timer);
      timer = setTimeout(build, 150);
    };
    addEventListener('resize', onResize);
    return () => {
      removeEventListener('resize', onResize);
      clearTimeout(timer);
    };
  });

  // the frame loop: 30 fps for the cities, 10 for the stars, 4 when reduced; one still frame when stopped
  $effect(() => {
    void look;
    void cv;
    void slow;
    void running;
    void perf.step;
    if (!cv || !scene) return;
    const ctx = cv.getContext('2d')!;
    const base = slow ? 4 : look === 'arcade' ? 10 : look === 'washi' ? 24 : 30;
    const fps = base / (perf.step === 1 ? 2 : 1);
    let raf = 0;
    let last = performance.now();
    let acc = 0;
    let t = shown;
    const frame = (now: number): void => {
      const dt = Math.min(0.1, (now - last) / 1000);
      last = now;
      acc += dt;
      level += ((connected ? 1 : busy ? 0.8 : 0.6) - level) * Math.min(1, dt * 1.5);
      if (acc >= 1 / fps) {
        t += acc;
        shown = t;
        const t0 = performance.now();
        scene?.draw(ctx, t, acc);
        sampleFrame(performance.now() - t0, now);
        acc = 0;
      }
      raf = requestAnimationFrame(frame);
    };
    if (running) raf = requestAnimationFrame(frame);
    else {
      level = connected ? 1 : 0.6;
      scene.draw(ctx, shown, 0); // hold the picture where it was
    }
    return () => cancelAnimationFrame(raf);
  });
</script>

{#if canvasLooks.includes(look)}
  <canvas class="backdrop {look}" bind:this={cv} aria-hidden="true"></canvas>
{:else if look === 'zen'}
  <div class="art {look}" aria-hidden="true"></div>
{:else if look === 'clean-light' || look === 'clean-dark'}
  <div class="soft" class:still={!running} aria-hidden="true">
    <i class="b1"></i><i class="b2"></i><i class="b3"></i>
  </div>
{/if}

<style>
  .backdrop,
  .soft {
    position: fixed;
    inset: 0;
    z-index: 0;
    width: 100%;
    height: 100%;
    pointer-events: none;
  }
  .backdrop {
    image-rendering: pixelated;
  }
  .backdrop.washi {
    image-rendering: auto;
  }
  .backdrop.arcade {
    opacity: 0.9;
  }
  .soft {
    overflow: hidden;
  }
  .soft i {
    position: absolute;
    width: 46vmax;
    height: 46vmax;
    border-radius: 50%;
    /* a soft-edged disc drawn by the gradient, not filter: blur(): no blur to redo on every frame */
    background: radial-gradient(closest-side, var(--c) 55%, transparent);
    opacity: 0.32;
    animation: drift 38s ease-in-out infinite alternate;
  }
  .b1 {
    left: -12vmax;
    top: -14vmax;
    --c: #83d6ff;
  }
  .b2 {
    right: -14vmax;
    top: 20vh;
    --c: #ffb3d1;
    animation-duration: 46s !important;
    animation-direction: alternate-reverse !important;
  }
  .b3 {
    left: 30vw;
    bottom: -22vmax;
    --c: #b8f5c8;
    animation-duration: 54s !important;
  }
  :global([data-theme='clean-dark']) .soft i {
    opacity: 0.14;
  }
  /* Zen: one still picture drawn by gradients, no cost after the first paint */
  .art {
    position: fixed;
    inset: 0;
    z-index: 0;
    pointer-events: none;
  }
  /* raked sand: straight furrows, and rings round one stone (the rings cover the furrows near it) */
  .art.zen {
    background:
      radial-gradient(circle at 78% 72%, #2b302a 0 5vmin, transparent calc(5vmin + 1px)),
      repeating-linear-gradient(transparent 0 14px, rgba(232, 228, 216, 0.03) 14px 15px);
  }
  .art.zen::after {
    content: "";
    position: absolute;
    inset: 0;
    background:
      radial-gradient(circle at 78% 72%, #161816 0 calc(5vmin + 6px), transparent calc(5vmin + 7px)),
      repeating-radial-gradient(circle at 78% 72%, #161816 0 14px, #262a25 14px 15px);
    -webkit-mask: radial-gradient(circle at 78% 72%, #000 0 26vmin, transparent 26.2vmin);
    mask: radial-gradient(circle at 78% 72%, #000 0 26vmin, transparent 26.2vmin);
  }
  .art.zen::before {
    content: "";
    position: absolute;
    inset: 0;
    z-index: 1;
    background: radial-gradient(circle at 78% 72%, #2b302a 0 5vmin, transparent calc(5vmin + 1px));
  }
  .still i {
    animation-play-state: paused;
  }
  @keyframes drift {
    to {
      transform: translate(8vw, 6vh) scale(1.15);
    }
  }
</style>
