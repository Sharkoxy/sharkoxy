// Messages written by the Go engine arrive in English; this translates the known ones (table from 1.9.1).
import data from './classic/engine-text.json';
import { lang } from './i18n.svelte';

const exact = data.exact as Record<string, Record<string, string>>;
const patterns = data.patterns as unknown as Record<string, [string, string][]>;

export function engineText(s: string): string {
  const l = lang();
  if (l === 'en') return s;
  const hit = exact[l]?.[s];
  if (hit) return hit;
  for (const [re, to] of patterns[l] ?? []) {
    const r = new RegExp(re);
    if (r.test(s)) return s.replace(r, to);
  }
  return s;
}
