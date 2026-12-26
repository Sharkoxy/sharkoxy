package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

func itoa(i int) string { return strconv.Itoa(i) }

type Settings struct {
	Profiles    []Profile `json:"profiles"`
	SubInput    string    `json:"subInput,omitempty"` // pre-1.5 single subscription, migrated into Profiles
	Links       []string  `json:"links,omitempty"`
	Updated     string    `json:"updated,omitempty"`
	Bypass      bool      `json:"bypass"` // true = smart routing (mainland sites go direct)
	SysProxy    bool      `json:"sysProxy"`
	TestURL     string    `json:"testUrl"`
	Mirror      string    `json:"mirror"`
	AutoStart   bool      `json:"autoStart"`
	AutoConnect bool      `json:"autoConnect"`
	AutoUpdate  bool      `json:"autoUpdate"`
	LAN         bool      `json:"lan"`
	DirectList  string    `json:"directList"`
	ProxyList   string    `json:"proxyList"`
	CheckSecs   int       `json:"checkSecs"` // how often the fastest server is re-checked
	ClashAPI    bool      `json:"clashApi"`  // expose a Clash-compatible controller for dashboards
	APISecret   string    `json:"apiSecret"`
	LastVer     string    `json:"lastVer"`    // version whose "what's new" popup was last shown
	Welcomed    bool      `json:"welcomed"`   // first-run thank-you popup already shown
	Theme       string    `json:"theme"`      // "", "pixel", "apple" or "void" ("" = not chosen yet = apple)
	NoAnim      bool      `json:"noAnim"`     // turn off the connecting animation popup
	Lang        string    `json:"lang"`       // "", "auto", "en", "zh", "ru"
	Terms       string    `json:"terms"`      // version of the terms the user agreed to ("" = not yet)
	LinkAll     bool      `json:"linkAll"`    // also open clash:// and sing-box:// links
	SelfUpdate  bool      `json:"selfUpdate"` // download signed app updates
	Block       bool      `json:"block"`      // while reconnecting keep the system proxy on, so nothing goes out unprotected
	Pin         string    `json:"pin"`        // Key of the server the user chose by hand ("" = automatic)
	Tor         bool      `json:"tor"`        // Tor mode: traffic goes through Tor, Tor through the server (tor.go)
	V           int       `json:"v"`          // settings version, for upgrades
}

func defaultSettings() Settings {
	return Settings{Bypass: true, SysProxy: true, AutoUpdate: true, SelfUpdate: true, AutoConnect: true, CheckSecs: 60,
		TestURL: defaultTestURL, ClashAPI: true, V: 4}
}

func loadSettings() Settings {
	s := defaultSettings()
	if b := readSettings(); b != nil {
		s.V = 0 // an existing file without a version is from an older release
		_ = json.Unmarshal(b, &s)
	}
	if s.TestURL == "" {
		s.TestURL = defaultTestURL
	}
	if s.V < 2 { // upgrade: always connect on start, check every minute
		s.AutoConnect, s.V = true, 2
	}
	if s.V < 3 { // v1.3: plain-HTTP latency probe (one round trip less than HTTPS)
		if s.TestURL == oldTestURL {
			s.TestURL = defaultTestURL
		}
		s.V = 3
	}
	migrateProfiles(&s)
	if s.CheckSecs < 15 {
		s.CheckSecs = 60
	}
	if s.V < 4 { // v1.10: the dashboard switch is real now; it starts on, as before
		s.ClashAPI, s.V = true, 4
	}
	if len(s.APISecret) < 32 { // 128-bit secret (older releases used 48 bits)
		s.APISecret = randHex(16)
	}
	return s
}

type checkResult struct {
	Name string `json:"name"`
	MS   int    `json:"ms"` // -1 = unreachable
}

type App struct {
	mu      sync.Mutex
	set     Settings
	nodes   []Node
	delays  map[string]int // id -> ms; -1 = failed/unreachable; missing = not tested yet
	inCfg   map[string]bool
	cmd     *exec.Cmd
	running bool
	busy    string
	testing bool
	err     string
	restart int

	mixed, apiPort int
	probePort      int        // local port routed through the speed-test selector
	sf             statsFile  // smoothed per-server figures, kept in nodestats.json
	hyst           hysteresis // state of the switching rule
	secret         string
	active         string
	pinned         bool
	userPin        string // node the user picked by hand ("" = automatic)
	liveMS         int    // last real request through the proxy
	hist           []histPt
	evSeq          int
	events         []evt
	delayErrs      []string
	swSeq          int
	swInfo         *switchView
	proxyFixAt     time.Time
	importReq      *pendingImport
	lastRefresh    time.Time
	lastSwitch     time.Time
	startedAt      time.Time
	netDown        bool
	proxyFixes     int
	switchMu       sync.Mutex
	coreVer        string

	up, down      int64
	cancelTraffic context.CancelFunc
	sessUp        int64     // bytes since the user connected (reconnects in between count on)
	sessDown      int64     //
	sessSince     time.Time // when that was
	exitIP        exitView  // how websites see us, from the last check
	blocked       bool      // not connected, but the system proxy was left on so nothing goes out unprotected
	connGen       int       // counts connect attempts and cancels: an older retry loop stops itself

	wake chan struct{} // wakeLoop -> fastestLoop: the PC just woke up

	checks   []checkResult
	checking bool

	geoCache map[string]*Geo
	geoTried map[string]bool

	dl struct {
		active      bool
		done, total int64
		err         string
	}

	upd updateState

	token        string
	controlToken string // separate key for /_quit, /_show and /_import; a program that reads it cannot drive the API
	gate         string // per-run key: only the app.s own window gets it, and with it the page that holds the token
	lastHB time.Time
}

func newApp() *App {
	a := &App{
		set: loadSettings(), delays: map[string]int{}, inCfg: map[string]bool{},
		token: tokenOrRandom(), geoCache: loadGeoCache(), geoTried: map[string]bool{}, wake: make(chan struct{}, 1),
		sf:   loadStats(),
		gate: gateOrRandom(),
	}
	// On Android the host app already knows SHARKOXY_TOKEN, so it is also the control key. On Windows the
	// control key is a different random value, written to control.token for the installer and a second launch.
	if isAndroid {
		a.controlToken = a.token
	} else {
		a.controlToken = randHex(16)
	}
	a.nodes = nodesFromProfiles(a.set.Profiles)
	if p := corePath(); p != "" {
		a.coreVer = coreVersion(p)
	}
	return a
}

func settingsPath() string { return filepath.Join(dataDir, "settings.json") }

// readSettings returns settings.json, or the copy of the last good one when a crash or power cut damaged it.
// The damaged file is kept as settings.broken.json. nil = a new install.
func readSettings() []byte {
	b, err := os.ReadFile(settingsPath())
	if err == nil && json.Valid(b) {
		return b
	}
	if bak, berr := os.ReadFile(settingsPath() + ".bak"); berr == nil && json.Valid(bak) {
		log.Println("settings.json is missing or damaged, using the last good copy")
		_ = os.Rename(settingsPath(), filepath.Join(dataDir, "settings.broken.json"))
		return bak
	}
	return nil
}

// writeFileAtomic writes to a temp file on disk first and then swaps it in, so a power cut leaves either the
// old file or the new one, never half of one.
func writeFileAtomic(path string, b []byte) error {
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// saveLocked writes the settings (they hold the user's servers) and keeps the previous good file beside them.
func (a *App) saveLocked() {
	b, _ := json.MarshalIndent(a.set, "", "  ")
	if old, err := os.ReadFile(settingsPath()); err == nil && json.Valid(old) {
		if bytes.Equal(old, b) {
			return
		}
		_ = writeFileAtomic(settingsPath()+".bak", old)
	}
	if err := writeFileAtomic(settingsPath(), b); err != nil {
		log.Println("saving settings:", err)
	}
}

func (a *App) setErr(err error) {
	a.mu.Lock()
	if err != nil {
		a.err = err.Error()
		log.Println("error:", err)
		a.noteLocked("error", "Something went wrong", a.err)
	}
	a.mu.Unlock()
}

func (a *App) begin(op string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.busy != "" {
		return errors.New("still " + a.busy + ", one moment")
	}
	a.busy = op
	a.err = ""
	return nil
}

func (a *App) end() {
	a.mu.Lock()
	a.busy = ""
	a.mu.Unlock()
}

// ---- system proxy bookkeeping ----------------------------------------------

func proxyMarker() string { return filepath.Join(dataDir, "sysproxy.on") }

// applySysProxy points Windows at us, or takes that back. Off only touches a proxy that we switched on and that
// still points at us: another proxy program (or another copy of Sharkoxy) must not lose its own setting.
func applySysProxy(on bool, addr string) {
	if !on {
		ours, err := os.ReadFile(proxyMarker())
		if err != nil {
			return
		}
		if len(ours) > 0 && !sysProxyIs(string(ours)) {
			_ = os.Remove(proxyMarker())
			return
		}
	}
	if err := setSystemProxy(on, addr); err != nil {
		log.Println("system proxy:", err)
		return
	}
	if on {
		_ = os.WriteFile(proxyMarker(), []byte(addr), 0o600)
	} else {
		_ = os.Remove(proxyMarker())
	}
}

// cleanupStaleProxy undoes a system proxy left behind by a crash.
func cleanupStaleProxy() {
	if _, err := os.Stat(proxyMarker()); err == nil {
		applySysProxy(false, "")
	}
}

// ---- core control ------------------------------------------------------------

func (a *App) apiCall(method, path string, body any, timeout time.Duration, out any) error {
	a.mu.Lock()
	port, secret := a.apiPort, a.secret
	a.mu.Unlock()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, fmt.Sprintf("http://127.0.0.1:%d%s", port, path), rd)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+secret)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	c := &http.Client{Timeout: timeout, Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true}}
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("core answered %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

func tailFile(path string, n int) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

func (a *App) startCore(exe, cfgPath string) error {
	logPath := filepath.Join(dataDir, "core.log")
	logf, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "run", "-c", cfgPath, "-D", dataDir)
	cmd.Dir = dataDir
	cmd.Stdout, cmd.Stderr = logf, logf
	hideWindow(cmd)
	if err := cmd.Start(); err != nil {
		logf.Close()
		return err
	}
	exited := make(chan struct{})
	a.mu.Lock()
	a.cmd = cmd
	a.mu.Unlock()
	go func() {
		_ = cmd.Wait()
		logf.Close()
		close(exited)
		a.onCoreExit(cmd)
	}()

	deadline := time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-exited:
			msg := tailFile(logPath, 4)
			if msg == "" {
				msg = "the core exited right after starting"
			}
			return errors.New("core failed to start: " + msg)
		default:
		}
		if err := a.apiCall("GET", "/version", nil, 1500*time.Millisecond, nil); err == nil {
			return nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	a.killCore()
	return errors.New("core did not become ready in time")
}

func (a *App) killCore() {
	a.mu.Lock()
	cmd := a.cmd
	a.cmd = nil
	a.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

// onCoreExit recovers when the core dies on its own (see recoverCore in stable.go).
func (a *App) onCoreExit(cmd *exec.Cmd) {
	a.mu.Lock()
	unexpected := a.cmd == cmd
	was := false
	if unexpected {
		a.cmd = nil
		was = a.running
		if was {
			a.running = false
			if a.cancelTraffic != nil {
				a.cancelTraffic()
			}
		}
	}
	a.mu.Unlock()
	if !unexpected {
		return
	}
	a.mu.Lock()
	keep := was && a.set.Block
	a.blocked = keep
	a.mu.Unlock()
	if !keep {
		applySysProxy(false, "") // never leave apps pointed at a dead proxy
	}
	if was {
		a.note("warn", "The engine stopped", "Sharkoxy is starting it again")
		go a.recoverCore()
	}
}

func (a *App) connect() error {
	exe := corePath()
	if exe == "" {
		return errors.New("the proxy core isn't installed yet")
	}
	a.mu.Lock()
	nodes := append([]Node(nil), a.nodes...)
	set := a.set
	ver := a.coreVer
	a.mu.Unlock()
	if len(nodes) == 0 {
		return errors.New("add a subscription first")
	}
	if ver == "" {
		ver = coreVersion(exe)
		a.mu.Lock()
		a.coreVer = ver
		a.mu.Unlock()
	}

	// Every server goes into the engine: a server that misses one quick dial is not dead for the whole session
	// (audit item 6), and skipping the dial saves up to 2.5 s.
	mixed, err := freePortPrefer(7890) // the usual Clash port: stable across restarts
	if err != nil {
		return err
	}
	probe, err := freePort()
	if err != nil {
		return err
	}
	api, err := freePort()
	if set.ClashAPI {
		api, err = freePortPrefer(9090) // the port Clash dashboards expect
	}
	if err != nil {
		return err
	}
	secret := randHex(16)
	if set.ClashAPI {
		secret = set.APISecret
	}
	var tp torPorts
	if set.Tor {
		if tp.Socks, err = freePort(); err == nil {
			tp.Up, err = freePort()
		}
		if err != nil {
			return err
		}
	}
	cfg, err := buildConfig(nodes, set, mixed, api, probe, secret, ver, tp)
	if err != nil {
		return err
	}
	cfgPath := filepath.Join(dataDir, "config.json")
	if err := os.WriteFile(cfgPath, cfg, 0o600); err != nil {
		return err
	}
	inCfg := map[string]bool{}
	for _, n := range nodes {
		inCfg[n.ID] = true
	}
	delays := map[string]int{}
	a.mu.Lock()
	a.mixed, a.apiPort, a.probePort, a.secret = mixed, api, probe, secret
	a.hyst = hysteresis{}
	a.delays, a.inCfg = delays, inCfg
	a.active, a.pinned, a.liveMS = "", false, 0
	a.userPin = a.idOfKeyLocked(a.set.Pin) // by key: the choice survives a restart and a subscription update
	a.up, a.down = 0, 0
	a.checks = nil
	a.mu.Unlock()

	if err := a.startCore(exe, cfgPath); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	a.running = true
	a.startedAt = time.Now()
	a.cancelTraffic = cancel
	pin := a.userPin
	a.mu.Unlock()
	go func() { // the speed feed re-attaches by itself if it ever drops
		for ctx.Err() == nil {
			a.streamTraffic(ctx, api, secret)
			select {
			case <-ctx.Done():
			case <-time.After(3 * time.Second):
			}
		}
	}()
	if pin != "" {
		_ = a.apiCall("PUT", "/proxies/proxy", map[string]string{"name": pin}, 5*time.Second, nil)
	}
	// Pick a working server and prove it carries traffic BEFORE the system proxy points at us. Fast path:
	// the server that worked last time (see initialSelect).
	if err := a.initialSelect(); err != nil {
		return err
	}
	// Tor mode: Tor must be fully up before anything is pointed at us (fail closed: never without Tor)
	if tp.Socks > 0 {
		if err := a.startTor(tp); err != nil {
			return fmt.Errorf("Tor mode: %v. The proxy was not switched on, so nothing went out without Tor", err)
		}
	}
	if a.cancelled() {
		return errCancelled
	}
	if set.SysProxy {
		applySysProxy(true, fmt.Sprintf("127.0.0.1:%d", mixed))
	}
	a.mu.Lock()
	a.blocked = false
	if a.sessSince.IsZero() {
		a.sessSince = time.Now()
	}
	a.mu.Unlock()
	go a.refine() // full test and speed tests in the background, without moving traffic
	go a.resolveGeo()
	a.mu.Lock()
	a.noteLocked("ok", "Connected", a.nameOf(a.active))
	a.mu.Unlock()
	return nil
}

// errCancelled: the user pressed the button again while it was connecting. Not a failure, never shown.
var errCancelled = errors.New("cancelled")

// cancelled reports whether the user asked to stop (restart 99 = "never restart by yourself").
func (a *App) cancelled() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.restart == 99
}

// startConnect is every "Connect" the user asks for (window, tray, picking a server while offline).
func (a *App) startConnect() error {
	if err := a.begin("connecting"); err != nil {
		return err
	}
	a.mu.Lock()
	a.restart = 0
	a.sessUp, a.sessDown, a.sessSince = 0, 0, time.Time{}
	a.connGen++
	gen := a.connGen
	a.mu.Unlock()
	go a.connectLoop(gen, true)
	return nil
}

// stopConnect is every "Disconnect" the user asks for: nothing may connect by itself afterwards.
func (a *App) stopConnect() {
	a.mu.Lock()
	a.restart = 99
	a.connGen++
	a.sessSince = time.Time{}
	a.mu.Unlock()
	a.disconnect()
}

// connectLoop connects, trying again for about 5 minutes. A connect the user asked for only repeats while the
// PC itself has no internet; any other failure is shown at once. At login (asked = false) the network may
// not be up yet, so every failure repeats. The first attempt of an asked connect already holds "busy".
func (a *App) connectLoop(gen int, asked bool) {
	for i := 0; ; i++ {
		if (i > 0 || !asked) && a.begin("connecting") != nil {
			return
		}
		err := a.connect()
		if err != nil {
			a.disconnect()
		}
		a.end()
		a.mu.Lock()
		stale, down := a.connGen != gen || a.restart == 99, a.netDown
		if err != nil && !stale {
			a.err = err.Error()
		}
		a.mu.Unlock()
		switch {
		case err == nil || stale:
			return
		case i >= 29 || asked && !down:
			a.setErr(err)
			return
		}
		time.Sleep(10 * time.Second)
		a.mu.Lock()
		stale = a.connGen != gen
		a.mu.Unlock()
		if stale {
			return
		}
	}
}

func (a *App) disconnect() { a.stop(false) }

// stop ends the engine. keepProxy leaves the system proxy pointed at the closed port ("Block traffic while
// reconnecting"): programs then fail instead of quietly going out without protection.
func (a *App) stop(keepProxy bool) {
	a.mu.Lock()
	if a.running && !keepProxy {
		a.noteLocked("info", "Disconnected", "")
	}
	a.blocked = keepProxy
	a.running = false
	a.testing = false
	a.active, a.pinned, a.liveMS = "", false, 0
	a.up, a.down = 0, 0
	if a.cancelTraffic != nil {
		a.cancelTraffic()
		a.cancelTraffic = nil
	}
	a.mu.Unlock()
	if !keepProxy {
		applySysProxy(false, "")
	}
	stopTor()
	a.killCore()
}

// streamTraffic follows the core's live speed feed.
func (a *App) streamTraffic(ctx context.Context, port int, secret string) {
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("http://127.0.0.1:%d/traffic", port), nil)
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+secret)
	resp, err := (&http.Client{Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true}}).Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		var t struct {
			Up   int64 `json:"up"`
			Down int64 `json:"down"`
		}
		if json.Unmarshal(sc.Bytes(), &t) == nil {
			a.mu.Lock()
			a.up, a.down = t.Up, t.Down
			a.sessUp, a.sessDown = a.sessUp+t.Up, a.sessDown+t.Down // one line a second
			a.hist = append(a.hist, histPt{t.Down, t.Up, a.liveMS})
			if len(a.hist) > 90 {
				a.hist = a.hist[len(a.hist)-90:]
			}
			a.mu.Unlock()
		}
	}
}

type proxiesResp struct {
	Proxies map[string]struct {
		Now     string `json:"now"`
		History []struct {
			Delay int `json:"delay"`
		} `json:"history"`
	} `json:"proxies"`
}

// refresh reads which node the core is currently routing through.
func (a *App) refresh() {
	var pr proxiesResp
	if err := a.apiCall("GET", "/proxies", nil, 3*time.Second, &pr); err != nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.running {
		return
	}
	if sel, ok := pr.Proxies["proxy"]; ok && a.active != "" { // "" = still choosing: the selector shows its default
		a.active = sel.Now
	}
	a.pinned = a.userPin != ""
	a.lastRefresh = time.Now()
}

func (a *App) selectNode(id string) error {
	if id == "" || id == "auto" {
		a.mu.Lock()
		a.userPin, a.set.Pin = "", ""
		a.pinned = false
		a.saveLocked()
		running := a.running
		a.mu.Unlock()
		if !running {
			return nil
		}
		a.pickBest()
		go a.testAll(false)
		a.refresh()
		return nil
	}
	a.mu.Lock()
	key, running := "", a.running
	for _, n := range a.nodes {
		if n.ID == id {
			key = n.Key
		}
	}
	a.mu.Unlock()
	if key == "" {
		return errors.New("that server is no longer in the list")
	}
	if running {
		if err := a.apiCall("PUT", "/proxies/proxy", map[string]string{"name": id}, 5*time.Second, nil); err != nil {
			return err
		}
	}
	a.mu.Lock()
	a.userPin, a.set.Pin = id, key
	a.exitIP = exitView{}
	a.saveLocked()
	a.mu.Unlock()
	if !running {
		return a.startConnect() // picking a server while offline means "connect to this one"
	}
	a.refresh()
	go a.lookupExit()
	return nil
}

// reconnect restarts the core with the current nodes/settings.
func (a *App) reconnect() error {
	a.mu.Lock()
	was := a.running
	a.mu.Unlock()
	if !was {
		return nil
	}
	a.mu.Lock()
	keep := a.set.Block
	a.mu.Unlock()
	a.stop(keep)
	return a.connect()
}

// reconnectOrRecover is for changes nobody may be watching (a subscription update at night): when the new
// configuration does not come up at once, the recovery loop keeps trying instead of leaving the PC offline.
func (a *App) reconnectOrRecover() error {
	err := a.reconnect()
	if errors.Is(err, errCancelled) {
		a.disconnect()
	} else if err != nil {
		a.mu.Lock()
		keep := a.set.Block && len(a.nodes) > 0
		a.mu.Unlock()
		a.stop(keep)
		go a.recoverCore()
	}
	return err
}

// ---- stability watchdog --------------------------------------------------------

func proxyClient(port int, timeout time.Duration) *http.Client {
	pu, _ := url.Parse("http://127.0.0.1:" + itoa(port))
	return &http.Client{
		Timeout:       timeout,
		Transport:     &http.Transport{Proxy: http.ProxyURL(pu), DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// ---- connectivity check (useful for "is X reachable right now?") ----------------

var checkTargets = []struct {
	name, url string
	direct    bool
}{
	{"Google", "https://www.google.com/generate_204", false},
	{"YouTube", "https://www.youtube.com/generate_204", false},
	{"GitHub", "https://github.com", false},
	{"ChatGPT", "https://chatgpt.com", false},
	{"Telegram", "https://telegram.org", false},
	{"Baidu", "https://www.baidu.com", true},
}

func (a *App) runChecks() {
	a.mu.Lock()
	if a.checking || !a.running {
		a.mu.Unlock()
		return
	}
	a.checking = true
	port := a.mixed
	a.mu.Unlock()

	res := make([]checkResult, len(checkTargets))
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); a.lookupExit() }()
	for i, t := range checkTargets {
		wg.Add(1)
		go func(i int, name, u string, direct bool) {
			defer wg.Done()
			var c *http.Client
			if direct {
				c = &http.Client{Timeout: 8 * time.Second, Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true},
					CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
			} else {
				c = proxyClient(port, 8*time.Second)
			}
			start := time.Now()
			resp, err := c.Get(u)
			ms := int(time.Since(start).Milliseconds())
			if err != nil {
				ms = -1
			} else {
				resp.Body.Close()
				if ms < 1 {
					ms = 1
				}
			}
			res[i] = checkResult{Name: name, MS: ms}
		}(i, t.name, t.url, t.direct)
	}
	wg.Wait()
	a.mu.Lock()
	a.checks = res
	a.checking = false
	a.mu.Unlock()
}

// ---- subscriptions ---------------------------------------------------------------

func sameLinks(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// ---- core download ------------------------------------------------------------------

func (a *App) installCoreAsync() error {
	a.mu.Lock()
	if a.dl.active {
		a.mu.Unlock()
		return errors.New("already downloading")
	}
	a.dl.active, a.dl.done, a.dl.total, a.dl.err = true, 0, 0, ""
	mirror := a.set.Mirror
	a.mu.Unlock()
	go func() {
		err := installCore(mirror, func(done, total int64) {
			a.mu.Lock()
			a.dl.done, a.dl.total = done, total
			a.mu.Unlock()
		})
		a.mu.Lock()
		a.dl.active = false
		if err != nil {
			a.dl.err = err.Error()
		} else if p := corePath(); p != "" {
			a.mu.Unlock()
			v := coreVersion(p)
			a.mu.Lock()
			a.coreVer = v
		}
		a.mu.Unlock()
	}()
	return nil
}

// quitHook removes the tray icon (set by the native shell) so no ghost icon is left behind.
var quitHook func()

// themeHook recolours the native window frame when the theme changes (set by the native shell).
var themeHook func()

func (a *App) quit() {
	a.disconnect()
	_ = os.Remove(controlTokenPath())
	if quitHook != nil {
		quitHook()
	}
	os.Exit(0)
}

// ---- state for the UI ------------------------------------------------------------------

type nodeView struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Type   string  `json:"type"`
	Server string  `json:"server"`
	Delay  int     `json:"delay"` // 0 = not tested, -1 = failed
	HasGeo bool    `json:"hasGeo"`
	Lat    float64 `json:"lat"`
	Lon    float64 `json:"lon"`
	Place  string  `json:"place"`
	Src    string  `json:"src"`
	// Smoothed figures behind the choice (0 = not measured yet). Additive: the old UI ignores them.
	Mbps   float64 `json:"mbps,omitempty"`
	Jitter int     `json:"jitter,omitempty"`
	Loss   int     `json:"loss,omitempty"` // percent
}

type histPt struct {
	D int64 `json:"d"`
	U int64 `json:"u"`
	P int   `json:"p"`
}

// exitView is how websites see us: the address and country the traffic comes out at.
type exitView struct {
	IP  string `json:"ip"`
	Loc string `json:"loc"` // two-letter country code
}

// lookupExit asks Cloudflare, through the proxy, which address the request came from (the speed tests already
// use Cloudflare, so no new party learns anything). Shown on Home only, never logged.
func (a *App) lookupExit() {
	a.mu.Lock()
	port, was := a.mixed, a.active
	a.mu.Unlock()
	var v exitView
	resp, err := proxyClient(port, 8*time.Second).Get("https://www.cloudflare.com/cdn-cgi/trace")
	if err == nil {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		v = parseTrace(string(b))
	}
	a.mu.Lock()
	if a.active == was { // a switch in between: the answer is about the old server
		a.exitIP = v
	}
	a.mu.Unlock()
}

func parseTrace(s string) (v exitView) {
	for _, l := range strings.Split(s, "\n") {
		k, val, _ := strings.Cut(strings.TrimSpace(l), "=")
		switch {
		case k == "ip" && net.ParseIP(val) != nil:
			v.IP = val
		case k == "loc" && len(val) == 2:
			v.Loc = val
		}
	}
	return v
}

type importView struct {
	URL  string `json:"url"`
	Name string `json:"name"`
}

type stateView struct {
	Android bool        `json:"android,omitempty"`
	Events  []evt       `json:"events"`
	EvSeq   int         `json:"evSeq"`
	Hist    []histPt    `json:"hist"`
	Switch  *switchView `json:"switch,omitempty"`
	Import  *importView `json:"import,omitempty"`
	Version string      `json:"version"`
	Core    struct {
		Installed   bool   `json:"installed"`
		Version     string `json:"version"`
		Dir         string `json:"dir"`
		Downloading bool   `json:"downloading"`
		Done        int64  `json:"done"`
		Total       int64  `json:"total"`
		Error       string `json:"error"`
	} `json:"core"`
	Connected bool          `json:"connected"`
	Busy      string        `json:"busy"`
	Testing   bool          `json:"testing"`
	Error     string        `json:"error"`
	Pinned    bool          `json:"pinned"`
	NetDown   bool          `json:"netDown"`
	Live      int           `json:"live"`
	Active    string        `json:"active"`
	Nodes     []nodeView    `json:"nodes"`
	Up        int64         `json:"up"`
	Down      int64         `json:"down"`
	Checks    []checkResult `json:"checks"`
	Checking  bool          `json:"checking"`
	Exit      exitView      `json:"exit"`
	Blocked   bool          `json:"blocked"`
	Session   struct {
		Since int64 `json:"since"` // unix seconds, 0 = not connected
		Up    int64 `json:"up"`
		Down  int64 `json:"down"`
	} `json:"session"`
	Profiles []profileView `json:"profiles"`
	Settings struct {
		Bypass      bool   `json:"bypass"`
		SysProxy    bool   `json:"sysProxy"`
		TestURL     string `json:"testUrl"`
		Mirror      string `json:"mirror"`
		AutoStart   bool   `json:"autoStart"`
		AutoConnect bool   `json:"autoConnect"`
		AutoUpdate  bool   `json:"autoUpdate"`
		LAN         bool   `json:"lan"`
		DirectList  string `json:"directList"`
		ProxyList   string `json:"proxyList"`
		CheckSecs   int    `json:"checkSecs"`
		ClashAPI    bool   `json:"clashApi"`
		SelfUpdate  bool   `json:"selfUpdate"`
		Theme       string `json:"theme"`
		NoAnim      bool   `json:"noAnim"`
		LinkAll     bool   `json:"linkAll"`
		Lang        string `json:"lang"`
		Terms       string `json:"terms"`
		Tor         bool   `json:"tor"`
		Block       bool   `json:"block"`
	} `json:"settings"`
	Tor    torView `json:"tor"`
	Update struct {
		Available string `json:"available"`
		Ready     bool   `json:"ready"`
		Notes     string `json:"notes"`
		Err       string `json:"err"`
		Checking  bool   `json:"checking"`
		Checked   string `json:"checked"`
	} `json:"update"`
	WhatsNew   *whatsNew `json:"whatsNew,omitempty"`
	Welcomed   bool      `json:"welcomed"`
	Proxy      string    `json:"proxy"`
	Controller string    `json:"controller"` // Clash-compatible API address (when enabled)
	Secret     string    `json:"secret"`
}

func (a *App) stateView() stateView {
	// keep delays fresh without hammering the core
	a.mu.Lock()
	need := a.running && time.Since(a.lastRefresh) > 1500*time.Millisecond
	a.mu.Unlock()
	if need {
		a.refresh()
	}

	var v stateView
	a.mu.Lock()
	defer a.mu.Unlock()
	v.Version = version
	v.Core.Installed = corePath() != ""
	v.Core.Version = a.coreVer
	v.Core.Dir = filepath.Join(dataDir, "core")
	v.Core.Downloading, v.Core.Done, v.Core.Total, v.Core.Error = a.dl.active, a.dl.done, a.dl.total, a.dl.err
	v.Connected, v.Busy, v.Testing, v.Error = a.running, a.busy, a.testing, a.err
	v.Pinned, v.Active, v.Live = a.pinned, a.active, a.liveMS
	v.NetDown = a.netDown
	v.Up, v.Down = a.up, a.down
	v.Hist = append([]histPt(nil), a.hist...)
	v.Switch = a.swInfo
	if p := a.importReq; p != nil {
		v.Import = &importView{URL: p.URL, Name: p.Name}
	}
	v.Settings.LinkAll = a.set.LinkAll
	v.Settings.Tor = a.set.Tor
	v.Settings.Block = a.set.Block
	v.Exit, v.Blocked = a.exitIP, a.blocked
	if !a.sessSince.IsZero() {
		v.Session.Since = a.sessSince.Unix()
	}
	v.Session.Up, v.Session.Down = a.sessUp, a.sessDown
	v.Tor = torSnapshot()
	v.Settings.Lang = a.set.Lang
	v.Settings.Terms = a.set.Terms
	v.Checks, v.Checking = a.checks, a.checking
	v.Nodes = make([]nodeView, 0, len(a.nodes))
	for _, n := range a.nodes {
		nv := nodeView{ID: n.ID, Name: n.Name, Type: n.Type, Server: n.Server, Delay: a.delays[n.ID], Src: n.Src}
		if s := a.sf.Stats[n.Key]; s != nil {
			if s.mbpsKnown(time.Now()) {
				nv.Mbps = math.Round(s.Mbps*10) / 10
			}
			nv.Jitter, nv.Loss = int(s.Jit+0.5), int(s.Loss*100+0.5)
		}
		g := n.Geo
		if g == nil {
			g = a.geoCache[n.Server]
		}
		if g != nil {
			nv.HasGeo, nv.Lat, nv.Lon, nv.Place = true, g.Lat, g.Lon, g.Place
		}
		v.Nodes = append(v.Nodes, nv)
	}
	for _, p := range a.set.Profiles {
		v.Profiles = append(v.Profiles, profileView{ID: p.ID, Name: p.Name, Source: profileSource(p), Count: len(p.Links), Updated: p.Updated, Off: p.Off, Refreshable: isURLInput(p.Input)})
	}
	s := a.set
	v.Welcomed = s.Welcomed
	if s.LastVer != version && s.Welcomed {
		v.WhatsNew = &whatsNew{Version: version, Notes: changelog[version]}
	}
	v.Update.Available, v.Update.Ready, v.Update.Notes, v.Update.Err = a.upd.Available, a.upd.Ready, a.upd.Notes, a.upd.Err
	v.Update.Checking, v.Update.Checked = a.upd.Checking, a.upd.Checked
	v.Settings.SelfUpdate = s.SelfUpdate
	v.Settings.Theme = s.Theme
	v.Android = isAndroid
	v.Events = a.events
	v.EvSeq = a.evSeq
	v.Settings.NoAnim = s.NoAnim
	v.Settings.Bypass, v.Settings.SysProxy = s.Bypass, s.SysProxy
	v.Settings.TestURL, v.Settings.Mirror = s.TestURL, s.Mirror
	v.Settings.AutoStart, v.Settings.AutoConnect, v.Settings.AutoUpdate, v.Settings.LAN =
		s.AutoStart, s.AutoConnect, s.AutoUpdate, s.LAN
	v.Settings.DirectList, v.Settings.ProxyList = s.DirectList, s.ProxyList
	v.Settings.CheckSecs, v.Settings.ClashAPI = s.CheckSecs, s.ClashAPI
	if a.running {
		v.Proxy = fmt.Sprintf("127.0.0.1:%d", a.mixed)
		if s.ClashAPI {
			v.Controller, v.Secret = fmt.Sprintf("127.0.0.1:%d", a.apiPort), a.secret
		}
	}
	return v
}

type profileView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Source      string `json:"source"`
	Count       int    `json:"count"`
	Updated     string `json:"updated"`
	Off         bool   `json:"off"`
	Refreshable bool   `json:"refreshable"`
}

func profileSource(p Profile) string {
	if isURLInput(p.Input) {
		return profileName(p.Input)
	}
	return "pasted links"
}
