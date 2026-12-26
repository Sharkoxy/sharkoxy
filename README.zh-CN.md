# Sharkoxy

[English](README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md)

![Sharkoxy 2.0](docs/banner.gif)

Sharkoxy 是一款免费、开源（GPL-3.0）的 Windows 代理客户端。添加一个订阅链接，它就会测遍所有节点、自动连接**最快的一个**，并持续检测，让你一直待在最快的节点上。我做它是为身处中国大陆及类似网络环境的人准备的——**安装包已内置 sing-box**，安装时无需访问 GitHub。

![Sharkoxy 2.0 主界面（深色）](docs/screenshots/home-dark.png)

## 2.0 更新内容
- **全新的窗口**（Wails v2 + Svelte 5）：顶部是实时速度图，旁边是像素风世界地图和服务器列表，下方的小组件可以随时关掉。
- **八种主题**：清爽柔和（跟随系统 / 浅色 / 深色）、午夜、8 位街机、霓虹东京、暗夜守护者、和纸、禅、高对比度，还有适合旧电脑的 **动画** 开关。
- **连接快了很多**：Sharkoxy 现在会优先尝试你上次可用的服务器。在我和 1.9.1 的并排对比测试里（同一台电脑、关闭系统代理、113 个节点的订阅），中位连接时间从 **24.9 秒降到 2.0 秒**、从 **24.7 秒降到 1.5 秒**（两轮测试），首次请求从 **25.1 秒降到 2.5 秒**。
- **切换服务器更稳重**：它不再来回跳节点——同一轮测试里切换 **0 次**，旧版是 **5 次**——如果当前节点连续两次测速都很慢，速度保底会自动帮你换一个。（排名仍然以延迟为准：测试证明切换更稳，但峰值速度没有更高。）
- **修复了“假醒”的问题**：以前 Sharkoxy 每隔一两分钟就误以为电脑“刚从睡眠唤醒”，并把连接断掉。现在睡眠检测在独立的 5 秒心跳上运行，每 2 分钟最多恢复一次。
- **一些虽小但重要的事**：设置文件损坏也能恢复、只改名字的订阅更新不会断开现有连接、连接过程中可以点 **取消**、你选的服务器会被记住。
- **两个新的可选模式**（默认都关闭）：
  - **重连时拦截流量**：连接断开时拦住使用系统代理的程序，防止流量在没有保护的情况下直连。
  - **Tor 模式**：在当前服务器之上再走一层 Tor 网络（服务器只看到加密的 Tor 流量，看不到你访问的网站）。注意：智能路由仍会让国内网站直连；若想全部走 Tor，请选择“全局”。
- **经典 1.x 窗口仍然保留**：本版本还可以运行 `Sharkoxy.exe -classic-ui` 或设置环境变量 `SHARKOXY_CLASSIC_UI=1` 打开旧窗口。

## 主要功能
- **自动选择最快节点**：从上次可用的节点开始，竞速已知较快的节点，经由真实代理路径测速，定期和真正睡醒后自动重测，本地网络恢复后自己重连。
- **订阅与多配置**：支持 v2ray/base64 链接、sing-box JSON 和 **Clash YAML**（`vmess`、`vless` + Reality、`trojan`、`shadowsocks`、`hysteria2`、`tuic`）——可以同时使用多个订阅，还能从浏览器一键导入（`sharkoxy://`，另可选 `clash://` / `sing-box://`）。
- **智能路由**：国内网站直连，其余走代理，也支持自定义直连和代理域名列表。
- **连通性检测**：Google、YouTube、GitHub、ChatGPT、Telegram、百度。
- **原生 Windows 体验**：带状态颜色的托盘图标、关闭到托盘、开机自启、进程内设置系统代理（不会弹出 `reg.exe` 黑框），并内置 Clash 兼容控制器，可以搭配 yacd / MetaCubeXD 使用。
- **三种语言**：英文、简体中文和俄语，包括托盘菜单和安装程序。
- **签名自动更新**：每次发布都附带 `update.json` 和 `update.json.sig`，安装前会校验 Ed25519 签名和 SHA-256。

## 主题预览

| 清爽柔和（浅色） | 午夜 | 8 位街机 |
|---|---|---|
| ![](docs/screenshots/home-light.png) | ![](docs/screenshots/home-midnight.png) | ![](docs/screenshots/home-arcade.png) |

| 霓虹东京 | 暗夜守护者 | 和纸 |
|---|---|---|
| ![](docs/screenshots/home-tokyo.png) | ![](docs/screenshots/home-vigilante.png) | ![](docs/screenshots/home-washi.png) |

| 禅 | 高对比度 | 设置 |
|---|---|---|
| ![](docs/screenshots/home-zen.png) | ![](docs/screenshots/home-contrast.png) | ![](docs/screenshots/settings.png) |

## 安装（Windows 10/11）
1. 从 [Releases](https://github.com/Sharkoxy/sharkoxy/releases) 下载 **Sharkoxy-Setup-Full.exe** 并运行——无需管理员权限，`sing-box` 已经包含在里面。
   - 也有不含内核的 `Sharkoxy-Setup.exe`；首次启动时 Sharkoxy 可以自动下载固定版本并经 SHA-256 校验的内核，或者你把 `sing-box.exe` 放在 `Sharkoxy.exe` 同目录。
2. **关于 SmartScreen**：我还没有购买商业代码签名证书，所以 Windows 可能会提示 *“Windows 已保护你的电脑” / “未知发布者”*。这在独立的、未签名的开源 Windows 软件里很常见。只要你是从官方 GitHub Releases 页面下载的安装包，点击 **更多信息 > 仍要运行** 即可。
3. 本版本如需退回经典 1.x 窗口，运行 `Sharkoxy.exe -classic-ui`，或设置 `SHARKOXY_CLASSIC_UI=1`。

## 从源码构建
需要 **Go 1.26+**、**Node.js 22+**（含 `npm`），以及 Windows WebView2 运行时（新版 Windows 10/11 已自带）。

```powershell
# 1. 构建并检查 Svelte 5 前端（多语言、类型、Vite 打包、WCAG 对比度）
cd ui/app
npm ci
npm run build
npm run contrast
cd ../..

# 2. 检查并测试 Go 后端
go vet ./...
go test ./...

# 3. 构建 Sharkoxy.exe（Windows amd64，纯 Go / 无需 cgo）
$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"
go build -tags desktop,production -trimpath -ldflags "-s -w -H windowsgui" -o Sharkoxy.exe .
```

制作安装程序：把 `Sharkoxy.exe` 复制到 `installer/payload/Sharkoxy.exe`，按 `installer/doc.txt` 构建 `installer/`，再把固定版本的官方 `sing-box` 压缩包附加到末尾（`copy /b Sharkoxy-Setup.exe + sing-box-<ver>-windows-amd64.zip Sharkoxy-Setup-Full.exe`）。CI 会在推送标签时自动执行以上步骤并签名 `update.json`（见 `.github/workflows/build.yml`）。

## 工作原理
Sharkoxy 生成一个 `sing-box` 配置（本地 mixed 入站、每个服务器一个出站和一个选择器），把 `sing-box` 作为子进程运行，再通过 Clash 兼容 API 给每个服务器测速、平滑切换并监视连接。默认窗口用 Wails v2 + WebView2 显示内嵌的 Svelte 5 界面（`ui/dist`），与 Go 后端在进程内通信；本地 HTTP API（`127.0.0.1:17800`）由随机令牌和 Host 校验保护。

## 状态与联系
2.0 阶段我的重心是 Windows 桌面端；Android 版本会在桌面端完善后继续推进，详见 [ROADMAP.md](ROADMAP.md)。

有问题、想报错，或者有好想法：**bookcollectionforcloud@gmail.com**

## 许可证
GPL-3.0 — 详见 [LICENSE](LICENSE) 与 [NOTICE](NOTICE)（列出全部第三方库、字体与二进制组件）。Sharkoxy 与 sing-box、SagerNet、The Tor Project、Karing 及 Microsoft 无隶属关系。
