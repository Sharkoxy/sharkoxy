// The window's own preferences (not the engine's): how much moves, the live background, and whether the
// welcome has run. The shell keeps them in ui-prefs.json in the data folder, so a fresh data folder means
// a fresh first run. The level is also put on <html data-motion> so CSS can switch motion off everywhere.
import { loadPrefs, savePrefs } from './shell';

/** full: everything moves. reduced: slow backgrounds, no transitions, the shark only reacts to events.
 *  off: still backgrounds and shark, no transitions, no celebrations. */
export type Motion = 'full' | 'reduced' | 'off';
const motions: Motion[] = ['full', 'reduced', 'off'];

/** The small widgets of the Home board, in their default order. */
export const WIDGETS = ['details', 'routing', 'tor', 'checks'] as const;
export type WidgetName = (typeof WIDGETS)[number];

const q = new URLSearchParams(location.search);
const sysReduce = matchMedia('(prefers-reduced-motion: reduce)').matches;

export const prefs = $state({
  motion: (sysReduce ? 'off' : 'full') as Motion,
  live: localStorage.getItem('sx.live') !== '0',
  /** pause the live background while the PC runs on battery */
  battery: true,
  /** "Keep animations": the live background never steps down by itself on a slow PC */
  keepLive: false,
  /** the widgets shown on Home, in order */
  widgets: [...WIDGETS] as WidgetName[],
  welcomed: false,
  /** ui-prefs.json has been read (or found missing) */
  loaded: false,
  /** there was no ui-prefs.json: a new install, or an upgrade from a version without one */
  fresh: false,
  /** the welcome wizard is open */
  wizard: false,
});

function apply(): void {
  document.documentElement.dataset.motion = prefs.motion;
}
apply();

function save(): void {
  savePrefs(
    JSON.stringify({
      motion: prefs.motion,
      live: prefs.live,
      battery: prefs.battery,
      keepLive: prefs.keepLive,
      widgets: prefs.widgets,
      welcomed: prefs.welcomed,
    }),
  );
}

/** Reads ui-prefs.json. sysNoAnim: Windows "Show animations" is off, so a first run starts with Off. */
export async function initPrefs(sysNoAnim: boolean): Promise<void> {
  const raw = await loadPrefs();
  let p: Partial<{
    motion: Motion;
    live: boolean;
    battery: boolean;
    keepLive: boolean;
    welcomed: boolean;
    widgets: unknown;
  }> = {};
  try {
    p = raw ? JSON.parse(raw) : {};
  } catch {
    /* a broken file counts as no file */
  }
  prefs.fresh = !raw;
  if (motions.includes(p.motion as Motion)) prefs.motion = p.motion!;
  else if (sysNoAnim || sysReduce) prefs.motion = 'off';
  if (typeof p.live === 'boolean') prefs.live = p.live;
  if (typeof p.battery === 'boolean') prefs.battery = p.battery;
  prefs.keepLive = p.keepLive === true;
  prefs.welcomed = p.welcomed === true;
  const w = p.widgets;
  if (Array.isArray(w)) prefs.widgets = [...new Set(w)].filter((x): x is WidgetName => WIDGETS.includes(x));
  const forced = q.get('motion') as Motion;
  if (motions.includes(forced)) prefs.motion = forced;
  apply();
  prefs.loaded = true;
}

export function setMotion(m: Motion): void {
  prefs.motion = m;
  apply();
  save();
}

/** The header sparkle: Full <-> Off (Reduced counts as on, so one click turns it off). */
export function toggleMotion(): void {
  setMotion(prefs.motion === 'off' ? 'full' : 'off');
}

export function setLive(on: boolean): void {
  prefs.live = on;
  save();
}

export function setBattery(on: boolean): void {
  prefs.battery = on;
  save();
}

export function setKeepLive(on: boolean): void {
  prefs.keepLive = on;
  save();
}

export function setWidgets(w: WidgetName[]): void {
  prefs.widgets = w;
  save();
}

/** The welcome is done (or was not needed): it never opens by itself again. */
export function finishWelcome(): void {
  prefs.welcomed = true;
  prefs.wizard = false;
  save();
}

/** Something that moves on its own (loops, page moves) may run. */
export const moving = (): boolean => prefs.motion === 'full';
/** Something that reacts to an event (a celebration, the connect animation) may run. */
export const reacting = (): boolean => prefs.motion !== 'off';
