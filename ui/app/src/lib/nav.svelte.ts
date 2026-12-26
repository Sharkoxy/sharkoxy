// Page navigation and the animated moves between pages and themes (View Transitions; themes style them in looks.css).
import { tick } from 'svelte';
import { moving } from './prefs.svelte';

export type Page = 'home' | 'profiles' | 'activity' | 'settings' | 'about';
export const pages: Page[] = ['home', 'profiles', 'activity', 'settings', 'about'];

const q = new URLSearchParams(location.search).get('page') as Page | null;
export const nav = $state({ page: (q && pages.includes(q) ? q : 'home') as Page });

let current: ViewTransition | undefined;

/** Applies a change inside a view transition. kind selects the CSS: page-next, page-prev or theme. */
export function transition(kind: 'page-next' | 'page-prev' | 'theme', change: () => void): void {
  const root = document.documentElement;
  if (!moving() || !document.startViewTransition) {
    change();
    return;
  }
  current?.skipTransition(); // a quick second click must not wait for the first move
  root.dataset.vt = kind;
  const vt = document.startViewTransition(async () => {
    change();
    await tick();
  });
  current = vt;
  vt.ready.catch(() => undefined); // skipped transitions reject; the change itself still happened
  void vt.finished.finally(() => {
    if (current !== vt) return;
    current = undefined;
    delete root.dataset.vt;
  });
}

export function go(p: Page): void {
  if (p === nav.page) return;
  const forward = pages.indexOf(p) > pages.indexOf(nav.page);
  transition(forward ? 'page-next' : 'page-prev', () => (nav.page = p));
}
