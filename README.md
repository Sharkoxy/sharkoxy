# Sharkoxy

[English](README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md)

![Sharkoxy 2.0](docs/banner.gif)

A free, open-source (GPL-3.0) proxy client for Windows built on **sing-box**. I built Sharkoxy for people in China and similar networks who want fast, calm, reliable internet from a subscription link — **sing-box is bundled**, so installing needs no GitHub access.

![Sharkoxy 2.0 Home (Dark)](docs/screenshots/home-dark.png)

## What's new in 2.0
- **New desktop window** (Wails v2 + Svelte 5 + TypeScript): live speed graph and connect card on top, interactive pixel world map beside the server list, and customizable widgets below.
- **Eight looks**: Clean & Soft (System / Light / Dark), Midnight, 8-bit Arcade, Neon Tokyo, Vigilante, Washi, Zen, and High contrast — plus an **Animations** switch for older PCs.
- **Much faster connect**: tries the last working server first. In isolated side-by-side tests against 1.9.1 (same PC, system proxy off, 113-server subscription), median time to connected dropped from **24.9 s to 2.0 s** (run 1) and **24.7 s to 1.5 s** (run 2); first request dropped from **25.1 s to 2.5 s**.
- **Calmer server switching**: waits for a lasting gain instead of jumping back and forth (**0 switches vs 5** in run 2), plus a speed safety net if the current server is very slow in two speed tests in a row. (Throughput ranking is still ping-only: run 2 showed steadier switching, not higher peak speed.)
- **Sleep-detection fix**: fixed the bug where Sharkoxy wrongly detected "woke from sleep" every minute or two and dropped connections. Sleep detection now runs on its own 5-second heartbeat (at most one recovery per 2 minutes).
- **Stability improvements**: settings survive a damaged file, subscription updates that only rename servers keep live connections, **Cancel** works while connecting, and your chosen server is remembered.
- **New optional modes** (both off by default):
  - **Block traffic while reconnecting**: pauses programs that use the system proxy if the connection drops, so traffic does not leak unprotected.
  - **Tor mode**: routes traffic through the Tor network over your active server (the server sees encrypted Tor traffic instead of the sites you visit). Note: Smart routing still sends China sites direct; choose Global to send everything through Tor.
- **Classic 1.x window fallback**: for this release, you can still open the old window by launching with `-classic-ui` or setting `SHARKOXY_CLASSIC_UI=1`.

## Features
- **Fastest-server selection**: connects on your last working server, races the best known servers, tests every server through the real proxy path, re-checks periodically and after real sleep, and recovers when the local network comes back.
- **Subscriptions & profiles**: v2ray/base64 links, sing-box JSON, and **Clash YAML** (`vmess`, `vless` + Reality, `trojan`, `shadowsocks`, `hysteria2`, `tuic`), multiple profiles at once, and browser deep links (`sharkoxy://`, optional `clash://` / `sing-box://`).
- **Smart routing**: China sites go direct, everything else through the proxy; custom direct and proxy domain lists.
- **Connectivity checks**: Google, YouTube, GitHub, ChatGPT, Telegram, and Baidu.
- **Native Windows app**: tray icon with state colors, close-to-tray, launch at login, in-process system proxy handling (no `reg.exe` pop-ups), and Clash-compatible controller for dashboards like yacd / MetaCubeXD.
- **Three languages**: English, Simplified Chinese (`zh`), and Russian (`ru`), including the tray menu and installer.
- **Signed self-updates**: every release ships `update.json` + `update.json.sig` (Ed25519 signature + SHA-256 check).

## Themes

| Clean & Soft (Light) | Midnight | 8-bit Arcade |
|---|---|---|
| ![](docs/screenshots/home-light.png) | ![](docs/screenshots/home-midnight.png) | ![](docs/screenshots/home-arcade.png) |

| Neon Tokyo | Vigilante | Washi |
|---|---|---|
| ![](docs/screenshots/home-tokyo.png) | ![](docs/screenshots/home-vigilante.png) | ![](docs/screenshots/home-washi.png) |

| Zen | High contrast | Settings |
|---|---|---|
| ![](docs/screenshots/home-zen.png) | ![](docs/screenshots/home-contrast.png) | ![](docs/screenshots/settings.png) |

## Install (Windows 10/11)
1. Download **Sharkoxy-Setup-Full.exe** from [Releases](https://github.com/Sharkoxy/sharkoxy/releases) and run it (no admin rights needed). It bundles `sing-box`.
   - `Sharkoxy-Setup.exe` (without `sing-box`) is also available; Sharkoxy can download the pinned, SHA-256-verified core afterwards, or you can place `sing-box.exe` next to `Sharkoxy.exe`.
2. **SmartScreen note**: I do not have a commercial code-signing certificate yet, so Windows SmartScreen may show *"Windows protected your PC" / "Unknown publisher"*. This happens for most independent open-source Windows apps until they are signed. Click **More info > Run anyway** only if you downloaded the installer from the official GitHub Releases page.
3. To fall back to the classic 1.x window for this release, run `Sharkoxy.exe -classic-ui` or set the environment variable `SHARKOXY_CLASSIC_UI=1`.

## Build from source
Requirements: **Go 1.26+**, **Node.js 22+** (with `npm`), and Windows WebView2 Runtime (preinstalled on current Windows 10/11).

```powershell
# 1. Build and check the Svelte 5 frontend (i18n, types, Vite bundle, WCAG contrast)
cd ui/app
npm ci
npm run build
npm run contrast
cd ../..

# 2. Vet and test the Go backend
go vet ./...
go test ./...

# 3. Build Sharkoxy.exe (Windows amd64, pure Go / no cgo)
$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"
go build -tags desktop,production -trimpath -ldflags "-s -w -H windowsgui" -o Sharkoxy.exe .
```

To build the installer: copy `Sharkoxy.exe` to `installer/payload/Sharkoxy.exe`, build `installer/` (see `installer/doc.txt`), then append the pinned official `sing-box` zip (`copy /b Sharkoxy-Setup.exe + sing-box-<ver>-windows-amd64.zip Sharkoxy-Setup-Full.exe`). CI runs all of these steps and signs `update.json` on tag pushes (`.github/workflows/build.yml`).

## How it works
Sharkoxy generates a `sing-box` configuration (local mixed inbound, one outbound per server, selector), runs `sing-box` as a child process, and drives it through its Clash-compatible API to test servers, switch smoothly, and monitor health. The default window uses Wails v2 + WebView2 to display the embedded Svelte 5 UI (`ui/dist`), talking to the Go backend in-process. The local HTTP API on `127.0.0.1:17800` is protected by a random token and Host check.

## Status & Contact
Windows desktop is the active focus for 2.0. Android comes later once the desktop release is solid; see [ROADMAP.md](ROADMAP.md).

Questions, bug reports, or ideas: **bookcollectionforcloud@gmail.com**

## License
GPL-3.0 — see [LICENSE](LICENSE) and [NOTICE](NOTICE) for all third-party libraries, fonts, and binaries. Sharkoxy is not affiliated with sing-box, SagerNet, The Tor Project, Karing, or Microsoft.
