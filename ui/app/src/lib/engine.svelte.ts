// The one store the screens read. It polls /api/state (1 s while visible, 5 s while hidden in the tray) and
// backs off 1-2-4-8-15 s while the engine cannot be reached. A push stream (/api/events) replaces polling
// once the engine provides it; screens do not change when that happens.
import { api, type EngineState } from './api';
import { demoState, demoAct } from './demo';
import { isPaused } from './shell';
import { t, fmtNumber } from './i18n.svelte';

const demo = new URLSearchParams(location.search).has('demo');
let demoConnected = !['off', 'connecting', 'blocked', 'error', 'empty', 'fresh'].includes(
  new URLSearchParams(location.search).get('demo') ?? '',
);

export const engine = $state({
  state: null as EngineState | null,
  reachable: true,
  retryIn: 0,
  pending: false,
  actionError: '',
});

let timer: ReturnType<typeof setTimeout> | undefined;
let failures = 0;

async function poll(): Promise<void> {
  clearTimeout(timer);
  try {
    engine.state = demo ? demoState(demoConnected) : await api.state();
    engine.reachable = true;
    engine.retryIn = 0;
    failures = 0;
    timer = setTimeout(poll, document.hidden || isPaused() ? 5000 : 1000);
  } catch {
    failures++;
    engine.reachable = false;
    engine.retryIn = Math.min(15, 2 ** Math.min(failures - 1, 4));
    const tick = (): void => {
      engine.retryIn--;
      if (engine.retryIn <= 0) void poll();
      else timer = setTimeout(tick, 1000);
    };
    timer = setTimeout(tick, 1000);
  }
}

export function startEngine(): void {
  addEventListener('sx-shown', () => engine.reachable && void poll());
  document.addEventListener('visibilitychange', () => {
    if (!document.hidden && engine.reachable) void poll();
  });
  void poll();
}

export function retryNow(): void {
  void poll();
}

export type Phase = 'offline' | 'connecting' | 'reconnecting' | 'connected' | 'netDown';

export function phaseOf(s: EngineState | null): Phase {
  if (!s) return 'offline';
  if (s.busy === 'connecting') return 'connecting';
  if (s.busy === 'reconnecting') return 'reconnecting';
  if (s.connected && s.netDown) return 'netDown';
  return s.connected ? 'connected' : 'offline';
}

export async function toggleConnection(): Promise<void> {
  const s = engine.state;
  if (!s || engine.pending) return;
  engine.pending = true;
  engine.actionError = '';
  try {
    if (demo) {
      demoConnected = !demoConnected;
      engine.state = demoState(demoConnected);
    } else {
      engine.state = await (s.connected || s.busy ? api.disconnect() : api.connect());
    }
  } catch (e) {
    engine.actionError = e instanceof Error ? e.message : String(e);
  } finally {
    engine.pending = false;
    void poll();
  }
}

/** Any other engine command. The reply is the new state; a failure is shown on the page. */
export async function act(path: string, body: unknown = {}): Promise<boolean> {
  engine.actionError = '';
  try {
    if (demo) engine.state = demoAct(path, body as Record<string, unknown>, demoConnected);
    else engine.state = await api.post<EngineState>(path, body);
    return true;
  } catch (e) {
    engine.actionError = e instanceof Error ? e.message : String(e);
    return false;
  }
}

export const setSetting = (patch: Partial<EngineState['settings']> & Record<string, unknown>) =>
  act('settings', patch);

/** Bytes per second as a short, localised speed. */
export function fmtRate(bps: number): { value: string; unit: string } {
  const units = ['unit.Bps', 'unit.KBps', 'unit.MBps', 'unit.GBps'] as const;
  let v = bps;
  let i = 0;
  while (v >= 1000 && i < units.length - 1) {
    v /= 1000;
    i++;
  }
  const digits = v < 10 && i > 0 ? 1 : 0;
  return {
    value: fmtNumber(v, digits),
    unit: t(units[i] ?? 'unit.Bps'),
  };
}

/** An amount of data, e.g. 1.4 GB. */
export function fmtBytes(n: number): string {
  const units = ['KB', 'MB', 'GB', 'TB'];
  let v = n / 1000;
  let i = 0;
  while (v >= 1000 && i < units.length - 1) {
    v /= 1000;
    i++;
  }
  return `${fmtNumber(v, v < 10 && i > 0 ? 1 : 0)} ${units[i]}`;
}
