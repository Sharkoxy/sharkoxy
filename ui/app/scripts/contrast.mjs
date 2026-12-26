// WCAG 2.x contrast check over every theme x accent in src/lib/tokens.css. Exit 1 on any failure.
// Text pairs need 4.5:1; large text, icons, focus rings and control borders need 3:1.
import { readFileSync } from 'node:fs';

const read = (f) => readFileSync(new URL(`../src/lib/${f}`, import.meta.url), 'utf8');
const css = (read('tokens.css') + read('themes.css')).replace(/\/\*[\s\S]*?\*\//g, '');

// collect `--color-x: #hex;` declarations per selector block
const blocks = [];
for (const m of css.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
  const vars = {};
  for (const d of m[2].matchAll(/--(color-[\w-]+):\s*(#[0-9a-fA-F]{6})\s*;/g)) vars[d[1]] = d[2];
  if (Object.keys(vars).length) blocks.push({ sel: m[1].trim(), vars });
}
const pick = (pred) => Object.assign({}, ...blocks.filter((b) => pred(b.sel)).map((b) => b.vars));

const lum = (hex) => {
  const c = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255);
  const [r, g, b] = c.map((v) => (v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4));
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
};
const ratio = (a, b) => {
  const [x, y] = [lum(a), lum(b)].sort((p, q) => q - p);
  return (x + 0.05) / (y + 0.05);
};

const pairs = [
  // [foreground, background, minimum]
  ['text', 'window', 4.5],
  ['text', 'surface', 4.5],
  ['text', 'surface-raised', 4.5],
  ['text', 'surface-hover', 4.5],
  ['text-muted', 'window', 4.5],
  ['text-muted', 'surface', 4.5],
  ['text-muted', 'surface-raised', 4.5],
  ['text-muted', 'surface-sunken', 4.5],
  ['text-disabled', 'surface-sunken', 2.0], // disabled controls are exempt from WCAG; keep them visible
  ['accent-text', 'surface', 4.5],
  ['accent-text', 'surface-raised', 4.5],
  ['on-accent', 'accent', 4.5],
  ['on-accent', 'accent-hover', 4.5],
  ['success', 'success-surface', 4.5],
  ['warning', 'warning-surface', 4.5],
  ['danger', 'danger-surface', 4.5],
  ['danger', 'surface-raised', 4.5],
  ['text', 'danger-surface', 4.5],
  ['text', 'warning-surface', 4.5],
  ['success', 'surface', 3],
  ['warning', 'surface', 3],
  ['accent', 'surface', 3],
  ['accent', 'surface-raised', 3],
  ['chart-up', 'surface-raised', 3],
  ['focus', 'surface', 3],
  ['focus', 'window', 3],
  ['border-strong', 'surface-raised', 3],
];

// Arcade draws a 3 px black outline (--color-border) round every control, so there the 3:1
// boundary of a filled button is its fill or its outline, whichever stands out more.
const outlined = ['arcade'];
const own = ['clean-light', 'clean-dark', 'midnight', 'tokyo', 'vigilante', 'washi', 'zen', ...outlined]; // themes with their own accent
const themes = ['light', 'dark', 'contrast', ...own];
const accentNames = [...new Set([...css.matchAll(/data-accent='(\w+)'/g)].map((m) => m[1]))];
let fails = 0;
let checks = 0;
for (const th of themes) {
  for (const ac of th === 'contrast' || own.includes(th) ? ['(own)'] : accentNames) {
    const v = pick((s) =>
      s.split(',').some((part) => {
        const p = part.trim();
        return p === `[data-theme='${th}']` || p === `[data-theme='${th}'][data-accent='${ac}']`;
      }),
    );
    v['color-focus'] ??= v['color-text'];
    for (const [fg, bg, min] of pairs) {
      const edge =
        outlined.includes(th) &&
        fg === 'accent' &&
        ratio(v['color-border'], v[`color-${bg}`]) > ratio(v['color-accent'], v[`color-${bg}`]);
      const a = v[`color-${edge ? 'border' : fg}`];
      const b = v[`color-${bg}`];
      if (!a || !b) {
        console.error(`${th}/${ac}: --color-${fg} or --color-${bg} is not set`);
        fails++;
        continue;
      }
      checks++;
      const r = ratio(a, b);
      if (r < min) {
        console.error(`${th}/${ac}: ${fg} ${a} on ${bg} ${b} = ${r.toFixed(2)}:1, needs ${min}:1`);
        fails++;
      }
    }
  }
}
if (fails) {
  console.error(`contrast: ${fails} failure(s) out of ${checks + fails}`);
  process.exit(1);
}
console.log(
  `contrast: all ${checks} pairs pass WCAG AA (${themes.length} themes, ${accentNames.length} accents)`,
);
