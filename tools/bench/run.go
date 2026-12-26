package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type profile struct {
	rounds, smallN, warmN, longSecs, delayServers, delaySamples, perServerCount int
	dlBytes, perServerBytes, uploadBytes                                        int64
	uploadRep                                                                   int
}

func profileFor(name string) profile {
	if name == "full" {
		return profile{rounds: 5, smallN: 30, warmN: 30, longSecs: 600,
			delayServers: 60, delaySamples: 5, perServerCount: 15,
			dlBytes: 5_000_000, perServerBytes: 2_000_000, uploadBytes: 2_000_000, uploadRep: 3}
	}
	return profile{rounds: 5, smallN: 10, warmN: 10, longSecs: 90,
		delayServers: 10, delaySamples: 5, perServerCount: 8,
		dlBytes: 1_500_000, perServerBytes: 1_000_000}
}

func (p profile) estimate(orderLen int) int64 {
	n := int64(p.rounds*orderLen)*p.dlBytes +
		int64(p.perServerCount)*p.perServerBytes +
		int64(p.uploadRep*3)*p.uploadBytes +
		int64(p.longSecs)*62500 // 0.5 Mbit/s
	return n
}

func (p profile) seconds(orderLen int) string {
	rough := p.rounds*(orderLen*3+p.smallN/p.rounds*orderLen/10) + p.longSecs + p.perServerCount*4
	return fmt.Sprintf("%d-%d min", rough/60, rough/60+3)
}

// run is the JSON format written for every measurement. Every field is aggregate: no names,
// hosts, links or addresses are stored.
type run struct {
	Context          runContext         `json:"context"`
	Metrics          map[string]*metric `json:"metrics"`
	Servers          []serverResult     `json:"servers"`
	Routing          map[string]string  `json:"routing"`
	Churn            churn              `json:"churn"`
	Notes            []string           `json:"notes"`
	EstimateBytes    int64              `json:"estimateBytes"`
	BytesUsed        int64              `json:"bytesUsed"`
	Overhead         float64            `json:"sharkoxyOverhead,omitempty"`
	SelectionRegret  float64            `json:"selectionRegret,omitempty"`
	ActiveThroughput float64            `json:"activeServerMbps,omitempty"`
	BestServer       string             `json:"bestServer,omitempty"`
}

func filterOrder(order []string, rawOK bool) []string {
	if rawOK {
		return order
	}
	var out []string
	for _, p := range order {
		if p != "raw" {
			out = append(out, p)
		}
	}
	return out
}

func cmdRun(o *opts) error {
	e, err := loadEngine(o)
	if err != nil {
		return err
	}
	t, err := o.loadTargets()
	if err != nil {
		return err
	}
	a := newAPI(o)
	p := profileFor(o.profile)
	if o.rounds > 0 {
		p.rounds = o.rounds
	}
	startSeq := 0
	if a.ok() {
		if s, err := a.state(); err == nil {
			startSeq = s.EvSeq
		}
	}
	activeTag := e.liveNow()
	ctx := buildContext(o, e, a)
	ctx.Active = hashID(activeTag)
	if activeTag == "" {
		ctx.Active = "unknown"
	}

	order := filterOrder([]string{"direct", "app", "raw", "app", "raw", "direct"},
		o.corePath() != "")
	est := p.estimate(len(order))
	fmt.Printf("== Sharkoxy bench %s | profile=%s label=%s ==\n", ctx.Time, o.profile, o.label)
	fmt.Printf("   servers=%d app port=%d active=%s core=%s\n", ctx.ServerCount, ctx.AppPort, ctx.Active, ctx.CoreVersion)
	fmt.Printf("   estimate: ~%.0f MB of subscription data, ~%s; paths: %v\n",
		float64(est)/1e6, p.seconds(len(order)), order)
	if !a.ok() {
		fmt.Println("   note: no --token, so event-log churn is unavailable (active-server polling still works)")
	}

	r := &run{Context: ctx, Metrics: map[string]*metric{}, Routing: map[string]string{}}
	addNote := func(f string, v ...any) { r.Notes = append(r.Notes, fmt.Sprintf(f, v...)) }
	newM := func(name, unit string, lower bool, ord []string) *metric {
		m := newMetric(unit, lower, ord)
		r.Metrics[name] = m
		return m
	}

	// ---- shadow core (raw path) ----
	var sh *shadow
	if o.corePath() != "" {
		sh, err = startShadow(o, e)
		if err != nil {
			addNote("raw path unavailable: %s", trimErr(err))
			fmt.Println("   raw path unavailable:", trimErr(err))
			order = filterOrder(order, false)
		} else {
			defer sh.close()
			if activeTag != "" {
				if err := sh.sel(activeTag); err != nil {
					addNote("could not pin raw to the app's server: %s", trimErr(err))
				}
			} else {
				addNote("raw path is on the engine's default server (active unknown)")
			}
		}
	} else {
		addNote("raw path skipped: no sing-box core (use --core)")
		fmt.Println("   raw path skipped: no sing-box core (use --core)")
	}

	// ---- clients ----
	direct := newClient(0, 20*time.Second, false)
	appC := newClient(e.mixed, 20*time.Second, false)
	warmDirect := newClient(0, 12*time.Second, true)
	warmApp := newClient(e.mixed, 12*time.Second, true)
	var rawC, warmRaw *client
	if sh != nil {
		rawC = newClient(sh.mixed, 20*time.Second, false)
		warmRaw = newClient(sh.mixed, 12*time.Second, true)
	}
	defer func() {
		for _, c := range []*client{direct, appC, rawC, warmDirect, warmApp, warmRaw} {
			if c != nil {
				c.close()
			}
		}
	}()
	cl := func(path string) *client {
		switch path {
		case "direct":
			return direct
		case "app":
			return appC
		case "raw":
			return rawC
		}
		return nil
	}
	warm := func(path string) *client {
		switch path {
		case "direct":
			return warmDirect
		case "app":
			return warmApp
		case "raw":
			return warmRaw
		}
		return nil
	}
	shortOrder := []string{"direct", "app", "raw"}
	if sh == nil {
		shortOrder = []string{"direct", "app"}
	}

	// ---- metrics ----
	mSmall := newM("small.ms", "ms", true, order)
	mWarm := newM("warm.ms", "ms", true, order)
	mDown := newM("download.mbps", "Mbit/s", false, order)
	mTTFB := newM("download.ttfbMs", "ms", true, order)
	mDomestic := newM("domestic.mbps", "Mbit/s", false, []string{"direct"})
	mDNS := newM("dns.ms", "ms", true, []string{"direct"})
	mCuts := newM("longflow.cuts", "count", true, []string{"app"})
	mStalls := newM("longflow.stalls", "count", true, []string{"app"})
	var mUp *metric
	if p.uploadRep > 0 {
		mUp = newM("upload.mbps", "Mbit/s", false, shortOrder)
	}

	// ---- routing correctness + DNS (one-offs) ----
	for _, path := range shortOrder {
		if c := cl(path); c != nil {
			if country, err := trace(c, t.Trace); err == nil {
				r.Routing[path] = country
			} else {
				r.Routing[path] = "unavailable"
			}
		}
	}
	if got, fails := dnsDirect(t.DNSNames, false); len(got) > 0 {
		for _, v := range got {
			mDNS.add([]float64{v})
		}
		mDNS.Fails += fails
	}
	if got, fails := dnsDirect(t.DNSNames, true); len(got) > 0 {
		for _, v := range got {
			mDNS.add([]float64{v})
		}
		mDNS.Fails += fails
	}
	addNote("DNS is measured on the direct path only: proxied paths resolve at the remote server")

	// warm up kept-alive clients once, outside the timed rounds
	for _, path := range order {
		if c := warm(path); c != nil {
			warmReq(c, t.SmallWarm, 1)
		}
	}

	// ---- interleaved rounds ----
	perRound := p.smallN / p.rounds
	if perRound < 1 {
		perRound = 1
	}
	warmPer := p.warmN / p.rounds
	if warmPer < 1 {
		warmPer = 1
	}
	lastActive := activeTag
	switchSeen := 0
	for round := 0; round < p.rounds; round++ {
		smallVals := make([]float64, 0, len(order))
		warmVals := make([]float64, 0, len(order))
		downVals := make([]float64, 0, len(order))
		ttfbVals := make([]float64, 0, len(order))
		for _, path := range order {
			c := cl(path)
			if c == nil {
				smallVals, warmVals, downVals, ttfbVals =
					append(smallVals, -1), append(warmVals, -1), append(downVals, -1), append(ttfbVals, -1)
				continue
			}
			got, fails := smallReq(c, t.SmallForeign, perRound)
			if len(got) == 0 {
				smallVals = append(smallVals, -1)
			} else {
				smallVals = append(smallVals, median(got))
			}
			mSmall.Fails += fails

			w := warm(path)
			if w == nil {
				warmVals = append(warmVals, -1)
			} else {
				wg, wf := warmReq(w, t.SmallWarm, warmPer)
				if len(wg) == 0 {
					warmVals = append(warmVals, -1)
				} else {
					warmVals = append(warmVals, median(wg))
				}
				mWarm.Fails += wf
			}

			d, err := dl(c, t.downloadURL(p.dlBytes), p.dlBytes, false)
			r.BytesUsed += d.Bytes
			if err != nil && d.Bytes == 0 {
				downVals = append(downVals, -1)
				ttfbVals = append(ttfbVals, -1)
			} else {
				downVals = append(downVals, d.Mbps)
				ttfbVals = append(ttfbVals, d.TTFB)
			}
		}
		mSmall.add(smallVals)
		mWarm.add(warmVals)
		mDown.add(downVals)
		mTTFB.add(ttfbVals)

		if d, err := dl(direct, t.DomesticDown, p.dlBytes, true); err == nil || d.Bytes > 0 {
			r.BytesUsed += d.Bytes
			mDomestic.add([]float64{d.Mbps})
		} else {
			mDomestic.add([]float64{-1})
			addNote("domestic mirror did not answer directly: %s", trimErr(err))
		}

		if mUp != nil {
			for k := 0; k < p.uploadRep; k++ {
				vals := make([]float64, 0, len(shortOrder))
				for _, path := range shortOrder {
					if c := cl(path); c == nil {
						vals = append(vals, -1)
						continue
					} else if mbps, n, err := upload(c, t.Upload, p.uploadBytes); err != nil {
						vals = append(vals, -1)
					} else {
						vals = append(vals, mbps)
						r.BytesUsed += n
					}
				}
				mUp.add(vals)
			}
		}

		if now := e.liveNow(); now != "" && now != lastActive {
			switchSeen++
			lastActive = now
		}
		fmt.Printf("   round %d/%d done\n", round+1, p.rounds)
	}

	// ---- long-flow survival: app and raw, in parallel (2 flows, under the 4-flow cap) ----
	lfOrder := []string{"app"}
	lfPort := map[string]int{"app": e.mixed}
	if sh != nil {
		lfOrder = append(lfOrder, "raw")
		lfPort["raw"] = sh.mixed
	}
	type lfRes struct {
		cuts, stalls int
		n            int64
	}
	lf := map[string]lfRes{}
	var lfMu sync.Mutex
	var wg sync.WaitGroup
	fmt.Printf("   long-flow survival: %d s per path ...\n", p.longSecs)
	for _, path := range lfOrder {
		wg.Add(1)
		go func(path string) {
			defer wg.Done()
			c := newClient(lfPort[path], time.Duration(p.longSecs+30)*time.Second, true)
			defer c.close()
			cuts, stalls, n := longFlow(c, t.LongFlow, p.longSecs)
			lfMu.Lock()
			lf[path] = lfRes{cuts, stalls, n}
			r.BytesUsed += n
			lfMu.Unlock()
		}(path)
	}
	wg.Wait()
	cutVals := make([]float64, 0, len(lfOrder))
	stallVals := make([]float64, 0, len(lfOrder))
	for _, path := range lfOrder {
		v := lf[path]
		cutVals = append(cutVals, float64(v.cuts))
		stallVals = append(stallVals, float64(v.stalls))
	}
	mCuts.Order = lfOrder
	mStalls.Order = lfOrder
	mCuts.add(cutVals)
	mStalls.add(stallVals)

	// ---- per-server quality (bounded by the profile) ----
	var quality []serverResult
	if sh != nil {
		cands := pickServers(e, sh, p.delayServers, "spread")
		quality = sh.sampleDelays("http://www.gstatic.com/generate_204", cands, p.delaySamples, 12)
		// throughput on a bounded subset: top by median delay + a few spread across the rest
		thr := pickServers(e, sh, p.perServerCount, "top+jitter")
		best := 0.0
		bestHash := ""
		findQ := func(h string) *serverResult {
			for i := range quality {
				if quality[i].Hash == h {
					return &quality[i]
				}
			}
			return nil
		}
		for _, s := range thr {
			if err := sh.sel(s.tag); err != nil {
				continue
			}
			d, err := dl(newClient(sh.mixed, 20*time.Second, false), t.downloadURL(p.perServerBytes), p.perServerBytes, false)
			r.BytesUsed += d.Bytes
			h := hashID(s.tag)
			q := findQ(h)
			if q == nil {
				quality = append(quality, serverResult{Hash: h, Type: s.typ, CappedAt: int(p.perServerBytes)})
				q = findQ(h)
			}
			q.CappedAt = int(p.perServerBytes)
			if err == nil || d.Bytes > 0 {
				q.Mbps, q.TTFB = round2(d.Mbps), int(d.TTFB)
			}
			if q.Mbps > best {
				best, bestHash = q.Mbps, h
			}
		}
		r.BestServer = bestHash
		for i := range quality {
			if quality[i].Hash == hashID(activeTag) && quality[i].Mbps > 0 {
				r.ActiveThroughput = quality[i].Mbps
			}
		}
		if r.ActiveThroughput == 0 && mDown.pathMedian("app") > 0 {
			r.ActiveThroughput = mDown.pathMedian("app")
		}
		if best > 0 && r.ActiveThroughput > 0 {
			r.SelectionRegret = round2(r.ActiveThroughput / best)
		}
		if activeTag != "" {
			_ = sh.sel(activeTag) // restore, so nothing is left pointing at another server
		}
	} else {
		addNote("per-server quality skipped: no raw engine")
	}
	r.Servers = quality

	// ---- overhead and derived numbers ----
	if raw, app := mDown.pathMedian("raw"), mDown.pathMedian("app"); raw > 0 && app > 0 {
		r.Overhead = round2(app / raw)
	}
	r.Churn = churnSince(a, e, startSeq, activeTag)
	r.Churn.Switches += switchSeen
	if r.Churn.Switched {
		addNote("the app changed server during this run: results are flagged")
	}
	for _, m := range r.Metrics {
		m.finish()
	}
	r.EstimateBytes = est

	// ---- output ----
	if err := os.MkdirAll(o.out, 0o755); err != nil {
		return err
	}
	name := fmt.Sprintf("%s-%s.json", time.Now().Format("20060102-150405"), safeLabel(o.label))
	path := filepath.Join(o.out, name)
	b, _ := json.MarshalIndent(r, "", "  ")
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return err
	}
	printTable(r, path)
	return nil
}

func safeLabel(s string) string {
	var b []rune
	for _, c := range s {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			b = append(b, c)
		}
	}
	if len(b) == 0 {
		return "run"
	}
	return string(b)
}

// pickServers chooses a bounded, deterministic set of servers. mode "spread" takes an even
// spread; "top+jitter" takes the fastest ones plus the ends of the remainder.
func pickServers(e *engine, sh *shadow, n int, mode string) []serverRef {
	if n > 15 {
		n = 15
	}
	all := append([]serverRef(nil), e.servers...)
	if len(all) == 0 || n <= 0 {
		return nil
	}
	if mode == "spread" {
		if n >= len(all) {
			return all
		}
		out := make([]serverRef, 0, n)
		seen := map[int]bool{}
		for i := 0; i < n; i++ {
			k := i * (len(all) - 1) / (n - 1)
			if seen[k] {
				continue
			}
			seen[k] = true
			out = append(out, all[k])
		}
		return out
	}
	// rank by one delay sample from the shadow core, bounded to 40 probes
	probe := all
	if len(probe) > 40 {
		probe = probe[:40]
	}
	type scored struct {
		ref serverRef
		d   int
	}
	var sc []scored
	sc = make([]scored, len(probe))
	var pwg sync.WaitGroup
	sem := make(chan struct{}, 12)
	for i, s := range probe {
		pwg.Add(1)
		go func(i int, s serverRef) {
			defer pwg.Done()
			sem <- struct{}{}
			d := sh.delay(s.tag, "http://www.gstatic.com/generate_204")
			<-sem
			if d < 0 {
				d = 1 << 28
			}
			sc[i] = scored{s, d}
		}(i, s)
	}
	pwg.Wait()
	sort.Slice(sc, func(i, j int) bool { return sc[i].d < sc[j].d })
	top := n * 2 / 3
	if top < 1 {
		top = 1
	}
	var out []serverRef
	for i := 0; i < top && i < len(sc); i++ {
		out = append(out, sc[i].ref)
	}
	for _, k := range []float64{.5, .75, 1} {
		i := int(float64(len(sc)-1) * k)
		if i >= 0 && i < len(sc) && len(out) < n {
			out = append(out, sc[i].ref)
		}
	}
	return out
}

func printTable(r *run, path string) {
	fmt.Println("\n| metric | direct | app | raw | worst |")
	fmt.Println("|---|---:|---:|---:|---:|")
	keys := make([]string, 0, len(r.Metrics))
	for k := range r.Metrics {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		m := r.Metrics[k]
		fmt.Printf("| %s (%s) | %s | %s | %s | %.2f |\n", k, m.Unit,
			fmtVal(m.pathMedian("direct")), fmtVal(m.pathMedian("app")),
			fmtVal(m.pathMedian("raw")), m.Worst)
	}
	fmt.Printf("\noverhead app/raw=%.2f | selection regret=%.2f | best=%s | active=%.2f Mbit/s\n",
		r.Overhead, r.SelectionRegret, r.BestServer, r.ActiveThroughput)
	fmt.Printf("routing: %v | churn: switches=%d restarts=%d kills=%d wakes=%d errors=%d switched=%v\n",
		r.Routing, r.Churn.Switches, r.Churn.Restarts, r.Churn.Kills, r.Churn.Wakes, r.Churn.Errors, r.Churn.Switched)
	fmt.Printf("data: %.1f MB used (est %.1f MB) | %d servers sampled | notes: %d\n",
		float64(r.BytesUsed)/1e6, float64(r.EstimateBytes)/1e6, len(r.Servers), len(r.Notes))
	for _, n := range r.Notes {
		fmt.Println("  -", n)
	}
	fmt.Println("written:", path)
}

func fmtVal(v float64) string {
	if v <= 0 {
		return "-"
	}
	return fmt.Sprintf("%.2f", v)
}
