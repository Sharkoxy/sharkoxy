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

**你好，我是 Shahriar，这是 Sharkoxy。**

我做它的想法很简单：不管你在世界哪个角落，联网都该轻松、快速、安心。贴上你的订阅链接，Sharkoxy 会测遍每个服务器，自动连上**最快的一个**，还会持续盯着，让你一直待在上面。免费、开源（GPL-3.0）、专为 Windows 打造，还配了一只连接成功时会很开心的小像素鲨鱼。

`sing-box` 已经内置在安装程序里，上手不需要访问 GitHub，也不用另外下载任何东西。

![Sharkoxy 2.0 主界面（深色）](docs/screenshots/home-dark.png)

## ▶ 技能加成

```
 ⚡ 极速启动      我的测试中约 2 秒连上（1.9.1 约 25 秒）
 🎯 自动选最快    挑出最佳节点、测真实线路、持续复测
 😌 平稳切换      不再来回跳节点，慢节点还有保底
 🌍 像素地图      所有服务器标在像素世界地图上，按速度着色
 🎨 8 种外观      从柔和清爽到霓虹都市和 8 位街机
 🛡️ 安全模式      重连时拦截流量，可选 Tor 模式
 🔄 自动更新      每次更新都签名并校验后才安装
 🗣️ 3 种语言      English, 简体中文, Русский（应用、托盘与安装程序）
```

## ▶ 2.0 更新内容

- **全新的窗口。** 顶部是实时速度图，服务器列表旁边是像素世界地图，下方的小组件可以随时关掉。
- **八种外观。** 清爽柔和（跟随系统 / 浅色 / 深色）、午夜、8 位街机、霓虹东京、暗夜守护者、和纸、禅、高对比度。还有一个 **动画** 开关，让老电脑也保持流畅。
- **连接快了很多。** Sharkoxy 现在会从上一次可用的服务器开始。在我和 1.9.1 的并排对比测试中（同一台电脑、113 个节点的订阅），两轮测试里连上的中位时间分别从 **24.9 s 降到 2.0 s**、从 **24.7 s 降到 1.5 s**，首个网页请求从 **25.1 s 降到 2.5 s**。
- **切换更平稳。** 在同一轮测试里，它切换了 **0 次，而不是 5 次**。如果你的服务器连续两次都很慢，速度保底会帮你换到更好的一个。（服务器仍按 ping 排序，所以换来的是更稳的切换，而不是更高的峰值速度。）
- **修复了睡眠误判。** 以前 Sharkoxy 每隔一两分钟就以为你的电脑刚从睡眠中醒来，然后把连接断掉。现在它有自己独立的 5 秒心跳，最多每 2 分钟恢复一次。
- **虽小但贴心的事。** 设置文件损坏了也能保住设置、只改服务器名字的订阅更新不会断开当前连接、连接时可以点 **取消**，而且你选过的服务器会被记住。
- **两个可选模式，默认都关闭。**
  - **重连时拦截流量**：连接断开时，暂停使用系统代理的程序，避免流量泄漏。
  - **Tor 模式**：在当前服务器之上再经 Tor 网络转发流量。服务器只看到加密的 Tor 流量，看不到你打开的网站。智能路由仍会让本地网站直连，想让全部流量走 Tor，请选择「全局」。
- **经典 1.x 窗口在这个版本里仍然保留**：运行 `Sharkoxy.exe -classic-ui`，或设置环境变量 `SHARKOXY_CLASSIC_UI=1`。

## ▶ 全部功能

- **自动选最快节点。** 从上一次可用的服务器起步，和已知较快的服务器一起竞速，经由真实代理路径测试每个节点，定时以及真正睡醒后自动复测，网络恢复时自己重连。
- **订阅与多配置。** 支持 v2ray/base64 链接、sing-box JSON 和 **Clash YAML**（`vmess`、`vless` + Reality、`trojan`、`shadowsocks`、`hysteria2`、`tuic`）。可以同时保存多个配置，还能从浏览器一键导入（`sharkoxy://`，另可选 `clash://` 和 `sing-box://`）。
- **智能路由。** 本地流量直连，其余全部走你最快的服务器。内置规则已覆盖中国，你也可以为其他地区自定义直连和代理域名列表。
- **连通性检测。** 点一下就知道 Google、YouTube、GitHub、ChatGPT、Telegram 和百度能不能打开。
- **真正的 Windows 应用。** 带状态颜色的托盘图标、关闭到托盘、开机自启、进程内设置系统代理（不会弹出 `reg.exe` 窗口），还有 Clash 兼容控制器，可以连 yacd、MetaCubeXD 这类面板。

## ▶ 挑一个喜欢的样子

| 清爽柔和（浅色） | 午夜 | 8 位街机 |
|---|---|---|
| ![](docs/screenshots/home-light.png) | ![](docs/screenshots/home-midnight.png) | ![](docs/screenshots/home-arcade.png) |

| 霓虹东京 | 暗夜守护者 | 和纸 |
|---|---|---|
| ![](docs/screenshots/home-tokyo.png) | ![](docs/screenshots/home-vigilante.png) | ![](docs/screenshots/home-washi.png) |

| 禅 | 高对比度 | 设置 |
|---|---|---|
| ![](docs/screenshots/home-zen.png) | ![](docs/screenshots/home-contrast.png) | ![](docs/screenshots/settings.png) |

## ▶ 安装（Windows 10/11）

1. 从 [Releases](https://github.com/Sharkoxy/sharkoxy/releases) 下载 **Sharkoxy-Setup-Full.exe** 并运行。不需要管理员权限，`sing-box` 已经内置。
   - 也有不含 `sing-box` 的 `Sharkoxy-Setup.exe`。首次启动时 Sharkoxy 可以自动下载固定版本并经 SHA-256 校验的内核，或者你把 `sing-box.exe` 放在 `Sharkoxy.exe` 旁边。
2. **关于 SmartScreen。** 我还没有购买付费的代码签名证书，所以 Windows 可能会提示 *"Windows 已保护你的电脑"* 或 *"未知发布者"*。大多数独立开源应用在签名之前都会这样。如果你是从官方 Releases 页面下载的安装包，点击 **更多信息 > 仍要运行** 即可。
3. 首次启动：选好语言和外观，决定是否开启动画，再粘贴你的订阅链接。就这样，搞定。

## ▶ 从源码构建
需要 **Go 1.26+**、**Node.js 22+**（含 `npm`），以及 Windows WebView2 运行时（新版 Windows 10/11 已自带）。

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

制作安装程序：把 `Sharkoxy.exe` 复制到 `installer/payload/Sharkoxy.exe`，构建 `installer/`（见 `installer/doc.txt`），再把固定版本的官方 `sing-box` 压缩包附加到末尾（`copy /b Sharkoxy-Setup.exe + sing-box-<ver>-windows-amd64.zip Sharkoxy-Setup-Full.exe`）。CI 会执行以上所有步骤，并在推送标签时签名 `update.json`（`.github/workflows/build.yml`）。

## ▶ 工作原理
Sharkoxy 会生成一份 `sing-box` 配置（本地 mixed 入站、每个服务器一个出站，以及一个选择器），把 `sing-box` 作为子进程运行，再通过 Clash 兼容 API 测速、平滑切换和监控连接状态。默认窗口用 Wails v2 + WebView2 显示内嵌的 Svelte 5 界面（`ui/dist`），与 Go 后端在进程内通信。`127.0.0.1:17800` 上的本地 HTTP API 由随机令牌和 Host 校验保护。

## ▶ 当前进度与联系
2.0 阶段我的重心是 Windows 桌面端；等桌面版稳定后再做 Android，详见 [ROADMAP.md](ROADMAP.md)。

有疑问、想反馈 bug、有好点子，或者只是打个招呼：**bookcollectionforcloud@gmail.com**。每一封我都会看。🦈

— Shahriar

## ▶ 许可证
GPL-3.0 — 全部第三方库、字体和二进制组件见 [LICENSE](LICENSE) 与 [NOTICE](NOTICE)。Sharkoxy 与 sing-box、SagerNet、The Tor Project、Karing 及 Microsoft 无隶属关系。
