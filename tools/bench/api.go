package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ---- the running engine, read from its own config.json (no token needed) ----

type serverRef struct {
	tag  string // internal tag, e.g. n001 - never printed
	typ  string
	addr string
}

type engine struct {
	mixed      int
	controller string
	secret     string
	selector   string
	servers    []serverRef
	cfg        map[string]any
	cfgPath    string
}

func loadEngine(o *opts) (*engine, error) {
	p := filepath.Join(o.dataDir(), "config.json")
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("no engine config at %s (is Sharkoxy connected?): %w", p, err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(b, &cfg); err != nil {
		return nil, err
	}
	e := &engine{cfg: cfg, cfgPath: p, selector: "proxy"}
	if ins, ok := cfg["inbounds"].([]any); ok {
		for _, v := range ins {
			m, _ := v.(map[string]any)
			port, _ := m["listen_port"].(float64)
			if port > 0 {
				e.mixed = int(port)
				break
			}
		}
	}
	if x, ok := cfg["experimental"].(map[string]any); ok {
		if ca, ok := x["clash_api"].(map[string]any); ok {
			e.controller, _ = ca["external_controller"].(string)
			e.secret, _ = ca["secret"].(string)
		}
	}
	if outs, ok := cfg["outbounds"].([]any); ok {
		for _, v := range outs {
			m, _ := v.(map[string]any)
			tag, _ := m["tag"].(string)
			typ, _ := m["type"].(string)
			if typ == "selector" {
				e.selector = tag
			}
			srv, _ := m["server"].(string)
			if srv == "" || tag == "" {
				continue
			}
			port, _ := m["server_port"].(float64)
			e.servers = append(e.servers, serverRef{tag: tag, typ: typ,
				addr: net.JoinHostPort(srv, strconv.Itoa(int(port)))})
		}
	}
	if e.mixed == 0 {
		return nil, fmt.Errorf("config has no inbound port")
	}
	return e, nil
}

func (e *engine) clashBase() string {
	if e.controller == "" {
		return ""
	}
	if strings.HasPrefix(e.controller, "http://") || strings.HasPrefix(e.controller, "https://") {
		return e.controller
	}
	return "http://" + e.controller
}

// liveNow reads the selector's current tag from the running engine's Clash controller.
// config.json carries both the controller address and its secret, so this needs no API token.
func (e *engine) liveNow() string {
	if e.clashBase() == "" {
		return ""
	}
	var r struct {
		Now string `json:"now"`
	}
	hdr := map[string]string{}
	if e.secret != "" {
		hdr["Authorization"] = "Bearer " + e.secret
	}
	if getJSON(newClient(0, 5*time.Second, false).c, "GET",
		e.clashBase()+"/proxies/"+url.PathEscape(e.selector), hdr, nil, &r) != nil {
		return ""
	}
	return r.Now
}

func (e *engine) liveDelay(tag string) int {
	var r struct {
		Delay int `json:"delay"`
	}
	hdr := map[string]string{}
	if e.secret != "" {
		hdr["Authorization"] = "Bearer " + e.secret
	}
	u := e.clashBase() + "/proxies/" + url.PathEscape(tag) + "/delay?url=" +
		url.QueryEscape("http://www.gstatic.com/generate_204") + "&timeout=4500"
	if getJSON(newClient(0, 7*time.Second, false).c, "GET", u, hdr, nil, &r) != nil {
		return 0
	}
	return r.Delay
}

// ---- optional local HTTP API (needs the token; only for events and ttc) ----

type event struct {
	Seq   int    `json:"seq"`
	T     int64  `json:"t"`
	Kind  string `json:"kind"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

type state struct {
	Version string `json:"version"`
	Core    struct {
		Version string `json:"version"`
	} `json:"core"`
	Connected bool    `json:"connected"`
	Busy      string  `json:"busy"`
	Active    string  `json:"active"`
	Proxy     string  `json:"proxy"`
	EvSeq     int     `json:"evSeq"`
	NetDown   bool    `json:"netDown"`
	Events    []event `json:"events"`
	Nodes     []struct {
		ID    string  `json:"id"`
		Delay int     `json:"delay"`
		Mbps  float64 `json:"mbps"`
	} `json:"nodes"`
}

type client struct {
	c  *http.Client
	tr *http.Transport
}

// newClient: port 0 = direct (Proxy nil, so Go never picks up the system proxy).
func newClient(port int, timeout time.Duration, keepalive bool) *client {
	tr := &http.Transport{
		Proxy:               nil,
		DisableKeepAlives:   !keepalive,
		MaxIdleConns:        16,
		MaxIdleConnsPerHost: 4,
		TLSHandshakeTimeout: 8 * time.Second,
	}
	if port > 0 {
		pu, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", port))
		tr.Proxy = http.ProxyURL(pu)
	}
	return &client{c: &http.Client{Transport: tr, Timeout: timeout}, tr: tr}
}

func (c *client) close() { c.tr.CloseIdleConnections() }

func getJSON(c *http.Client, method, u string, hdr map[string]string, body any, out any) error {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, u, rd)
	if err != nil {
		return err
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

type apiClient struct {
	port  int
	token string
	c     *http.Client
}

func newAPI(o *opts) *apiClient {
	tok := o.apiToken()
	return &apiClient{port: o.port, token: tok, c: newClient(0, 8*time.Second, true).c}
}

func (a *apiClient) ok() bool { return a.token != "" }

func (a *apiClient) hdr() map[string]string { return map[string]string{"X-Token": a.token} }

func (a *apiClient) base() string { return fmt.Sprintf("http://127.0.0.1:%d", a.port) }

func (a *apiClient) state() (state, error) {
	var s state
	err := getJSON(a.c, "GET", a.base()+"/api/state", a.hdr(), nil, &s)
	return s, err
}

func (a *apiClient) post(path string) error {
	return getJSON(a.c, "POST", a.base()+path, a.hdr(), map[string]any{}, nil)
}

// churn counts what the app did to the connection during a run. Titles are never printed.
type churn struct {
	Switches    int    `json:"switches"`
	Restarts    int    `json:"restarts"`
	Kills       int    `json:"kills"`
	Wakes       int    `json:"wakes"`
	Errors      int    `json:"errors"`
	ActiveStart string `json:"activeStart"`
	ActiveEnd   string `json:"activeEnd"`
	Switched    bool   `json:"switched"`
	Available   bool   `json:"eventLogAvailable"`
}

func classify(title string) string {
	t := strings.ToLower(title)
	switch {
	case strings.Contains(t, "switch"), strings.Contains(t, "切换"), strings.Contains(t, "переключ"):
		return "switch"
	case strings.Contains(t, "restart"), strings.Contains(t, "重启"), strings.Contains(t, "перезапуск"):
		return "restart"
	case strings.Contains(t, "kill"), strings.Contains(t, "close"), strings.Contains(t, "закрыт"):
		return "kill"
	case strings.Contains(t, "wake"), strings.Contains(t, "sleep"), strings.Contains(t, "пробужд"):
		return "wake"
	case strings.Contains(t, "error"), strings.Contains(t, "fail"), strings.Contains(t, "ошиб"):
		return "error"
	}
	return ""
}

func churnSince(a *apiClient, e *engine, seq int, activeStart string) churn {
	ch := churn{Available: a.ok(), ActiveStart: hashID(activeStart)}
	ch.ActiveEnd = hashID(e.liveNow())
	ch.Switched = e.liveNow() != activeStart
	if !a.ok() {
		return ch
	}
	s, err := a.state()
	if err != nil {
		return ch
	}
	if !ch.Switched {
		ch.Switched = s.Active != activeStart
	}
	for _, e := range s.Events {
		if e.Seq <= seq {
			continue
		}
		switch classify(e.Title) {
		case "switch":
			ch.Switches++
		case "restart":
			ch.Restarts++
		case "kill":
			ch.Kills++
		case "wake":
			ch.Wakes++
		case "error":
			ch.Errors++
		}
	}
	return ch
}

// ---- context recorded with every run ----

type runContext struct {
	Time        string `json:"time"`
	TimeOfDay   string `json:"timeOfDay"`
	AppVersion  string `json:"appVersion"`
	Commit      string `json:"commit"`
	CoreVersion string `json:"coreVersion"`
	Profile     string `json:"profile"`
	Label       string `json:"label"`
	ServerCount int    `json:"serverCount"`
	Active      string `json:"active"`
	AppPort     int    `json:"appPort"`
	TokenState  bool   `json:"apiStateAvailable"`
}

func buildContext(o *opts, e *engine, a *apiClient) runContext {
	now := time.Now()
	c := runContext{
		Time: now.Format(time.RFC3339), TimeOfDay: now.Format("15:04"),
		CoreVersion: "unknown", Profile: o.profile, Label: o.label,
		ServerCount: len(e.servers), AppPort: e.mixed, TokenState: a.ok(),
	}
	if a.ok() {
		if s, err := a.state(); err == nil {
			c.AppVersion = s.Version
			c.CoreVersion = s.Core.Version
			c.Active = hashID(s.Active)
		}
	}
	if p := o.corePath(); p != "" {
		// cheap source of the engine version when the API is unavailable
		if v, err := coreVersionOf(p); err == nil && c.CoreVersion == "unknown" {
			c.CoreVersion = v
		}
	}
	c.Commit = gitCommit()
	return c
}

func gitCommit() string {
	out, err := runCmd("git", "rev-parse", "--short", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}
