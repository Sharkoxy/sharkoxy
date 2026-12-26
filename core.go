package main

import (
	"archive/zip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func coreDir() string { return filepath.Join(dataDir, "core") }

func coreName() string {
	if runtime.GOOS == "windows" {
		return "sing-box.exe"
	}
	return "sing-box"
}

// corePath finds sing-box next to the app, or in the data folder.
func corePath() string {
	if p := envAny("SHARKOXY_CORE", "FASTNODE_CORE"); p != "" {
		return p
	}
	var cands []string
	if exe, err := os.Executable(); err == nil {
		cands = append(cands, filepath.Join(filepath.Dir(exe), coreName()))
	}
	cands = append(cands, filepath.Join(dataDir, "core", coreName()))
	for _, p := range cands {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

func coreVersion(path string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "version")
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	line := strings.SplitN(string(out), "\n", 2)[0]
	f := strings.Fields(line)
	if len(f) >= 3 {
		return f[2]
	}
	return ""
}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// freePortPrefer returns want if it is free, otherwise any free port.
func freePortPrefer(want int) (int, error) {
	if l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", want)); err == nil {
		l.Close()
		return want, nil
	}
	return freePort()
}

// ---- core download -------------------------------------------------------

// The engine version is pinned and every download is checked against a known SHA-256 before it is unpacked,
// so a hostile mirror or a changed upstream file cannot run code on the PC, and a new upstream release with
// config changes cannot break new installs. Bump coreTag, coreSHA256 and SINGBOX_VERSION/SINGBOX_SHA256 in
// .github/workflows/build.yml together.
const coreTag = "v1.14.4"

var coreSHA256 = map[string]string{
	// amd64: the sing-box.exe inside matches the copy shipped by the 1.9.1 installer (8f30682e...), checked 2026-12-17.
	"amd64": "99185d75d314a07dbba4a130c8ad986cbeb629a07927975636b341ca61f991df",
	// arm64: recorded from the official GitHub release on 2026-12-17 (no second source to compare with).
	"arm64": "8cd0a4d0cd8cd480be5731ac31f17038969a42d12add9feb6e031fd43d85bbae",
}

// fileSHA256 returns the hex SHA-256 of a file.
func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

type progressWriter struct {
	done, total int64
	fn          func(done, total int64)
}

func (p *progressWriter) Write(b []byte) (int, error) {
	p.done += int64(len(b))
	p.fn(p.done, p.total)
	return len(b), nil
}

func downloadTo(url, dest string, fn func(done, total int64)) error {
	c := &http.Client{Timeout: 10 * time.Minute}
	resp, err := c.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	pw := &progressWriter{total: resp.ContentLength, fn: fn}
	_, err = io.Copy(f, io.TeeReader(resp.Body, pw))
	return err
}

func unzipFlat(zipPath, destDir string) (bool, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return false, err
	}
	defer zr.Close()
	found := false
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		base := filepath.Base(f.Name) // flatten: also protects against path tricks
		if base == "." || base == ".." || base == string(filepath.Separator) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return false, err
		}
		out, err := os.OpenFile(filepath.Join(destDir, base), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err != nil {
			rc.Close()
			return false, err
		}
		_, err = io.Copy(out, rc)
		rc.Close()
		out.Close()
		if err != nil {
			return false, err
		}
		if base == coreName() {
			found = true
		}
	}
	return found, nil
}

func installCore(mirror string, fn func(done, total int64)) error {
	if runtime.GOOS != "windows" {
		return errors.New("automatic core download is only built for Windows - place a sing-box binary next to the app")
	}
	arch := runtime.GOARCH
	if arch != "amd64" && arch != "arm64" {
		return fmt.Errorf("no sing-box build for %s", arch)
	}
	tag := coreTag
	ver := strings.TrimPrefix(tag, "v")
	asset := fmt.Sprintf("sing-box-%s-windows-%s.zip", ver, arch)
	base := "https://github.com/SagerNet/sing-box/releases/download/" + tag + "/" + asset
	urls := []string{base}
	if mirror != "" {
		urls = append(urls, strings.TrimRight(mirror, "/")+"/"+base)
	}
	dir := filepath.Join(dataDir, "core")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := filepath.Join(dir, "download.zip")
	defer os.Remove(tmp)
	var lastErr error
	for _, u := range urls {
		if lastErr = downloadTo(u, tmp, fn); lastErr == nil {
			break
		}
	}
	if lastErr != nil {
		return fmt.Errorf("download failed (%v). Set a GitHub mirror prefix in Settings, or put sing-box.exe next to Sharkoxy.exe", lastErr)
	}
	if sum, err := fileSHA256(tmp); err != nil || sum != coreSHA256[arch] {
		return errors.New("the downloaded engine did not match the expected checksum, so it was not installed. " +
			"If you set a mirror in Settings, try without it, or put sing-box.exe next to Sharkoxy.exe")
	}
	ok, err := unzipFlat(tmp, dir)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("downloaded archive did not contain sing-box.exe")
	}
	return nil
}
