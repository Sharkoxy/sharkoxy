# Sharkoxy

[English](README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md)

![Sharkoxy 2.0](docs/banner.gif)

免费、开源（GPL-3.0）的 Windows 代理客户端，基于 **sing-box** 内核。我为身处中国大陆及类似网络环境的用户开发了 Sharkoxy，只需一个订阅链接即可获得快速、稳定、安静的上网体验。**安装包已内置 sing-box**，安装时无需访问 GitHub。

![Sharkoxy 2.0 主界面（深色）](docs/screenshots/home-dark.png)

## 2.0 更新内容
- **全新桌面窗口**（Wails v2 + Svelte 5 + TypeScript）：顶部为连接按钮与实时速度图，中间并排展示交互式像素世界地图与服务器列表，下方为可隐藏、可排序的小组件。
- **八种主题外观**：清爽柔和（跟随系统 / 浅色 / 深色）、午夜、8 位街机、霓虹东京、暗夜守护者、和纸、禅、高对比度，并提供适用于旧电脑的 **动画** 开关。
- **连接明显更快**：优先尝试上次可用的服务器。在与 1.9.1 的隔离对照测试中（同一台电脑、关闭系统代理、113 个节点的订阅），中位连接时间从 **24.9 秒降至 2.0 秒**（第 1 轮）和 **24.7 秒降至 1.5 秒**（第 2 轮）；首次请求从 **25.1 秒降至 2.5 秒**。
- **切换服务器更冷静**：只在优势持续时才切换，避免来回跳动（第 2 轮测试中切换 **0 次**，旧版为 **5 次**）；若当前服务器连续两次测速极慢，则启用速度保底自动切换。（当前排名仍以延迟为主：第 2 轮证明切换更稳定，但并未证明峰值速度更高。）
- **修复睡眠误判问题**：修复了每 1～2 分钟误报“从睡眠唤醒”并断开所有连接的漏洞。睡眠检测现在运行在独立的 5 秒心跳上（每 2 分钟最多触发一次）。
- **稳定性增强**：设置文件损坏时仍能恢复、仅重命名节点的订阅更新不会中断现有连接、连接过程中可以点击 **取消**，并会记住你手动选择的服务器。
- **新可选功能**（均默认关闭）：
  - **重连时拦截流量**：连接断开时拦截走系统代理的程序，防止流量在无保护状态下直连。
  - **Tor 模式**：通过当前服务器再走一层 Tor 网络（服务器只看到加密的 Tor 流量，看不到你访问的网站）。注意：智能路由仍会让国内网站直连；若需全部走 Tor，请切换到“全局”。
- **保留经典 1.x 窗口作为备用**：本版本仍可通过 `-classic-ui` 启动参数或环境变量 `SHARKOXY_CLASSIC_UI=1` 打开旧窗口。

## 主要功能
- **自动选择最快节点**：优先连接上次可用节点，并发竞速已知较快节点，经由真实代理路径测速，定期及唤醒后自动重测，本地网络恢复后自动重连。
- **订阅与多配置**：支持 v2ray/base64 链接、sing-box JSON 与 **Clash YAML**（`vmess`、`vless` + Reality、`trojan`、`shadowsocks`、`hysteria2`、`tuic`），多订阅合并，支持 `sharkoxy://`（以及可选的 `clash://` / `sing-box://`）浏览器一键导入。
- **智能路由**：国内网站直连，其余走代理；支持自定义直连和代理域名列表。
- **连通性检测**：Google、YouTube、GitHub、ChatGPT、Telegram、百度。
- **原生 Windows 体验**：状态托盘图标、关闭到托盘、开机自启、进程内设置系统代理（不会弹出 `reg.exe` 黑框），内置 Clash 兼容控制器，可搭配 yacd / MetaCubeXD 使用。
- **三语界面**：完整支持英文、简体中文和俄语（含托盘菜单与安装程序）。
- **签名自动更新**：每次发布都会附带 `update.json` 与 `update.json.sig`（Ed25519 签名 + SHA-256 校验）。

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
1. 从 [Releases](https://github.com/Sharkoxy/sharkoxy/releases) 下载 **Sharkoxy-Setup-Full.exe** 并运行（无需管理员权限），已内置 `sing-box`。
   - 也提供不含内核的 `Sharkoxy-Setup.exe`；首次启动时可自动下载已固定版本并通过 SHA-256 校验的内核，或自行将 `sing-box.exe` 放在 `Sharkoxy.exe` 同目录。
2. **SmartScreen 提示说明**：我目前还没有购买商业代码签名证书，因此 Windows SmartScreen 可能会提示 *“Windows 已保护你的电脑” / “未知发布者”*。这是未签名的独立开源 Windows 软件的常见提示。请确保你从官方 GitHub Releases 页面下载，然后点击 **更多信息 > 仍要运行**。
3. 如需在本版本退回经典 1.x 窗口，请运行 `Sharkoxy.exe -classic-ui`，或设置环境变量 `SHARKOXY_CLASSIC_UI=1`。

## 从源码构建
环境要求：**Go 1.26+**、**Node.js 22+**（含 `npm`）以及 Windows WebView2 运行时（新版 Windows 10/11 已自带）。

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

制作安装程序：将 `Sharkoxy.exe` 复制到 `installer/payload/Sharkoxy.exe`，按 `installer/doc.txt` 构建 `installer/`，再将对应版本官方 `sing-box` 压缩包附加到末尾（`copy /b Sharkoxy-Setup.exe + sing-box-<ver>-windows-amd64.zip Sharkoxy-Setup-Full.exe`）。CI 会在推送标签时自动执行以上步骤并签名 `update.json`（见 `.github/workflows/build.yml`）。

## 工作原理
Sharkoxy 生成 `sing-box` 配置（本地 mixed 入站、每个服务器对应一个出站及选择器），作为子进程运行 `sing-box`，并通过 Clash 兼容 API 测速、切换和健康检查。默认窗口使用 Wails v2 + WebView2 渲染内嵌的 Svelte 5 界面（`ui/dist`），在进程内与 Go 后端通信；本地 HTTP API（`127.0.0.1:17800`）受随机令牌与 Host 校验保护。

## 状态与联系
2.0 当前专注于 Windows 桌面端；Android 版本将在桌面端完善后继续推进，详见 [ROADMAP.md](ROADMAP.md)。

问题反馈、建议或联系我：**bookcollectionforcloud@gmail.com**

## 许可证
GPL-3.0 — 详见 [LICENSE](LICENSE) 与 [NOTICE](NOTICE)（列出全部第三方库、字体与二进制组件）。Sharkoxy 与 sing-box、SagerNet、The Tor Project、Karing 及 Microsoft 无隶属关系。
