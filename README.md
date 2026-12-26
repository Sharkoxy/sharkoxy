# Sharkoxy

[English](README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md)

![Sharkoxy 2.0](docs/banner.gif)

A free, open-source (GPL-3.0) proxy client for Windows. Add a subscription and Sharkoxy tests every server, connects to the **fastest one automatically**, and keeps checking so you stay on it. I built it for people in China and similar networks who just want fast, calm internet from a subscription link — **sing-box is bundled**, so installing needs no GitHub access.

![Sharkoxy 2.0 Home (Dark)](docs/screenshots/home-dark.png)

## What's new in 2.0
- **A whole new window** (Wails v2 + Svelte 5): a live speed graph on top, a pixel world map next to your server list, and widgets below that you can turn off.
- **Eight looks**: Clean & Soft (System / Light / Dark), Midnight, 8-bit Arcade, Neon Tokyo, Vigilante, Washi, Zen, and High contrast — plus an **Animations** switch for older PCs.
- **Connects much faster**: Sharkoxy now tries your last working server first. In my side-by-side tests against 1.9.1 (same PC, system proxy off, a 113-server subscription), the median time to connected went from **24.9 s to 2.0 s** and **24.7 s to 1.5 s** in the two runs, and the first request from **25.1 s to 2.5 s**.
- **Calmer server switching**: it no longer jumps back and forth — **0 switches vs 5** in the same test — and if your current server is very slow twice in a row, a speed safety net moves you to a better one. (Servers are still ranked by ping: the test showed steadier switching, not a higher peak speed.)
- **A sleep bug is gone**: Sharkoxy used to think the PC "woke up" every minute or two and dropped your connection. Sleep detection now runs on its own 5-second heartbeat, at most one recovery per 2 minutes.
- **Small things that matter**: settings survive a damaged file, a subscription update that only renames servers keeps live connections, **Cancel** works while connecting, and your chosen server is remembered.
- **Two new optional modes** (both off by default):
  - **Block traffic while reconnecting**: pauses programs that use the system proxy if the connection drops, so nothing leaks unprotected.
  - **Tor mode**: routes traffic through the Tor network over your active server (the server sees encrypted Tor traffic, not the sites you open). Note: Smart routing still sends China sites direct; choose Global to send everything through Tor.
- **The classic 1.x window is still there** for this release: run `Sharkoxy.exe -classic-ui` or set the environment variable `SHARKOXY_CLASSIC_UI=1`.

## Features
- **Fastest-server selection**: starts on your last working server, races the best known ones, tests every server through the real proxy path, re-checks on a timer and after real sleep, and recovers by itself when the local network comes back.
- **Subscriptions & profiles**: v2ray/base64 links, sing-box JSON, and **Clash YAML** (`vmess`, `vless` + Reality, `trojan`, `shadowsocks`, `hysteria2`, `tuic`) — several profiles at once, and one-click import from the browser (`sharkoxy://`, plus optional `clash://` / `sing-box://`).
- **Smart routing**: China sites go direct, everything else through the proxy, with your own direct and proxy domain lists.
- **Connectivity checks**: Google, YouTube, GitHub, ChatGPT, Telegram, and Baidu.
- **A native Windows app**: tray icon with state colors, close-to-tray, launch at login, in-process system proxy handling (no `reg.exe` pop-ups), and a Clash-compatible controller so dashboards like yacd / MetaCubeXD can connect.
- **Three languages**: English, Simplified Chinese, and Russian — including the tray menu and the installer.
- **Signed self-updates**: every release ships `update.json` + `update.json.sig`; the app checks the Ed25519 signature and the SHA-256 before installing.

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
1. Download **Sharkoxy-Setup-Full.exe** from [Releases](https://github.com/Sharkoxy/sharkoxy/releases) and run it — no admin rights needed, and `sing-box` is already inside.
   - `Sharkoxy-Setup.exe` (without `sing-box`) is also there; Sharkoxy can then download the pinned, SHA-256-verified core on first start, or you can place `sing-box.exe` next to `Sharkoxy.exe`.
2. **About SmartScreen**: I don't have a commercial code-signing certificate yet, so Windows may show *"Windows protected your PC" / "Unknown publisher"*. That happens with most independent open-source Windows apps until they are signed. If you downloaded the installer from the official GitHub Releases page, click **More info > Run anyway**.
3. To fall back to the classic 1.x window for this release, run `Sharkoxy.exe -classic-ui` or set `SHARKOXY_CLASSIC_UI=1`.

## Build from source
You need **Go 1.26+**, **Node.js 22+** (with `npm`), and Windows WebView2 Runtime (preinstalled on current Windows 10/11).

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
Sharkoxy writes a `sing-box` config (local mixed inbound, one outbound per server, a selector), runs `sing-box` as a child process, and drives it through its Clash-compatible API to time each server, switch smoothly, and watch the connection. The default window uses Wails v2 + WebView2 to show the embedded Svelte 5 UI (`ui/dist`), talking to the Go backend in-process. The local HTTP API on `127.0.0.1:17800` is protected by a random token and a Host check.

## Status & Contact
Windows desktop is where my focus is for 2.0. Android comes later, once the desktop release is solid — see [ROADMAP.md](ROADMAP.md).

Questions, bug reports, or ideas: **bookcollectionforcloud@gmail.com**

## License
GPL-3.0 — see [LICENSE](LICENSE) and [NOTICE](NOTICE) for all third-party libraries, fonts, and binaries. Sharkoxy is not affiliated with sing-box, SagerNet, The Tor Project, Karing, or Microsoft.
