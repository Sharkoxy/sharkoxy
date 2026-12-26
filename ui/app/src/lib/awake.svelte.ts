// Is anyone using the window? Everything that moves only for show runs while someone is, and the shark only
// now and then.
// asleep: nobody can see it (hidden in the tray, minimised, a hidden browser tab; Go sets data-paused, see
//   shell_wails_windows.go), so every animation stops (base.css, data-asleep).
// active: the mouse, keyboard or wheel was used on the window in the last 30 s. Otherwise every loop for show
//   waits (data-rest) and the live background holds a still picture: Chromium redraws the whole window 60
//   times a second for as long as any loop runs, which costs about a tenth of a weak laptop's CPU.
// play: the shark and the little scenes move for a few seconds after something happens (a click, a key, the
//   window shown, a new page, the connection changing; poke()) and for a short fidget every 40 s while
//   someone is there. The rest of the time they hold still (data-play missing), so a window left open next to
//   a browser costs nothing for the gimmick.
import { isPaused } from './shell';

const IDLE_MS = 30_000;
const PLAY_MS = 6_000;
const FIDGET_MS = 40_000;

export const awake = $state({ asleep: false, active: true, play: true });

// demo only, for measuring: ?demo&idle=rest or ?demo&idle=asleep
const q = new URLSearchParams(location.search);
const force = q.has('demo') ? q.get('idle') : null;

let lastInput = performance.now();
let timer: ReturnType<typeof setTimeout> | undefined;
let playTimer: ReturnType<typeof setTimeout> | undefined;

function setPlay(on: boolean): void {
  awake.play = on;
  if (on) document.documentElement.dataset.play = '1';
  else delete document.documentElement.dataset.play;
}

/** Something happened: let the shark move for a few seconds (only while someone is using the window). */
export function poke(): void {
  clearTimeout(playTimer);
  if (!awake.active) return setPlay(false);
  setPlay(true);
  playTimer = setTimeout(() => {
    setPlay(false);
    playTimer = setTimeout(poke, FIDGET_MS);
  }, PLAY_MS);
}

function update(): void {
  const r = document.documentElement;
  const idle = performance.now() - lastInput >= IDLE_MS;
  const was = awake.active;
  awake.asleep = isPaused() || document.hidden || force === 'asleep';
  awake.active = !awake.asleep && !idle && force !== 'rest';
  if (awake.asleep) r.dataset.asleep = '1';
  else delete r.dataset.asleep;
  if (awake.active) delete r.dataset.rest;
  else r.dataset.rest = '1';
  clearTimeout(timer);
  if (awake.active) timer = setTimeout(update, IDLE_MS - (performance.now() - lastInput));
  if (!awake.active) {
    clearTimeout(playTimer);
    setPlay(false);
  } else if (!was) poke(); // someone came back: say hello
}

function input(): void {
  lastInput = performance.now();
  if (!awake.active) update(); // the running timer re-checks the rest
}

new MutationObserver(update).observe(document.documentElement, {
  attributes: true,
  attributeFilter: ['data-paused'],
});
document.addEventListener('visibilitychange', update);
for (const e of ['pointermove', 'pointerdown', 'keydown', 'wheel', 'focus'])
  addEventListener(e, input, { capture: true, passive: true });
// a click or a key is "something happened"; moving the mouse only keeps the window awake
for (const e of ['pointerdown', 'keydown']) addEventListener(e, poke, { passive: true });
// switched to another program: rest at once
addEventListener('blur', () => {
  lastInput = -IDLE_MS;
  update();
});
// shown again from the tray: someone opened it to look
addEventListener('sx-shown', () => {
  input();
  poke();
});
if (!document.hasFocus()) lastInput = -IDLE_MS;
awake.active = false; // so the first update() counts as someone arriving
update();
