// Screenshots of the demo mode (sample servers, nothing connects) with headless Edge or Chrome.
//   npm run build && node scripts/shots.mjs <out dir> name=query[@WxH[@scale]] ...
//   e.g. node scripts/shots.mjs shots "home-dark=theme=dark@1280x800@2" "set=page=settings&lang=ru"
// Prints a layout report for every shot: horizontal overflow and text that is cut off.
import { createServer } from 'node:http';
import { readFile, mkdir, writeFile, mkdtemp, rm } from 'node:fs/promises';
import { existsSync } from 'node:fs';
import { spawn } from 'node:child_process';
import { join, extname, resolve, sep } from 'node:path';
import { tmpdir } from 'node:os';
import { fileURLToPath } from 'node:url';

const dist = resolve(fileURLToPath(new URL('../../dist', import.meta.url)));
const TYPES = {
  '.html': 'text/html',
  '.js': 'text/javascript',
  '.css': 'text/css',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.woff2': 'font/woff2',
};
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

export function serve() {
  const srv = createServer(async (req, res) => {
    const p = resolve(join(dist, decodeURIComponent(new URL(req.url, 'http://x').pathname)));
    const file = p === dist ? join(dist, 'index.html') : p;
    if (!file.startsWith(dist + sep)) return res.writeHead(403).end();
    try {
      const body = await readFile(file);
      res.writeHead(200, { 'Content-Type': TYPES[extname(file)] ?? 'application/octet-stream' }).end(body);
    } catch {
      res.writeHead(404).end();
    }
  });
  return new Promise((ok) =>
    srv.listen(0, '127.0.0.1', () => ok({ srv, base: `http://127.0.0.1:${srv.address().port}/` })),
  );
}

export async function browser() {
  const exe = [
    process.env.BROWSER_EXE,
    'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe',
    'C:/Program Files/Microsoft/Edge/Application/msedge.exe',
    'C:/Program Files/Google/Chrome/Application/chrome.exe',
    '/usr/bin/google-chrome',
  ].find((p) => p && existsSync(p));
  if (!exe) throw new Error('no Edge or Chrome found: set BROWSER_EXE');
  const dir = await mkdtemp(join(tmpdir(), 'sx-shots-'));
  const proc = spawn(
    exe,
    [
      '--headless=new',
      '--remote-debugging-port=0',
      `--user-data-dir=${dir}`,
      '--no-first-run',
      '--hide-scrollbars',
      'about:blank',
    ],
    { stdio: ['ignore', 'ignore', 'pipe'] },
  );
  const url = await new Promise((ok, no) => {
    let buf = '';
    proc.stderr.on('data', (d) => {
      buf += d;
      const m = /DevTools listening on (ws:\S+)/.exec(buf);
      if (m) ok(m[1]);
    });
    proc.on('exit', () => no(new Error('the browser stopped: ' + buf.slice(-300))));
    setTimeout(() => no(new Error('the browser did not start')), 15000).unref();
  });
  const ws = new WebSocket(url);
  await new Promise((ok, no) => ((ws.onopen = ok), (ws.onerror = no)));
  let id = 0;
  const waiting = new Map();
  ws.onmessage = (e) => {
    const m = JSON.parse(e.data);
    const w = waiting.get(m.id);
    if (!w) return;
    waiting.delete(m.id);
    if (m.error) w.no(new Error(m.error.message));
    else w.ok(m.result);
  };
  const send = (method, params = {}, sessionId) =>
    new Promise((ok, no) => {
      waiting.set(++id, { ok, no });
      ws.send(JSON.stringify({ id, method, params, sessionId }));
    });
  async function tab(w, h, scale = 1) {
    const { browserContextId } = await send('Target.createBrowserContext'); // its own storage
    const { targetId } = await send('Target.createTarget', { url: 'about:blank', browserContextId });
    const { sessionId } = await send('Target.attachToTarget', { targetId, flatten: true });
    const cmd = (m, p) => send(m, p, sessionId);
    await cmd('Page.enable');
    await cmd('Emulation.setDeviceMetricsOverride', {
      width: w,
      height: h,
      deviceScaleFactor: scale,
      mobile: false,
    });
    return {
      cmd,
      goto: (u) => cmd('Page.navigate', { url: u }),
      eval: async (x) =>
        (await cmd('Runtime.evaluate', { expression: x, returnByValue: true, awaitPromise: true })).result
          .value,
      shot: async (file) =>
        writeFile(file, Buffer.from((await cmd('Page.captureScreenshot', { format: 'png' })).data, 'base64')),
      close: () => send('Target.closeTarget', { targetId }),
    };
  }
  async function close() {
    await send('Browser.close').catch(() => {});
    await sleep(400);
    await rm(dir, { recursive: true, force: true, maxRetries: 5, retryDelay: 200 }).catch(() => {});
  }
  return { tab, close };
}

// what a person would call broken: the page scrolls sideways, or text is cut without an ellipsis
const LAYOUT = `(() => {
  const out = [];
  const m = document.querySelector('main');
  if (m && m.scrollWidth > m.clientWidth + 1) out.push('page scrolls sideways by ' + (m.scrollWidth - m.clientWidth) + 'px');
  for (const e of document.querySelectorAll('button,p,span,h1,h2,h3,li,label,small,b,em')) {
    if (!e.textContent.trim() || e.closest('.sr-only,.pin,.skip,[aria-hidden=true]')) continue;
    const c = getComputedStyle(e);
    if (c.overflowX === 'visible' && e.scrollWidth > e.clientWidth + 2 && e.clientWidth > 0 && c.display !== 'inline')
      out.push('text wider than its box: ' + e.tagName + '.' + e.className + ' "' + e.textContent.trim().slice(0, 40) + '"');
  }
  if (m) out.push('height ' + m.scrollHeight + '/' + m.clientHeight);
  return [...new Set(out)].slice(0, 8);
})()`;

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const [out, ...specs] = process.argv.slice(2);
  if (!out || !specs.length) {
    console.error('usage: node scripts/shots.mjs <out dir> name=query[@WxH[@scale]] ...');
    process.exit(2);
  }
  await mkdir(out, { recursive: true });
  const { srv, base } = await serve();
  const b = await browser();
  const jobs = specs.map((s) => {
    const [head, size = '1180x820', scale = '1'] = s.split('@');
    const i = head.indexOf('=');
    const [w, h] = size.split('x').map(Number);
    const q = head.slice(i + 1);
    return { name: head.slice(0, i), q: /(^|&)demo/.test(q) ? q : 'demo&' + q, w, h, scale: Number(scale) };
  });
  const worker = async () => {
    for (let j; (j = jobs.shift());) {
      const t = await b.tab(j.w, j.h, j.scale);
      await t.goto(base + '?' + j.q);
      await sleep(2300);
      await t.shot(join(out, j.name + '.png'));
      console.log(j.name + ': ' + (await t.eval(LAYOUT)).join(' | '));
      await t.close();
    }
  };
  await Promise.all([worker(), worker(), worker(), worker()]);
  await b.close();
  srv.close();
}
