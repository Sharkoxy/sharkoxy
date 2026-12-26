//go:build windows

package main

// The default window host: Wails v2 shows the Svelte UI from ui/dist, embedded in the exe.
// Wails is used only for the window. The tray stays our own Win32 code (shell_windows.go) on its own OS
// thread, app logic stays behind the HTTP API (the page reaches it in-process, see apiBridge), and single
// instance plus sharkoxy:// hand-over stay on the existing port-17800 check in main.go.

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:ui/dist
var uiDist embed.FS

var (
	pFindWindow         = user32.NewProc("FindWindowW")
	pGetWindowPlacement = user32.NewProc("GetWindowPlacement")
	pSetWindowPlacement = user32.NewProc("SetWindowPlacement")
	pRtlGetVersion      = syscall.NewLazyDLL("ntdll.dll").NewProc("RtlGetVersion")
	pIsIconic           = user32.NewProc("IsIconic")
	pIsWindowVisible    = user32.NewProc("IsWindowVisible")

	wailsCtx     context.Context
	firstShow    sync.Once
	domReadyOnce sync.Once
	watchOnce    sync.Once
	asleepSent   atomic.Int32 // what the page was last told: 0 nothing yet, 1 awake, 2 asleep
)

// windowPlacement is WINDOWPLACEMENT; rcNormalPosition is in work-area pixels, so it survives DPI changes.
type windowPlacement struct {
	Length, Flags, ShowCmd uint32
	MinX, MinY, MaxX, MaxY int32
	Normal                 winRect
}

// Shell is the only Go object the page can call. Window facts only; app logic stays on the HTTP API.
type Shell struct{}

// ShellInfo tells the page what the window can do.
type ShellInfo struct {
	Version  string `json:"version"`
	Backdrop bool   `json:"backdrop"` // Windows 11 Mica is behind the page, so the page background may be translucent
	SysLang  string `json:"sysLang"`  // en, zh or ru from the Windows display language
	NoAnim   bool   `json:"noAnim"`   // Windows "Show animations in Windows" is off
}

func (Shell) Info() ShellInfo {
	var on int32 = 1
	pSysParamsInfo.Call(0x1042, 0, uintptr(unsafe.Pointer(&on)), 0) // SPI_GETCLIENTAREAANIMATION
	return ShellInfo{Version: version, Backdrop: winBuild() >= 22000, SysLang: effLang(""), NoAnim: on == 0}
}

// Prefs returns ui-prefs.json (the window's own preferences: animations, live background, welcome done),
// or "" when there is none yet, which is how the page knows this is a first run.
func (Shell) Prefs() string {
	b, err := os.ReadFile(uiPrefsFile())
	if err != nil || !json.Valid(b) {
		return ""
	}
	return string(b)
}

// SetPrefs saves ui-prefs.json (small JSON object only; written to a temp file and renamed).
func (Shell) SetPrefs(s string) error {
	var m map[string]any
	if len(s) > 4096 || json.Unmarshal([]byte(s), &m) != nil {
		return fmt.Errorf("ui prefs: not a small JSON object")
	}
	tmp := uiPrefsFile() + ".tmp"
	if err := os.WriteFile(tmp, []byte(s), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, uiPrefsFile())
}

func uiPrefsFile() string { return filepath.Join(dataDir, "ui-prefs.json") }

// TitleBar paints the caption and border in the page's look. Windows 11 honours the colours; Windows 10
// only gets the dark/light switch, which the page sets through the Wails runtime.
func (Shell) TitleBar(look string) {
	h := wailsHwnd()
	if h == 0 || pDwmSetAttr.Find() != nil {
		return
	}
	set := func(attr, val uintptr) { pDwmSetAttr.Call(h, attr, uintptr(unsafe.Pointer(&val)), 4) }
	// caption, text, border as COLORREF (0x00BBGGRR)
	c, ok := map[string][3]uintptr{
		"tokyo":     {0x1F060B, 0xFFF0FD, 0xD62BFF}, // #0b061f, #fdf0ff, #ff2bd6
		"vigilante": {0x0A0807, 0xF0EDE8, 0x00C8FF}, // #07080a, #e8edf0, #ffc800
		"arcade":    {0x1F0A0C, 0xE8F1FF, 0x532B1D}, // #0c0a1f, #fff1e8, #1d2b53
		"midnight":  {0x000000, 0xE6E6E6, 0x1C1C1C},
		"washi":     {0xE3EEF3, 0x141A1F, 0x2B39C0}, // #f3eee3, #1f1a14, #c0392b
		"zen":       {0x161816, 0xD8E4E8, 0x323833}, // #161816, #e8e4d8, #333832
	}[look]
	if !ok {
		c = [3]uintptr{0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF} // DWMWA_COLOR_DEFAULT: Clean & Soft and High contrast follow Windows
	}
	set(35, c[0])
	set(36, c[1])
	set(34, c[2])
}

// winBuild returns the Windows build number (19045 = Windows 10 22H2, 22000+ = Windows 11).
func winBuild() uint32 {
	var v struct {
		Size, Major, Minor, Build, Platform uint32
		CSD                                 [128]uint16
	}
	v.Size = uint32(unsafe.Sizeof(v))
	if pRtlGetVersion.Find() != nil {
		return 0
	}
	pRtlGetVersion.Call(uintptr(unsafe.Pointer(&v)))
	return v.Build
}

func wailsHwnd() uintptr {
	h, _, _ := pFindWindow.Call(up(u16("wailsWindow")), up(u16("Sharkoxy")))
	return h
}

// watchAsleep tells the page when nobody can see it (hidden in the tray or minimised), so every animation
// stops and the poll slows down; Wails does not pass this on to WebView2. Two cheap Win32 calls twice a second.
func watchAsleep() {
	for range time.Tick(500 * time.Millisecond) {
		ctx, h := wailsCtx, wailsHwnd()
		if ctx == nil || h == 0 {
			continue
		}
		vis, _, _ := pIsWindowVisible.Call(h)
		icon, _, _ := pIsIconic.Call(h)
		state := int32(1)
		if vis == 0 || icon != 0 {
			state = 2
		}
		if asleepSent.Swap(state) == state {
			continue
		}
		if state == 2 {
			wr.WindowExecJS(ctx, "document.documentElement.dataset.paused='1'")
		} else {
			wr.WindowExecJS(ctx, "delete document.documentElement.dataset.paused;dispatchEvent(new Event('sx-shown'))")
		}
	}
}

func placementFile() string { return filepath.Join(dataDir, "window.json") }

// savePlacement remembers size, position and maximised state for the next start.
func savePlacement() {
	h := wailsHwnd()
	if h == 0 {
		return
	}
	var wp windowPlacement
	wp.Length = uint32(unsafe.Sizeof(wp))
	if r, _, _ := pGetWindowPlacement.Call(h, uintptr(unsafe.Pointer(&wp))); r == 0 {
		return
	}
	if b, err := json.Marshal(wp); err == nil {
		_ = os.WriteFile(placementFile(), b, 0o600)
	}
}

// restorePlacement puts the hidden window back where it was. Windows moves it onto a screen if that
// monitor is gone.
func restorePlacement() (maximised bool) {
	b, err := os.ReadFile(placementFile())
	if err != nil {
		return false
	}
	var wp windowPlacement
	h := wailsHwnd()
	if json.Unmarshal(b, &wp) != nil || h == 0 || wp.Normal.R-wp.Normal.L < 200 || wp.Normal.B-wp.Normal.T < 200 {
		return false
	}
	maximised = wp.ShowCmd == 3
	wp.Length, wp.Flags, wp.ShowCmd = uint32(unsafe.Sizeof(wp)), 0, 0 // SW_HIDE: only set the rectangle
	pSetWindowPlacement.Call(h, uintptr(unsafe.Pointer(&wp)))
	return maximised
}

// showWailsMain brings the window up (tray click, second launch, deep link).
func showWailsMain() {
	ctx := wailsCtx
	if ctx == nil {
		return
	}
	firstShow.Do(func() {
		if restorePlacement() {
			defer wr.WindowMaximise(ctx)
		}
	})
	wr.WindowShow(ctx)
	wr.WindowUnminimise(ctx)
	// wake the page: animations and the 1 s poll resume (see pauseHook)
	wr.WindowExecJS(ctx, "delete document.documentElement.dataset.paused;dispatchEvent(new Event('sx-shown'))")
	if h := wailsHwnd(); h != 0 {
		pSetForeground.Call(h)
	}
}

// trayBalloon shows a Windows notification from the tray icon (a toast on Windows 10/11).
// It uses its own copy of the icon data so it never races the tray thread.
func trayBalloon(title, text string) {
	if hostHwnd == 0 {
		return
	}
	var n notifyIcon
	n.Size = uint32(unsafe.Sizeof(n))
	n.HWnd, n.ID, n.Flags, n.InfoFlags = hostHwnd, 1, 0x10, 0x1 // NIF_INFO, NIIF_INFO
	copy(n.InfoTitle[:len(n.InfoTitle)-1], syscall.StringToUTF16(title))
	copy(n.Info[:len(n.Info)-1], syscall.StringToUTF16(text))
	pShellNotifyIcon.Call(1, uintptr(unsafe.Pointer(&n))) // NIM_MODIFY
}

// closeHintOnce explains close-to-tray the first time the user closes the window.
func closeHintOnce() {
	marker := filepath.Join(dataDir, "tray-hint-shown")
	if _, err := os.Stat(marker); err == nil {
		return
	}
	_ = os.WriteFile(marker, nil, 0o600)
	shellApp.mu.Lock()
	lang := effLang(shellApp.set.Lang)
	shellApp.mu.Unlock()
	trayBalloon(tr(lang, "tray.hint.title"), tr(lang, "tray.hint.body"))
}

// runTray owns the tray icon and the hidden host window on a thread of its own, because Wails runs
// its own message loop on the main thread.
func runTray(app *App) {
	runtime.LockOSThread()
	hInstance, _, _ = pGetModuleHandle.Call(0)
	icoPath := filepath.Join(dataDir, "app.ico")
	_ = os.WriteFile(icoPath, iconICO, 0o644)
	hIcon, _, _ = pLoadImage.Call(0, up(u16(icoPath)), 1, 0, 0, 0x10|0x40) // IMAGE_ICON, LR_LOADFROMFILE|LR_DEFAULTSIZE
	if hIcon == 0 {
		hIcon, _, _ = pLoadImage.Call(0, 32512, 1, 0, 0, 0x8000)
	}
	wc := wndClassEx{Instance: hInstance, Icon: hIcon, IconSm: hIcon, WndProc: syscall.NewCallback(hostProc), ClassName: u16("SharkoxyHost")}
	wc.Size = uint32(unsafe.Sizeof(wc))
	if r, _, err := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		log.Println("tray: RegisterClass:", err)
		return
	}
	h, _, err := pCreateWindowEx.Call(0, up(u16("SharkoxyHost")), up(u16("Sharkoxy")), 0, 0, 0, 0, 0, 0, 0, hInstance, 0)
	if h == 0 {
		log.Println("tray: host window:", err)
		return
	}
	hostHwnd = h
	taskbarMsg, _, _ = pRegisterWinMsg.Call(up(u16("TaskbarCreated")))
	trayAdd()
	var m winMsg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// The middleware must have exactly the signature Wails expects, so a Wails upgrade cannot silently
// leave the new window without a CSP.
var _ assetserver.Middleware = cspMiddleware

// runWailsShell blocks running the Wails window until the app quits. It returns false only if the window
// could not be created (main then falls back to a browser window).
func runWailsShell(_ string, app *App, showNow bool) bool {
	dist, err := fs.Sub(uiDist, "ui/dist")
	if err != nil {
		log.Println("shell: ui:", err)
		return false
	}
	shellApp = app
	pSetDpiAwareness.Call(^uintptr(3)) // per-monitor v2; harmless if Wails already set it
	go runTray(app)
	quitHook = func() {
		savePlacement()
		trayRemove()
	}

	// The page reaches the API in-process on its own origin: no CORS, and the token never leaves Go.
	api := app.routes()
	apiBridge := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		r.Host = fmt.Sprintf("127.0.0.1:%d", uiPort)
		r.Header.Set("X-Token", app.token)
		r.Header.Del("Origin") // in-process call from Wails's own WebView2 origin
		api.ServeHTTP(w, r)
	})

	backdrop := winBuild() >= 22000
	bg := &options.RGBA{R: 243, G: 243, B: 243, A: 255}
	if windowsDark() {
		bg = &options.RGBA{R: 32, G: 32, B: 32, A: 255}
	}
	opts := &options.App{
		Title:            "Sharkoxy",
		Width:            1120,
		Height:           760,
		MinWidth:         760,
		MinHeight:        520,
		StartHidden:      true, // shown once the page has painted: no white flash
		BackgroundColour: bg,
		AssetServer:      &assetserver.Options{Assets: dist, Handler: apiBridge, Middleware: cspMiddleware},
		OnStartup: func(ctx context.Context) {
			wailsCtx = ctx
			showHook = func() bool { go showWailsMain(); return true }
		},
		OnDomReady: func(ctx context.Context) {
			asleepSent.Store(0) // a (re)loaded page knows nothing yet: tell it again
			watchOnce.Do(func() { go watchAsleep() })
			if showNow {
				domReadyOnce.Do(showWailsMain) // not again when the page reloads while hidden
			}
		},
		OnBeforeClose: func(ctx context.Context) bool {
			savePlacement()
			wr.WindowHide(ctx)
			// in the tray: the live background stops and the page polls every 5 s instead of every second
			wr.WindowExecJS(ctx, "document.documentElement.dataset.paused='1'")
			asleepSent.Store(2)
			closeHintOnce()
			return true // keep running in the tray; Quit is in the tray menu
		},
		Bind: []interface{}{&Shell{}},
		Windows: &windows.Options{
			WebviewIsTransparent: backdrop,
			WindowIsTranslucent:  backdrop,
			BackdropType:         map[bool]windows.BackdropType{true: windows.Mica, false: windows.None}[backdrop],
			Theme:                windows.SystemDefault,
			WebviewUserDataPath:  filepath.Join(dataDir, "webview-next"),
			DisablePinchZoom:     true,
		},
	}
	if err := wails.Run(opts); err != nil {
		log.Println("shell: wails:", err)
		return false
	}
	return true
}
