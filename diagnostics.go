package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// Diagnostics are safe to send to a reviewer: only allow-listed settings are included, and every
// free-text field goes through redactDiagnosticText. The original files are never changed.
var diagnosticRedactors = []struct {
	re   *regexp.Regexp
	repl string
}{
	{regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://[^\s"'<>]+`), "<redacted-url>"},
	{regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\b`), "<redacted-uuid>"},
	{regexp.MustCompile(`(?i)\b(password|passwd|passphrase|token|secret|api[-_]?key|authorization|x-token|uuid)(\s*["']?\s*[:=]\s*["']?)[^\s,"'&;}]+`), "${1}${2}<redacted>"},
	{regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}(?::\d+)?\b`), "<redacted-ip>"},
	{regexp.MustCompile(`\b(?:[0-9a-fA-F]{1,4}:){2,}[0-9a-fA-F:.%]+\b`), "<redacted-ip>"},
	{regexp.MustCompile(`(?i)\b[0-9a-f]{16,128}\b`), "<redacted-token>"},
	{regexp.MustCompile(`(?i)\b(?:[a-z0-9-]+\.)+[a-z]{2,}\b`), "<redacted-host>"},
	{regexp.MustCompile(`(?i)([A-Z]:\\Users\\)[^\\\s]+`), "${1}<redacted-user>"},
}

func redactDiagnosticText(s string) string {
	for _, r := range diagnosticRedactors {
		s = r.re.ReplaceAllString(s, r.repl)
	}
	return s
}

// readDiagnosticTail returns at most the last lineLimit lines, reading at most 8 MiB from the end.
func readDiagnosticTail(path string, lineLimit int) string {
	f, err := os.Open(path)
	if err != nil {
		return "not available: " + redactDiagnosticText(err.Error())
	}
	defer f.Close()
	const capBytes int64 = 8 << 20
	st, err := f.Stat()
	if err != nil {
		return "not available"
	}
	start := int64(0)
	if st.Size() > capBytes {
		start = st.Size() - capBytes
	}
	if _, err := f.Seek(start, 0); err != nil {
		return "not available"
	}
	b, _ := io.ReadAll(f)
	lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	if start > 0 && len(lines) > 0 {
		lines = lines[1:] // the first line can be cut in the middle
	}
	if len(lines) > lineLimit {
		lines = lines[len(lines)-lineLimit:]
	}
	return redactDiagnosticText(strings.Join(lines, "\n"))
}

func readDiagnosticFile(path string, limit int64) string {
	f, err := os.Open(path)
	if err != nil {
		return "not available: " + redactDiagnosticText(err.Error())
	}
	defer f.Close()
	b, _ := io.ReadAll(io.LimitReader(f, limit))
	return redactDiagnosticText(string(b))
}

func (a *App) diagnosticSummary(now time.Time) map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	return map[string]any{
		"created":        now.Format(time.RFC3339),
		"appVersion":     version,
		"os":             runtime.GOOS + "/" + runtime.GOARCH,
		"windowsVersion": diagnosticWindowsVersion(),
		"core":           map[string]any{"installed": corePath() != "", "version": a.coreVer},
		"state":          map[string]any{"connected": a.running, "busy": a.busy, "testing": a.testing, "netDown": a.netDown, "servers": len(a.nodes)},
		"settings": map[string]any{
			"theme": a.set.Theme, "noAnim": a.set.NoAnim, "bypass": a.set.Bypass,
			"sysProxy": a.set.SysProxy, "autoStart": a.set.AutoStart, "autoConnect": a.set.AutoConnect,
			"checkSecs": a.set.CheckSecs, "lan": a.set.LAN, "tor": a.set.Tor, "block": a.set.Block,
			"lang": a.set.Lang,
		},
	}
}

func (a *App) diagnosticEvents() []byte {
	a.mu.Lock()
	events := append([]evt(nil), a.events...)
	a.mu.Unlock()
	b, _ := json.MarshalIndent(events, "", "  ")
	return []byte(redactDiagnosticText(string(b)))
}

func (a *App) diagnosticSelfCheck() string {
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	w("Quick self-check (no network requests)")
	w("app version: %s", version)
	if _, err := os.Stat(dataDir); err != nil {
		w("data folder: FAIL (%s)", redactDiagnosticText(err.Error()))
	} else {
		w("data folder: OK")
	}
	if p := corePath(); p == "" {
		w("sing-box core: MISSING")
	} else {
		w("sing-box core: OK (%s)", a.coreVer)
	}
	if raw, err := os.ReadFile(filepath.Join(dataDir, "config.json")); err != nil {
		w("last engine config: not present (normal before the first connection)")
	} else if !json.Valid(raw) {
		w("last engine config: FAIL (invalid JSON)")
	} else {
		w("last engine config: valid JSON")
	}
	a.mu.Lock()
	w("engine running: %v; busy: %q; network down flag: %v", a.running, a.busy, a.netDown)
	if a.err != "" {
		w("last app error: %s", redactDiagnosticText(a.err))
	}
	a.mu.Unlock()
	return b.String()
}

// createDiagnosticsZip writes a new zip in dir and never overwrites an existing report.
func (a *App) createDiagnosticsZip(dir string, now time.Time) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	name := "Sharkoxy-diagnostics-" + now.Format("20060102-150405") + ".zip"
	path := filepath.Join(dir, name)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	ok := false
	defer func() {
		_ = f.Close()
		if !ok {
			_ = os.Remove(path)
		}
	}()
	zw := zip.NewWriter(f)
	add := func(name string, body []byte) error {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		h.SetMode(0o600)
		h.SetModTime(now)
		w, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		_, err = w.Write(body)
		return err
	}
	summary, _ := json.MarshalIndent(a.diagnosticSummary(now), "", "  ")
	files := []struct {
		name string
		body []byte
	}{
		{"summary.json", []byte(redactDiagnosticText(string(summary)))},
		{"self-check.txt", []byte(redactDiagnosticText(a.diagnosticSelfCheck()))},
		{"app.log", []byte(readDiagnosticTail(filepath.Join(dataDir, "app.log"), 2000))},
		{"nodestats.json", []byte(readDiagnosticFile(statsPath(), 8<<20))},
		{"activity.json", a.diagnosticEvents()},
	}
	for _, file := range files {
		if err := add(file.name, file.body); err != nil {
			_ = zw.Close()
			return "", err
		}
	}
	if err := zw.Close(); err != nil {
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	ok = true
	return path, nil
}

func (a *App) saveDiagnostics() (string, error) {
	desktop, err := diagnosticDesktop()
	if err != nil {
		return "", err
	}
	return a.createDiagnosticsZip(desktop, time.Now())
}
