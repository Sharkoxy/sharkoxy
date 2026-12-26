<script lang="ts">
  // The 1.9.1 pixel world map: servers as coloured pins (blue in use, green < 150 ms, orange < 400 ms,
  // red slow), wheel or pinch to zoom, drag to move, double-click to zoom in, + - 0 keys. It fills the box it is
  // given: the world keeps its shape (at most 30 % taller, about what a Mercator map does) with sea around it.
  // A dot marks this PC (guessed from its time zone) and a line runs from it to the server in use.
  import { moving } from '../lib/prefs.svelte';
  import { untrack } from 'svelte';
  import MAP from '../lib/classic/map.json';
  import type { NodeView } from '../lib/api';
  import { t } from '../lib/i18n.svelte';
  import { theme } from '../lib/theme.svelte';
  import { here } from '../lib/whereami';

  let {
    nodes,
    active,
    connected,
    onpick,
  }: { nodes: NodeView[]; active: string; connected: boolean; onpick: (id: string) => void } = $props();

  const ZMAX = 40;
  const bits = (() => {
    const bin = atob(MAP.data);
    const b = new Uint8Array(MAP.cols * MAP.rows);
    for (let i = 0; i < b.length; i++) b[i] = (bin.charCodeAt(i >> 3) >> (7 - (i & 7))) & 1;
    return b;
  })();
  const geoU = (lon: number): number => (lon + 180) / 360;
  const geoV = (lat: number): number => (MAP.latMax - lat) / (MAP.latMax - MAP.latMin);

  let box: HTMLDivElement;
  let cv: HTMLCanvasElement;
  let W = $state(0);
  let H = $state(0);
  let view = $state({ z: 1, cx: 0.5, cy: 0.5 });
  let dragging = $state(false);
  let touched = false; // the user moved the map: stop framing the servers by ourselves
  // size of the whole world at zoom 1, in screen pixels
  const ASPECT = MAP.cols / MAP.rows;
  const BW = $derived(Math.max(1, Math.min(W, H * ASPECT)));
  const BH = $derived(Math.max(1, Math.min(H, (BW / ASPECT) * 1.3)));

  function clamp(v: { z: number; cx: number; cy: number }): { z: number; cx: number; cy: number } {
    const z = Math.min(ZMAX, Math.max(1, v.z));
    const hx = Math.min(0.5, W / (2 * BW * z)),
      hy = Math.min(0.5, H / (2 * BH * z));
    return { z, cx: Math.min(1 - hx, Math.max(hx, v.cx)), cy: Math.min(1 - hy, Math.max(hy, v.cy)) };
  }

  function draw(): void {
    if (!cv || !W || !H) return;
    const dpr = Math.min(2, devicePixelRatio || 1);
    if (cv.width !== Math.round(W * dpr)) cv.width = Math.round(W * dpr);
    if (cv.height !== Math.round(H * dpr)) cv.height = Math.round(H * dpr);
    const ctx = cv.getContext('2d')!;
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.imageSmoothingEnabled = false;
    ctx.clearRect(0, 0, W, H);
    const { z, cx, cy } = view;
    const cw = (BW / MAP.cols) * z,
      ch = (BH / MAP.rows) * z;
    const ox = W / 2 - cx * z * BW,
      oy = H / 2 - cy * z * BH;
    const cs = getComputedStyle(box);
    const LAND = cs.getPropertyValue('--map-land').trim();
    const LAND2 = cs.getPropertyValue('--map-land2').trim();
    ctx.fillStyle = cs.getPropertyValue('--map-grat').trim();
    for (let lon = -540; lon <= 540; lon += 30) {
      const x = Math.round(geoU(lon) * BW * z + ox);
      if (x >= 0 && x < W) ctx.fillRect(x, 0, 1, H);
    }
    for (let lat = -360; lat <= 360; lat += 30) {
      const y = Math.round(geoV(lat) * BH * z + oy);
      if (y >= 0 && y < H) ctx.fillRect(0, y, W, 1);
    }
    const x0 = Math.max(0, Math.floor(-ox / cw)),
      x1 = Math.min(MAP.cols - 1, Math.ceil((W - ox) / cw));
    const y0 = Math.max(0, Math.floor(-oy / ch)),
      y1 = Math.min(MAP.rows - 1, Math.ceil((H - oy) / ch));
    const gap = cw >= 7 ? 1 : 0;
    for (let y = y0; y <= y1; y++) {
      const sy = Math.round(oy + y * ch),
        sh = Math.round(oy + (y + 1) * ch) - sy;
      for (let x = x0; x <= x1; x++) {
        if (!bits[y * MAP.cols + x]) continue;
        const sx = Math.round(ox + x * cw),
          sw = Math.round(ox + (x + 1) * cw) - sx;
        ctx.fillStyle = LAND;
        ctx.fillRect(sx, sy, sw - gap, sh - gap);
        if ((y === 0 || !bits[(y - 1) * MAP.cols + x]) && sh >= 3) {
          ctx.fillStyle = LAND2;
          ctx.fillRect(sx, sy, sw - gap, Math.max(1, Math.round(sh * 0.34)));
        }
      }
    }
  }

  $effect(() => {
    void view;
    void W;
    void H;
    void theme.look;
    // wait one frame so a theme change has applied its colours
    const id = requestAnimationFrame(draw);
    return () => cancelAnimationFrame(id);
  });

  $effect(() => {
    const ro = new ResizeObserver(() => {
      W = box.clientWidth;
      H = box.clientHeight;
    });
    ro.observe(box);
    return () => ro.disconnect();
  });

  let raf = 0;
  function flyTo(z: number, cx: number, cy: number): void {
    const from = { ...view };
    const to = clamp({ z, cx, cy });
    const t0 = performance.now();
    const reduce = !moving();
    cancelAnimationFrame(raf);
    const step = (now: number): void => {
      const p = reduce ? 1 : Math.min(1, (now - t0) / 260);
      const e = 1 - (1 - p) ** 3;
      view = clamp({
        z: from.z * (to.z / from.z) ** e,
        cx: from.cx + (to.cx - from.cx) * e,
        cy: from.cy + (to.cy - from.cy) * e,
      });
      if (p < 1) raf = requestAnimationFrame(step);
    };
    raf = requestAnimationFrame(step);
  }

  function zoomAt(f: number, mx: number, my: number): void {
    touched = true;
    const u = (mx - W / 2) / (BW * view.z) + view.cx,
      v = (my - H / 2) / (BH * view.z) + view.cy;
    const z = Math.min(ZMAX, Math.max(1, view.z * f));
    view = clamp({ z, cx: u - (mx - W / 2) / (BW * z), cy: v - (my - H / 2) / (BH * z) });
  }

  /** The view that shows every server (and this PC) with some room around them. */
  function framed(): { z: number; cx: number; cy: number } {
    const g = nodes.filter((n) => n.hasGeo).map((n) => [n.lat ?? 0, n.lon ?? 0] as [number, number]);
    if (!g.length) return { z: 1, cx: 0.5, cy: 0.5 };
    if (here) g.push(here);
    const us = g.map((p) => geoU(p[1])),
      vs = g.map((p) => geoV(p[0]));
    const u0 = Math.min(...us),
      u1 = Math.max(...us),
      v0 = Math.min(...vs),
      v1 = Math.max(...vs);
    const z = Math.min(
      (W * 0.84) / (Math.max(u1 - u0, 0.02) * BW),
      (H * 0.7) / (Math.max(v1 - v0, 0.04) * BH),
      6,
    );
    return { z: Math.max(1, z), cx: (u0 + u1) / 2, cy: (v0 + v1) / 2 };
  }
  function fit(): void {
    const v = framed();
    flyTo(v.z, v.cx, v.cy);
  }
  // until the user moves the map it frames the servers by itself (first list, a resized window)
  const places = $derived(nodes.reduce((k, n) => k + (n.hasGeo ? `${n.lat},${n.lon};` : ''), ''));
  $effect(() => {
    void places;
    if (!W || !H) return;
    untrack(() => (view = clamp(touched ? view : framed())));
  });

  // pointer: drag to move, two fingers to pinch
  const ptrs = new Map<number, [number, number]>();
  let moved = 0;
  let last: [number, number] = [0, 0];
  let pinch = 0;
  function down(e: PointerEvent): void {
    if ((e.target as HTMLElement).closest('.zoomctl')) return;
    ptrs.set(e.pointerId, [e.clientX, e.clientY]);
    moved = 0;
    last = [e.clientX, e.clientY];
    if (ptrs.size === 2) {
      const [a, b] = [...ptrs.values()] as [[number, number], [number, number]];
      pinch = Math.hypot(a[0] - b[0], a[1] - b[1]) || 1;
    }
  }
  function move(e: PointerEvent): void {
    if (!ptrs.has(e.pointerId)) return;
    ptrs.set(e.pointerId, [e.clientX, e.clientY]);
    if (ptrs.size === 2 && pinch) {
      const [a, b] = [...ptrs.values()] as [[number, number], [number, number]];
      const d = Math.hypot(a[0] - b[0], a[1] - b[1]) || 1;
      const r = box.getBoundingClientRect();
      zoomAt(d / pinch, (a[0] + b[0]) / 2 - r.left, (a[1] + b[1]) / 2 - r.top);
      pinch = d;
      moved = 99;
      return;
    }
    const dx = e.clientX - last[0],
      dy = e.clientY - last[1];
    moved += Math.abs(dx) + Math.abs(dy);
    if (!dragging && moved > 6) {
      dragging = true;
      box.setPointerCapture(e.pointerId);
    }
    if (dragging) {
      touched = true;
      view = clamp({ z: view.z, cx: view.cx - dx / (BW * view.z), cy: view.cy - dy / (BH * view.z) });
      last = [e.clientX, e.clientY];
    }
  }
  function up(e: PointerEvent): void {
    ptrs.delete(e.pointerId);
    if (ptrs.size < 2) pinch = 0;
    if (!ptrs.size) dragging = false;
  }
  function wheel(e: WheelEvent): void {
    e.preventDefault();
    const r = box.getBoundingClientRect();
    zoomAt(
      Math.exp(-Math.max(-120, Math.min(120, e.deltaY)) * 0.0022),
      e.clientX - r.left,
      e.clientY - r.top,
    );
  }
  function dbl(e: MouseEvent): void {
    if ((e.target as HTMLElement).closest('.pin,.zoomctl')) return;
    const r = box.getBoundingClientRect();
    zoomAt(2, e.clientX - r.left, e.clientY - r.top);
  }
  function key(e: KeyboardEvent): void {
    if (e.key === '+' || e.key === '=') flyTo(view.z * 1.8, view.cx, view.cy);
    else if (e.key === '-' || e.key === '_') flyTo(view.z / 1.8, view.cx, view.cy);
    else if (e.key === '0') flyTo(1, 0.5, 0.5);
    else return;
    e.preventDefault();
  }
  // a drag must not count as a click on a pin
  function stopDragClick(e: MouseEvent): void {
    if (moved > 6) {
      e.stopPropagation();
      e.preventDefault();
      moved = 0;
    }
  }

  const color = (d: number): string =>
    d > 0
      ? d < 150
        ? 'var(--color-success)'
        : d < 400
          ? 'var(--color-warning)'
          : 'var(--color-danger)'
      : d < 0
        ? 'var(--color-danger)'
        : 'var(--color-text-disabled)';

  type Pin = {
    x: number;
    y: number;
    u: number;
    v: number;
    count: number;
    act: boolean;
    best: NodeView;
    title: string;
    lines: string[];
    places: number;
  };
  const at = (u: number, v: number): [number, number] => [
    (u - view.cx) * view.z * BW + W / 2,
    (v - view.cy) * view.z * BH + H / 2,
  ];
  const me = $derived(here && W ? at(geoU(here[1]), geoV(here[0])) : null);
  // the way your traffic takes: a bow from this PC to the server in use
  const route = $derived.by((): string => {
    const n = connected ? nodes.find((n) => n.id === active && n.hasGeo) : undefined;
    if (!n || !me) return '';
    const [x1, y1] = me,
      [x2, y2] = at(geoU(n.lon ?? 0), geoV(n.lat ?? 0));
    const d = Math.hypot(x2 - x1, y2 - y1);
    if (d < 14) return '';
    const lift = Math.min(H * 0.3, d * 0.28);
    return `M${x1.toFixed(1)} ${y1.toFixed(1)}Q${((x1 + x2) / 2).toFixed(1)} ${((y1 + y2) / 2 - lift).toFixed(1)} ${x2.toFixed(1)} ${y2.toFixed(1)}`;
  });
  const placed = $derived(nodes.filter((n) => n.hasGeo));
  const unplaced = $derived(nodes.length - placed.length);
  const pins = $derived.by((): Pin[] => {
    if (!W || !H) return [];
    const groups = new Map<string, { lat: number; lon: number; place: string; nodes: NodeView[] }>();
    for (const n of placed) {
      const k = `${(n.lat ?? 0).toFixed(2)},${(n.lon ?? 0).toFixed(2)}`;
      const g = groups.get(k) ?? { lat: n.lat ?? 0, lon: n.lon ?? 0, place: n.place, nodes: [] };
      g.nodes.push(n);
      groups.set(k, g);
    }
    const items = [...groups.values()].flatMap((g) => {
      const u = geoU(g.lon),
        v = geoV(g.lat);
      const [x, y] = at(u, v);
      if (x < -24 || x > W + 24 || y < -24 || y > H + 24) return [];
      const best =
        [...g.nodes].filter((n) => n.delay > 0).sort((a, b) => a.delay - b.delay)[0] ?? g.nodes[0]!;
      return [{ g, x, y, u, v, best, act: connected && g.nodes.some((n) => n.id === active) }];
    });
    const rank = (d: number): number => (d > 0 ? d : 1e9);
    items.sort((a, b) => Number(b.act) - Number(a.act) || rank(a.best.delay) - rank(b.best.delay));
    const clusters: (typeof items)[] = [];
    for (const it of items) {
      const c = clusters.find((c) => Math.abs(c[0]!.x - it.x) < 20 && Math.abs(c[0]!.y - it.y) < 20);
      if (c) c.push(it);
      else clusters.push([it]);
    }
    return clusters.map((c) => {
      const rep = c[0]!;
      const count = c.reduce((s, m) => s + m.g.nodes.length, 0);
      const d = rep.best.delay;
      const multi = c.length > 1;
      return {
        x: rep.x,
        y: rep.y,
        u: c.reduce((s, m) => s + m.u, 0) / c.length,
        v: c.reduce((s, m) => s + m.v, 0) / c.length,
        count,
        act: c.some((m) => m.act),
        best: rep.best,
        places: c.length,
        title: multi ? t('map.places', { n: c.length }) : rep.g.place,
        lines: multi
          ? [...c.slice(0, 4).map((m) => `${m.g.place} · ${m.g.nodes.length}`), t('map.clickZoom')]
          : [
              `${count} · ${d > 0 ? t('map.best', { ms: d }) : d < 0 ? t('map.unreachable') : t('map.untested')}`,
              connected ? t('map.clickUse') : t('map.clickConnect'),
            ],
      };
    });
  });
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
<div
  class="mapbox"
  class:drag={dragging}
  bind:this={box}
  role="application"
  aria-label="{t('map.title')}. {t('map.hint')}"
  tabindex="0"
  onpointerdown={down}
  onpointermove={move}
  onpointerup={up}
  onpointercancel={up}
  onwheel={wheel}
  ondblclick={dbl}
  onkeydown={key}
  onclickcapture={stopDragClick}
>
  <canvas bind:this={cv}></canvas>
  <svg class="route" aria-hidden="true">
    {#if route}<path class="lane" d={route} /><path class="flow" d={route} />{/if}
  </svg>
  {#if me}
    <span
      class="me"
      style:left="{me[0].toFixed(1)}px"
      style:top="{me[1].toFixed(1)}px"
      title={t('map.youHint')}
    >
      <em>{t('map.you')}</em>
    </span>
  {/if}
  {#each pins as p (p.best.id)}
    <button
      class="pin"
      class:on={p.act}
      class:l={p.x < 90}
      class:r={p.x > W - 90}
      class:b={p.y < 70}
      style:left="{p.x.toFixed(1)}px"
      style:top="{p.y.toFixed(1)}px"
      style:--c={p.act ? 'var(--color-chart-up)' : color(p.best.delay)}
      aria-label="{p.title}: {p.lines.join(', ')}"
      onclick={() => (p.places > 1 ? flyTo(view.z * 2.6, p.u, p.v) : onpick(p.best.id))}
    >
      {#if p.count > 1}<b>{p.count}</b>{/if}
      <span class="tip">
        <strong>{p.title}</strong>{#each p.lines as l (l)}<em>{l}</em>{/each}
      </span>
    </button>
  {/each}
  <div class="zoomctl">
    <button
      title={t('map.zoomIn')}
      aria-label={t('map.zoomIn')}
      onclick={() => ((touched = true), flyTo(view.z * 1.8, view.cx, view.cy))}
    >
      +
    </button>
    <button
      title={t('map.zoomOut')}
      aria-label={t('map.zoomOut')}
      onclick={() => ((touched = true), flyTo(view.z / 1.8, view.cx, view.cy))}
    >
      −
    </button>
    <button title={t('map.fit')} aria-label={t('map.fit')} onclick={() => ((touched = false), fit())}>
      ⤢
    </button>
    <button
      title={t('map.world')}
      aria-label={t('map.world')}
      onclick={() => ((touched = true), flyTo(1, 0.5, 0.5))}
    >
      ◎
    </button>
  </div>
  <div class="legend">
    {#if !nodes.length}
      <span>{t('map.empty')}</span>
    {:else}
      <span><i style:background="var(--color-chart-up)"></i>{t('map.inUse')}</span>
      <span><i style:background="var(--color-success)"></i>&lt;150 ms</span>
      <span><i style:background="var(--color-warning)"></i>&lt;400 ms</span>
      <span><i style:background="var(--color-danger)"></i>{t('map.slow')}</span>
      {#if unplaced}<span>{t('map.unplaced', { n: unplaced })}</span>{/if}
    {/if}
  </div>
</div>

<style>
  .mapbox {
    position: relative;
    width: 100%;
    height: 100%;
    min-height: 220px;
    background: var(--map-ocean);
    border-radius: var(--theme-radius-control, 12px);
    box-shadow: inset 0 0 0 1px var(--color-border);
    overflow: hidden;
    cursor: grab;
    touch-action: none;
    user-select: none;
  }
  .mapbox.drag {
    cursor: grabbing;
  }
  canvas {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    image-rendering: pixelated;
  }
  .pin {
    position: absolute;
    z-index: 2;
    width: 14px;
    height: 14px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    transform: translate(-50%, -50%);
    background: var(--c);
    box-shadow:
      0 0 0 2px var(--color-surface-raised),
      0 2px 6px rgba(0, 0, 0, 0.35);
    cursor: pointer;
    animation: pop 380ms var(--ease-decelerate) both;
  }
  @keyframes pop {
    from {
      transform: translate(-50%, -50%) scale(0);
    }
  }
  .pin:hover,
  .pin:focus-visible {
    z-index: 30;
    filter: brightness(1.15);
  }
  .pin.on {
    width: 18px;
    height: 18px;
    z-index: 20;
  }
  .pin.on::before {
    content: '';
    position: absolute;
    inset: -10px;
    border: 2px solid var(--c);
    border-radius: 50%;
    animation: ring 1.4s ease-out infinite;
  }
  @keyframes ring {
    from {
      transform: scale(0.5);
      opacity: 1;
    }
    to {
      transform: scale(1.3);
      opacity: 0;
    }
  }
  .pin b {
    position: absolute;
    top: -12px;
    right: -16px;
    min-width: 18px;
    height: 18px;
    padding: 0 4px;
    border-radius: 9px;
    background: var(--color-text);
    color: var(--color-surface-raised);
    font: 600 10px/18px var(--font-sans);
    box-shadow: 0 0 0 2px var(--color-surface-raised);
  }
  .tip {
    position: absolute;
    left: 50%;
    bottom: calc(100% + 14px);
    transform: translateX(-50%);
    padding: 8px 11px;
    white-space: nowrap;
    text-align: start;
    background: var(--color-surface-raised);
    color: var(--color-text);
    border-radius: 10px;
    box-shadow:
      var(--elevation-3, 0 8px 24px rgba(0, 0, 0, 0.3)),
      0 0 0 1px var(--color-border);
    font-size: 13px;
    line-height: 1.35;
    opacity: 0;
    pointer-events: none;
    transition: opacity var(--duration-fast);
  }
  .tip strong {
    display: block;
    font-weight: 600;
  }
  .tip em {
    display: block;
    font-style: normal;
    color: var(--color-text-muted);
  }
  .pin:hover .tip,
  .pin:focus-visible .tip {
    opacity: 1;
  }
  .pin.b .tip {
    bottom: auto;
    top: calc(100% + 14px);
  }
  .pin.l .tip {
    left: 0;
    transform: none;
  }
  .pin.r .tip {
    left: auto;
    right: 0;
    transform: none;
  }
  .zoomctl {
    position: absolute;
    right: 10px;
    top: 10px;
    z-index: 40;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .zoomctl button {
    width: 32px;
    height: 32px;
    display: grid;
    place-items: center;
    border: 0;
    border-radius: var(--theme-radius-control, 10px);
    background: var(--color-surface-raised);
    color: var(--color-text);
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.25);
    font-size: 16px;
    cursor: pointer;
  }
  .zoomctl button:hover {
    background: var(--color-surface-hover);
  }
  .legend {
    position: absolute;
    left: 10px;
    bottom: 10px;
    z-index: 25;
    display: flex;
    flex-wrap: wrap;
    gap: 4px 12px;
    max-width: calc(100% - 20px);
    padding: 5px 10px;
    border-radius: var(--theme-radius-control, 10px);
    background: color-mix(in srgb, var(--color-surface-raised) 90%, transparent);
    color: var(--color-text-muted);
    font-size: 12px;
    pointer-events: none;
  }
  .legend span {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }
  .legend i {
    width: 9px;
    height: 9px;
    border-radius: 3px;
  }
  .route {
    position: absolute;
    inset: 0;
    z-index: 1;
    width: 100%;
    height: 100%;
    pointer-events: none;
  }
  .route path {
    fill: none;
    stroke: var(--color-chart-up);
    stroke-linecap: round;
  }
  .lane {
    stroke-width: 5;
    opacity: 0.22;
  }
  .flow {
    stroke-width: 2;
    stroke-dasharray: 5 9;
    animation: flow 900ms linear infinite;
  }
  @keyframes flow {
    to {
      stroke-dashoffset: -14;
    }
  }
  .me {
    position: absolute;
    z-index: 3;
    width: 11px;
    height: 11px;
    transform: translate(-50%, -50%);
    border: 3px solid var(--color-surface-raised);
    border-radius: 50%;
    background: var(--color-text);
    box-shadow: 0 1px 5px rgba(0, 0, 0, 0.45);
    box-sizing: content-box;
  }
  .me em {
    position: absolute;
    right: calc(100% + 6px);
    top: 50%;
    transform: translateY(-50%);
    padding: 1px 6px;
    border-radius: 6px;
    background: var(--color-surface-raised);
    color: var(--color-text);
    font: 600 11px/16px var(--font-sans);
    white-space: nowrap;
  }

  /* 8-bit Arcade: the old square pins with black outlines and a yellow ring */
  :global([data-theme='arcade']) .mapbox {
    border-radius: 0;
    box-shadow: 0 0 0 4px #000;
  }
  :global([data-theme='arcade']) .pin {
    border-radius: 0;
    box-shadow:
      0 0 0 3px #000,
      0 0 0 5px #fff1e8;
    animation-timing-function: steps(3, end);
  }
  :global([data-theme='arcade']) .pin.on {
    box-shadow:
      0 0 0 3px #000,
      0 0 0 6px #ffec27;
  }
  :global([data-theme='arcade']) .pin.on::before {
    border: 3px solid #ffec27;
    border-radius: 0;
    animation-timing-function: steps(4, end);
  }
  :global([data-theme='arcade']) .pin b {
    border-radius: 0;
    font:
      8px/18px 'Press Start 2P',
      monospace;
    box-shadow: 0 0 0 2px #000;
  }
  :global([data-theme='arcade']) .me,
  :global([data-theme='arcade']) .me em,
  :global([data-theme='arcade']) .legend i {
    border-radius: 0;
  }
  :global([data-theme='arcade']) .flow {
    animation-timing-function: steps(4, end);
  }
  :global([data-theme='arcade']) .tip,
  :global([data-theme='arcade']) .zoomctl button,
  :global([data-theme='arcade']) .legend {
    border-radius: 0;
    background: #000;
    box-shadow: 0 0 0 3px #fff1e8;
  }
  :global([data-theme='arcade']) .zoomctl button {
    background: #83769c;
    box-shadow:
      inset -3px -3px 0 rgba(0, 0, 0, 0.35),
      inset 3px 3px 0 rgba(255, 255, 255, 0.25),
      0 0 0 3px #000;
  }
  :global([data-theme='midnight']) .mapbox,
  :global([data-theme='midnight']) .legend,
  :global([data-theme='midnight']) .me em,
  :global([data-theme='midnight']) .pin,
  :global([data-theme='midnight']) .tip,
  :global([data-theme='midnight']) .zoomctl button {
    border-radius: 0;
  }
  :global([data-theme='tokyo']) .mapbox {
    box-shadow:
      inset 0 0 0 1px #3a2470,
      inset 0 0 40px rgba(255, 43, 214, 0.15);
  }
  :global([data-theme='tokyo']) .pin {
    box-shadow:
      0 0 0 2px #0a0518,
      0 0 10px var(--c),
      0 0 18px var(--c);
  }
  :global([data-theme='tokyo']) .flow {
    filter: drop-shadow(0 0 4px var(--color-chart-up));
  }
  :global([data-theme='vigilante']) .mapbox {
    border-radius: 2px;
  }
  :global([data-theme='vigilante']) .pin {
    box-shadow:
      0 0 0 2px #050608,
      0 0 12px var(--c);
  }
  @media (prefers-reduced-motion: reduce) {
    .pin,
    .flow,
    .pin.on::before {
      animation: none;
    }
  }
</style>
