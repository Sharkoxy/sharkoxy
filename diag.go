package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
)

// diagnose builds a plain-text report of what works and what does not, so a failing phone can be understood
// from one copy-paste. It contains no subscription links or secrets (only server host names).
func (a *App) diagnose() string {
	var b strings.Builder
	w := func(f string, args ...any) { fmt.Fprintf(&b, f+"\n", args...) }

	a.mu.Lock()
	nodes := append([]Node(nil), a.nodes...)
	running, active, mixed := a.running, a.active, a.mixed
	testURL := a.set.TestURL
	delays := map[string]int{}
	for k, v := range a.delays {
		delays[k] = v
	}
	derrs := append([]string(nil), a.delayErrs...)
	ver, cver := version, a.coreVer
	netDown := a.netDown
	bypass := a.set.Bypass
	a.mu.Unlock()
	if testURL == "" {
		testURL = defaultTestURL
	}

	w("Sharkoxy %s | core %s | %s/%s | android=%v", ver, cver, runtime.GOOS, runtime.GOARCH, isAndroid)
	w("time %s | running=%v netDown=%v smart-routing=%v | mixed port %d", time.Now().Format("2006-01-02 15:04:05"), running, netDown, bypass, mixed)
	if running {
		a.mu.Lock()
		w("active server: %s | live delay %d ms", a.nameOf(active), a.liveMS)
		a.mu.Unlock()
	}
	w("servers: %d", len(nodes))

	// 1. name resolution
	w("\n[DNS]")
	for _, h := range []string{"www.gstatic.com", "www.baidu.com"} {
		t0 := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		ips, err := net.DefaultResolver.LookupHost(ctx, h)
		cancel()
		if err != nil {
			w("  %s: FAILED %v", h, err)
		} else {
			w("  %s: %s (%d ms)", h, strings.Join(ips[:min(len(ips), 3)], ","), time.Since(t0).Milliseconds())
		}
	}

	// 2. can the servers be reached directly?
	w("\n[Server reachability, direct]")
	type res struct{ line string }
	n := min(len(nodes), 12)
	out := make([]string, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			nd := nodes[i]
			if nd.UDP {
				out[i] = fmt.Sprintf("  %-22s %s:%d  (UDP based, not checked)", short(nd.Name), nd.Server, nd.Port)
				return
			}
			t0 := time.Now()
			c, err := net.DialTimeout("tcp", net.JoinHostPort(nd.Server, fmt.Sprint(nd.Port)), 4*time.Second)
			if err != nil {
				out[i] = fmt.Sprintf("  %-22s %s:%d  FAILED %v", short(nd.Name), nd.Server, nd.Port, trimErr(err))
				return
			}
			c.Close()
			out[i] = fmt.Sprintf("  %-22s %s:%d  ok %d ms", short(nd.Name), nd.Server, nd.Port, time.Since(t0).Milliseconds())
		}(i)
	}
	wg.Wait()
	for _, l := range out {
		w("%s", l)
	}
	if len(nodes) > n {
		w("  ... and %d more", len(nodes)-n)
	}

	// 3. what the engine measured
	if running {
		good, bad := 0, 0
		for _, d := range delays {
			if d > 0 {
				good++
			} else {
				bad++
			}
		}
		w("\n[Engine tests] %d servers answered, %d did not", good, bad)
		for _, m := range derrs {
			w("  last error - %s", m)
		}
		t0 := time.Now()
		resp, err := proxyClient(mixed, 8*time.Second).Get(testURL)
		if err != nil {
			w("[Through the proxy] %s FAILED %v", testURL, trimErr(err))
		} else {
			resp.Body.Close()
			w("[Through the proxy] %s -> %d in %d ms", testURL, resp.StatusCode, time.Since(t0).Milliseconds())
		}
		t0 = time.Now()
		resp, err = proxyClient(mixed, 8*time.Second).Get("https://www.gstatic.com/generate_204")
		if err != nil {
			w("[Through the proxy] https://www.gstatic.com/generate_204 FAILED %v", trimErr(err))
		} else {
			resp.Body.Close()
			w("[Through the proxy] https://www.gstatic.com/generate_204 -> %d in %d ms", resp.StatusCode, time.Since(t0).Milliseconds())
		}
	}

	w("\n[Engine log, last lines]\n%s", tailFile(coreLogPath(), 14))
	if p := os.Getenv("SHARKOXY_APPLOG"); p != "" {
		w("\n[App log, last lines]\n%s", tailFile(p, 14))
	}
	return b.String()
}

func short(s string) string {
	r := []rune(s)
	if len(r) > 20 {
		return string(r[:20])
	}
	return s
}

func trimErr(err error) string {
	s := err.Error()
	if len(s) > 160 {
		s = s[:160]
	}
	return s
}
