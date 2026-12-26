# Sharkoxy UI (new window)

Svelte 5 + TypeScript + Vite. Builds into `ui/dist`, which the Go binary embeds when built with the `newui` tag.
Without that tag the app is the classic window (`ui/index.html`), and no Node.js is needed.

```
cd ui/app
npm ci
npm run build        # i18n check + type check + bundle into ../dist
npm run contrast     # WCAG AA check of every theme and accent in src/lib/tokens.css
cd ../..
go build -tags desktop,production,newui -trimpath -ldflags "-s -w -H windowsgui" -o Sharkoxy.exe .
```

Design review in a browser without the engine: `npm run build && npx vite preview`, then open `/?demo`
(also `&theme=light|dark|contrast`, `&accent=blue|teal|violet|orange`, `&lang=en|zh|ru`, `&page=settings`).

Text lives in `/i18n/*.json` (shared with Go). `en.json` is the source; `go test` and `npm run i18n` fail when
`zh.json` or `ru.json` miss a key or change a `{parameter}`.
