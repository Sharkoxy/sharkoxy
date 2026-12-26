package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Every document and API answer the windows load must carry the same restrictive policy, including
// the locked page and 404s (an attacker-controlled response must not be an unrestricted one).
func TestWindowCSPOnEveryResponse(t *testing.T) {
	prev := dataDir
	dataDir = t.TempDir()
	defer func() { dataDir = prev }()

	a := &App{token: "0123456789abcdef0123456789abcdef", controlToken: "fedcba9876543210fedcba9876543210",
		gate: "GATE456", delays: map[string]int{}, inCfg: map[string]bool{}}
	h := a.routes()
	for _, p := range []string{"/", "/api/state", "/missing", "/api/quit", "/_quit"} {
		r := httptest.NewRequest("GET", p, nil)
		r.Host = fmt.Sprintf("127.0.0.1:%d", uiPort)
		r.Header.Set("X-Token", a.token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if got := w.Header().Get("Content-Security-Policy"); got != windowCSP {
			t.Errorf("%s: CSP = %q", p, got)
		}
		if got := w.Header().Get("X-Frame-Options"); got != "DENY" {
			t.Errorf("%s: X-Frame-Options = %q", p, got)
		}
		if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s: nosniff missing", p)
		}
	}
}

func TestWindowCSPBlocksRemoteContentAndEval(t *testing.T) {
	p := windowCSP
	for _, want := range []string{"default-src 'self'", "connect-src 'self'", "object-src 'none'", "frame-ancestors 'none'", "base-uri 'none'"} {
		if !strings.Contains(p, want) {
			t.Errorf("CSP missing %q", want)
		}
	}
	for _, bad := range []string{"unsafe-eval", "https://", "http://", "*", "connect-src *"} {
		if strings.Contains(p, bad) {
			t.Errorf("CSP too loose: contains %q", bad)
		}
	}
	// The middleware is also usable directly on Wails' asset handler.
	w := httptest.NewRecorder()
	cspMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Header().Get("Content-Security-Policy") != windowCSP {
		t.Fatal("middleware did not set the CSP")
	}
}
