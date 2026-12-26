package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

func runCmd(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	b, err := cmd.Output()
	return string(b), err
}

func coreVersionOf(path string) (string, error) {
	cmd := exec.Command(path, "version")
	done := make(chan struct{})
	go func() {
		<-time.After(6 * time.Second)
		select {
		case <-done:
		default:
			_ = cmd.Process.Kill()
		}
	}()
	b, err := cmd.Output()
	close(done)
	if err != nil {
		return "", err
	}
	line := strings.TrimSpace(strings.SplitN(string(b), "\n", 2)[0])
	return line, nil
}

func freePort() int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// shadow is the "raw" path: a throwaway sing-box on the same servers, one outbound selected at a
// time, no routing rules of the app. It is started with its own ports and its own temp folder, so
// the live app is never touched.
type shadow struct {
	mixed   int
	base    string
	hdr     map[string]string
	selTag  string
	tmp     string
	cmd     *exec.Cmd
	logf    *os.File
	c       *http.Client
	servers []serverRef
}

func startShadow(o *opts, e *engine) (*shadow, error) {
	core := o.corePath()
	if core == "" {
		return nil, fmt.Errorf("no sing-box core found (use --core)")
	}
	tmp, err := os.MkdirTemp("", "sxbench-")
	if err != nil {
		return nil, err
	}
	s := &shadow{tmp: tmp, selTag: e.selector, servers: e.servers, c: newClient(0, 8*time.Second, true).c}
	fail := func(err error) (*shadow, error) {
		s.close()
		return nil, err
	}

	cfg := map[string]any{}
	b, err := os.ReadFile(e.cfgPath)
	if err != nil || json.Unmarshal(b, &cfg) != nil {
		return fail(fmt.Errorf("cannot parse engine config"))
	}
	mixed, api := freePort(), freePort()
	if mixed == 0 || api == 0 {
		return fail(fmt.Errorf("no free local port"))
	}
	s.mixed = mixed
	if ins, ok := cfg["inbounds"].([]any); ok && len(ins) > 0 {
		if m, ok := ins[0].(map[string]any); ok {
			m["listen"] = "127.0.0.1"
			m["listen_port"] = mixed
		}
	}
	sb := make([]byte, 12)
	_, _ = rand.Read(sb)
	secret := hex.EncodeToString(sb)
	cfg["experimental"] = map[string]any{"clash_api": map[string]any{
		"external_controller": fmt.Sprintf("127.0.0.1:%d", api), "secret": secret,
	}}
	cfgPath := filepath.Join(tmp, "config.json")
	bb, _ := json.Marshal(cfg)
	if err := os.WriteFile(cfgPath, bb, 0o600); err != nil {
		return fail(err)
	}
	logf, err := os.Create(filepath.Join(tmp, "core.log"))
	if err != nil {
		return fail(err)
	}
	s.logf = logf
	s.cmd = exec.Command(core, "run", "-c", cfgPath, "-D", tmp)
	s.cmd.Stdout, s.cmd.Stderr = logf, logf
	if err := s.cmd.Start(); err != nil {
		return fail(fmt.Errorf("shadow core did not start: %w", err))
	}
	s.base = fmt.Sprintf("http://127.0.0.1:%d", api)
	s.hdr = map[string]string{"Authorization": "Bearer " + secret}
	ready := false
	for i := 0; i < 120; i++ {
		if getJSON(newClient(0, time.Second, false).c, "GET", s.base+"/version", s.hdr, nil, nil) == nil {
			ready = true
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !ready {
		return fail(fmt.Errorf("shadow core not ready in 12 s (see %s)", filepath.Join(tmp, "core.log")))
	}
	return s, nil
}

func (s *shadow) close() {
	if s.cmd != nil && s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
		_, _ = s.cmd.Process.Wait()
	}
	if s.logf != nil {
		_ = s.logf.Close()
	}
	if s.tmp != "" {
		_ = os.RemoveAll(s.tmp)
	}
}

func (s *shadow) sel(tag string) error {
	if s == nil || s.base == "" {
		return fmt.Errorf("no shadow core")
	}
	return getJSON(s.c, "PUT", s.base+"/proxies/"+url.PathEscape(s.selTag), s.hdr,
		map[string]string{"name": tag}, nil)
}

// delay returns one Clash-API delay sample in ms, or -1 on failure.
func (s *shadow) delay(tag, testURL string) int {
	var r struct {
		Delay int `json:"delay"`
	}
	u := s.base + "/proxies/" + url.PathEscape(tag) + "/delay?url=" + url.QueryEscape(testURL) + "&timeout=4500"
	if getJSON(newClient(0, 7*time.Second, false).c, "GET", u, s.hdr, nil, &r) != nil || r.Delay <= 0 {
		return -1
	}
	return r.Delay
}

// ---- per-server quality samples, bounded by maxServers and parallelism ----

type serverResult struct {
	Hash     string  `json:"hash"`
	Type     string  `json:"type"`
	Min      int     `json:"minDelayMs,omitempty"`
	Median   int     `json:"medianDelayMs,omitempty"`
	Spread   int     `json:"spreadMs,omitempty"`
	Loss     float64 `json:"lossPct,omitempty"`
	Mbps     float64 `json:"mbps,omitempty"`
	TTFB     int     `json:"ttfbMs,omitempty"`
	Sampled  int     `json:"samples"`
	CappedAt int     `json:"cappedAt,omitempty"`
}

func (s *shadow) sampleDelays(testURL string, list []serverRef, samples, parallel int) []serverResult {
	type acc struct {
		vals  []int
		fails int
	}
	accs := make([]acc, len(list))
	var mu sync.Mutex
	sem := make(chan struct{}, parallel)
	for k := 0; k < samples; k++ {
		var wg sync.WaitGroup
		for i := range list {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				sem <- struct{}{}
				d := s.delay(list[i].tag, testURL)
				<-sem
				mu.Lock()
				if d > 0 {
					accs[i].vals = append(accs[i].vals, d)
				} else {
					accs[i].fails++
				}
				mu.Unlock()
			}(i)
		}
		wg.Wait()
	}
	out := make([]serverResult, len(list))
	for i, r := range list {
		v := accs[i].vals
		sort.Ints(v)
		o := serverResult{Hash: hashID(r.tag), Type: r.typ, Sampled: samples,
			Loss: 100 * float64(accs[i].fails) / float64(samples)}
		if len(v) > 0 {
			o.Min, o.Median, o.Spread = v[0], v[len(v)/2], v[len(v)-1]-v[0]
		}
		out[i] = o
	}
	return out
}
