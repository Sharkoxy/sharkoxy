// Theme: saved in the window's local storage, applied as data-theme, which selects a token set in
// themes.css or tokens.css (High contrast) and the shapes and motion in looks.css.
import { setTitleBar, titleBarLook } from './shell';
import { transition } from './nav.svelte';

/** 'system', 'light' and 'dark' are Clean & Soft; 'system' follows Windows. */
export type ThemeMode =
  'system' | 'light' | 'dark' | 'midnight' | 'arcade' | 'tokyo' | 'vigilante' | 'washi' | 'zen' | 'contrast';
export const themeModes: ThemeMode[] = [
  'system',
  'light',
  'dark',
  'midnight',
  'arcade',
  'tokyo',
  'vigilante',
  'washi',
  'zen',
  'contrast',
];

const dark = matchMedia('(prefers-color-scheme: dark)');
const q = new URLSearchParams(location.search);
const saved = localStorage.getItem('sx.theme');

function valid(m: string | null): ThemeMode | null {
  return themeModes.includes(m as ThemeMode) ? (m as ThemeMode) : null;
}

export const theme = $state({
  mode: valid(q.get('theme')) ?? valid(saved) ?? 'system',
  /** false until someone picked a look (or 1.9.1's choice was taken over) */
  chosen: valid(q.get('theme')) !== null || valid(saved) !== null,
  /** the token set in use: clean-light, clean-dark, midnight, arcade, tokyo, vigilante, washi, zen or contrast */
  look: '',
});

function resolve(): string {
  switch (theme.mode) {
    case 'system':
      return dark.matches ? 'clean-dark' : 'clean-light';
    case 'light':
      return 'clean-light';
    case 'dark':
      return 'clean-dark';
    default:
      return theme.mode;
  }
}

function apply(): void {
  const r = resolve();
  theme.look = r;
  document.documentElement.dataset.theme = r;
  setTitleBar(theme.mode === 'system' ? 'system' : r === 'clean-light' || r === 'washi' ? 'light' : 'dark');
  titleBarLook(r);
}

/** Changes the look. The new one opens as a growing circle from the click (x, y). */
export function setTheme(mode: ThemeMode, at?: { x: number; y: number }): void {
  localStorage.setItem('sx.theme', mode);
  theme.chosen = true;
  if (mode === theme.mode) return;
  const css = document.documentElement.style;
  css.setProperty('--vt-x', `${at?.x ?? innerWidth / 2}px`);
  css.setProperty('--vt-y', `${at?.y ?? innerHeight / 2}px`);
  transition('theme', () => {
    theme.mode = mode;
    apply();
  });
}

/** Keeps the look in use as the chosen one (the welcome's Next, the old chooser's Continue). */
export function keepTheme(): void {
  localStorage.setItem('sx.theme', theme.mode);
  theme.chosen = true;
}

/** Takes over the look chosen in the classic window (settings.theme) once, if none was picked here. */
export function adoptClassicTheme(old: string): void {
  if (theme.chosen || !old) return;
  setTheme(old === 'pixel' ? 'arcade' : old === 'void' ? 'midnight' : 'system');
}

export function initTheme(backdrop: boolean): void {
  document.documentElement.dataset.backdrop = String(backdrop);
  dark.addEventListener('change', apply);
  apply();
}
