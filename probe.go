package main

// Throughput probe: a short, capped download through one chosen server, without touching the person's
// traffic. The engine has a second selector ("sharkoxy-probe") behind its own local port; we point it at
// the server under test and download through that port, so the main selector never moves.

import (
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

const (
	probeSelector = "sharkoxy-probe"
	probeDownURL  = "https://speed.cloudflare.com/__down?bytes=2000000" // 2 MB per test
	probeMaxTime  = 6 * time.Second
	probeDayCap   = 60 << 20 // at most 60 MB of speed tests per day
	probeUserBusy = 250_000  // bytes/s: above this the person is downloading, so we do not compete
	probeStale    = 30 * time.Minute
	probeRecheck  = 3 * time.Minute
)

// probeThroughput speed-tests up to n servers: the current one if its figure is old, then the best-ranked
// candidates whose speed is unknown or older than probeStale. One at a time, never while the person is
// busy, within the daily cap. Then the selector is re-evaluated.
func (a *App) probeThroughput(n int) {
	a.mu.Lock()
	now := time.Now()
	var ids []string
	if a.probeOKLocked(now) {
		stale := func(id string) bool {
			s := a.statLocked(id)
			age := now.Sub(s.MbpsAt)
			// unknown, old, or a single sample that needs a second opinion (one sample is mostly noise)
			return s != nil && (!s.mbpsKnown(now) || age > probeStale || (s.MbpsN < 2 && age > probeRecheck))
		}
		// one slow sample of the active server: get the second opinion soon (speed safety net, score.go)
		slowRecheck := false
		if s := a.statLocked(a.active); s != nil && a.hyst.slowPending(a.active) {
			slowRecheck = now.Sub(s.MbpsAt) > probeRecheck
		}
		if a.active != "" && a.delays[a.active] > 0 && (stale(a.active) || slowRecheck) {
			ids = append(ids, a.active)
		}
		for _, r := range a.rankedLocked(now) {
			if len(ids) >= n {
				break
			}
			if r.id != a.active && stale(r.id) {
				ids = append(ids, r.id)
			}
		}
	}
	port := a.probePort
	a.mu.Unlock()
	if len(ids) == 0 {
		return
	}
	for i, id := range ids {
		if i > 0 {
			// The traffic counter is a per-second rate that includes our own last test: let it settle so only
			// the person.s traffic decides whether we may go on.
			time.Sleep(1500 * time.Millisecond)
		}
		a.mu.Lock()
		ok := a.probeOKLocked(time.Now())
		a.mu.Unlock()
		if !ok {
			break
		}
		if err := a.apiCall("PUT", "/proxies/"+probeSelector, map[string]string{"name": id}, 5*time.Second, nil); err != nil {
			log.Println("speed test:", err)
			return
		}
		mbps, got := downloadRate(port, probeDownURL, probeMaxTime)
		a.mu.Lock()
		a.sf.ProbeBytes += got
		if s := a.statLocked(id); s != nil && got > 0 {
			now := time.Now()
			s.addMbps(mbps, now)
			a.hyst.noteSpeed(a.active, id, mbps, slowFloor(a.rankedLocked(now), now))
		}
		a.mu.Unlock()
	}
	a.mu.Lock()
	a.saveStatsLocked()
	a.mu.Unlock()
	a.pickBest()
}

// probeOKLocked: connected, automatic, the person is not downloading, and today's cap is not used up.
func (a *App) probeOKLocked(now time.Time) bool {
	if day := now.Format("2006-01-02"); a.sf.Day != day {
		a.sf.Day, a.sf.ProbeBytes = day, 0
	}
	return a.running && a.probePort > 0 && a.userPin == "" && a.down < probeUserBusy && a.sf.ProbeBytes < probeDayCap
}

// downloadRate fetches u through the local proxy port for at most max and returns the transfer rate in
// Mbit/s measured from the first byte (so the server's latency is not counted twice) and the bytes read.
// A server that stalls gets a low figure; one that fails before any byte gets no figure (0 bytes).
func downloadRate(port int, u string, max time.Duration) (float64, int64) {
	pu, _ := url.Parse("http://127.0.0.1:" + itoa(port))
	c := &http.Client{Timeout: max + 2*time.Second, Transport: &http.Transport{Proxy: http.ProxyURL(pu), DisableKeepAlives: true}}
	t0 := time.Now()
	resp, err := c.Get(u)
	if err != nil {
		return 0, 0
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, 0
	}
	buf := make([]byte, 32<<10)
	var got int64
	var first time.Time
	for time.Since(t0) < max {
		n, err := resp.Body.Read(buf)
		if n > 0 && first.IsZero() {
			first = time.Now()
		}
		got += int64(n)
		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}
	}
	if got == 0 {
		return 0, 0
	}
	span := time.Since(first)
	if span < 50*time.Millisecond {
		span = time.Since(t0)
	}
	return float64(got*8) / 1e6 / span.Seconds(), got
}
