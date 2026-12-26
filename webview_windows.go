//go:build windows

package main

// Native Windows shell: a real top-level window that hosts Microsoft WebView2 (the Edge engine),
// a system-tray icon with a menu, close-to-tray, and "second launch brings up the first window".
// Written against plain Win32 / COM through syscall, so it needs no third-party Go modules.
// If WebView2 can't start, the window falls back to an Edge/Chrome app window.

import (
	"crypto/sha256"
	_ "embed"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

//go:embed assets/WebView2Loader.dll
var loaderDLL []byte

// The loader is written to a user-writable folder and then loaded into this process. Size alone is not
// enough: another program running as this user could replace it with a same-size DLL. Compare the bytes
// with the copy embedded in the signed exe instead.
var loaderSHA256 = sha256.Sum256(loaderDLL)

// ---- COM helpers ------------------------------------------------------------------

func vcall(obj uintptr, idx int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(foreignPtr(obj))
	fn := *(*uintptr)(foreignPtr(vtbl + uintptr(idx)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return r
}
func comAddRef(o uintptr) {
	if o != 0 {
		vcall(o, 1)
	}
}
func comRelease(o uintptr) {
	if o != 0 {
		vcall(o, 2)
	}
}

// a COM object implemented in Go: pointer to a vtable of {QueryInterface, AddRef, Release, Invoke}
type comObj struct{ vtbl *[4]uintptr }

func newHandler(invoke func(this, hr, p uintptr) uintptr) *comObj {
	o := &comObj{}
	o.vtbl = &[4]uintptr{
		syscall.NewCallback(func(this, iid, ppv uintptr) uintptr { // QueryInterface: always ourselves
			if ppv != 0 {
				*(*uintptr)(foreignPtr(ppv)) = this
			}
			return 0
		}),
		syscall.NewCallback(func(this uintptr) uintptr { return 1 }),
		syscall.NewCallback(func(this uintptr) uintptr { return 1 }),
		syscall.NewCallback(func(this, hr, p uintptr) uintptr {
			defer safe("webview callback")
			return invoke(this, hr, p)
		}),
	}
	return o
}

var envHandler, ctrlHandler *comObj

func initHandlers() {
	envHandler = newHandler(func(this, hr, env uintptr) uintptr {
		if int32(hr) < 0 || env == 0 {
			log.Printf("webview2: environment failed (0x%x)", uint32(hr))
			fallbackWindow()
			return 0
		}
		comAddRef(env)
		wvEnv = env
		if mainHwnd == 0 {
			return 0
		}
		if r := vcall(env, 3, mainHwnd, uintptr(unsafe.Pointer(ctrlHandler))); int32(r) < 0 {
			log.Printf("webview2: controller failed (0x%x)", uint32(r))
			fallbackWindow()
		}
		return 0
	})
	ctrlHandler = newHandler(func(this, hr, ctrl uintptr) uintptr {
		if int32(hr) < 0 || ctrl == 0 {
			log.Printf("webview2: controller creation failed (0x%x)", uint32(hr))
			fallbackWindow()
			return 0
		}
		comAddRef(ctrl)
		wvCtrl = ctrl
		outPtr = 0
		vcall(ctrl, 25, uintptr(unsafe.Pointer(&outPtr))) // get_CoreWebView2
		wvView = outPtr
		comAddRef(wvView)
		// tidy the page: no status bar, no browser context menu
		outPtr = 0
		if vcall(wvView, 3, uintptr(unsafe.Pointer(&outPtr))) == 0 && outPtr != 0 { // get_Settings
			vcall(outPtr, 10, 0) // put_IsStatusBarEnabled(false)
			vcall(outPtr, 14, 0) // put_AreDefaultContextMenusEnabled(false)
			vcall(outPtr, 12, 0) // put_AreDevToolsEnabled(false): it should feel like an app, not a browser
			comRelease(outPtr)
		}
		resizeWV()
		nav := u16(shellURL)
		vcall(wvView, 5, up(nav)) // Navigate
		runtime.KeepAlive(nav)
		vcall(ctrl, 4, 1)  // put_IsVisible(true)
		vcall(ctrl, 12, 0) // MoveFocus(programmatic)
		log.Println("webview2: ready")
		return 0
	})
}

func resizeWV() {
	if wvCtrl == 0 || mainHwnd == 0 {
		return
	}
	pGetClientRect.Call(mainHwnd, uintptr(unsafe.Pointer(&rcScratch)))
	vcall(wvCtrl, 6, uintptr(unsafe.Pointer(&rcScratch))) // put_Bounds
}

func closeWV() {
	if wvCtrl != 0 {
		vcall(wvCtrl, 24) // Close
		comRelease(wvCtrl)
	}
	comRelease(wvView)
	comRelease(wvEnv)
	wvCtrl, wvView, wvEnv = 0, 0, 0
}

func ensureLoader() (string, error) {
	dir := filepath.Join(dataDir, "webview2")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	p := filepath.Join(dir, "WebView2Loader.dll")
	if b, err := os.ReadFile(p); err != nil || sha256.Sum256(b) != loaderSHA256 {
		if err := os.WriteFile(p, loaderDLL, 0o755); err != nil {
			return "", err
		}
	}
	return p, nil
}

func startWebView() {
	// The page is served by this very program on 127.0.0.1. Never route it through the Windows system proxy
	// (that is our own proxy, which is down while disconnected or restarting: that was the Edge "no connection" page).
	_ = os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS", "--no-proxy-server --disable-features=msSmartScreenProtection")
	if runtime.GOARCH != "amd64" {
		fallbackWindow()
		return
	}
	p, err := ensureLoader()
	if err != nil {
		log.Println("webview2: loader:", err)
		fallbackWindow()
		return
	}
	dll, err := syscall.LoadDLL(p)
	if err != nil {
		log.Println("webview2: load:", err)
		fallbackWindow()
		return
	}
	proc, err := dll.FindProc("CreateCoreWebView2EnvironmentWithOptions")
	if err != nil {
		log.Println("webview2: proc:", err)
		fallbackWindow()
		return
	}
	udf := u16(filepath.Join(dataDir, "webview"))
	r, _, _ := proc.Call(0, up(udf), 0, uintptr(unsafe.Pointer(envHandler)))
	runtime.KeepAlive(udf)
	if int32(r) < 0 {
		log.Printf("webview2: runtime not available (0x%x)", uint32(r))
		fallbackWindow()
	}
}

// fallbackWindow is used when WebView2 can't run: close our window, open the UI in Edge/Chrome app mode.
func fallbackWindow() {
	if mainHwnd != 0 {
		h := mainHwnd
		pDestroyWindow.Call(h)
	}
	openWindow(shellURL, nil)
}

// ---- windows -------------------------------------------------------------------------

func mainProc(hwnd, msg, wp, lp uintptr) uintptr {
	defer safe("mainProc")
	switch msg {
	case wmSize:
		resizeWV()
		return 0
	case wmSetFocus:
		if wvCtrl != 0 {
			vcall(wvCtrl, 12, 0)
		}
		return 0
	case wmGetMinMaxInfo:
		mm := (*[10]int32)(foreignPtr(lp))
		mm[6], mm[7] = int32(420*dpiScale), int32(540*dpiScale)
		return 0
	case wmDpiChanged:
		r := (*winRect)(foreignPtr(lp))
		pSetWindowPos.Call(hwnd, 0, uintptr(r.L), uintptr(r.T), uintptr(r.R-r.L), uintptr(r.B-r.T), 0x4|0x10)
		return 0
	case wmTimer:
		pKillTimer.Call(hwnd, 1)
		if wvCtrl == 0 && mainHwnd == hwnd {
			log.Println("webview2: did not start in time")
			fallbackWindow()
		}
		return 0
	case 0x0010: // WM_CLOSE: hide to the tray instead of destroying the window and the page inside it
		pShowWindow.Call(hwnd, 0)
		return 0
	case wmDestroy: // window really going away
		closeWV()
		mainHwnd = 0
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wp, lp)
	return r
}

func showLegacyMain() {
	if mainHwnd != 0 {
		pShowWindow.Call(mainHwnd, swRestore)
		pSetForeground.Call(mainHwnd)
		return
	}
	// size: 1120x780 (scaled for DPI), kept inside the work area and centred
	var wa winRect
	pSysParamsInfo.Call(0x30, 0, uintptr(unsafe.Pointer(&wa)), 0)
	w, h := int32(1120*dpiScale), int32(780*dpiScale)
	if aw := wa.R - wa.L; aw > 0 && w > aw {
		w = aw
	}
	if ah := wa.B - wa.T; ah > 0 && h > ah {
		h = ah
	}
	x, y := wa.L+(wa.R-wa.L-w)/2, wa.T+(wa.B-wa.T-h)/2
	r, _, err := pCreateWindowEx.Call(0, up(u16("SharkoxyMain")), up(u16("Sharkoxy")), wsOverlappedWindow|wsClipChildren,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, hInstance, 0)
	if r == 0 {
		log.Println("shell: CreateWindow:", err)
		openWindow(shellURL, nil)
		return
	}
	mainHwnd = r
	themeTitleBar(r)
	pShowWindow.Call(r, swShow)
	pSetForeground.Call(r)
	pSetTimer.Call(r, 1, 20000, 0) // safety net: fall back if WebView2 hangs
	startWebView()
}

// ---- entry point -----------------------------------------------------------------------

// runLegacyShell blocks running the classic 1.x window/tray message loop. It returns false only if the
// shell could not be created at all (the caller then falls back to a browser window).
func runLegacyShell(url string, app *App, showNow bool) bool {
	runtime.LockOSThread()
	shellApp, shellURL = app, url
	pSetDpiAwareness.Call(^uintptr(3)) // per-monitor v2 (-4); harmless if unsupported
	if pGetDpiForSystem.Find() == nil {
		if d, _, _ := pGetDpiForSystem.Call(); d >= 96 {
			dpiScale = float64(d) / 96
		}
	}
	pCoInitializeEx.Call(0, 2) // apartment threaded, required by WebView2
	initHandlers()
	hInstance, _, _ = pGetModuleHandle.Call(0)

	icoPath := filepath.Join(dataDir, "app.ico")
	_ = os.WriteFile(icoPath, iconICO, 0o644)
	hIcon, _, _ = pLoadImage.Call(0, up(u16(icoPath)), 1, 0, 0, 0x10|0x40) // IMAGE_ICON, LR_LOADFROMFILE|LR_DEFAULTSIZE
	if hIcon == 0 {
		hIcon, _, _ = pLoadImage.Call(0, 32512, 1, 0, 0, 0x8000) // stock application icon
	}
	cursor, _, _ := pLoadCursor.Call(0, 32512)      // IDC_ARROW
	brush, _, _ := pCreateSolidBrush.Call(0x1F0A0C) // BGR of #0c0a1f, so there is no white flash

	reg := func(name string, proc uintptr, bg uintptr) bool {
		wc := wndClassEx{Instance: hInstance, Icon: hIcon, IconSm: hIcon, Cursor: cursor, Background: bg, WndProc: proc, ClassName: u16(name)}
		wc.Size = uint32(unsafe.Sizeof(wc))
		r, _, err := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
		if r == 0 {
			log.Println("shell: RegisterClass", name, err)
		}
		return r != 0
	}
	if !reg("SharkoxyMain", syscall.NewCallback(mainProc), brush) || !reg("SharkoxyHost", syscall.NewCallback(hostProc), 0) {
		return false
	}
	h, _, err := pCreateWindowEx.Call(0, up(u16("SharkoxyHost")), up(u16("Sharkoxy")), 0, 0, 0, 0, 0, 0, 0, hInstance, 0)
	if h == 0 {
		log.Println("shell: host window:", err)
		return false
	}
	hostHwnd = h
	taskbarMsg, _, _ = pRegisterWinMsg.Call(up(u16("TaskbarCreated")))
	trayAdd()
	quitHook = trayRemove
	themeHook = func() {
		if mainHwnd != 0 {
			themeTitleBar(mainHwnd)
		}
	}
	showHook = func() bool { pPostMessage.Call(hostHwnd, wmShow, 0, 0); return true }
	if showNow {
		showLegacyMain()
	}
	var m winMsg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	return true
}
