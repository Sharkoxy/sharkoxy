// Sample engine state for design review in a plain browser (open the page with ?demo).
import type { EngineState, HistPoint, NodeView, Settings } from './api';

// ?demo=connecting shows the engine half-way through connecting; ?demo=error shows an error.
const variant = new URLSearchParams(location.search).get('demo') ?? '';

const rows: [string, string, number, string, number, number][] = [
  ['HK-01 IPLC', 'trojan', 70, 'Hong Kong', 22.32, 114.17],
  ['JP-Tokyo-03', 'trojan', 55, 'Tokyo', 35.68, 139.69],
  ['Mumbai', 'trojan', 70, 'Mumbai', 19.08, 72.88],
  ['新加坡 03', 'vless', 89, 'Singapore', 1.35, 103.82],
  ['Osaka 02', 'hysteria2', 62, 'Osaka', 34.69, 135.5],
  ['Seoul 01', 'vless', 96, 'Seoul', 37.57, 126.98],
  ['Frankfurt 1', 'vmess', 182, 'Frankfurt', 50.11, 8.68],
  ['London 4', 'ss', 214, 'London', 51.51, -0.13],
  ['Los Angeles', 'trojan', 148, 'Los Angeles', 34.05, -118.24],
  ['New York 2', 'vless', 226, 'New York', 40.71, -74.0],
  ['São Paulo', 'vmess', 338, 'São Paulo', -23.55, -46.63],
  ['Cape Town', 'ss', 412, 'Cape Town', -33.92, 18.42],
  ['Sydney 1', 'trojan', 455, 'Sydney', -33.87, 151.21],
  ['Moscow 3', 'vless', -1, 'Moscow', 55.76, 37.62],
];
const nodes: NodeView[] = rows.map(([name, type, delay, place, lat, lon], i) => ({
  id: `n${i}`,
  name,
  type,
  delay,
  place,
  lat,
  lon,
  hasGeo: true,
  server: '',
  src: '',
  ...(i < 4 ? { mbps: [84, 61, 38.5, 72][i] } : {}),
}));

const settings: Settings = {
  lang: '',
  theme: 'apple',
  bypass: true,
  sysProxy: true,
  testUrl: 'http://www.gstatic.com/generate_204',
  mirror: '',
  autoStart: true,
  autoConnect: true,
  autoUpdate: true,
  lan: false,
  directList: '',
  proxyList: '',
  checkSecs: 60,
  selfUpdate: true,
  noAnim: false,
  linkAll: false,
  terms: variant === 'terms' ? '' : '1',
};
let active = 'n0';
let welcomed = variant !== 'fresh'; // ?demo=fresh: About says thank you after the first Connect
let pinned = false;

export function demoAct(path: string, body: Record<string, unknown>, connected: boolean): EngineState {
  if (path === 'settings') {
    if (body.welcomed === true) welcomed = true;
    Object.assign(settings, body);
  }
  if (path === 'select') {
    pinned = body.id !== 'auto';
    active = pinned ? String(body.id) : 'n1';
  }
  return demoState(connected);
}

export function demoState(connected: boolean): EngineState {
  const busy = !connected && variant === 'connecting';
  const now = Math.floor(Date.now() / 1000);
  const hist: HistPoint[] = [];
  for (let i = 0; i < 90; i++) {
    const x = i + (now % 90);
    const w = Math.max(0, Math.sin(x / 9)) ** 3 + Math.max(0, Math.sin(x / 4 + 2)) ** 5 * 0.5;
    hist.push({ d: 1.4e5 + w * 2.6e6 + (x % 7) * 3e4, u: 6e4 + w * 1.6e5, p: 68 + (x % 9) });
  }
  return {
    version: 'demo',
    connected,
    busy: busy ? 'connecting' : '',
    testing: false,
    error: variant === 'error' ? 'none of the 14 servers answered' : '',
    pinned,
    netDown: false,
    live: connected ? 74 : 0,
    active: connected ? active : '',
    nodes: nodes.map((n) => ({ ...n })),
    up: connected ? 83_000 : 0,
    down: connected ? 2_400_000 : 0,
    hist: connected ? hist : [],
    profiles: [
      { id: 'p1', name: 'My subscription', count: 11, updated: '2026-12-25 09:30', refreshable: true },
      { id: 'p2', name: 'Backup', count: 3, off: true, refreshable: true },
    ],
    core: { installed: true, version: '1.14.4', dir: '', downloading: false, done: 0, total: 0, error: '' },
    tor: {
      installed: true,
      phase: settings.tor && connected ? 'ready' : '',
      progress: 100,
      done: 0,
      total: 0,
      version: '16.0.4',
    },
    settings: { ...settings },
    checks: connected
      ? [
          { name: 'Google', ms: 121 },
          { name: 'YouTube', ms: 138 },
          { name: 'GitHub', ms: 202 },
          { name: 'ChatGPT', ms: 164 },
          { name: 'Telegram', ms: 431 },
          { name: 'Baidu', ms: 28 },
        ]
      : [],
    checking: false,
    exit: connected ? { ip: '203.0.113.24', loc: 'HK' } : { ip: '', loc: '' },
    session: { since: connected ? now - 5047 : 0, up: 9.1e7, down: 1.32e9 },
    blocked: variant === 'blocked' && !connected,
    events: [
      {
        seq: 3,
        t: now - 40,
        kind: 'switch',
        title: 'Switched to HK-01 IPLC',
        text: 'A faster server was found',
      },
      { seq: 2, t: now - 900, kind: 'ok', title: 'Internet is back' },
      {
        seq: 1,
        t: now - 960,
        kind: 'warn',
        title: 'No internet',
        text: 'Your network is down. Sharkoxy will keep checking',
      },
    ],
    evSeq: 3,
    update: { available: '', ready: false, notes: '', err: '', checking: false, checked: '09:12' },
    welcomed,
    proxy: connected ? '127.0.0.1:7890' : '',
    controller: connected ? '127.0.0.1:9090' : '',
    secret: connected ? 'demo-secret' : '',
  };
}
