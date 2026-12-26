package main

import (
	"math/rand"
	"testing"
	"time"
)

// sim drives the switching rule like the app does: latency samples every minute (2 passes), speed samples
// every 30 minutes, a decision after every pass. It returns the active server after each minute and
// the number of switches.
type simNode struct {
	id         string
	lat, noise float64 // ms mean and +- uniform spread
	mbps       float64 // mean speed; samples vary +-50 %
}

func simulate(t *testing.T, nodes []simNode, start string, minutes int, seed int64) (string, int) {
	t.Helper()
	r := rand.New(rand.NewSource(seed))
	t0 := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	stats := make([]*nodeStat, len(nodes))
	ids := make([]string, len(nodes))
	for i, n := range nodes {
		stats[i], ids[i] = &nodeStat{}, n.id
	}
	var h hysteresis
	cur, switches := start, 0
	for m := 0; m < minutes; m++ {
		for pass := 0; pass < 2; pass++ {
			now := t0.Add(time.Duration(m)*time.Minute + time.Duration(pass)*30*time.Second)
			for i, n := range nodes {
				stats[i].addLat(int(n.lat+(r.Float64()*2-1)*n.noise), now)
				if m%30 == 0 && pass == 0 {
					stats[i].addMbps(n.mbps*(0.5+r.Float64()), now)
				}
			}
			if try := h.decide(now, cur, true, rank(ids, stats, now)); len(try) > 0 && try[0] != cur {
				cur = try[0]
				h.lastOpt, h.betterID = now, ""
				switches++
			}
		}
	}
	return cur, switches
}

func TestScoringPrefersThroughput(t *testing.T) {
	speedRule(t)
	// Same latency, 10x different speed (the baseline's real situation): move to the fast one and stay there.
	for seed := int64(1); seed <= 20; seed++ {
		cur, sw := simulate(t, []simNode{{"slow", 300, 50, 5}, {"fast", 300, 50, 50}}, "slow", 60, seed)
		if cur != "fast" || sw != 1 {
			t.Fatalf("seed %d: ended on %s after %d switches, want fast after 1", seed, cur, sw)
		}
	}
}

func TestScoringNoFlappingOnNoise(t *testing.T) {
	speedRule(t)
	// Five servers with equal means but huge latency spread (baseline: ~700 ms between 5 probes to one server)
	// and noisy speed (+-50 %). 50 simulated hours allow at most one switch (about 0.5 a day; v1.9.1 made ~116 a day).
	nodes := []simNode{{"a", 450, 350, 20}, {"b", 450, 350, 20}, {"c", 450, 350, 20}, {"d", 450, 350, 20}, {"e", 450, 350, 20}}
	total := 0
	for seed := int64(1); seed <= 50; seed++ {
		_, sw := simulate(t, nodes, "a", 60, seed)
		total += sw
	}
	if total > 1 {
		t.Fatalf("%d switches over 50 simulated hours of pure noise, want at most 1", total)
	}
}

func TestScoringDwellAndDeadServer(t *testing.T) {
	speedRule(t)
	now := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	good := nodeStat{Lat: 200, N: 5, Mbps: 50, MbpsAt: now}
	ranked := []scored{{"b", good.cost(10, now), good}, {"a", 5000, nodeStat{Lat: 900, N: 5}}}

	// A dead current server is left at once, no hold or dwell.
	h := hysteresis{lastOpt: now}
	if try := h.decide(now, "a", false, ranked); len(try) == 0 || try[0] != "b" {
		t.Fatalf("dead server: got %v", try)
	}
	// A working one: first sighting only starts the hold; after the hold it moves, unless inside the dwell.
	h = hysteresis{}
	if h.decide(now, "a", true, ranked) != nil {
		t.Fatal("moved on first sighting")
	}
	if try := h.decide(now.Add(switchHold), "a", true, ranked); len(try) != 1 || try[0] != "b" {
		t.Fatalf("did not move after the hold: %v", try)
	}
	h = hysteresis{lastOpt: now}
	h.decide(now, "a", true, ranked)
	if h.decide(now.Add(switchHold), "a", true, ranked) != nil {
		t.Fatal("moved inside the dwell time")
	}
	// No speed figure for the candidate: not enough evidence to leave a working server.
	unknown := nodeStat{Lat: 100, N: 5}
	h = hysteresis{}
	r2 := []scored{{"c", 100, unknown}, {"a", 5000, nodeStat{Lat: 900, N: 5}}}
	h.decide(now, "a", true, r2)
	if h.decide(now.Add(time.Hour), "a", true, r2) != nil {
		t.Fatal("moved to a server whose speed was never measured")
	}
}

func TestNodeStatEWMA(t *testing.T) {
	now := time.Now()
	var s nodeStat
	s.addLat(100, now)
	s.addLat(200, now)
	if s.Lat != 130 || s.Jit != 30 || s.N != 2 {
		t.Fatalf("lat %.0f jit %.0f n %d", s.Lat, s.Jit, s.N)
	}
	s.addFail()
	if s.Fails != 1 || s.Loss <= 0 {
		t.Fatal("failure not recorded")
	}
	s.addLat(100, now)
	if s.Fails != 0 {
		t.Fatal("an answer did not clear the failure count")
	}
	s.addMbps(10, now)
	s.addMbps(30, now)
	if s.Mbps != 20 {
		t.Fatalf("mbps %.1f", s.Mbps)
	}
	s.addMbps(4, now.Add(3*time.Hour)) // an old figure is replaced, not averaged
	if s.Mbps != 4 {
		t.Fatalf("stale mbps not replaced: %.1f", s.Mbps)
	}
}

// speedRule turns on the throughput-aware ranking for one test (it is off by owner decision).
func speedRule(t *testing.T) {
	rankBySpeed = true
	t.Cleanup(func() { rankBySpeed = false })
}

func TestPingRuleIgnoresSpeed(t *testing.T) {
	// Default rule: a much faster download does not matter, a clearly lower latency does, and still only once.
	for seed := int64(1); seed <= 20; seed++ {
		if cur, sw := simulate(t, []simNode{{"slow", 300, 50, 5}, {"fast", 300, 50, 50}}, "slow", 60, seed); sw > 1 {
			t.Fatalf("seed %d: %d switches (ended on %s) between equal-latency servers", seed, sw, cur)
		}
		if cur, sw := simulate(t, []simNode{{"far", 400, 50, 50}, {"near", 120, 30, 5}}, "far", 60, seed); cur != "near" || sw != 1 {
			t.Fatalf("seed %d: ended on %s after %d switches, want near after 1", seed, cur, sw)
		}
	}
	// No speed figure needed to move.
	now := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	near, far := nodeStat{Lat: 100, N: 5}, nodeStat{Lat: 400, N: 5}
	r := []scored{{"near", near.cost(10, now), near}, {"far", far.cost(10, now), far}}
	var h hysteresis
	h.decide(now, "far", true, r)
	if try := h.decide(now.Add(switchHold), "far", true, r); len(try) != 1 || try[0] != "near" {
		t.Fatalf("ping rule did not move from 400 ms to 100 ms: %v", try)
	}
}

func TestPingRuleNoFlappingOnNoise(t *testing.T) {
	// Same noise as TestScoringNoFlappingOnNoise, latency-only ranking. Without the speed term the latency noise
	// shows through more: measured 12 switches in 50 h (about one per 4 h; v1.9.1 made ~116 a day). Guard: 15.
	nodes := []simNode{{"a", 450, 350, 20}, {"b", 450, 350, 20}, {"c", 450, 350, 20}, {"d", 450, 350, 20}, {"e", 450, 350, 20}}
	total := 0
	for seed := int64(1); seed <= 50; seed++ {
		_, sw := simulate(t, nodes, "a", 60, seed)
		total += sw
	}
	t.Logf("ping rule: %d switches in 50 simulated hours of noise", total)
	if total > 15 {
		t.Fatalf("%d switches over 50 simulated hours of pure noise, want at most 15", total)
	}
}
