package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeEngine speaks just enough of the core's API: per-server answers, the selector and closing connections.
type fakeEngine struct {
	mu       sync.Mutex
	dead     map[string]bool
	delay    time.Duration
	selected string
}

func (f *fakeEngine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/proxies/")
	switch {
	case p == "proxy":
		var b struct{ Name string }
		_ = json.NewDecoder(r.Body).Decode(&b)
		f.mu.Lock()
		f.selected = b.Name
		f.mu.Unlock()
		w.WriteHeader(204)
	case strings.HasSuffix(p, "/delay"):
		id := strings.TrimSuffix(p, "/delay")
		f.mu.Lock()
		dead, d := f.dead[id], f.delay
		f.mu.Unlock()
		time.Sleep(d)
		if dead {
			http.Error(w, "timeout", 504)
			return
		}
		fmt.Fprint(w, `{"delay":80}`)
	default:
		w.WriteHeader(204)
	}
}

func fakeApp(t *testing.T, n int) (*App, *fakeEngine) {
	t.Helper()
	old := dataDir
	dataDir = t.TempDir()
	t.Cleanup(func() { dataDir = old })
	t.Setenv("SHARKOXY_NETCHECK", "off")
	f := &fakeEngine{dead: map[string]bool{}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	port, _ := strconv.Atoi(u.Port())
	a := newApp()
	for i := range n {
		id := fmt.Sprintf("n%03d", i+1)
		a.nodes = append(a.nodes, Node{ID: id, Key: "k" + id, Name: "Server " + id})
		a.inCfg[id] = true
	}
	a.apiPort, a.mixed, a.running = port, 1, true // port 1: every request through the proxy fails at once
	a.active = "n001"
	return a, f
}

// A server that dies while a long server test runs is replaced at once, not when the test is over.
func TestFailoverDuringTest(t *testing.T) {
	a, f := fakeApp(t, 4)
	a.testing = true
	a.delays = map[string]int{"n001": 80, "n002": 90, "n003": 100, "n004": 110}
	f.dead["n001"] = true
	for id := range a.delays {
		a.statLocked(id).addLat(80, time.Now())
	}
	t0 := time.Now()
	a.checkLive()
	if a.active == "n001" {
		t.Fatal("still on the dead server")
	}
	if d := time.Since(t0); d > 15*time.Second {
		t.Fatalf("took %v", d)
	}
}

func TestHealthyServerStays(t *testing.T) {
	a, _ := fakeApp(t, 3)
	a.checkLive() // the local port does not answer, but the server does: a hiccup, no move
	if a.active != "n001" {
		t.Fatalf("moved to %s", a.active)
	}
}

func TestCancelStopsConnect(t *testing.T) {
	a, f := fakeApp(t, 30)
	for _, n := range a.nodes {
		f.dead[n.ID] = true
	}
	a.active = ""
	done := make(chan error, 1)
	go func() { done <- a.initialSelect() }()
	time.Sleep(100 * time.Millisecond)
	a.mu.Lock()
	a.restart = 99
	a.mu.Unlock()
	select {
	case err := <-done:
		if err != errCancelled {
			t.Fatalf("got %v", err)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("still trying after cancel")
	}
}

func TestSettingsSurviveDamage(t *testing.T) {
	old := dataDir
	dataDir = t.TempDir()
	defer func() { dataDir = old }()
	a := newApp()
	a.set.Profiles = []Profile{{ID: "p1", Name: "Mine", Links: []string{"trojan://x@h.example:1"}}}
	a.saveLocked()
	a.set.Lang = "zh"
	a.saveLocked()
	for _, junk := range []string{"", `{"profiles":[{"id":"p1"`, strings.Repeat("\x00", 400)} {
		if err := os.WriteFile(settingsPath(), []byte(junk), 0o600); err != nil {
			t.Fatal(err)
		}
		if s := loadSettings(); len(s.Profiles) != 1 || s.Profiles[0].Name != "Mine" {
			t.Fatalf("junk %q: lost the servers: %+v", junk, s.Profiles)
		}
	}
	if _, err := os.Stat(filepath.Join(dataDir, "settings.broken.json")); err != nil {
		t.Error("the damaged file was not kept")
	}
}

func TestSameServers(t *testing.T) {
	a := []string{"trojan://p@h.example:443?sni=a.example#HK 01", "trojan://p@i.example:443#12 GB left"}
	b := []string{"trojan://p@h.example:443?sni=a.example#HK 01", "trojan://p@i.example:443#11 GB left"}
	c := []string{"trojan://NEW@h.example:443?sni=a.example#HK 01", "trojan://p@i.example:443#12 GB left"}
	if !sameServers(a, b) {
		t.Error("a new label must not restart the engine")
	}
	if sameServers(a, c) || sameServers(a, a[:1]) {
		t.Error("a new password or a missing server must")
	}
}

// A subscription link is a password: an error about it must not carry it into the log or the Activity page.
func TestSubscriptionErrorHidesLink(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	for _, u := range []string{"http://" + addr + "/sub?token=SECRET", "http://bad host/SECRET"} {
		_, err := loadSubscription(u, 0)
		if err == nil || strings.Contains(err.Error(), "SECRET") {
			t.Errorf("error: %v", err)
		}
	}
}

func TestPinIsKept(t *testing.T) {
	a, _ := fakeApp(t, 3)
	if err := a.selectNode("n002"); err != nil {
		t.Fatal(err)
	}
	if s := loadSettings(); s.Pin != "kn002" {
		t.Fatalf("pin %q", s.Pin)
	}
	if err := a.selectNode("nope"); err == nil {
		t.Error("an unknown server must be refused")
	}
}

func TestParseTrace(t *testing.T) {
	v := parseTrace("fl=1\nip=203.0.113.7\nloc=JP\nwarp=off\n")
	if v.IP != "203.0.113.7" || v.Loc != "JP" {
		t.Fatalf("%+v", v)
	}
	if v := parseTrace("<html>ip=<script>\nloc=JAPAN"); v != (exitView{}) {
		t.Fatalf("junk accepted: %+v", v)
	}
}
