package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTorConfigRouting(t *testing.T) {
	nodes := nodesFromLinks([]string{"trojan://p@a.example.com:443#A"})
	set := defaultSettings()
	set.ProxyList = "example.org"
	raw, err := buildConfig(nodes, set, 1, 2, 3, "s", "1.14.4", torPorts{Socks: 4, Up: 5})
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Inbounds  []map[string]any `json:"inbounds"`
		Outbounds []map[string]any `json:"outbounds"`
		Route     struct {
			Rules []map[string]any `json:"rules"`
			Final string           `json:"final"`
		} `json:"route"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Route.Final != "tor" {
		t.Fatalf("final = %q, want tor", cfg.Route.Final)
	}
	// Tor's own connections must go to the server, and that rule must come first (no loop back into Tor)
	first := cfg.Route.Rules[0]
	if first["outbound"] != "proxy" || !strings.Contains(fmt.Sprint(first["inbound"]), "tor-up") {
		t.Fatalf("first rule = %v", first)
	}
	for _, r := range cfg.Route.Rules[1:] {
		if r["outbound"] == "proxy" {
			t.Fatalf("a user rule still bypasses Tor: %v", r)
		}
	}
	last := cfg.Route.Rules[len(cfg.Route.Rules)-1]
	if last["network"] != "udp" || last["action"] != "reject" {
		t.Fatalf("UDP must be refused in Tor mode, last rule = %v", last)
	}
	var socks, up bool
	for _, o := range cfg.Outbounds {
		if o["tag"] == "tor" && o["type"] == "socks" && o["server"] == "127.0.0.1" && o["server_port"] == float64(4) {
			socks = true
		}
	}
	for _, in := range cfg.Inbounds {
		if in["tag"] == "tor-up" && in["listen"] == "127.0.0.1" && in["listen_port"] == float64(5) {
			up = true
		}
	}
	if !socks || !up {
		t.Fatalf("tor outbound %v, tor-up inbound %v", socks, up)
	}

	// Tor mode off: nothing about Tor in the config
	raw, _ = buildConfig(nodes, set, 1, 2, 3, "s", "1.14.4", torPorts{})
	if strings.Contains(string(raw), `"tor`) {
		t.Fatal("Tor mode off but the config mentions tor")
	}
}

func TestTorrc(t *testing.T) {
	c := torrc(9150, 9151, filepath.FromSlash("C:/x/tor"))
	for _, want := range []string{"SocksPort 127.0.0.1:9150", "Socks5Proxy 127.0.0.1:9151", "DataDirectory C:/x/tor/data", "ClientOnly 1"} {
		if !strings.Contains(c, want) {
			t.Fatalf("torrc misses %q:\n%s", want, c)
		}
	}
	if strings.Contains(torrc(9150, 0, "d"), "Socks5Proxy") {
		t.Fatal("no upstream proxy expected when up = 0")
	}
}

func tarGz(t *testing.T, files map[string]string) string {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, body := range files {
		_ = tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg})
		_, _ = tw.Write([]byte(body))
	}
	tw.Close()
	gz.Close()
	p := filepath.Join(t.TempDir(), "b.tar.gz")
	if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestUntarTorTakesOnlyWhatItNeeds(t *testing.T) {
	dir := t.TempDir()
	p := tarGz(t, map[string]string{
		"tor/tor.exe":                           "T",
		"tor/pluggable_transports/lyrebird.exe": "L",
		"data/geoip":                            "4",
		"data/geoip6":                           "6",
		"../evil.exe":                           "X",
		"tor/other.dll":                         "D",
	})
	if err := untarTor(p, dir); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"tor.exe", "lyrebird.exe", "geoip", "geoip6"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Fatalf("%s missing", f)
		}
	}
	for _, f := range []string{"other.dll", filepath.Join("..", "evil.exe"), "evil.exe"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
			t.Fatalf("%s must not be unpacked", f)
		}
	}
	if err := untarTor(tarGz(t, map[string]string{"tor/tor.exe": "T"}), t.TempDir()); err == nil {
		t.Fatal("an incomplete bundle must be refused")
	}
}
