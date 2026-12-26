package main

// Stability engine: choosing the server, keeping it healthy, and recovering from failures.
//
//  connect      initialSelect: time all servers, pick the fastest, prove it carries traffic, only then set the system proxy
//  health loop  every 8s check the live server; two failures in a row -> fail over to the next best at once
//  scheduler    light re-test of the best few every CheckSecs, full re-test every 10 min and after sleep/network return
//  core crash   recoverCore restarts the core with back-off instead of giving up
//  no internet  never blames the servers for a dead local network and never flaps

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"
)

var netProbeURLs = []string{
	"http://connect.rom.miui.com/generate_204",
	"http://www.msftconnecttest.com/connecttest.txt",
	"http://www.baidu.com",
}

// netUp reports whether the PC itself has internet (checked WITHOUT the proxy).
func netUp() bool {
	if os.Getenv("SHARKOXY_NETCHECK") == "off" {
		return true
	}
	c := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res := make(chan bool, len(netProbeURLs))
	for _, u := range netProbeURLs {
		go func(u string) {
			resp, err := c.Get(u)
			if err == nil {
				resp.Body.Close()
			}
			res <- err == nil
		}(u)
	}
	for range netProbeURLs {
		if <-res {
			return true
		}
	}
	return false
}

func (a *App) setNet(down bool) {
	a.mu.Lock()
	if a.netDown != down {
		log.Printf("network %s", map[bool]string{true: "is down", false: "is back"}[down])
		if down {
			a.noteLocked("warn", "No internet", "Your network is down. Sharkoxy will keep checking")
		} else {
			a.noteLocked("ok", "Internet is back", "")
		}
	}
	a.netDown = down
	a.mu.Unlock()
}

func (a *App) closeConnections() {
	_ = a.apiCall("DELETE", "/connections", nil, 3*time.Second, nil)
}

// measure times one node through the real proxy path. Zero/negative = failed.
func (a *App) measure(id, testURL string) int { return a.measureT(id, testURL, 4500) }

func (a *App) measureT(id, testURL string, timeoutMS int) int {
	var r struct {
		Delay int `json:"delay"`
	}
	q := "/proxies/" + url.PathEscape(id) + "/delay?url=" + url.QueryEscape(testURL) + "&timeout=" + itoa(timeoutMS)
	err := a.apiCall("GET", q, nil, time.Duration(timeoutMS)*time.Millisecond+2500*time.Millisecond, &r)
	if err != nil || r.Delay <= 0 {
		if err != nil {
			a.noteDelayErr(id, err)
		}
		return -1
	}
	return r.Delay
}

// measureMany times the given nodes once, 8 at a time (never hundreds at once: that skews the numbers
// and competes with the person's own traffic).
func (a *App) measureMany(ids []string, testURL string) []int {
	got := make([]int, len(ids))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for i, id := range ids {
		wg.Add(1)
		go func(i int, id string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			got[i] = a.measure(id, testURL)
		}(i, id)
	}
	wg.Wait()
	return got
}

// noteSample feeds one successful latency sample into the server's record.
func (a *App) noteSample(id string, ms int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if s := a.statLocked(id); s != nil {
		s.addLat(ms, time.Now())
		a.delays[id] = int(s.Lat + 0.5)
	}
}

// noteFail marks a server as not answering for now.
func (a *App) noteFail(id string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if s := a.statLocked(id); s != nil {
		s.addFail()
	}
	a.delays[id] = -1
}

func (a *App) allIDs() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	var ids []string
	for _, n := range a.nodes {
		if a.inCfg[n.ID] {
			ids = append(ids, n.ID)
		}
	}
	return ids
}

// lightIDs: the active server, the 8 best known ones and a few never-tested ones.
func (a *App) lightIDs() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	seen := map[string]bool{}
	var ids []string
	add := func(id string) {
		if id != "" && !seen[id] && a.inCfg[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	add(a.active)
	for i, r := range a.rankedLocked(time.Now()) {
		if i >= 8 {
			break
		}
		add(r.id)
	}
	fresh := 0
	for _, n := range a.nodes {
		if _, tested := a.delays[n.ID]; !tested && fresh < 4 {
			add(n.ID)
			fresh++
		}
	}
	return ids
}

// runTest times ids over several passes; every answer is a sample for the server's smoothed record.
// A server that failed every pass while others answered is out for now. The selector is re-evaluated
// after every pass.
func (a *App) runTest(ids []string, passes int, testURL string) bool {
	answered := map[string]bool{}
	anyEver := false
	for pass := 0; pass < passes; pass++ {
		got := a.measureMany(ids, testURL)
		ok := false
		for i, id := range ids {
			if got[i] > 0 {
				ok = true
				answered[id] = true
				a.noteSample(id, got[i])
			}
		}
		anyEver = anyEver || ok
		a.mu.Lock()
		running := a.running
		a.mu.Unlock()
		if !running {
			return anyEver
		}
		if ok && pass < passes-1 {
			a.pickBest()
		}
	}
	if anyEver { // others answered, so the network is fine: the silent ones are dead (for now)
		for _, id := range ids {
			if !answered[id] {
				a.noteFail(id)
			}
		}
		a.mu.Lock()
		a.saveStatsLocked()
		a.mu.Unlock()
		a.pickBest()
	}
	return anyEver
}

// testAll re-tests servers. full = every server; otherwise only the likely candidates. 2 passes each.
func (a *App) testAll(full bool) {
	a.mu.Lock()
	if !a.running || a.testing {
		a.mu.Unlock()
		return
	}
	a.testing = true
	testURL := a.set.TestURL
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.testing = false
		a.mu.Unlock()
		a.refresh()
	}()

	ids := a.lightIDs()
	if full || len(ids) == 0 {
		ids = a.allIDs()
	}
	for attempt := 0; attempt < 3; attempt++ {
		if a.runTest(ids, 2, testURL) {
			a.setNet(false)
			return
		}
		a.mu.Lock()
		still := a.running
		a.mu.Unlock()
		if !still {
			return
		}
		if !netUp() { // not the servers' fault: keep what we know, the scheduler retries when the network returns
			a.setNet(true)
			return
		}
		a.setNet(false)
		time.Sleep(3 * time.Second)
	}
	for _, id := range ids {
		a.noteFail(id)
	}
}

// switchTo moves traffic to a node. killOld also closes connections that were riding the dead node.
func (a *App) switchTo(id string, killOld bool) error { return a.switchWhy(id, killOld, "") }

// switchWhy is switchTo with the plain-language reason shown in Activity ("" = the default reason).
func (a *App) switchWhy(id string, killOld bool, why string) error {
	if err := a.apiCall("PUT", "/proxies/proxy", map[string]string{"name": id}, 5*time.Second, nil); err != nil {
		return err
	}
	a.mu.Lock()
	prev := a.active
	a.active = id
	a.lastSwitch = time.Now()
	if prev != id {
		a.exitIP = exitView{}
	}
	for _, n := range a.nodes {
		if n.ID == id {
			a.sf.LastGood = n.Key
		}
	}
	a.saveStatsLocked()
	if prev != "" && prev != id {
		a.swSeq++
		a.swInfo = &switchView{Seq: a.swSeq, From: a.nameOf(prev), To: a.nameOf(id), MS: a.delays[id], Dead: killOld}
		reason := "A faster server was found"
		if killOld {
			reason = "The old server stopped answering"
		}
		if why != "" {
			reason = why
		}
		a.noteLocked("switch", "Switched to "+a.nameOf(id), reason)
	}
	a.mu.Unlock()
	if killOld {
		a.closeConnections()
	}
	if prev != "" && prev != id {
		go a.lookupExit()
	}
	return nil
}

// pickBest moves the selector to the best working server unless the user pinned one. A dead current
// server is replaced at once; a working one only for a clear, measured and lasting gain (see score.go).
// Every candidate is re-verified through the server itself before traffic moves.
func (a *App) pickBest() {
	a.switchMu.Lock()
	defer a.switchMu.Unlock()
	a.mu.Lock()
	if !a.running || a.userPin != "" {
		a.mu.Unlock()
		return
	}
	now := time.Now()
	cur := a.active
	curAlive := cur != "" && a.delays[cur] > 0
	killOld := cur != "" && a.delays[cur] < 0
	ranked := a.rankedLocked(now)
	try := a.hyst.decide(now, cur, curAlive, ranked)
	why := ""
	if len(try) == 0 && curAlive {
		if to := a.hyst.rescue(now, cur, ranked); to != "" {
			try = []string{to}
			why = fmt.Sprintf("%s downloaded at only %.1f Mbit/s in two speed tests in a row, so Sharkoxy moved to %s, which tested at %.1f Mbit/s with a good ping",
				a.nameOf(cur), a.statLocked(cur).Mbps, a.nameOf(to), a.statLocked(to).Mbps)
		}
	}
	testURL := a.set.TestURL
	a.mu.Unlock()

	for _, id := range try {
		ms := a.measure(id, testURL)
		if ms <= 0 { // looked good earlier; confirm before moving traffic
			a.noteFail(id)
			continue
		}
		a.noteSample(id, ms)
		if err := a.switchWhy(id, killOld, why); err == nil {
			a.mu.Lock()
			if why != "" {
				a.hyst.rescued(now, cur)
			} else if curAlive {
				a.hyst.lastOpt, a.hyst.betterID = now, ""
			}
			a.mu.Unlock()
			log.Printf("switched to %s (%d ms), previous %q (alive %v)", id, ms, cur, curAlive)
		}
		return
	}
}

// knownBestLocked: up to n servers ranked by what earlier sessions measured, excluding skip (a.mu held).
func (a *App) knownBestLocked(n int, skip string) []string {
	var ids []string
	var stats []*nodeStat
	for _, nd := range a.nodes {
		if s := a.sf.Stats[nd.Key]; s != nil && s.N > 0 && nd.ID != skip && a.inCfg[nd.ID] {
			c := *s
			c.Fails = 0 // an old session's failure is not today's
			ids, stats = append(ids, nd.ID), append(stats, &c)
		}
	}
	var out []string
	for _, r := range rank(ids, stats, time.Now()) {
		if len(out) == n {
			break
		}
		out = append(out, r.id)
	}
	return out
}

// race checks ids at the same time and returns the first that answers (late answers are still recorded).
func (a *App) race(ids []string, testURL string, timeoutMS int) string {
	type res struct {
		id string
		ms int
	}
	ch := make(chan res, len(ids))
	for _, id := range ids {
		go func(id string) { ch <- res{id, a.measureT(id, testURL, timeoutMS)} }(id)
	}
	for i := range ids {
		r := <-ch
		if r.ms > 0 {
			a.noteSample(r.id, r.ms)
			go func(rest int) {
				for ; rest > 0; rest-- {
					if r := <-ch; r.ms > 0 {
						a.noteSample(r.id, r.ms)
					}
				}
			}(len(ids) - i - 1)
			return r.id
		}
	}
	return ""
}

// firstAnswers tests ids 8 at a time and returns as soon as k servers have answered (or all were tried);
// no new tests start after that, the rest are covered by the background test. Samples are recorded.
func (a *App) firstAnswers(ids []string, testURL string, k int) int {
	if len(ids) == 0 {
		return 0
	}
	var mu sync.Mutex
	ok, left := 0, len(ids)
	done := make(chan struct{})
	var once sync.Once
	go func() {
		sem := make(chan struct{}, 8)
		for _, id := range ids {
			select {
			case <-done:
				return
			case sem <- struct{}{}:
			}
			go func(id string) {
				defer func() { <-sem }()
				ms := a.measure(id, testURL)
				if ms > 0 {
					a.noteSample(id, ms)
				}
				mu.Lock()
				left--
				if ms > 0 {
					ok++
				}
				reached := ok >= k || left == 0
				mu.Unlock()
				if reached {
					once.Do(func() { close(done) })
				}
			}(id)
		}
	}()
	<-done
	mu.Lock()
	defer mu.Unlock()
	return ok
}

// initialSelect runs at connect: it must end with a server that carries traffic, or an error.
// Fast path: the server that worked last time (one ~0.5 s check), then the best servers we know about,
// raced. Only when neither works is every server tested first. The full test runs afterwards, in the
// background (refine).
func (a *App) initialSelect() error {
	a.mu.Lock()
	a.testing = true
	testURL := a.set.TestURL
	first := a.userPin
	if first == "" {
		first = a.idOfKeyLocked(a.sf.LastGood)
	}
	known := a.knownBestLocked(8, first)
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.testing = false
		a.mu.Unlock()
	}()
	use := func(id string) error {
		if err := a.switchTo(id, false); err != nil {
			return err
		}
		a.setNet(false)
		a.refresh()
		return nil
	}

	if first != "" {
		if ms := a.measureT(first, testURL, 2500); ms > 0 {
			a.noteSample(first, ms)
			return use(first)
		}
		a.noteFail(first)
		a.mu.Lock()
		if a.userPin == first && a.restart != 99 {
			a.userPin = "" // the pinned server does not answer: automatic (the choice stays for next time)
			a.noteLocked("warn", "Your chosen server is not answering", "Sharkoxy picked another one")
		}
		a.mu.Unlock()
	}
	if a.cancelled() {
		return errCancelled
	}
	if id := a.race(known, testURL, 3000); id != "" {
		return use(id)
	}

	ids := a.allIDs()
	okCount := 0
	for attempt := 0; attempt < 3 && okCount == 0; attempt++ {
		if attempt > 0 {
			time.Sleep(3 * time.Second)
		}
		if a.cancelled() {
			return errCancelled
		}
		okCount = a.firstAnswers(ids, testURL, 3)
	}
	if a.cancelled() {
		return errCancelled
	}
	if okCount == 0 {
		if !netUp() {
			a.setNet(true)
			return errors.New("no internet connection - will keep trying")
		}
		return fmt.Errorf("none of the %d servers answered. Update the subscription or check that it is still valid", len(ids))
	}
	a.setNet(false)
	a.pickBest() // nothing active yet, so this takes the best and verifies it
	a.refresh()
	a.mu.Lock()
	active := a.active
	a.mu.Unlock()
	if active == "" {
		return errors.New("no server could be verified. Sharkoxy will keep trying")
	}
	return nil
}

// refine runs after connecting: a real request through our own port, the full test, then speed tests.
func (a *App) refine() {
	if !a.realProbe(7 * time.Second) {
		log.Println("note: the local proxy port did not answer the first request; continuing")
	}
	go a.lookupExit()
	a.testAll(true)
	a.probeThroughput(4)
}

// realProbe fetches the test URL through the local proxy port: the whole path the apps will use.
func (a *App) realProbe(max time.Duration) bool {
	a.mu.Lock()
	port, testURL := a.mixed, a.set.TestURL
	a.mu.Unlock()
	t0 := time.Now()
	resp, err := proxyClient(port, max).Get(testURL)
	if err != nil {
		return false
	}
	resp.Body.Close()
	a.mu.Lock()
	a.liveMS = int(time.Since(t0).Milliseconds())
	a.mu.Unlock()
	return true
}

// ---- health loop -------------------------------------------------------------------

// healthLoop watches the live server: one check every 8 s, and after a failed one a second look right away.
// Two in a row mean fail-over; while a server test fills the line it takes three. (It used to stand still
// during tests, so a server that died then was only noticed when the test ended, a minute or more later.)
func (a *App) healthLoop() {
	for range time.Tick(8 * time.Second) {
		a.checkLive()
	}
}

func (a *App) checkLive() {
	a.mu.Lock()
	watched := a.active
	a.mu.Unlock()
	for fails := 0; ; {
		a.mu.Lock()
		ok := a.running && a.busy == "" && a.active != "" && a.active == watched
		need := 2
		if a.testing {
			need = 3
		}
		testURL := a.set.TestURL
		a.mu.Unlock()
		if !ok {
			return
		}
		if a.realProbe(5*time.Second) || a.measureT(watched, testURL, 3000) > 0 { // second: the server answers, a local hiccup
			return
		}
		if fails++; fails >= need {
			break
		}
		time.Sleep(time.Second)
	}
	if !netUp() { // the PC itself is offline: not the server's fault. The scheduler takes over (fastestLoop)
		a.setNet(true)
		return
	}
	a.failover(watched)
}

func (a *App) failover(dead string) {
	a.mu.Lock()
	if a.active != dead || !a.running {
		a.mu.Unlock()
		return
	}
	if s := a.statLocked(dead); s != nil {
		s.addFail()
	}
	a.delays[dead] = -1
	if a.userPin == dead {
		a.userPin = "" // a pinned server that died: back to automatic
	}
	a.mu.Unlock()
	log.Printf("server %s stopped answering, failing over", dead)
	a.pickBest()

	a.mu.Lock()
	moved := a.active != dead
	a.mu.Unlock()
	if moved {
		go a.testAll(false) // refresh the candidate list in the background
		return
	}
	go a.testAll(true) // nothing verified: full test (also decides whether the local network is down)
}

// ---- scheduler -----------------------------------------------------------------------

func waitNet(max time.Duration) {
	end := time.Now().Add(max)
	for time.Now().Before(end) {
		if netUp() {
			return
		}
		time.Sleep(2 * time.Second)
	}
}

// fastestLoop keeps the choice fresh: light re-test every CheckSecs, full re-test every 10 minutes,
// after sleep, and when the network comes back.
func (a *App) fastestLoop() {
	now := time.Now()
	lastLight, lastFull, lastFresh, lastSys := now, now, now, now
	var badSince, lastRestart time.Time // no server verified although the PC has internet
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	for {
		resumed := false
		select {
		case <-tick.C:
		case <-a.wake: // wakeLoop saw the wall clock jump: the PC was asleep
			resumed = true
		}
		now := time.Now()

		a.mu.Lock()
		ok := a.running && a.busy == ""
		every := time.Duration(a.set.CheckSecs) * time.Second
		pinnedDead := a.userPin != "" && a.delays[a.userPin] < 0
		down := a.netDown
		untested := true
		for _, d := range a.delays {
			if d > 0 {
				untested = false
				break
			}
		}
		a.mu.Unlock()
		if !ok {
			continue
		}
		switch {
		case resumed:
			log.Println("woke from sleep: dropping stale connections and re-testing")
			a.closeConnections()
			waitNet(30 * time.Second)
			a.testAll(true)
			lastLight, lastFull = time.Now(), time.Now()
			continue
		case down:
			if netUp() {
				a.setNet(false)
				a.closeConnections()
				a.testAll(true)
				lastLight, lastFull = time.Now(), time.Now()
				if a.noneVerified() && time.Since(lastRestart) > time.Minute {
					lastRestart = time.Now()
					a.restartCore("network came back but no server answers")
				}
			} else if now.Sub(lastFresh) >= 30*time.Second {
				// our own probes may be blocked while the servers still work: try the servers
				lastFresh = now
				a.testAll(false)
			}
			continue
		}
		if pinnedDead {
			log.Println("pinned server stopped answering, back to auto")
			a.mu.Lock()
			a.userPin, a.pinned = "", false // the saved choice stays for the next connect
			a.mu.Unlock()
			a.pickBest()
		}
		if untested && now.Sub(lastFresh) >= 15*time.Second {
			// Everything failed while the PC itself is online: the core may be stuck on an old network
			// (Wi-Fi change, VPN, adapter reset). After 90 s, start it fresh.
			if badSince.IsZero() {
				badSince = now
			} else if now.Sub(badSince) > 90*time.Second && now.Sub(lastRestart) > 5*time.Minute && netUp() {
				lastRestart, badSince = now, time.Time{}
				a.restartCore("no server answered for 90 s while the internet is up")
				lastLight, lastFull, lastFresh = time.Now(), time.Now(), time.Now()
				continue
			}
		} else if !untested {
			badSince = time.Time{}
		}
		if now.Sub(lastSys) >= 30*time.Second {
			lastSys = now
			a.assertSysProxy()
		}
		switch {
		case untested && now.Sub(lastFresh) >= 15*time.Second:
			lastFresh = now
			a.testAll(true)
			lastLight, lastFull = time.Now(), time.Now()
		case now.Sub(lastFull) >= 10*time.Minute:
			a.testAll(true)
			a.probeThroughput(3)
			lastLight, lastFull = time.Now(), time.Now()
		case now.Sub(lastLight) >= every:
			a.testAll(false)
			lastLight = time.Now()
		}
	}
}

// assertSysProxy puts the system proxy back if something else changed it (max 3 times per session).
func (a *App) assertSysProxy() {
	a.mu.Lock()
	if time.Since(a.proxyFixAt) > 10*time.Minute {
		a.proxyFixes = 0 // up to 3 repairs per 10 minutes, not 3 per session
	}
	want := a.set.SysProxy && a.running && a.proxyFixes < 3
	addr := fmt.Sprintf("127.0.0.1:%d", a.mixed)
	a.mu.Unlock()
	if !want || sysProxyIs(addr) {
		return
	}
	log.Println("system proxy was changed by another program, restoring it")
	a.mu.Lock()
	a.proxyFixes++
	a.proxyFixAt = time.Now()
	a.mu.Unlock()
	applySysProxy(true, addr)
}

// ---- core crash recovery ---------------------------------------------------------------

// recoverCore restarts the core after an unexpected exit, with back-off (1.5 s ... 60 s). It keeps trying until
// the person disconnects or someone else has reconnected, because a long session should heal by itself.
func (a *App) recoverCore() {
	for attempt := 0; ; attempt++ {
		d := 1500 * time.Millisecond << uint(min(attempt, 6))
		if d > 60*time.Second {
			d = 60 * time.Second
		}
		time.Sleep(d)
		a.mu.Lock()
		gone := a.restart == 99 || a.running || len(a.nodes) == 0 // user disconnected, or someone already reconnected
		a.mu.Unlock()
		if gone {
			return
		}
		if attempt >= 3 {
			waitNet(20 * time.Second)
		}
		if a.begin("reconnecting") != nil {
			continue
		}
		err := a.connect()
		if err != nil {
			a.mu.Lock()
			keep := a.set.Block && a.restart != 99
			a.mu.Unlock()
			a.stop(keep)
		}
		a.end()
		if err == nil {
			log.Printf("core restarted after crash (attempt %d)", attempt+1)
			a.note("ok", "Engine is back", "")
			return
		}
		log.Println("core restart failed:", err)
		if attempt == 7 {
			a.setErr(errors.New("The core keeps stopping, still trying: " + tailFile(coreLogPath(), 2)))
		}
	}
}

// noneVerified: no server currently has a good delay.
func (a *App) noneVerified() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, d := range a.delays {
		if d > 0 {
			return false
		}
	}
	return true
}

// restartCore starts the core again (keeps the system proxy and settings) to clear a stuck state.
func (a *App) restartCore(why string) {
	log.Println("restarting the core:", why)
	if a.begin("reconnecting") != nil {
		return
	}
	err := a.reconnectOrRecover()
	a.end()
	if err != nil {
		log.Println("restart failed:", err)
	}
}

func coreLogPath() string { return dataDir + string(os.PathSeparator) + "core.log" }

type switchView struct {
	Seq  int    `json:"seq"`
	From string `json:"from"`
	To   string `json:"to"`
	MS   int    `json:"ms"`
	Dead bool   `json:"dead"` // the old server stopped working (as opposed to a faster one being found)
}

// nameOf returns a server's display name (a.mu must be held).
func (a *App) nameOf(id string) string {
	for _, n := range a.nodes {
		if n.ID == id {
			return n.Name
		}
	}
	return id
}
