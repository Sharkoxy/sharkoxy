package main

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Fake secrets only. Nothing here comes from the owner's data folder or subscription.
const (
	fakeSub    = "https://sub.example.net/link/abc123def456?token=feedface"
	fakeUUID   = "3f2504e0-4f89-41d3-9a0c-0305e82c3301"
	fakeIP     = "192.168.13.77"
	fakeTok    = "0123456789abcdef0123456789abcdef"
	fakeHost   = "hk-node-07.example-provider.com"
	fakePasswd = "s3cr3t-p@ssw0rd"
)

func diagnosticSampleLog() string {
	return strings.Join([]string{
		"12:01 connected ok",
		"subscription: " + fakeSub,
		"server uuid=" + fakeUUID + " host=" + fakeHost,
		"clash controller at " + fakeIP + ":9090 with secret=" + fakeTok,
		"password: " + fakePasswd,
		"X-Token: " + fakeTok,
		"all done, no trouble",
	}, "\n")
}

func TestRedactDiagnosticText(t *testing.T) {
	got := redactDiagnosticText(diagnosticSampleLog())
	for _, secret := range []string{fakeSub, fakeUUID, fakeIP, fakeTok, fakeHost, fakePasswd, "abc123def456"} {
		if strings.Contains(got, secret) {
			t.Errorf("sensitive value %q survived redaction in:\n%s", secret, got)
		}
	}
	if !strings.Contains(got, "<redacted") {
		t.Fatal("no redaction marker in:\n" + got)
	}
	for _, plain := range []string{"connected ok", "all done, no trouble"} {
		if !strings.Contains(got, plain) {
			t.Errorf("ordinary text %q was lost", plain)
		}
	}
}

func TestRedactDiagnosticTextIPv6AndBareHosts(t *testing.T) {
	in := "peer 2001:0db8:85a3::8a2e:0370:7334 via proxy.example.org:443 user C:\\Users\\shahriar\\app.log"
	got := redactDiagnosticText(in)
	for _, secret := range []string{"2001:0db8:85a3::8a2e:0370:7334", "proxy.example.org", "shahriar"} {
		if strings.Contains(got, secret) {
			t.Errorf("%q survived in %q", secret, got)
		}
	}
}

func TestReadDiagnosticTailLimitsAndRedacts(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "app.log")
	var b strings.Builder
	for i := 0; i < 2400; i++ {
		b.WriteString("line ")
		b.WriteString(strings.Repeat("x", 3))
		b.WriteByte('\n')
	}
	b.WriteString("last line mentions " + fakeTok + "\n")
	if err := os.WriteFile(p, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	got := readDiagnosticTail(p, 2000)
	if strings.Contains(got, fakeTok) {
		t.Fatal("tail was not redacted")
	}
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) > 2000 {
		t.Fatalf("tail returned more than 2000 lines: %d", len(lines))
	}
	if !strings.Contains(lines[len(lines)-1], "last line mentions") {
		t.Fatalf("last line missing, got %q", lines[len(lines)-1])
	}
	if s := readDiagnosticTail(filepath.Join(dir, "missing.log"), 10); !strings.Contains(s, "not available") {
		t.Fatalf("missing file should be reported plainly, got %q", s)
	}
}

func TestReadDiagnosticFileLimit(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "nodestats.json")
	if err := os.WriteFile(p, []byte(strings.Repeat(fakeTok, 500)), 0o600); err != nil {
		t.Fatal(err)
	}
	got := readDiagnosticFile(p, 64)
	if len(got) > 200 {
		t.Fatalf("file limit ignored: %d bytes", len(got))
	}
	if strings.Contains(got, fakeTok) {
		t.Fatal("file was not redacted")
	}
}

func diagnosticTestApp(t *testing.T) (*App, string) {
	t.Helper()
	old := dataDir
	dataDir = t.TempDir()
	t.Cleanup(func() { dataDir = old })
	if err := os.WriteFile(filepath.Join(dataDir, "app.log"), []byte(diagnosticSampleLog()), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statsPath(), []byte(`{"host":"`+fakeHost+`","token":"`+fakeTok+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	a := &App{set: Settings{Theme: "midnight", Lang: "en"}, coreVer: "1.12.0"}
	a.events = []evt{{Seq: 1, T: 1700000000, Kind: "switch", Title: "Switched", Text: "to " + fakeHost + " via " + fakeIP}}
	return a, t.TempDir()
}

func readZip(t *testing.T, path string) map[string]string {
	t.Helper()
	r, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	out := map[string]string{}
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			t.Errorf("unexpected directory entry %s", f.Name)
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		out[f.Name] = string(b)
	}
	return out
}

func TestCreateDiagnosticsZipContentsAreClean(t *testing.T) {
	a, out := diagnosticTestApp(t)
	now := time.Date(2026, 12, 26, 17, 0, 0, 0, time.Local)
	path, err := a.createDiagnosticsZip(out, now)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != out || !strings.HasPrefix(filepath.Base(path), "Sharkoxy-diagnostics-") {
		t.Fatalf("unexpected output path %q", path)
	}
	files := readZip(t, path)
	want := []string{"summary.json", "self-check.txt", "app.log", "nodestats.json", "activity.json"}
	if len(files) != len(want) {
		t.Fatalf("want %d entries, got %d (%v)", len(want), len(files), files)
	}
	for _, name := range want {
		if _, ok := files[name]; !ok {
			t.Errorf("missing %s", name)
		}
	}
	all := strings.Join([]string{files["summary.json"], files["self-check.txt"], files["app.log"], files["nodestats.json"], files["activity.json"]}, "\n")
	for _, secret := range []string{fakeSub, fakeUUID, fakeIP, fakeTok, fakeHost, fakePasswd} {
		if strings.Contains(all, secret) {
			t.Errorf("sensitive value %q leaked into the zip via %q", secret, all)
		}
	}
	if !strings.Contains(files["summary.json"], version) {
		t.Error("summary.json has no app version")
	}
	if !strings.Contains(files["summary.json"], "windowsVersion") {
		t.Error("summary.json has no Windows version")
	}
	if !strings.Contains(files["app.log"], "connected ok") {
		t.Error("app.log lost its readable lines")
	}
	if !strings.Contains(files["self-check.txt"], "Quick self-check") {
		t.Error("self-check missing")
	}
}

func TestCreateDiagnosticsZipNeverOverwrites(t *testing.T) {
	a, out := diagnosticTestApp(t)
	now := time.Date(2026, 12, 26, 17, 0, 0, 0, time.Local)
	first, err := a.createDiagnosticsZip(out, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.createDiagnosticsZip(out, now); err == nil {
		t.Fatal("second call with the same timestamp should fail instead of overwriting the report")
	}
	entries, err := os.ReadDir(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || filepath.Join(out, entries[0].Name()) != first {
		t.Fatalf("unexpected files left behind: %v", entries)
	}
}
