// Fails when zh/ru miss a key, have an extra one, or use different {parameters} than en.
// Plural groups (key.one/few/many/other) must have every form Intl.PluralRules uses for that language.
// The same rules run in Go: i18n_test.go.
import { readFileSync } from 'node:fs';

const dir = new URL('../../../i18n/', import.meta.url);
const load = (l) => JSON.parse(readFileSync(new URL(`${l}.json`, dir), 'utf8'));
const forms = ['zero', 'one', 'two', 'few', 'many', 'other'];
const split = (k) => {
  const f = forms.find((f) => k.endsWith(`.${f}`));
  return f ? [k.slice(0, -f.length - 1), f] : [k, ''];
};
const params = (s) => [...new Set(s.match(/\{\w+\}/g) ?? [])].sort().join(',');

const en = load('en');
const plain = new Map();
const plural = new Map();
for (const [k, v] of Object.entries(en)) {
  const [base, f] = split(k);
  if (!f) plain.set(k, params(v));
  else if (f === 'other') plural.set(base, params(v));
}

let errors = 0;
const err = (m) => (errors++, console.error(m));
for (const l of ['en', 'zh', 'ru']) {
  const c = load(l);
  const need = new Intl.PluralRules(l).resolvedOptions().pluralCategories;
  for (const [k, p] of plain) {
    if (!(k in c)) err(`${l}: missing key "${k}"`);
    else if (params(c[k]) !== p) err(`${l}: "${k}" has parameters [${params(c[k])}], en has [${p}]`);
  }
  for (const [base, p] of plural) {
    for (const f of need) {
      const v = c[`${base}.${f}`];
      if (v === undefined) err(`${l}: missing plural form "${base}.${f}"`);
      else if (params(v) !== p) err(`${l}: "${base}.${f}" has parameters [${params(v)}], en has [${p}]`);
    }
  }
  for (const k of Object.keys(c)) {
    const [base, f] = split(k);
    if (!plain.has(k) && !(f && plural.has(base))) err(`${l}: key "${k}" is not in en.json`);
  }
}
if (errors) {
  console.error(`i18n: ${errors} problem(s)`);
  process.exit(1);
}
console.log(`i18n: ${plain.size + plural.size} keys complete in en, zh, ru`);
