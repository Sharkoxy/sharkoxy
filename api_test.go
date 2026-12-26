package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The page that holds the API token is only served to a window that opened /_open with the per-run gate.
func TestIndexNeedsGate(t *testing.T) {
	a := &App{token: "TOKEN123", gate: "GATE456"}
	h := a.routes()
	do := func(path string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.Host = fmt.Sprintf("127.0.0.1:%d", uiPort)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := do("/", nil); w.Code != http.StatusForbidden || strings.Contains(w.Body.String(), "TOKEN123") {
		t.Fatalf("no cookie: %d, token leaked=%v", w.Code, strings.Contains(w.Body.String(), "TOKEN123"))
	}
	if w := do("/", &http.Cookie{Name: "g", Value: "wrong"}); w.Code != http.StatusForbidden {
		t.Fatalf("wrong cookie: %d", w.Code)
	}
	if w := do("/_open?g=wrong", nil); w.Code != http.StatusForbidden || len(w.Result().Cookies()) != 0 {
		t.Fatalf("wrong gate: %d", w.Code)
	}
	w := do("/_open?g=GATE456", nil)
	cs := w.Result().Cookies()
	if w.Code != http.StatusFound || len(cs) != 1 || !cs[0].HttpOnly || cs[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("right gate: %d cookies %v", w.Code, cs)
	}
	w = do("/", cs[0])
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "TOKEN123") {
		t.Fatalf("with cookie: %d", w.Code)
	}
	if w.Header().Get("X-Frame-Options") != "DENY" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Fatal("framing not forbidden")
	}
}

func TestControlEndpointsRequireTokenAndOrigin(t *testing.T) {
	prevShow := showHook
	shown := 0
	showHook = func() bool { shown++; return true }
	defer func() { showHook = prevShow }()

	prevDir := dataDir
	dataDir = t.TempDir()
	defer func() { dataDir = prevDir }()

	tok := "0123456789abcdef0123456789abcdef"
	ctl := "fedcba9876543210fedcba9876543210"
	a := &App{token: tok, controlToken: ctl, gate: "GATE456", delays: map[string]int{}, inCfg: map[string]bool{}}
	a.writeControlToken()
	if got := readControlToken(); got != ctl {
		t.Fatalf("readControlToken = %q, want %q", got, ctl)
	}
	h := a.routes()
	call := func(method, path, body, token, origin, xhdr string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Host = fmt.Sprintf("127.0.0.1:%d", uiPort)
		if token != "" {
			r.Header.Set("X-Token", token)
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if xhdr != "" {
			r.Header.Set("X-Sharkoxy", xhdr)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	// /_quit, /_show, /_import reject requests that only carry X-Sharkoxy
	for _, ep := range []string{"/_quit", "/_show", "/_import"} {
		body := ""
		if ep == "/_import" {
			body = `{"link":"sharkoxy://add?url=https://example.com/sub"}`
		}
		if w := call("POST", ep, body, "", "", "1"); w.Code != http.StatusNotFound {
			t.Fatalf("%s without token: got %d, want 404", ep, w.Code)
		}
		if w := call("POST", ep, body, ctl, "https://evil.example", "1"); w.Code != http.StatusNotFound {
			t.Fatalf("%s with foreign origin: got %d, want 404", ep, w.Code)
		}
	}
	if shown != 0 {
		t.Fatalf("showHook called %d times without valid token", shown)
	}
	// The API token must not open the control endpoints, and the control token must not open the API.
	if w := call("POST", "/_show", "", tok, "", "1"); w.Code != http.StatusNotFound || shown != 0 {
		t.Fatalf("API token opened /_show: code=%d shown=%d", w.Code, shown)
	}
	if w := call("POST", "/_show", "", ctl, "", "1"); w.Code != http.StatusOK || shown != 1 {
		t.Fatalf("/_show with control token: code=%d shown=%d", w.Code, shown)
	}
	if w := call("POST", "/_import", `{"link":"sharkoxy://add?url=https://example.com/sub"}`, ctl, "", "1"); w.Code != http.StatusOK || a.importReq == nil {
		t.Fatalf("/_import with control token: code=%d importReq=%v", w.Code, a.importReq)
	}
	if w := call("POST", "/api/disconnect", "", ctl, "", ""); w.Code != http.StatusForbidden {
		t.Fatalf("control token opened the API: got %d, want 403", w.Code)
	}
	// mutating API endpoints reject GET and foreign Origin
	if w := call("GET", "/api/disconnect", "", tok, "", ""); w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /api/disconnect: got %d, want 405", w.Code)
	}
	if w := call("GET", "/api/state", "", tok, "https://evil.example", ""); w.Code != http.StatusForbidden {
		t.Fatalf("GET /api/state foreign Origin: got %d, want 403", w.Code)
	}
	if w := call("POST", "/api/settings", `{"mirror":"http://insecure.example"}`, tok, "", ""); w.Code != http.StatusBadRequest {
		t.Fatalf("non-https mirror accepted: got %d, want 400", w.Code)
	}
	if w := call("POST", "/api/settings", `{"testUrl":"file:///etc/passwd"}`, tok, "", ""); w.Code != http.StatusBadRequest {
		t.Fatalf("file:// testUrl accepted: got %d, want 400", w.Code)
	}
}
