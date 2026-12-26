package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHashIDCoversNames(t *testing.T) {
	a, b := hashID("Hong Kong IPLC 01"), hashID("Hong Kong IPLC 01")
	if a != b || len(a) != 8 {
		t.Fatalf("hash must be stable and 8 chars, got %q %q", a, b)
	}
	if strings.Contains(a, "Hong") || a == hashID("Hong Kong IPLC 02") {
		t.Fatal("hash leaks or collides")
	}
}

func TestTrimErrMasksHosts(t *testing.T) {
	s := trimErr(fmt.Errorf("Get \"https://speed.cloudflare.com/__down\": dial tcp 1.2.3.4:443: timeout"))
	if strings.Contains(s, "cloudflare") || strings.Contains(s, "1.2.3.4") {
		t.Fatal("host leaked into an error string:", s)
	}
	if !strings.Contains(s, "<host>") {
		t.Fatal("expected a masked host, got", s)
	}
}

func TestStats(t *testing.T) {
	if got := median([]float64{3, 1, 2}); got != 2 {
		t.Fatal("median", got)
	}
	if got := median([]float64{4, 1, 3, 2}); got != 2.5 {
		t.Fatal("even median", got)
	}
	if got := pct([]float64{1, 2, 3, 4, 5}, .9); got != 5 {
		t.Fatal("p90", got)
	}
	if got := positives([]float64{-1, 2, -1, 4}); len(got) != 2 || got[0] != 2 {
		t.Fatal("positives", got)
	}
}

func TestMetricInterleaving(t *testing.T) {
	order := []string{"direct", "app", "raw", "app", "raw", "direct"}
	m := newMetric("Mbit/s", false, order)
	m.add([]float64{10, 5, 6, 5.5, 6.5, 11})
	m.add([]float64{9, 4, 5, 4.5, 5.5, 10})
	m.finish()
	if got := m.pathMedian("app"); got != 4.75 {
		t.Fatal("app median over interleaved rounds =", got)
	}
	if got := m.pathMedian("raw"); got != 5.75 {
		t.Fatal("raw median =", got)
	}
	if got := m.roundMedian(0); got != 6.25 {
		t.Fatal("round median", got)
	}
	if m.Worst != 4 {
		t.Fatal("worst for higher-better should be min", m.Worst)
	}
	if len(m.pathValues("direct")) != 4 {
		t.Fatal("direct values", m.pathValues("direct"))
	}
}

func TestMetricWorstForTimes(t *testing.T) {
	m := newMetric("ms", true, []string{"app"})
	m.add([]float64{20})
	m.add([]float64{90})
	m.finish()
	if m.Worst != 90 {
		t.Fatal("worst time", m.Worst)
	}
}

func TestVerdict(t *testing.T) {
	mk := func(vals ...float64) *metric {
		m := newMetric("u", true, []string{"app"})
		for _, v := range vals {
			m.add([]float64{v})
		}
		m.finish()
		return m
	}
	if got := verdict(mk(1, 2, 3), mk(1, 1, 1)); got != "cannot tell" {
		t.Fatal("fewer than 5 rounds must be undecidable, got", got)
	}
	if got := verdict(mk(10, 10, 10, 10, 10), mk(5, 5, 5, 5, 5)); got != "better" {
		t.Fatal("consistent improvement", got)
	}
	if got := verdict(mk(5, 5, 5, 5, 5), mk(10, 10, 10, 10, 10)); got != "worse" {
		t.Fatal("consistent regression", got)
	}
	if got := verdict(mk(10, 10, 10, 10, 10), mk(9, 11, 9, 11, 9)); got != "cannot tell" {
		t.Fatal("noise must be undecidable", got)
	}
	hi := newMetric("Mbit/s", false, []string{"app"})
	lo := newMetric("Mbit/s", false, []string{"app"})
	for i := 0; i < 5; i++ {
		hi.add([]float64{5})
		lo.add([]float64{9})
	}
	hi.finish()
	lo.finish()
	if got := verdict(hi, lo); got != "better" {
		t.Fatal("higher-better metric", got)
	}
}

func TestClassifyChurn(t *testing.T) {
	cases := map[string]string{
		"Switched to a faster server": "switch", "切换到更快的节点": "switch",
		"Переключение узла": "switch", "Engine restarted": "restart",
		"Old connections closed": "kill", "Wake from sleep": "wake",
		"Connection failed": "error", "Just an info note": "",
	}
	for title, want := range cases {
		if got := classify(title); got != want {
			t.Errorf("classify(%q) = %q, want %q", title, got, want)
		}
	}
}

func TestProfilesAndHelpers(t *testing.T) {
	for _, name := range []string{"quick", "full"} {
		p := profileFor(name)
		if p.rounds < 5 {
			t.Fatal(name, "needs >=5 rounds for the sign test")
		}
		if p.perServerCount > 15 {
			t.Fatal(name, "must never test more than 15 servers")
		}
		if p.estimate(6) <= 0 {
			t.Fatal(name, "bad estimate")
		}
	}
	if got := filterOrder([]string{"direct", "app", "raw"}, false); strings.Join(got, ",") != "direct,app" {
		t.Fatal("filterOrder", got)
	}
	if safeLabel("before 2026/12") != "before202612" {
		t.Fatal("safeLabel", safeLabel("before 2026/12"))
	}
	tg := defaultTargets()
	if got := tg.downloadURL(12345); !strings.Contains(got, "12345") || strings.Contains(got, "{bytes}") {
		t.Fatal("downloadURL", got)
	}
}

// longFlow is exercised against a local server: no external network, no subscription data.
func TestLongFlowCountsCuts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		buf := make([]byte, 6250)
		for i := 0; i < 40; i++ {
			_, _ = w.Write(buf)
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		}
	}))
	defer srv.Close()
	c := newClient(0, 5*time.Second, true)
	defer c.close()
	cuts, stalls, n := longFlow(c, srv.URL, 1)
	if cuts != 0 || stalls != 0 || n == 0 {
		t.Fatalf("clean stream: cuts=%d stalls=%d bytes=%d", cuts, stalls, n)
	}
}
