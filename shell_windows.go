//go:build windows

package main

// Native Windows pieces shared by both window hosts: the tray icon and its menu, the hidden host window
// (second-launch hand-over, Explorer restarts, log-off), the title-bar colours and the system language.
// The legacy WebView2 host is in webview_windows.go; the Wails host (default) is in shell_wails_windows.go.

import (
	_ "embed"
	"fmt"
	"log"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"
)

//go:embed assets/app.ico
var iconICO []byte

// Tray icons, one per connection state, each with 16/20/24/32 px images (made by tools/mkicons).
var (
	//go:embed assets/icons/tray-off.ico
	trayOffICO []byte
	//go:embed assets/icons/tray-connecting.ico
	trayConnectingICO []byte
	//go:embed assets/icons/tray-connected.ico
	trayConnectedICO []byte
	//go:embed assets/icons/tray-error.ico
	trayErrorICO []byte
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")

	pRegisterClassEx   = user32.NewProc("RegisterClassExW")
	pDwmSetAttr        = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	pCreateWindowEx    = user32.NewProc("CreateWindowExW")
	pDefWindowProc     = user32.NewProc("DefWindowProcW")
	pDestroyWindow     = user32.NewProc("DestroyWindow")
	pShowWindow        = user32.NewProc("ShowWindow")
	pSetForeground     = user32.NewProc("SetForegroundWindow")
	pGetMessage        = user32.NewProc("GetMessageW")
	pTranslateMessage  = user32.NewProc("TranslateMessage")
	pDispatchMessage   = user32.NewProc("DispatchMessageW")
	pPostMessage       = user32.NewProc("PostMessageW")
	pGetClientRect     = user32.NewProc("GetClientRect")
	pLoadImage         = user32.NewProc("LoadImageW")
	pLoadCursor        = user32.NewProc("LoadCursorW")
	pCreatePopupMenu   = user32.NewProc("CreatePopupMenu")
	pAppendMenu        = user32.NewProc("AppendMenuW")
	pTrackPopupMenu    = user32.NewProc("TrackPopupMenu")
	pDestroyMenu       = user32.NewProc("DestroyMenu")
	pGetCursorPos      = user32.NewProc("GetCursorPos")
	pRegisterWinMsg    = user32.NewProc("RegisterWindowMessageW")
	pSetTimer          = user32.NewProc("SetTimer")
	pGetSystemMetrics  = user32.NewProc("GetSystemMetrics")
	pCreateIconFromRes = user32.NewProc("CreateIconFromResourceEx")
	pKillTimer         = user32.NewProc("KillTimer")
	pSysParamsInfo     = user32.NewProc("SystemParametersInfoW")
	pSetWindowPos      = user32.NewProc("SetWindowPos")
	pGetDpiForSystem   = user32.NewProc("GetDpiForSystem")
	pSetDpiAwareness   = user32.NewProc("SetProcessDpiAwarenessContext")
	pGetModuleHandle   = kernel32.NewProc("GetModuleHandleW")
	pShellNotifyIcon   = shell32.NewProc("Shell_NotifyIconW")
	pCoInitializeEx    = ole32.NewProc("CoInitializeEx")
	pCreateSolidBrush  = gdi32.NewProc("CreateSolidBrush")
)

const (
	wmDestroy       = 0x0002
	wmSize          = 0x0005
	wmSetFocus      = 0x0007
	wmEndSession    = 0x0016
	wmGetMinMaxInfo = 0x0024
	wmTimer         = 0x0113
	wmDpiChanged    = 0x02E0
	wmShow          = 0x8000 + 1 // our own: bring the window up
	wmTray          = 0x8000 + 2 // tray icon callback

	swShow    = 5
	swRestore = 9

	wsOverlappedWindow = 0x00CF0000
	wsClipChildren     = 0x02000000
)

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type winMsg struct {
	HWnd    uintptr
	Message uint32
	_       uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	PtX     int32
	PtY     int32
	_       uint32
}

type winRect struct{ L, T, R, B int32 }

type notifyIcon struct {
	Size        uint32
	HWnd        uintptr
	ID          uint32
	Flags       uint32
	CallbackMsg uint32
	Icon        uintptr
	Tip         [128]uint16
	State       uint32
	StateMask   uint32
	Info        [256]uint16
	Version     uint32
	InfoTitle   [64]uint16
	InfoFlags   uint32
	Guid        [16]byte
	BalloonIcon uintptr
}

// everything below is touched only from the UI thread
var (
	shellApp   *App
	shellURL   string
	hostHwnd   uintptr
	mainHwnd   uintptr
	showMainFn func()
	hIcon      uintptr
	hInstance  uintptr
	dpiScale   = 1.0
	nid        notifyIcon
	taskbarMsg uintptr

	// WebView2 objects (raw COM pointers)
	wvEnv, wvCtrl, wvView uintptr
	outPtr                uintptr // scratch out-parameter (global so the address never moves)
	rcScratch             winRect
)

func u16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func up(p *uint16) uintptr { return uintptr(unsafe.Pointer(p)) }

func safe(name string) {
	if r := recover(); r != nil {
		log.Printf("shell: panic in %s: %v", name, r)
	}
}

func hostProc(hwnd, msg, wp, lp uintptr) uintptr {
	defer safe("hostProc")
	switch msg {
	case wmShow:
		showMain()
		return 0
	case wmTray:
		switch uint32(lp) {
		case 0x202, 0x203: // left click / double click
			showMain()
		case 0x205: // right click
			trayMenu(hwnd)
		}
		return 0
	case 0x0113: // WM_TIMER
		if wp == trayTimer {
			trayRefresh()
		}
		return 0
	case wmEndSession:
		if wp != 0 {
			shellApp.quit() // Windows is shutting down: put the system proxy back
		}
		return 0
	}
	if taskbarMsg != 0 && msg == taskbarMsg { // Explorer restarted
		trayAdd()
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wp, lp)
	return r
}

// ---- tray ------------------------------------------------------------------------------

func trayAdd() {
	nid = notifyIcon{}
	nid.Size = uint32(unsafe.Sizeof(nid))
	nid.HWnd, nid.ID, nid.Flags, nid.CallbackMsg = hostHwnd, 1, 1|2|4, wmTray
	trayShown = trayState()
	traySet(trayShown)
	pShellNotifyIcon.Call(0, uintptr(unsafe.Pointer(&nid))) // NIM_ADD
	pSetTimer.Call(hostHwnd, trayTimer, 1000, 0)
}

const trayTimer = 7 // WM_TIMER id on the host window: refresh the tray icon state

var (
	trayShown string                 // state the tray icon shows now
	trayIcons = map[string]uintptr{} // state -> HICON, loaded once at the tray size
)

// trayState maps the app state to one of the four tray icons. It never waits for the app lock:
// if the app is busy right now, the icon keeps its current state until the next tick.
func trayState() string {
	a := shellApp
	if a == nil || !a.mu.TryLock() {
		if trayShown == "" {
			return "off"
		}
		return trayShown
	}
	defer a.mu.Unlock()
	switch {
	case a.busy == "connecting" || a.busy == "reconnecting":
		return "connecting"
	case a.running:
		return "connected"
	case a.err != "":
		return "error"
	}
	return "off"
}

// traySet puts the icon and tooltip for state into nid.
func traySet(state string) {
	h, ok := trayIcons[state]
	if !ok {
		data := map[string][]byte{"off": trayOffICO, "connecting": trayConnectingICO, "connected": trayConnectedICO, "error": trayErrorICO}[state]
		size, _, _ := pGetSystemMetrics.Call(49) // SM_CXSMICON: the tray size at the system DPI
		h = iconFromICO(data, int(size))
		if h == 0 {
			h = hIcon
		}
		trayIcons[state] = h
	}
	nid.Icon = h
	lang := "en"
	if shellApp != nil && shellApp.mu.TryLock() {
		lang = effLang(shellApp.set.Lang)
		shellApp.mu.Unlock()
	}
	nid.Tip = [128]uint16{}
	copy(nid.Tip[:len(nid.Tip)-1], syscall.StringToUTF16(tr(lang, "tray.state."+state)))
}

// trayRefresh runs every second on the tray thread and swaps the icon when the state changes.
func trayRefresh() {
	s := trayState()
	if s == trayShown || hostHwnd == 0 {
		return
	}
	trayShown = s
	traySet(s)
	nid.Flags = 2 | 4                                       // NIF_ICON | NIF_TIP
	pShellNotifyIcon.Call(1, uintptr(unsafe.Pointer(&nid))) // NIM_MODIFY
	nid.Flags = 1 | 2 | 4
}

// iconFromICO makes an HICON from the image in an .ico file closest to size (the smallest that is at
// least size, else the largest). Our icons store PNG images, which Windows accepts here.
func iconFromICO(ico []byte, size int) uintptr {
	if len(ico) < 6 || size <= 0 {
		return 0
	}
	n := int(ico[4]) | int(ico[5])<<8
	best, bestW := -1, 0
	for i := 0; i < n && 6+16*i+16 <= len(ico); i++ {
		w := int(ico[6+16*i])
		if w == 0 {
			w = 256
		}
		if best < 0 || (w >= size && (bestW < size || w < bestW)) || (bestW < size && w > bestW) {
			best, bestW = i, w
		}
	}
	if best < 0 {
		return 0
	}
	e := ico[6+16*best:]
	ln := int(uint32(e[8]) | uint32(e[9])<<8 | uint32(e[10])<<16 | uint32(e[11])<<24)
	off := int(uint32(e[12]) | uint32(e[13])<<8 | uint32(e[14])<<16 | uint32(e[15])<<24)
	if off < 0 || ln <= 0 || off+ln > len(ico) {
		return 0
	}
	h, _, _ := pCreateIconFromRes.Call(uintptr(unsafe.Pointer(&ico[off])), uintptr(ln), 1, 0x00030000, uintptr(size), uintptr(size), 0)
	return h
}

func trayRemove() { pShellNotifyIcon.Call(2, uintptr(unsafe.Pointer(&nid))) }

func trayMenu(hwnd uintptr) {
	a := shellApp
	a.mu.Lock()
	running, busy := a.running, a.busy
	lang := a.set.Lang
	name, ms := "", 0
	for _, n := range a.nodes {
		if n.ID == a.active {
			name, ms = n.Name, a.delays[n.ID]
		}
	}
	a.mu.Unlock()
	lang = effLang(lang)
	status := trayT(lang, "Offline")
	if busy == "connecting" || busy == "reconnecting" {
		status = trayT(lang, "Connecting...")
	} else if running {
		status = trayT(lang, "Online")
		if name != "" {
			status += ": " + name
			if ms > 0 {
				status += fmt.Sprintf(" (%d ms)", ms)
			}
		}
	}
	m, _, _ := pCreatePopupMenu.Call()
	pAppendMenu.Call(m, 0x1, 0, up(u16(status))) // MF_GRAYED
	pAppendMenu.Call(m, 0x800, 0, 0)             // separator
	pAppendMenu.Call(m, 0, 1, up(u16(trayT(lang, "Open Sharkoxy"))))
	if running {
		pAppendMenu.Call(m, 0, 2, up(u16(trayT(lang, "Disconnect"))))
	} else {
		pAppendMenu.Call(m, 0, 2, up(u16(trayT(lang, "Connect"))))
	}
	pAppendMenu.Call(m, 0x800, 0, 0)
	pAppendMenu.Call(m, 0, 3, up(u16(trayT(lang, "Quit"))))
	var pt struct{ X, Y int32 }
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForeground.Call(hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(m, 0x100|0x2, uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0) // RETURNCMD|RIGHTBUTTON
	pPostMessage.Call(hwnd, 0, 0, 0)
	pDestroyMenu.Call(m)
	switch cmd {
	case 1:
		showMain()
	case 2:
		go trayToggle(running)
	case 3:
		trayRemove()
		a.quit()
	}
}

func trayToggle(running bool) {
	a := shellApp
	if running {
		a.stopConnect()
		return
	}
	_ = a.startConnect()
}

// windowsDark reports whether Windows apps are set to dark mode.
func windowsDark() bool {
	c := exec.Command("reg", "query", `HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "/v", "AppsUseLightTheme")
	hideWindow(c)
	out, err := c.Output()
	return err == nil && strings.Contains(string(out), "0x0")
}

// themeTitleBar paints the caption and border to match the chosen theme (Windows 11 honours colours,
// Windows 10 at least gets the dark/light switch).
func themeTitleBar(hwnd uintptr) {
	if pDwmSetAttr.Find() != nil {
		return
	}
	set := func(attr, val uintptr) { pDwmSetAttr.Call(hwnd, attr, uintptr(unsafe.Pointer(&val)), 4) }
	theme := "apple"
	if shellApp != nil {
		shellApp.mu.Lock()
		theme = shellApp.set.Theme
		shellApp.mu.Unlock()
	}
	if theme == "" {
		theme = "apple" // Clean & Soft is the default look
	}
	if theme == "void" { // Midnight: pure black, always dark
		set(20, 1)
		set(19, 1)
		set(35, 0x000000)
		set(36, 0xDDDDDD)
		set(34, 0x1A1A1A)
		return
	}
	if theme == "apple" {
		if windowsDark() {
			set(20, 1)
			set(19, 1)
			set(35, 0x000000) // black, like the dark Clean theme
			set(36, 0xF7F5F5)
			set(34, 0x1E1E1C)
			return
		}
		set(20, 0)
		set(19, 0)
		set(35, 0xF7F2F2) // #f2f2f7
		set(36, 0x1F1D1D) // #1d1d1f
		set(34, 0xE5E1E1)
		return
	}
	set(20, 1)        // DWMWA_USE_IMMERSIVE_DARK_MODE
	set(19, 1)        // the same switch on early Windows 10 builds
	set(35, 0x1F0A0C) // DWMWA_CAPTION_COLOR   #0c0a1f
	set(36, 0xE8F1FF) // DWMWA_TEXT_COLOR      #fff1e8
	set(34, 0x532B1D) // DWMWA_BORDER_COLOR    #1d2b53
}

func showMain() {
	if showMainFn != nil {
		showMainFn()
	}
}

func useClassicUI() bool {
	if classicUI {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(envAny("SHARKOXY_CLASSIC_UI"))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// runShell starts the default Wails window, or the classic 1.x WebView2 window when requested by
// -classic-ui or SHARKOXY_CLASSIC_UI=1. It returns false only if the window could not be created.
func runShell(url string, app *App, showNow bool) bool {
	if useClassicUI() {
		showMainFn = showLegacyMain
		return runLegacyShell(url, app, showNow)
	}
	showMainFn = showWailsMain
	return runWailsShell(url, app, showNow)
}

// effLang turns the saved language setting ("", "auto", "en", "zh", "ru") into en, zh or ru.
func effLang(l string) string {
	switch l {
	case "en", "zh", "ru":
		return l
	}
	r, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	switch r & 0x3ff {
	case 0x04:
		return "zh"
	case 0x19:
		return "ru"
	}
	return "en"
}

var trayWords = map[string][2]string{
	"Offline":       {"未连接", "Не подключено"},
	"Connecting...": {"连接中…", "Подключение…"},
	"Online":        {"已连接", "Подключено"},
	"Open Sharkoxy": {"打开 Sharkoxy", "Открыть Sharkoxy"},
	"Disconnect":    {"断开连接", "Отключить"},
	"Connect":       {"连接", "Подключить"},
	"Quit":          {"退出", "Выход"},
}

func trayT(lang, s string) string {
	w, ok := trayWords[s]
	switch {
	case !ok:
		return s
	case lang == "zh":
		return w[0]
	case lang == "ru":
		return w[1]
	}
	return s
}
