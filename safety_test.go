package main

import (
	"testing"
	"time"
)

// safetyFixture: a = active, good ping, 1 Mbit/s; b = worse ping, 25 Mbit/s; c = best ping of the others
// but only 8 Mbit/s (below the 10 Mbit/s target floor); d = 12 Mbit/s, ping between a and b.
func safetyFixture(now time.Time) []scored {
	mk := func(id string, lat, mbps float64) scored {
		st := nodeStat{Lat: lat, N: 5, Mbps: mbps, MbpsN: 2, MbpsAt: now.Add(-time.Minute)}
		return scored{id, lat, st}
	}
	return rank([]string{"a", "b", "c", "d"}, []*nodeStat{
		ptr(mk("a", 150, 1).st), ptr(mk("b", 260, 25).st), ptr(mk("c", 170, 8).st), ptr(mk("d", 200, 12).st),
	}, now)
}

func ptr(s nodeStat) *nodeStat { return &s }

func TestSlowFloor(t *testing.T) {
	now := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	if f := slowFloor(safetyFixture(now), now); f != 6.25 { // 25 % of 25
		t.Fatalf("floor = %v, want 6.25", f)
	}
	if f := slowFloor(nil, now); f != slowFloorMbps {
		t.Fatalf("floor with nothing measured = %v, want %v", f, slowFloorMbps)
	}
}

func TestSpeedRescue(t *testing.T) {
	now := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	ranked := safetyFixture(now)
	floor := slowFloor(ranked, now)
	var h hysteresis

	h.noteSpeed("a", "a", 1, floor)
	if to := h.rescue(now, "a", ranked); to != "" {
		t.Fatalf("one slow sample moved to %q", to)
	}
	h.noteSpeed("a", "b", 1, floor) // another server's sample does not count
	h.noteSpeed("a", "a", 9, floor) // a good sample resets
	h.noteSpeed("a", "a", 1, floor)
	if to := h.rescue(now, "a", ranked); to != "" {
		t.Fatalf("slow, fast, slow moved to %q", to)
	}
	h.noteSpeed("a", "a", 2, floor)
	// d: best ping among those at >= 10 Mbit/s (c has a better ping but only 8 Mbit/s)
	if to := h.rescue(now, "a", ranked); to != "d" {
		t.Fatalf("two slow samples: got %q, want d", to)
	}

	// calm-switching: no rescue within switchDwell of an optimisation switch
	h2 := h
	h2.lastOpt = now.Add(-5 * time.Minute)
	if to := h2.rescue(now, "a", ranked); to != "" {
		t.Fatalf("rescue within dwell moved to %q", to)
	}

	// after a rescue: none for 15 min, and the ping rule does not go back to the slow server
	h.rescued(now, "a")
	h.noteSpeed("d", "d", 1, floor)
	h.noteSpeed("d", "d", 1, floor)
	if to := h.rescue(now.Add(10*time.Minute), "d", ranked); to != "" {
		t.Fatalf("second rescue within 15 min moved to %q", to)
	}
	if to := h.rescue(now.Add(16*time.Minute), "d", ranked); to != "b" {
		t.Fatalf("rescue after 15 min: got %q, want b (a is avoided, c too slow)", to)
	}
	for m := 16; m < 50; m++ { // a has 25 % better ping than d, would not pass 40 % anyway; force a clear gain
		r2 := append([]scored(nil), ranked...)
		for i := range r2 {
			if r2[i].id == "a" {
				r2[i].cost, r2[i].st.Lat = 20, 20
			}
		}
		r2 = rank([]string{"a", "b", "c", "d"}, []*nodeStat{&r2[0].st, &r2[1].st, &r2[2].st, &r2[3].st}, now)
		if try := h.decide(now.Add(time.Duration(m)*time.Minute), "d", true, r2); len(try) > 0 && try[0] == "a" {
			t.Fatalf("ping rule went back to the slow server after %d min", m)
		}
	}
	if !h.avoided("a", now.Add(59*time.Minute)) || h.avoided("a", now.Add(61*time.Minute)) {
		t.Fatal("slow server should be avoided for one hour")
	}
}

func TestNoRescueWithoutTarget(t *testing.T) {
	now := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	ranked := rank([]string{"a", "c"}, []*nodeStat{
		{Lat: 150, N: 5, Mbps: 1, MbpsN: 2, MbpsAt: now},
		{Lat: 170, N: 5, Mbps: 8, MbpsN: 2, MbpsAt: now},
	}, now)
	var h hysteresis
	h.noteSpeed("a", "a", 1, 3)
	h.noteSpeed("a", "a", 1, 3)
	if to := h.rescue(now, "a", ranked); to != "" {
		t.Fatalf("no server at 10 Mbit/s, but moved to %q", to)
	}
}
