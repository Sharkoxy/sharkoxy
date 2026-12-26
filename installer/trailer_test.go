package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestTrailer(t *testing.T) {
	dir := t.TempDir()
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	for name, body := range map[string]string{"sing-box-1.14.4-windows-amd64/sing-box.exe": "CORE", "sing-box-1.14.4-windows-amd64/libcronet.dll": "DLL", "../evil.txt": "x"} {
		w, _ := zw.Create(name)
		w.Write([]byte(body))
	}
	zw.Close()
	exe := filepath.Join(dir, "setup.exe")
	os.WriteFile(exe, append(bytes.Repeat([]byte("MZ-fake-exe-"), 5000), zb.Bytes()...), 0o755)
	out := filepath.Join(dir, "out")
	os.Mkdir(out, 0o755)
	ok, err := extractTrailer(exe, out)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if b, _ := os.ReadFile(filepath.Join(out, "sing-box.exe")); string(b) != "CORE" {
		t.Fatal("core content", string(b))
	}
	if _, err := os.Stat(filepath.Join(dir, "evil.txt")); err == nil {
		t.Fatal("escaped")
	}
	// no trailer: not an error
	plain := filepath.Join(dir, "plain.exe")
	os.WriteFile(plain, []byte("just bytes, no zip"), 0o755)
	if ok, err := extractTrailer(plain, out); ok || err != nil {
		t.Fatal(ok, err)
	}
}

// The full installer must ship the exact pinned zip: build a real PE + zip and check the hash is the
// appended bytes only (not the exe), then check a different zip is rejected by install().
func TestTrailerHash(t *testing.T) {
	self, err := os.Executable() // the test binary itself is a real PE
	if err != nil {
		t.Fatal(err)
	}
	exe, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	w, _ := zw.Create("sing-box.exe")
	w.Write([]byte("CORE"))
	zw.Close()
	full := filepath.Join(dir, "Setup-Full.exe")
	if err := os.WriteFile(full, append(append([]byte(nil), exe...), zb.Bytes()...), 0o755); err != nil {
		t.Fatal(err)
	}
	want := sha256.Sum256(zb.Bytes())
	got, err := trailerSHA256(full)
	if err != nil {
		t.Fatal(err)
	}
	if got != hex.EncodeToString(want[:]) {
		t.Fatalf("trailer hash = %s, want %s", got, hex.EncodeToString(want[:]))
	}
	plain := filepath.Join(dir, "Setup.exe")
	if err := os.WriteFile(plain, exe, 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := trailerSHA256(plain); err != nil || got != "" {
		t.Fatalf("no trailer: got %q err %v", got, err)
	}
	// a different zip must not be trusted
	var other bytes.Buffer
	zw2 := zip.NewWriter(&other)
	w2, _ := zw2.Create("sing-box.exe")
	w2.Write([]byte("EVIL"))
	zw2.Close()
	tampered := filepath.Join(dir, "Tampered.exe")
	if err := os.WriteFile(tampered, append(append([]byte(nil), exe...), other.Bytes()...), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := trailerSHA256(tampered); err != nil || got == bundledZipSHA256 {
		t.Fatalf("tampered trailer accepted: %q err %v", got, err)
	}
}
