package main

import (
	"testing"
	"time"
)

func TestWakeDetector(t *testing.T) {
	t0 := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	w := newWakeDetector()
	at := func(d time.Duration) bool { return w.observe(t0.Add(d)) }

	// Regular 5 s heartbeats for an hour: never a wake-up. (Audit item 1: a 60 s server test used to look like sleep;
	// the heartbeat now runs on its own goroutine, so a slow test cannot delay it.)
	fired := 0
	var d time.Duration
	for ; d <= time.Hour; d += 5 * time.Second {
		if at(d) {
			fired++
		}
	}
	if fired != 0 {
		t.Fatalf("regular heartbeats fired %d times", fired)
	}

	// A real 10-minute sleep: exactly one wake-up, then quiet again.
	d += 10 * time.Minute
	if !at(d) {
		t.Fatal("a 10-minute clock jump did not fire")
	}
	for i := 0; i < 20; i++ {
		d += 5 * time.Second
		if at(d) {
			t.Fatal("fired again after a single sleep")
		}
	}

	// A second sleep within 2 minutes of the first action is ignored (at most one action per 2 minutes)...
	w2 := newWakeDetector()
	w2.observe(t0)
	if !w2.observe(t0.Add(time.Minute)) {
		t.Fatal("first jump did not fire")
	}
	if w2.observe(t0.Add(2*time.Minute + 10*time.Second)) {
		t.Fatal("second jump inside the cooldown fired")
	}
	// ...but one after the cooldown fires.
	if !w2.observe(t0.Add(4 * time.Minute)) {
		t.Fatal("jump after the cooldown did not fire")
	}

	// A clock moved backwards never fires.
	if w2.observe(t0) {
		t.Fatal("a backwards clock fired")
	}
}
