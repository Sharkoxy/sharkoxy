//go:build windows

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// A same-size DLL dropped into the data folder must be replaced with the embedded copy before it is loaded.
func TestEnsureLoaderRejectsTamperedDLL(t *testing.T) {
	old := dataDir
	dataDir = t.TempDir()
	defer func() { dataDir = old }()
	dir := filepath.Join(dataDir, "webview2")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "WebView2Loader.dll")
	tampered := bytes.Repeat([]byte{0x41}, len(loaderDLL))
	if err := os.WriteFile(p, tampered, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := ensureLoader()
	if err != nil || got != p {
		t.Fatalf("ensureLoader = %q, %v", got, err)
	}
	b, err := os.ReadFile(p)
	if err != nil || !bytes.Equal(b, loaderDLL) {
		t.Fatal("tampered loader was kept")
	}
	// A correct copy is left alone.
	if err := os.WriteFile(p, loaderDLL, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := ensureLoader(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); !bytes.Equal(b, loaderDLL) {
		t.Fatal("valid loader was rewritten")
	}
}
