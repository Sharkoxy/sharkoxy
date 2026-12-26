// Keeps the live background from slowing a weak PC or draining a battery.
// Safety valve: if drawing a frame takes longer than the limit on average for 5 s, the background steps
// down (half speed, then a still picture) and the window says so once, with a way to keep it moving.
import { prefs, setKeepLive } from './prefs.svelte';

const FRAME_LIMIT_MS = 8; // per drawn frame: above this, a 30 fps scene eats a quarter of a slow CPU core
const WINDOW_MS = 5000;

/** step 0: as designed, 1: half speed, 2: still. notice counts step-downs (the window shows a toast). */
export const perf = $state({ step: 0, notice: 0 });

let sum = 0;
let n = 0;
let since = 0;

/** Called by the background after each drawn frame with how long the drawing took. */
export function sampleFrame(ms: number, now: number): void {
  if (prefs.keepLive || perf.step >= 2) return;
  if (!since || now - since > WINDOW_MS * 2) {
    since = now; // first frame, or the loop slept (hidden, paused): start a fresh window
    sum = n = 0;
  }
  sum += ms;
  n++;
  if (now - since < WINDOW_MS) return;
  const avg = sum / n;
  since = now;
  sum = n = 0;
  if (avg > FRAME_LIMIT_MS) {
    perf.step++;
    perf.notice++;
  }
}

/** The "Keep animations" answer: full speed again and never step down by itself. */
export function keepAnimations(): void {
  perf.step = 0;
  setKeepLive(true);
}

// The Battery Status API where the browser has it; everywhere else we simply never know we are on battery.
const bat = $state({ on: false });
type Battery = EventTarget & { charging: boolean };
const nav = navigator as Navigator & { getBattery?: () => Promise<Battery> };
nav
  .getBattery?.()
  .then((b) => {
    const u = (): void => void (bat.on = !b.charging);
    u();
    b.addEventListener('chargingchange', u);
  })
  .catch(() => undefined);

/** Running on battery right now (false when unknown). */
export const onBattery = (): boolean => bat.on;
