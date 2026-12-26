// Generates docs/social-preview.png (1280x640) and docs/banner.gif (960x320 animated GIF89a)
// from Sharkoxy's own pixel shark mascot, world map mask, and theme palettes. Zero extra deps.
//   node scripts/release-media.mjs
import { readFile, writeFile, mkdir } from 'node:fs/promises';
import { resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { browser } from './shots.mjs';

const root = resolve(fileURLToPath(new URL('../../..', import.meta.url)));
const mascotSvg = await readFile(resolve(root, 'ui/app/src/assets/mascot/connected.svg'), 'utf8');
const mapData = JSON.parse(await readFile(resolve(root, 'ui/app/src/lib/classic/map.json'), 'utf8'));
const fontB64 = (
  await readFile(resolve(root, 'ui/app/src/assets/fonts/PressStart2P.woff2'))
).toString('base64');

function mapRects(fill, opacity) {
  const { cols, rows, data } = mapData;
  const raw = Buffer.from(data, 'base64');
  let out = '';
  for (let y = 0; y < rows; y++) {
    let x = 0;
    while (x < cols) {
      const i = y * cols + x;
      if ((raw[i >> 3] >> (7 - (i & 7))) & 1) {
        const s = x;
        while (x < cols) {
          const j = y * cols + x;
          if (!((raw[j >> 3] >> (7 - (j & 7))) & 1)) break;
          x++;
        }
        out += `<rect x="${s}" y="${y}" width="${x - s}" height="1"/>`;
      } else {
        x++;
      }
    }
  }
  return `<svg viewBox="0 0 ${cols} ${rows}" preserveAspectRatio="xMidYMid slice" style="position:absolute;inset:0;width:100%;height:100%;opacity:${opacity};fill:${fill}" shape-rendering="crispEdges">${out}</svg>`;
}

const themes = [
  { name: 'Clean Dark', bg: '#0e1116', panel: '#171c24', text: '#eef2f6', muted: '#9aa7b8', accent: '#3b82f6', land: '#253244', chip: '#1f2937', green: '#22c55e' },
  { name: 'Neon Tokyo', bg: '#0b061f', panel: '#170c36', text: '#fdf0ff', muted: '#c6a5df', accent: '#ff2bd6', land: '#2e1659', chip: '#241046', green: '#00f5a0' },
  { name: 'Washi', bg: '#f3eee3', panel: '#fbf8f1', text: '#1f1a14', muted: '#5d5347', accent: '#c0392b', land: '#d7cdb8', chip: '#ece4d4', green: '#2e6f40' },
  { name: '8-bit Arcade', bg: '#0c0a1f', panel: '#1d2b53', text: '#fff1e8', muted: '#c2c3c7', accent: '#ffec27', land: '#008751', chip: '#000000', green: '#00e436' },
  { name: 'Vigilante', bg: '#07080a', panel: '#13161c', text: '#e8edf0', muted: '#9ca8b4', accent: '#ffc800', land: '#232832', chip: '#1c2028', green: '#22c55e' },
  { name: 'Zen', bg: '#161816', panel: '#202420', text: '#e8e4d8', muted: '#a9ad9d', accent: '#a7c49b', land: '#2f352e', chip: '#262b25', green: '#9fc592' },
];

const sharkDataUri = 'data:image/svg+xml;base64,' + Buffer.from(mascotSvg).toString('base64');

function htmlPage(w, h, th, opts = {}) {
  const { tag = 'v2.0', sub = 'Fast, calm, open-source proxy client for Windows', bob = 0, step = 0, social = false } = opts;
  const dots = themes
    .map(
      (x, i) =>
        `<span style="width:${i === step ? 28 : 12}px;height:12px;border-radius:99px;background:${x.accent};opacity:${i === step ? 1 : 0.45};display:inline-block"></span>`,
    )
    .join('');
  return `<!doctype html><html><head><meta charset="utf-8"><style>
    @font-face{font-family:'PS2P';src:url(data:font/woff2;base64,${fontB64}) format('woff2');}
    *{box-sizing:border-box;margin:0;padding:0}
    body{width:${w}px;height:${h}px;overflow:hidden;background:${th.bg};color:${th.text};font-family:'Segoe UI',system-ui,sans-serif;position:relative}
    .glow{position:absolute;inset:0;background:radial-gradient(650px 360px at 78% 48%, ${th.accent}28, transparent 70%),radial-gradient(500px 260px at 12% 15%, ${th.green}18, transparent 70%)}
    .card{position:relative;z-index:2;width:100%;height:100%;display:flex;align-items:center;justify-content:space-between;padding:${social ? '64px 80px' : '36px 56px'}}
    .badge{display:inline-flex;align-items:center;gap:10px;padding:${social ? '10px 18px' : '7px 14px'};border-radius:999px;background:${th.panel};border:2px solid ${th.accent};font-family:'PS2P',monospace;font-size:${social ? 14 : 11}px;color:${th.accent};margin-bottom:${social ? 26 : 16}px}
    h1{font-family:'PS2P',monospace;font-size:${social ? 64 : 44}px;line-height:1.15;letter-spacing:2px;margin-bottom:${social ? 20 : 12}px;text-shadow:4px 4px 0 ${th.accent}44}
    .sub{font-size:${social ? 26 : 19}px;color:${th.muted};max-width:${social ? 660 : 540}px;line-height:1.45;margin-bottom:${social ? 30 : 20}px}
    .pills{display:flex;gap:12px;flex-wrap:wrap}
    .pill{background:${th.chip};border:1.5px solid ${th.muted}44;color:${th.text};padding:${social ? '9px 16px' : '6px 12px'};border-radius:10px;font-size:${social ? 17 : 13}px;font-weight:600}
    .right{display:flex;flex-direction:column;align-items:center;gap:14px}
    .frame{background:${th.panel};border:3px solid ${th.accent};border-radius:${th.name === '8-bit Arcade' ? '0' : '28px'};padding:${social ? '28px' : '18px'};box-shadow:0 24px 60px rgba(0,0,0,.35)}
    .shark{width:${social ? 220 : 156}px;height:${social ? 220 : 156}px;image-rendering:pixelated;transform:translateY(${bob}px);display:block}
    .themeName{font-family:'PS2P',monospace;font-size:${social ? 12 : 10}px;color:${th.muted};letter-spacing:1px}
    .swatches{position:absolute;bottom:${social ? 32 : 18}px;left:${social ? 80 : 56}px;display:flex;gap:8px;z-index:3}
    .bar{position:absolute;top:0;left:0;right:0;height:6px;background:${th.accent};z-index:3}
  </style></head><body>
    <div class="bar"></div>
    ${mapRects(th.land, social ? 0.52 : 0.45)}
    <div class="glow"></div>
    <div class="card">
      <div>
        <div class="badge"><span style="width:10px;height:10px;border-radius:99px;background:${th.green};display:inline-block"></span>SHARKOXY ${tag} · GPL-3.0</div>
        <h1>SHARKOXY</h1>
        <p class="sub">${sub}</p>
        <div class="pills">
          <span class="pill">~1.5–2.0 s median connect</span>
          <span class="pill">sing-box bundled</span>
          <span class="pill">EN · 中文 · RU</span>
        </div>
      </div>
      <div class="right">
        <div class="frame"><img class="shark" src="${sharkDataUri}" alt="Sharkoxy"/></div>
        <div class="themeName">${th.name.toUpperCase()}</div>
      </div>
    </div>
    <div class="swatches">${dots}</div>
  </body></html>`;
}

// ---- Minimal pure-JS GIF89a encoder (global/local 256-color palette + LZW) -----------------
function lzwEncode(indices, minCodeSize = 8) {
  const clear = 1 << minCodeSize;
  const eoi = clear + 1;
  let codeSize = minCodeSize + 1;
  let nextCode = eoi + 1;
  let dict = new Map();
  const reset = () => {
    dict = new Map();
    codeSize = minCodeSize + 1;
    nextCode = eoi + 1;
  };
  const bytes = [];
  let bitBuf = 0;
  let bitLen = 0;
  const write = (code) => {
    bitBuf |= code << bitLen;
    bitLen += codeSize;
    while (bitLen >= 8) {
      bytes.push(bitBuf & 0xff);
      bitBuf >>>= 8;
      bitLen -= 8;
    }
  };
  write(clear);
  let prefix = indices[0];
  for (let i = 1; i < indices.length; i++) {
    const k = indices[i];
    const key = (prefix << 8) | k;
    const hit = dict.get(key);
    if (hit !== undefined) {
      prefix = hit;
    } else {
      write(prefix);
      if (nextCode < 4096) {
        dict.set(key, nextCode++);
        // GIF LZW: the decoder's table lags the encoder's by one entry, so grow one code later.
        if (nextCode === (1 << codeSize) + 1 && codeSize < 12) codeSize++;
      } else {
        write(clear);
        reset();
      }
      prefix = k;
    }
  }
  write(prefix);
  write(eoi);
  if (bitLen > 0) bytes.push(bitBuf & 0xff);
  const out = [minCodeSize];
  for (let i = 0; i < bytes.length; i += 255) {
    const len = Math.min(255, bytes.length - i);
    out.push(len, ...bytes.slice(i, i + len));
  }
  out.push(0);
  return Buffer.from(out);
}

// Per-frame top-256 frequency palette quantized to 5-bit RGB (32768 buckets) — fast and crisp for UI.
function quantizeFrame(rgba) {
  const counts = new Map();
  for (let i = 0; i < rgba.length; i += 4) {
    const key = ((rgba[i] >> 3) << 10) | ((rgba[i + 1] >> 3) << 5) | (rgba[i + 2] >> 3);
    counts.set(key, (counts.get(key) ?? 0) + 1);
  }
  const top = [...counts.entries()].sort((a, b) => b[1] - a[1]).slice(0, 256);
  const pal = new Uint8Array(256 * 3);
  const palRGB = [];
  const exact = new Map();
  for (let i = 0; i < top.length; i++) {
    const k = top[i][0];
    const r = ((k >> 10) & 31) * 8 + 4;
    const g = ((k >> 5) & 31) * 8 + 4;
    const b = (k & 31) * 8 + 4;
    pal[i * 3] = Math.min(255, r);
    pal[i * 3 + 1] = Math.min(255, g);
    pal[i * 3 + 2] = Math.min(255, b);
    palRGB.push([pal[i * 3], pal[i * 3 + 1], pal[i * 3 + 2]]);
    exact.set(k, i);
  }
  const cache = new Map();
  const idx = new Uint8Array(rgba.length / 4);
  for (let i = 0, p = 0; i < rgba.length; i += 4, p++) {
    const r = rgba[i], g = rgba[i + 1], b = rgba[i + 2];
    const k = ((r >> 3) << 10) | ((g >> 3) << 5) | (b >> 3);
    let c = exact.get(k) ?? cache.get(k);
    if (c === undefined) {
      let best = 0, bestD = 1e9;
      for (let j = 0; j < palRGB.length; j++) {
        const dr = r - palRGB[j][0], dg = g - palRGB[j][1], db = b - palRGB[j][2];
        const d = dr * dr + dg * dg + db * db;
        if (d < bestD) { bestD = d; best = j; }
      }
      c = best;
      cache.set(k, c);
    }
    idx[p] = c;
  }
  return { pal, idx };
}

function encodeGif(w, h, frames, delayCs = 120) {
  const parts = [];
  const u16 = (v) => Buffer.from([v & 0xff, (v >> 8) & 0xff]);
  parts.push(Buffer.from('GIF89a'));
  parts.push(u16(w), u16(h), Buffer.from([0x70, 0x00, 0x00])); // no global color table
  // Netscape loop extension (infinite)
  parts.push(Buffer.from([0x21, 0xff, 0x0b]), Buffer.from('NETSCAPE2.0'), Buffer.from([0x03, 0x01, 0x00, 0x00, 0x00]));
  for (const rgba of frames) {
    const { pal, idx } = quantizeFrame(rgba);
    parts.push(Buffer.from([0x21, 0xf9, 0x04, 0x04]), u16(delayCs), Buffer.from([0x00, 0x00]));
    parts.push(Buffer.from([0x2c]), u16(0), u16(0), u16(w), u16(h), Buffer.from([0x87])); // local table, 256 colors
    parts.push(Buffer.from(pal));
    parts.push(lzwEncode(idx, 8));
  }
  parts.push(Buffer.from([0x3b]));
  return Buffer.concat(parts);
}

await mkdir(resolve(root, 'docs'), { recursive: true });
const b = await browser();

// 1. docs/social-preview.png (1280x640)
{
  const t = await b.tab(1280, 640, 1);
  await t.goto('data:text/html;charset=utf-8,' + encodeURIComponent(htmlPage(1280, 640, themes[0], { social: true, step: 0 })));
  await new Promise((r) => setTimeout(r, 400));
  await t.shot(resolve(root, 'docs/social-preview.png'));
  await t.close();
  console.log('wrote docs/social-preview.png');
}

// 2. docs/banner.gif (960x320, 6 themes)
{
  const w = 960, h = 320;
  const t = await b.tab(w, h, 1);
  const frames = [];
  for (let i = 0; i < themes.length; i++) {
    const bob = i % 2 === 0 ? -4 : 4;
    await t.goto('data:text/html;charset=utf-8,' + encodeURIComponent(htmlPage(w, h, themes[i], { step: i, bob })));
    await new Promise((r) => setTimeout(r, 250));
    const pngB64 = (await t.cmd('Page.captureScreenshot', { format: 'png' })).data;
    const rawB64 = await t.eval(`(async () => {
      const img = new Image();
      img.src = 'data:image/png;base64,${pngB64}';
      await img.decode();
      const c = document.createElement('canvas');
      c.width = ${w}; c.height = ${h};
      const ctx = c.getContext('2d');
      ctx.drawImage(img, 0, 0);
      const d = ctx.getImageData(0, 0, ${w}, ${h}).data;
      let bin = '';
      const bytes = new Uint8Array(d.buffer);
      for (let k = 0; k < bytes.length; k += 8192) bin += String.fromCharCode(...bytes.subarray(k, k + 8192));
      return btoa(bin);
    })()`);
    frames.push(Buffer.from(rawB64, 'base64'));
  }
  await t.close();
  const gif = encodeGif(w, h, frames, 130);
  await writeFile(resolve(root, 'docs/banner.gif'), gif);
  console.log(`wrote docs/banner.gif (${(gif.length / 1024).toFixed(1)} KB, ${frames.length} frames)`);
}

await b.close();
