//go:build windows

package main

import (
	"os/exec"
	"regexp"
	"testing"
)

// Read-only: the in-process registry reader must agree with reg.exe about the current proxy setting.
func TestSysProxyReadMatchesRegExe(t *testing.T) {
	out, err := exec.Command("reg", "query", `HKCU\`+inetKey, "/v", "ProxyServer").Output()
	if err != nil {
		t.Skip("no ProxyServer value on this machine")
	}
	m := regexp.MustCompile(`REG_SZ\s+(\S+)`).FindSubmatch(out)
	if m == nil {
		t.Skip("unexpected reg.exe output")
	}
	en, _ := exec.Command("reg", "query", `HKCU\`+inetKey, "/v", "ProxyEnable").Output()
	want := regexp.MustCompile(`0x1\b`).Match(en)
	if got := sysProxyIs(string(m[1])); got != want {
		t.Fatalf("sysProxyIs(%q) = %v, reg.exe says enabled=%v", m[1], got, want)
	}
	if sysProxyIs("127.0.0.1:1") {
		t.Fatal("matched an address that is not set")
	}
}
