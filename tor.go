package main

// Tor mode: everything that would go through a server goes through Tor instead, and Tor itself reaches the Tor
// network through the server in use. So the server only sees encrypted Tor traffic to a Tor relay, never which
// sites you open, and in China the server does the job of a Tor bridge.
//
//	apps -> sing-box (mixed-in) -> "tor" outbound -> tor.exe SocksPort
//	tor.exe (Socks5Proxy) -> sing-box (tor-up) -> "proxy" selector -> server -> Tor network -> website
//
// Tor comes from the official Tor Expert Bundle, downloaded on first use through our own connection
// (dist.torproject.org is blocked in some places) and checked against a pinned SHA-256 before unpacking.
// Fail closed: if Tor does not finish starting, connect fails and the system proxy is not switched on.

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Bump torVersion and torSHA256 together. The hash is the one in the Tor Project's
// sha256sums-signed-build.txt for 16.0.4, and matched a download made on 2026-12-25.
const torVersion = "16.0.4"

var torSHA256 = map[string]string{
	"amd64": "a604c095282582fb7a466a47c945715f0ea148cbe8bbfe71a070970c702dbbd9",
}

const torBootTimeout = 150 * time.Second // Tor through a slow server in China can need well over a minute

// torPorts are the two local ports of Tor mode (zero = Tor mode off).
type torPorts struct {
	Socks int // tor.exe listens here for our traffic
	Up    int // sing-box listens here for tor.exe's own connections and sends them to the server in use
}

// torView is the part of the window's state about Tor.
type torView struct {
	Installed   bool   `json:"installed"`
	Phase       string `json:"phase"` // "", "download", "start", "ready"
	Progress    int    `json:"progress"`
	Done        int64  `json:"done"`
	Total       int64  `json:"total"`
	Error       string `json:"error,omitempty"`
	Version     string `json:"version"`
	FailsClosed bool   `json:"failsClosed"`
}

var torState struct {
	mu   sync.Mutex
	cmd  *exec.Cmd
	view torView
}

func torDir() string { return filepath.Join(dataDir, "tor") }
func torExe() string { return filepath.Join(torDir(), "tor.exe") }

func torInstalled() bool {
	_, err := os.Stat(torExe())
	return err == nil
}

func torSnapshot() torView {
	torState.mu.Lock()
	v := torState.view
	torState.mu.Unlock()
	v.Installed, v.Version, v.FailsClosed = torInstalled(), torVersion, true
	return v
}

func torSet(f func(v *torView)) {
	torState.mu.Lock()
	f(&torState.view)
	torState.mu.Unlock()
}

// torWanted: the files we take from the bundle, and where they go (flat in torDir). Nothing else is unpacked.
var torWanted = map[string]string{
	"tor/tor.exe":                           "tor.exe",
	"tor/pluggable_transports/lyrebird.exe": "lyrebird.exe",
	"data/geoip":                            "geoip",
	"data/geoip6":                           "geoip6",
}

// untarTor unpacks only the files in torWanted from the bundle at path into dir.
func untarTor(path, dir string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	found := 0
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		name, ok := torWanted[strings.TrimPrefix(h.Name, "./")]
		if !ok || h.Typeflag != tar.TypeReg {
			continue
		}
		tmp := filepath.Join(dir, name+".new")
		out, err := os.Create(tmp)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, io.LimitReader(tr, 64<<20))
		out.Close()
		if err != nil {
			os.Remove(tmp)
			return err
		}
		if err := os.Rename(tmp, filepath.Join(dir, name)); err != nil {
			return err
		}
		found++
	}
	if found < len(torWanted) {
		return errors.New("the Tor download did not contain everything Sharkoxy needs")
	}
	return nil
}

// installTor downloads the Tor Expert Bundle (through our own proxy first, then directly), checks it and unpacks it.
func (a *App) installTor() error {
	if runtime.GOOS != "windows" || torSHA256[runtime.GOARCH] == "" {
		return fmt.Errorf("automatic Tor download is only built for 64-bit Windows: put tor.exe in %s", torDir())
	}
	dir := torDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	u := fmt.Sprintf("https://dist.torproject.org/torbrowser/%s/tor-expert-bundle-windows-x86_64-%s.tar.gz", torVersion, torVersion)
	tmp := filepath.Join(dir, "download.tar.gz")
	defer os.Remove(tmp)
	torSet(func(v *torView) { v.Phase, v.Done, v.Total, v.Error = "download", 0, 0, "" })
	var last error
	for _, c := range a.updateClients() {
		resp, err := c.Get(u)
		if err != nil {
			last = err
			continue
		}
		if resp.StatusCode != 200 {
			resp.Body.Close()
			last = fmt.Errorf("HTTP %d", resp.StatusCode)
			continue
		}
		f, err := os.Create(tmp)
		if err != nil {
			resp.Body.Close()
			return err
		}
		pw := &progressWriter{total: resp.ContentLength, fn: func(d, t int64) { torSet(func(v *torView) { v.Done, v.Total = d, t }) }}
		_, err = io.Copy(f, io.TeeReader(io.LimitReader(resp.Body, 64<<20), pw))
		resp.Body.Close()
		f.Close()
		if err == nil {
			last = nil
			break
		}
		last = err
	}
	if last != nil {
		return fmt.Errorf("could not download Tor (%v)", last)
	}
	if sum, err := fileSHA256(tmp); err != nil || sum != torSHA256[runtime.GOARCH] {
		return errors.New("the Tor download did not match the expected checksum, so it was not installed")
	}
	return untarTor(tmp, dir)
}

// torrc is Tor's configuration for Tor mode. up > 0: reach the Tor network through sing-box (the server in use).
func torrc(socks, up int, dir string) string {
	slash := func(p string) string { return filepath.ToSlash(p) }
	var b strings.Builder
	fmt.Fprintf(&b, "SocksPort 127.0.0.1:%d\n", socks)
	fmt.Fprintf(&b, "DataDirectory %s\n", slash(filepath.Join(dir, "data")))
	fmt.Fprintf(&b, "GeoIPFile %s\nGeoIPv6File %s\n", slash(filepath.Join(dir, "geoip")), slash(filepath.Join(dir, "geoip6")))
	if up > 0 {
		fmt.Fprintf(&b, "Socks5Proxy 127.0.0.1:%d\n", up)
	}
	b.WriteString("ClientOnly 1\nAvoidDiskWrites 1\nLog notice stdout\n")
	return b.String()
}

var bootRe = regexp.MustCompile(`Bootstrapped (\d+)%`)

// startTor runs tor.exe and waits until it has fully joined the Tor network.
func (a *App) startTor(tp torPorts) error {
	stopTor() // never two: a crash recovery or reconnect can call this while an old one runs
	if !torInstalled() {
		if err := a.installTor(); err != nil {
			torSet(func(v *torView) { v.Phase, v.Error = "", err.Error() })
			return err
		}
	}
	dir := torDir()
	conf := filepath.Join(dir, "torrc")
	if err := os.WriteFile(conf, []byte(torrc(tp.Socks, tp.Up, dir)), 0o600); err != nil {
		return err
	}
	cmd := exec.Command(torExe(), "-f", conf, "--ignore-missing-torrc")
	cmd.Dir = dir
	hideWindow(cmd)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("could not start Tor: %v", err)
	}
	torSet(func(v *torView) { v.Phase, v.Progress, v.Error = "start", 0, "" })
	torState.mu.Lock()
	torState.cmd = cmd
	torState.mu.Unlock()
	ready := make(chan struct{})
	exited := make(chan struct{})
	go func() {
		sc := bufio.NewScanner(out)
		once := false
		for sc.Scan() {
			m := bootRe.FindStringSubmatch(sc.Text())
			if m == nil {
				continue
			}
			p, _ := strconv.Atoi(m[1])
			torSet(func(v *torView) { v.Progress = p })
			if p == 100 && !once {
				once = true
				torSet(func(v *torView) { v.Phase = "ready" })
				close(ready)
			}
		}
		_ = cmd.Wait()
		close(exited)
		torState.mu.Lock()
		mine := torState.cmd == cmd
		if mine {
			torState.cmd = nil
			torState.view.Phase = ""
		}
		torState.mu.Unlock()
		if mine && once {
			// Tor died while in use: traffic now fails (closed), never goes out without Tor. Say so.
			a.mu.Lock()
			a.noteLocked("error", "Tor stopped", "Nothing goes out until you connect again")
			a.mu.Unlock()
			log.Println("tor: exited while connected")
		}
	}()
	select {
	case <-ready:
		return nil
	case <-exited:
		return errors.New("Tor stopped while starting")
	case <-time.After(torBootTimeout):
		stopTor()
		return errors.New("Tor could not reach the Tor network in time")
	}
}

func stopTor() {
	torState.mu.Lock()
	cmd := torState.cmd
	torState.cmd = nil
	torState.view.Phase, torState.view.Progress = "", 0
	torState.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}
