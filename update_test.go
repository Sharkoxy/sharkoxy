package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCmpVersion(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{{"1.5.0", "1.4.9", 1}, {"1.4.0", "1.4.0", 0}, {"v1.10.0", "1.9.0", 1}, {"1.4", "1.4.1", -1}} {
		if got := cmpVersion(c.a, c.b); got != c.want {
			t.Errorf("cmpVersion(%s,%s)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestVerifyManifest(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	body := []byte(`{"version":"9.9.9","url":"https://x/y.exe","sha256":"` + hex.EncodeToString(make([]byte, 32)) + `","size":10}`)
	sig := hex.EncodeToString(ed25519.Sign(priv, body))
	if _, err := verifyManifest(hex.EncodeToString(pub), body, []byte(sig)); err != nil {
		t.Fatal("good signature rejected:", err)
	}
	if _, err := verifyManifest(hex.EncodeToString(pub), append(body, ' '), []byte(sig)); err == nil {
		t.Fatal("tampered manifest accepted")
	}
	pub2, _, _ := ed25519.GenerateKey(rand.Reader)
	if _, err := verifyManifest(hex.EncodeToString(pub2), body, []byte(sig)); err == nil {
		t.Fatal("wrong key accepted")
	}
	if _, err := verifyManifest("", body, []byte(sig)); err == nil {
		t.Fatal("empty key accepted")
	}
	http := []byte(`{"version":"9.9.9","url":"http://x/y.exe","sha256":"` + hex.EncodeToString(make([]byte, 32)) + `","size":10}`)
	if _, err := verifyManifest(hex.EncodeToString(pub), http, []byte(hex.EncodeToString(ed25519.Sign(priv, http)))); err == nil {
		t.Fatal("non-https URL accepted")
	}
}

func TestDownloadVerified(t *testing.T) {
	data := []byte("pretend this is an exe")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(data) }))
	defer srv.Close()
	sum := sha256.Sum256(data)
	m := manifest{Version: "9", URL: srv.URL, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(data))}
	dst := filepath.Join(t.TempDir(), "new.exe")
	if err := downloadVerified(srv.Client(), m, dst); err != nil {
		t.Fatal(err)
	}
	if fileHash(dst) != m.SHA256 {
		t.Fatal("hash mismatch after download")
	}
	m.SHA256 = hex.EncodeToString(make([]byte, 32))
	if err := downloadVerified(srv.Client(), m, filepath.Join(t.TempDir(), "bad.exe")); err == nil {
		t.Fatal("wrong hash accepted")
	}
}

// The pinned engine must have a checksum for every architecture installCore accepts.
func TestCorePinned(t *testing.T) {
	if coreTag == "" || !strings.HasPrefix(coreTag, "v") {
		t.Fatalf("coreTag %q", coreTag)
	}
	for _, arch := range []string{"amd64", "arm64"} {
		if len(coreSHA256[arch]) != 64 {
			t.Errorf("no SHA-256 for %s", arch)
		}
	}
}

// pending.json sits in a user-writable folder; only the signed manifest may authorise a swap.
func TestVerifiedPending(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	prevPub := updatePubHex
	updatePubHex = hex.EncodeToString(pub)
	defer func() { updatePubHex = prevPub }()

	dir := t.TempDir()
	data := []byte("pretend this is an exe")
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	ver := "9.9.9"
	path := filepath.Join(dir, "Sharkoxy-"+ver+".exe")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	body := []byte(fmt.Sprintf(`{"version":%q,"url":"https://x/y.exe","sha256":%q,"size":%d}`, ver, hash, len(data)))
	sig := []byte(hex.EncodeToString(ed25519.Sign(priv, body)))
	pending := func(p, s, v string) {
		_ = writeFileAtomic(filepath.Join(dir, "pending.json"),
			mustJSON(map[string]string{"path": p, "sha256": s, "version": v}))
	}

	pending(path, hash, ver)
	if _, _, ok := verifiedPending(dir); ok {
		t.Fatal("pending without a signed manifest accepted")
	}
	if err := writeFileAtomic(filepath.Join(dir, "update.json"), body); err != nil {
		t.Fatal(err)
	}
	if err := writeFileAtomic(filepath.Join(dir, "update.json.sig"), sig); err != nil {
		t.Fatal(err)
	}
	if gotPath, gotSum, ok := verifiedPending(dir); !ok || gotPath != path || gotSum != hash {
		t.Fatalf("valid pending rejected: path=%q sum=%q ok=%v", gotPath, gotSum, ok)
	}

	for name, f := range map[string]func(){
		"wrong hash":     func() { pending(path, hex.EncodeToString(make([]byte, 32)), ver) },
		"wrong version":  func() { pending(path, hash, "8.8.8") },
		"outside folder": func() { pending(filepath.Join(t.TempDir(), "evil.exe"), hash, ver) },
		"wrong file name": func() {
			pending(filepath.Join(dir, "evil.exe"), hash, ver)
		},
		"downgrade": func() { pending(path, hash, "1.0.0") },
	} {
		f()
		if _, _, ok := verifiedPending(dir); ok {
			t.Errorf("%s accepted", name)
		}
	}
	// A forged manifest cannot be signed with the project's key.
	if err := writeFileAtomic(filepath.Join(dir, "update.json"),
		[]byte(fmt.Sprintf(`{"version":%q,"url":"https://x/y.exe","sha256":%q,"size":%d}`, "9.9.9",
			hex.EncodeToString(make([]byte, 32)), len(data)))); err != nil {
		t.Fatal(err)
	}
	pending(path, hex.EncodeToString(make([]byte, 32)), ver)
	if _, _, ok := verifiedPending(dir); ok {
		t.Fatal("tampered manifest accepted")
	}
}
