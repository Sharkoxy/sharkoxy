package main

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", a.handleIndex)
	mux.HandleFunc("/_open", a.handleOpen)
	mux.HandleFunc("/api/state", a.guard(a.handleState))
	mux.HandleFunc("/api/update/check", a.guardPost(a.handleUpdateCheck))
	mux.HandleFunc("/api/update/apply", a.guardPost(a.handleUpdateApply))
	mux.HandleFunc("/api/profile", a.guardPost(a.handleProfile))
	mux.HandleFunc("/api/connect", a.guardPost(a.handleConnect))
	mux.HandleFunc("/api/disconnect", a.guardPost(a.handleDisconnect))
	mux.HandleFunc("/api/test", a.guardPost(a.handleTest))
	mux.HandleFunc("/api/check", a.guardPost(a.handleCheck))
	mux.HandleFunc("/api/select", a.guardPost(a.handleSelect))
	mux.HandleFunc("/api/settings", a.guardPost(a.handleSettings))
	mux.HandleFunc("/api/core/install", a.guardPost(a.handleCoreInstall))
	mux.HandleFunc("/api/core/folder", a.guardPost(a.handleCoreFolder))
	mux.HandleFunc("/api/quit", a.guardPost(a.handleQuit))
	mux.HandleFunc("/_show", a.handleShow)
	mux.HandleFunc("/_quit", a.handleQuitExt)
	mux.HandleFunc("/_import", a.handleImportExt)
	mux.HandleFunc("/api/import", a.guardPost(a.handleImport))
	mux.HandleFunc("/api/clipboard", a.guardPost(a.handleClipboard))
	mux.HandleFunc("/api/diag", a.guardPost(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"text": a.diagnose()})
	}))
	mux.HandleFunc("/api/diagnostics/save", a.guardPost(func(w http.ResponseWriter, r *http.Request) {
		path, err := a.saveDiagnostics()
		if err != nil {
			fail(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"path": path})
	}))
	mux.HandleFunc("/api/events/clear", a.guardPost(func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		a.events = nil
		a.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(a.stateView())
	}))
	return cspMiddleware(mux)
}

func hostOK(r *http.Request) bool {
	return r.Host == fmt.Sprintf("127.0.0.1:%d", uiPort) || r.Host == fmt.Sprintf("localhost:%d", uiPort)
}

func originOK(r *http.Request) bool {
	orig := r.Header.Get("Origin")
	if orig == "" {
		return true
	}
	return orig == fmt.Sprintf("http://127.0.0.1:%d", uiPort) || orig == fmt.Sprintf("http://localhost:%d", uiPort)
}

func (a *App) tokenOK(r *http.Request) bool {
	tok := r.Header.Get("X-Token")
	return a.token != "" && subtle.ConstantTimeCompare([]byte(tok), []byte(a.token)) == 1
}

// controlTokenOK is deliberately separate from tokenOK: control.token is a file on disk so the installer
// and a second launch can close/show/import. Whoever can read that file must not gain the API token too.
func (a *App) controlTokenOK(r *http.Request) bool {
	tok := r.Header.Get("X-Token")
	return a.controlToken != "" && subtle.ConstantTimeCompare([]byte(tok), []byte(a.controlToken)) == 1
}

func controlTokenPath() string { return filepath.Join(dataDir, "control.token") }

func isHexToken(s string) bool {
	if len(s) < 16 || len(s) > 128 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func (a *App) writeControlToken() {
	if a.controlToken != "" {
		_ = writeFileAtomic(controlTokenPath(), []byte(a.controlToken))
	}
}

func readControlToken() string {
	b, err := os.ReadFile(controlTokenPath())
	if err != nil {
		return ""
	}
	s := strings.TrimSpace(string(b))
	if !isHexToken(s) {
		return ""
	}
	return s
}

func validSettingURL(raw string, httpsOnly bool) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || strings.ContainsAny(raw, "\x00\r\n") {
		return false
	}
	if httpsOnly {
		return u.Scheme == "https"
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

// guard blocks other web pages from driving the local API (DNS rebinding / CSRF).
func (a *App) guard(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !hostOK(r) || !originOK(r) || !a.tokenOK(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		h(w, r)
	}
}

func (a *App) guardPost(h http.HandlerFunc) http.HandlerFunc {
	return a.guard(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h(w, r)
	})
}

func (a *App) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" || !hostOK(r) {
		http.NotFound(w, r)
		return
	}
	// Other programs and other Windows accounts on this PC can reach 127.0.0.1 too, so the page (which holds the API
	// token) is only served to the app.s own window: it opened /_open with the per-run gate and got a cookie.
	w.Header().Set("Cache-Control", "no-store")
	if c, err := r.Cookie("g"); err != nil || subtle.ConstantTimeCompare([]byte(c.Value), []byte(a.gate)) != 1 {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(lockedPage))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(strings.NewReplacer("__TOKEN__", a.token, "__THEME__", a.themeAttr(), "__LANG__", a.langAttr()).Replace(indexHTML)))
}

func (a *App) reply(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(a.stateView())
}

func fail(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusBadRequest)
}

func (a *App) handleState(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	a.lastHB = time.Now()
	a.mu.Unlock()
	a.reply(w)
}

func (a *App) handleConnect(w http.ResponseWriter, r *http.Request) {
	if err := a.startConnect(); err != nil {
		fail(w, err)
		return
	}
	a.reply(w)
}

func (a *App) handleDisconnect(w http.ResponseWriter, r *http.Request) {
	a.stopConnect()
	a.reply(w)
}

func (a *App) handleTest(w http.ResponseWriter, r *http.Request) {
	go a.testAll(true)
	time.Sleep(60 * time.Millisecond)
	a.reply(w)
}

func (a *App) handleCheck(w http.ResponseWriter, r *http.Request) {
	go a.runChecks()
	time.Sleep(60 * time.Millisecond)
	a.reply(w)
}

func (a *App) handleSelect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req)
	if err := a.selectNode(req.ID); err != nil {
		fail(w, err)
		return
	}
	a.reply(w)
}

func (a *App) handleSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Bypass      *bool   `json:"bypass"`
		SysProxy    *bool   `json:"sysProxy"`
		TestURL     *string `json:"testUrl"`
		Mirror      *string `json:"mirror"`
		AutoStart   *bool   `json:"autoStart"`
		AutoConnect *bool   `json:"autoConnect"`
		AutoUpdate  *bool   `json:"autoUpdate"`
		LAN         *bool   `json:"lan"`
		DirectList  *string `json:"directList"`
		ProxyList   *string `json:"proxyList"`
		CheckSecs   *int    `json:"checkSecs"`
		ClashAPI    *bool   `json:"clashApi"`
		Welcomed    *bool   `json:"welcomed"`
		SeenVersion *bool   `json:"seenVersion"`
		Lang        *string `json:"lang"`
		Terms       *string `json:"terms"`
		SelfUpdate  *bool   `json:"selfUpdate"`
		Theme       *string `json:"theme"`
		NoAnim      *bool   `json:"noAnim"`
		LinkAll     *bool   `json:"linkAll"`
		Tor         *bool   `json:"tor"`
		Block       *bool   `json:"block"`
	}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req)

	if req.TestURL != nil {
		u := strings.TrimSpace(*req.TestURL)
		if u != "" && !validSettingURL(u, false) {
			fail(w, errors.New("test URL must start with http:// or https://"))
			return
		}
	}
	if req.Mirror != nil {
		m := strings.TrimSpace(*req.Mirror)
		if m != "" && !validSettingURL(m, true) {
			fail(w, errors.New("mirror prefix must start with https://"))
			return
		}
	}

	a.mu.Lock()
	restart, sysChanged, autoStartChanged := false, false, false
	if req.Bypass != nil && *req.Bypass != a.set.Bypass {
		a.set.Bypass, restart = *req.Bypass, true
	}
	if req.LAN != nil && *req.LAN != a.set.LAN {
		a.set.LAN, restart = *req.LAN, true
	}
	if req.CheckSecs != nil && *req.CheckSecs >= 15 && *req.CheckSecs <= 3600 && *req.CheckSecs != a.set.CheckSecs {
		a.set.CheckSecs, restart = *req.CheckSecs, true
	}
	if req.TestURL != nil {
		u := strings.TrimSpace(*req.TestURL)
		if u == "" {
			u = defaultTestURL
		}
		if u != a.set.TestURL {
			a.set.TestURL, restart = u, true
		}
	}
	if req.DirectList != nil && strings.TrimSpace(*req.DirectList) != strings.TrimSpace(a.set.DirectList) {
		a.set.DirectList, restart = strings.TrimSpace(*req.DirectList), true
	}
	if req.ProxyList != nil && strings.TrimSpace(*req.ProxyList) != strings.TrimSpace(a.set.ProxyList) {
		a.set.ProxyList, restart = strings.TrimSpace(*req.ProxyList), true
	}
	if req.ClashAPI != nil && *req.ClashAPI != a.set.ClashAPI {
		a.set.ClashAPI, restart = *req.ClashAPI, true
	}
	if req.Tor != nil && *req.Tor != a.set.Tor {
		a.set.Tor, restart = *req.Tor, true
	}
	if req.SysProxy != nil && *req.SysProxy != a.set.SysProxy {
		a.set.SysProxy, sysChanged = *req.SysProxy, true
	}
	if req.AutoStart != nil && *req.AutoStart != a.set.AutoStart {
		a.set.AutoStart, autoStartChanged = *req.AutoStart, true
	}
	if req.Block != nil {
		a.set.Block = *req.Block
	}
	if req.AutoConnect != nil {
		a.set.AutoConnect = *req.AutoConnect
	}
	if req.AutoUpdate != nil {
		a.set.AutoUpdate = *req.AutoUpdate
	}
	if req.Theme != nil && (*req.Theme == "pixel" || *req.Theme == "apple" || *req.Theme == "void") {
		if a.set.Theme != *req.Theme {
			a.set.Theme = *req.Theme
			if themeHook != nil {
				defer themeHook()
			}
		}
	}
	if req.LinkAll != nil {
		a.set.LinkAll = *req.LinkAll
		go registerProtocols(*req.LinkAll)
	}
	if req.NoAnim != nil {
		a.set.NoAnim = *req.NoAnim
	}
	if req.SelfUpdate != nil {
		a.set.SelfUpdate = *req.SelfUpdate
	}
	if req.Terms != nil && *req.Terms == "1" {
		a.set.Terms = "1"
	}
	if req.Lang != nil && (*req.Lang == "auto" || *req.Lang == "en" || *req.Lang == "zh" || *req.Lang == "ru") {
		a.set.Lang = *req.Lang
	}
	if req.SeenVersion != nil && *req.SeenVersion {
		a.set.LastVer = version
	}
	if req.Welcomed != nil {
		a.set.Welcomed = *req.Welcomed
		if *req.Welcomed {
			a.set.LastVer = version // a brand-new install needs no "what's new"
		}
	}
	if req.Mirror != nil {
		a.set.Mirror = strings.TrimSpace(*req.Mirror)
	}
	a.saveLocked()
	running, sysOn, mixed, autoOn := a.running, a.set.SysProxy, a.mixed, a.set.AutoStart
	a.mu.Unlock()

	if autoStartChanged {
		if err := setAutostart(autoOn); err != nil {
			a.setErr(err)
		}
	}
	if running && sysChanged {
		applySysProxy(sysOn, fmt.Sprintf("127.0.0.1:%d", mixed))
	}
	if running && restart {
		if err := a.begin("reconnecting"); err == nil {
			go func() {
				defer a.end()
				if err := a.reconnectOrRecover(); err != nil && !errors.Is(err, errCancelled) {
					a.setErr(err)
				}
			}()
		}
	}
	a.reply(w)
}

func (a *App) handleCoreInstall(w http.ResponseWriter, r *http.Request) {
	if err := a.installCoreAsync(); err != nil {
		fail(w, err)
		return
	}
	a.reply(w)
}

func (a *App) handleCoreFolder(w http.ResponseWriter, r *http.Request) {
	openFolder(coreDir())
	a.reply(w)
}

func (a *App) handleQuit(w http.ResponseWriter, r *http.Request) {
	a.reply(w)
	go func() {
		time.Sleep(150 * time.Millisecond)
		a.quit()
	}()
}

// handleShow lets a second launch bring the first window to the front. It only shows a window,
// and the custom header stops other web pages from poking it.
// handleQuitExt lets the uninstaller/installer close a running copy cleanly (proxy settings restored, tray icon removed).
func (a *App) handleQuitExt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !hostOK(r) || !originOK(r) || r.Header.Get("X-Sharkoxy") == "" || !a.controlTokenOK(r) {
		http.NotFound(w, r)
		return
	}
	_, _ = w.Write([]byte("ok"))
	go func() { time.Sleep(200 * time.Millisecond); a.quit() }()
}

func (a *App) handleShow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !hostOK(r) || !originOK(r) || r.Header.Get("X-Sharkoxy") == "" || !a.controlTokenOK(r) || showHook == nil {
		http.NotFound(w, r)
		return
	}
	showHook()
	_, _ = w.Write([]byte("ok"))
}

// themeAttr is the theme the page should open with (no flash of the wrong look). Not chosen yet = Clean & Soft.
func (a *App) langAttr() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch a.set.Lang {
	case "en", "zh", "ru":
		return a.set.Lang
	}
	return "auto"
}

func (a *App) themeAttr() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch a.set.Theme {
	case "pixel":
		return "pixel"
	case "void":
		return `apple" data-tone="void` // Midnight = Clean & Soft layout with its own colours
	}
	return "apple"
}

// handleOpen trades the per-run gate (only in the URL the app itself opens) for a session cookie, then shows the page.
func (a *App) handleOpen(w http.ResponseWriter, r *http.Request) {
	if !hostOK(r) || subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("g")), []byte(a.gate)) != 1 {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(lockedPage))
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "g", Value: a.gate, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, "/", http.StatusFound)
}

// openURL is the address the app's own window opens: it carries the gate.
func (a *App) openURL() string { return fmt.Sprintf("http://127.0.0.1:%d/_open?g=%s", uiPort, a.gate) }

// gateOrRandom: Android's host app sets the gate cookie itself and passes the value in SHARKOXY_GATE.
func gateOrRandom() string {
	if g := os.Getenv("SHARKOXY_GATE"); g != "" {
		return g
	}
	return randHex(16)
}

const lockedPage = `<!doctype html><meta charset="utf-8"><title>Sharkoxy</title>` +
	`<body style="font:15px system-ui,sans-serif;margin:3em;color:#222">` +
	`<p>Sharkoxy is running. Open it from its icon in the taskbar tray.</p>` +
	`<p>Sharkoxy 正在运行。请从任务栏托盘图标打开。</p>` +
	`<p>Sharkoxy работает. Откройте его через значок в области уведомлений.</p>`
