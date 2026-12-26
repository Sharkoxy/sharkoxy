package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// ---- metric container ----
// A metric is measured in rounds. Within each round the paths are interleaved in Order, so
// "direct, app, raw, app, raw, direct" cancels out short-term line noise. -1 = failed sample.

type metric struct {
	Unit        string      `json:"unit"`
	LowerBetter bool        `json:"lowerBetter"`
	Order       []string    `json:"order"`
	Rounds      [][]float64 `json:"rounds"`
	Fails       int         `json:"fails"`
	Median      float64     `json:"median"`
	Worst       float64     `json:"worst"`
}

func newMetric(unit string, lower bool, order []string) *metric {
	return &metric{Unit: unit, LowerBetter: lower, Order: append([]string(nil), order...)}
}

func (m *metric) add(vals []float64) {
	for _, v := range vals {
		if v < 0 {
			m.Fails++
		}
	}
	m.Rounds = append(m.Rounds, append([]float64(nil), vals...))
}

func positives(v []float64) []float64 {
	out := make([]float64, 0, len(v))
	for _, x := range v {
		if x >= 0 {
			out = append(out, x)
		}
	}
	return out
}

func (m *metric) finish() {
	var all []float64
	for _, r := range m.Rounds {
		all = append(all, positives(r)...)
	}
	m.Median = round2(median(all))
	if len(all) > 0 {
		if m.LowerBetter {
			m.Worst = round2(pct(all, 1))
		} else {
			m.Worst = round2(pct(all, 0))
		}
	}
}

func (m *metric) roundMedian(i int) float64 {
	if i < 0 || i >= len(m.Rounds) {
		return 0
	}
	return median(positives(m.Rounds[i]))
}

func (m *metric) pathValues(path string) []float64 {
	var idx []int
	for i, p := range m.Order {
		if p == path {
			idx = append(idx, i)
		}
	}
	var out []float64
	for _, r := range m.Rounds {
		for _, i := range idx {
			if i < len(r) && r[i] >= 0 {
				out = append(out, r[i])
			}
		}
	}
	return out
}

func (m *metric) pathMedian(path string) float64 { return round2(median(m.pathValues(path))) }

// ---- HTTP primitives ----

type dlResult struct {
	TTFB  float64 // ms to first byte
	Mbps  float64
	Bytes int64
}

// dl downloads at most capBytes. It never exceeds the client's timeout (hard cap 20 s).
func dl(c *client, u string, capBytes int64, ranged bool) (dlResult, error) {
	var out dlResult
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return out, err
	}
	if ranged {
		req.Header.Set("Range", fmt.Sprintf("bytes=0-%d", capBytes-1))
	}
	t0 := time.Now()
	resp, err := c.c.Do(req)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return out, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	out.TTFB = ms(time.Since(t0))
	t1 := time.Now()
	n, err := io.Copy(io.Discard, io.LimitReader(resp.Body, capBytes))
	el := time.Since(t1).Seconds()
	if el <= 0 {
		el = 0.001
	}
	out.Bytes = n
	out.Mbps = float64(n) * 8 / 1e6 / el
	if err != nil && n == 0 {
		return out, err
	}
	return out, nil
}

// smallReq: fresh connection each time (DisableKeepAlives client). Returns ms per success.
func smallReq(c *client, u string, n int) ([]float64, int) {
	var got []float64
	fails := 0
	for i := 0; i < n; i++ {
		t0 := time.Now()
		resp, err := c.c.Get(u)
		if err != nil {
			fails++
			continue
		}
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		_ = resp.Body.Close()
		got = append(got, ms(time.Since(t0)))
	}
	return got, fails
}

// warmReq: one kept-alive connection, a warmup, then n timed requests (no handshake).
func warmReq(c *client, u string, n int) ([]float64, int) {
	if resp, err := c.c.Get(u); err == nil {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		_ = resp.Body.Close()
	}
	var got []float64
	fails := 0
	for i := 0; i < n; i++ {
		t0 := time.Now()
		resp, err := c.c.Get(u)
		if err != nil {
			fails++
			continue
		}
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		_ = resp.Body.Close()
		got = append(got, ms(time.Since(t0)))
	}
	return got, fails
}

func upload(c *client, u string, n int64) (float64, int64, error) {
	body := bytes.NewReader(make([]byte, n))
	req, err := http.NewRequest("POST", u, body)
	if err != nil {
		return 0, 0, err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	t0 := time.Now()
	resp, err := c.c.Do(req)
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return 0, 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
	el := time.Since(t0).Seconds()
	if el <= 0 {
		el = 0.001
	}
	return float64(n) * 8 / 1e6 / el, n, nil
}

// trace: exit country only. No IP or host is printed.
func trace(c *client, u string) (string, error) {
	resp, err := c.c.Get(u)
	if err != nil {
		return "", err
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	_ = resp.Body.Close()
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "loc=") {
			return strings.TrimSpace(l[4:]), nil
		}
	}
	return "", fmt.Errorf("no loc in trace")
}

// dnsDirect measures local resolution. Proxied paths resolve remotely (the proxy does it), so
// they are reported as n/a rather than inventing a number.
func dnsDirect(names []string, warm bool) ([]float64, int) {
	r := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		d := net.Dialer{Timeout: 4 * time.Second}
		return d.DialContext(ctx, network, address)
	}}
	var got []float64
	fails := 0
	for _, name := range names {
		t0 := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, err := r.LookupHost(ctx, name)
		cancel()
		if err != nil {
			fails++
			continue
		}
		got = append(got, ms(time.Since(t0)))
	}
	_ = warm
	return got, fails
}

// longFlow holds one throttled stream open at about 0.5 Mbit/s and counts cuts and stalls.
func longFlow(c *client, u string, seconds int) (cuts int, stalls int, bytesUsed int64) {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return 1, 0, 0
	}
	t0 := time.Now()
	resp, err := c.c.Do(req)
	if err != nil {
		return 1, 0, 0
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return 1, 0, 0
	}
	buf := make([]byte, 6250) // 6250 B / 100 ms = 0.5 Mbit/s
	deadline := t0.Add(time.Duration(seconds) * time.Second)
	for time.Now().Before(deadline) {
		rt := time.Now()
		n, err := io.ReadFull(resp.Body, buf)
		bytesUsed += int64(n)
		d := time.Since(rt)
		if d > 2*time.Second {
			stalls++
		}
		if err != nil {
			cuts++
			return
		}
		if left := 100*time.Millisecond - d; left > 0 {
			time.Sleep(left)
		}
	}
	return
}
