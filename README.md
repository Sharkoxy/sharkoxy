# Sharkoxy 🦈

[English](README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md)

![Sharkoxy 2.0](docs/banner.gif)

<p align="center">
  <a href="https://github.com/Sharkoxy/sharkoxy/releases/latest/download/Sharkoxy-Setup-Full.exe">
    <img src="https://img.shields.io/badge/Download-Windows_Installer-2ea44f?style=for-the-badge&logo=windows&logoColor=white" alt="Download Sharkoxy for Windows">
  </a>
</p>

<p align="center">
  <a href="https://github.com/Sharkoxy/sharkoxy/releases/latest"><img src="https://img.shields.io/github/v/release/Sharkoxy/sharkoxy?style=flat-square&label=version" alt="Latest version"></a>
  <a href="https://github.com/Sharkoxy/sharkoxy/releases"><img src="https://img.shields.io/github/downloads/Sharkoxy/sharkoxy/latest/Sharkoxy-Setup-Full.svg?style=flat-square&label=downloads" alt="Downloads"></a>
  <a href="https://github.com/Sharkoxy/sharkoxy/stargazers"><img src="https://img.shields.io/github/stars/Sharkoxy/sharkoxy?style=flat-square" alt="Stars"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-GPL--3.0-blue?style=flat-square" alt="License"></a>
</p>

**Hi, I'm Shahriar, and this is Sharkoxy.**

I made it so that getting online stays simple, fast and calm, wherever you are in the world. You add your subscription link, Sharkoxy tests every server, connects you to the **fastest one on its own**, and keeps watching so you stay on it. Free, open source (GPL-3.0), made for Windows, with a little pixel shark who is very happy when you are connected.

`sing-box` is already inside the installer, so you don't need GitHub access or any extra download to get started.

![Sharkoxy 2.0 Home (Dark)](docs/screenshots/home-dark.png)

## ▶ Power-ups

```
 ⚡ FAST START      connects in about 2 seconds on my tests (1.9.1 took about 25)
 🎯 FASTEST SERVER  picks the best one, tests the real route, keeps re-checking
 😌 CALM SWITCHING  no more jumping back and forth, and a safety net for slow servers
 🌍 PIXEL MAP       every server on a pixel world map, coloured by speed
 🎨 8 LOOKS         from soft and clean to neon city and 8-bit arcade
 🛡️ SAFE MODES      block traffic while reconnecting, optional Tor mode
 🔄 SELF-UPDATING   every update is signed and checked before it installs
 🗣️ 3 LANGUAGES     English, 简体中文, Русский (app, tray and installer)
```

## ▶ What's new in 2.0

- **A brand new window.** A live speed graph on top, the pixel world map beside your server list, and small widgets underneath that you can switch off.
- **Eight looks.** Clean & Soft (System / Light / Dark), Midnight, 8-bit Arcade, Neon Tokyo, Vigilante, Washi, Zen, and High contrast. There is also an **Animations** switch, so older PCs stay smooth.
- **It connects much faster.** Sharkoxy now starts on the last server that worked. In my side-by-side tests against 1.9.1 (same PC, 113-server subscription), the median time to connected dropped from **24.9 s to 2.0 s** and from **24.7 s to 1.5 s** in two runs, and the first web request from **25.1 s to 2.5 s**.
- **Calmer switching.** In the same test it switched **0 times instead of 5**. If your server is very slow twice in a row, a speed safety net moves you to a better one. (Servers are still ranked by ping, so you get steadier switching rather than a higher top speed.)
- **A sleep bug is gone.** Sharkoxy used to think your PC had woken up every minute or two and drop the connection. It now has its own 5-second heartbeat and recovers at most once every 2 minutes.
- **Small things that matter.** Settings survive a damaged file, a subscription update that only renames servers keeps your live connections, **Cancel** works while connecting, and your chosen server is remembered.
- **Two optional modes, both off by default.**
  - **Block traffic while reconnecting** pauses programs that use the system proxy if the connection drops, so nothing leaks.
  - **Tor mode** sends traffic through the Tor network over your active server. The server sees encrypted Tor traffic, not the sites you open. Smart routing still sends local sites direct, so choose Global to send everything through Tor.
- **The classic 1.x window is still here** for this release: run `Sharkoxy.exe -classic-ui` or set `SHARKOXY_CLASSIC_UI=1`.

## ▶ Everything it does

- **Fastest server, automatically.** Starts on your last working server, races the best known ones, tests each server through the real proxy path, re-checks on a timer and after real sleep, and recovers by itself when your network comes back.
- **Subscriptions and profiles.** v2ray/base64 links, sing-box JSON and **Clash YAML** (`vmess`, `vless` + Reality, `trojan`, `shadowsocks`, `hysteria2`, `tuic`). Keep several profiles, and import from the browser in one click (`sharkoxy://`, plus optional `clash://` and `sing-box://`).
- **Smart routing.** Local traffic goes direct and everything else uses your fastest server. Built-in rules cover China, and you can add your own direct and proxy domain lists for anywhere else.
- **Connectivity checks.** One tap tells you whether Google, YouTube, GitHub, ChatGPT, Telegram and Baidu are reachable.
- **A proper Windows app.** Tray icon with state colours, close to tray, launch at login, system proxy handled in-process (no `reg.exe` pop-ups), and a Clash-compatible controller so dashboards like yacd and MetaCubeXD can connect.

## ▶ Pick your look

| Clean & Soft (Light) | Midnight | 8-bit Arcade |
|---|---|---|
| ![](docs/screenshots/home-light.png) | ![](docs/screenshots/home-midnight.png) | ![](docs/screenshots/home-arcade.png) |

| Neon Tokyo | Vigilante | Washi |
|---|---|---|
| ![](docs/screenshots/home-tokyo.png) | ![](docs/screenshots/home-vigilante.png) | ![](docs/screenshots/home-washi.png) |

| Zen | High contrast | Settings |
|---|---|---|
| ![](docs/screenshots/home-zen.png) | ![](docs/screenshots/home-contrast.png) | ![](docs/screenshots/settings.png) |

## ▶ Install (Windows 10/11)

1. Download **Sharkoxy-Setup-Full.exe** from [Releases](https://github.com/Sharkoxy/sharkoxy/releases) and run it. No admin rights needed, and `sing-box` is already inside.
   - `Sharkoxy-Setup.exe` (without `sing-box`) is there too. Sharkoxy can then download the pinned, SHA-256-verified core on first start, or you can place `sing-box.exe` next to `Sharkoxy.exe`.
2. **About SmartScreen.** I don't have a paid code-signing certificate yet, so Windows may say *"Windows protected your PC"* or *"Unknown publisher"*. That happens to most independent open-source apps until they are signed. If you downloaded the installer from the official Releases page, click **More info > Run anyway**.
3. First launch: pick your language and look, choose whether you want animations, and paste your subscription link. That's it.

## ▶ Build from source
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

## ▶ How it works
Sharkoxy generates a `sing-box` configuration (local mixed inbound, one outbound per server, selector), runs `sing-box` as a child process, and drives it through its Clash-compatible API to test servers, switch smoothly, and monitor health. The default window uses Wails v2 + WebView2 to display the embedded Svelte 5 UI (`ui/dist`), talking to the Go backend in-process. The local HTTP API on `127.0.0.1:17800` is protected by a random token and Host check.

## ▶ Status and contact
Windows desktop is the active focus for 2.0. Android comes later once the desktop release is solid; see [ROADMAP.md](ROADMAP.md).

Questions, bug reports, ideas, or just a hello: **bookcollectionforcloud@gmail.com**. I read everything. 🦈

— Shahriar

## ▶ License
GPL-3.0 — see [LICENSE](LICENSE) and [NOTICE](NOTICE) for all third-party libraries, fonts, and binaries. Sharkoxy is not affiliated with sing-box, SagerNet, The Tor Project, Karing, or Microsoft.
