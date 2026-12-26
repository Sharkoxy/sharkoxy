// Typed translations over the shared catalogs in /i18n (the Go side reads the same files).
import en from '../../../../i18n/en.json';
import zh from '../../../../i18n/zh.json';
import ru from '../../../../i18n/ru.json';

export type Lang = 'en' | 'zh' | 'ru';
export type Key = keyof typeof en;
type PluralBase = { [K in Key]: K extends `${infer B}.other` ? B : never }[Key];
type Params = Record<string, string | number>;

const catalogs: Record<Lang, Record<string, string>> = { en, zh, ru };
const intlLocale: Record<Lang, string> = { en: 'en', zh: 'zh-CN', ru: 'ru' };

let current = $state<Lang>('en');

export function setLang(l: Lang): void {
  current = l;
  document.documentElement.lang = intlLocale[l];
}

export function lang(): Lang {
  return current;
}

/** Resolves a saved setting ('', 'auto', 'en', 'zh', 'ru') and the system language to en, zh or ru. */
export function pickLang(setting: string, sys: string): Lang {
  for (const l of [setting, sys, navigator.language.slice(0, 2)]) {
    if (l === 'en' || l === 'zh' || l === 'ru') return l;
  }
  return 'en';
}

function fill(s: string, p?: Params): string {
  return p ? s.replace(/\{(\w+)\}/g, (m, k: string) => (k in p ? String(p[k]) : m)) : s;
}

export function t(key: Key, params?: Params): string {
  return fill(catalogs[current][key] ?? en[key], params);
}

/** Plural text: tn('home.servers', 5) picks home.servers.one/few/many/other for the current language. */
export function tn(base: PluralBase, count: number, params?: Params): string {
  const rule = new Intl.PluralRules(intlLocale[current]).select(count);
  const c = catalogs[current];
  const s =
    c[`${base}.${rule}`] ?? c[`${base}.other`] ?? (en as Record<string, string>)[`${base}.other`] ?? base;
  return fill(s, { count: fmtNumber(count), ...params });
}

export function fmtNumber(n: number, digits = 0): string {
  return new Intl.NumberFormat(intlLocale[current], { maximumFractionDigits: digits }).format(n);
}
