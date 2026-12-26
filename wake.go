package main

import "time"

// wakeDetector notices that the PC slept: the wall clock jumped well past one heartbeat.
// It runs on its own goroutine, so long work elsewhere (a full server test) can never look like sleep,
// and it fires at most once per cooldown so a flapping clock cannot cause a storm of recoveries.
type wakeDetector struct {
	gap, cooldown  time.Duration
	last, lastFire time.Time
}

func newWakeDetector() *wakeDetector {
	return &wakeDetector{gap: 30 * time.Second, cooldown: 2 * time.Minute}
}

// observe takes one heartbeat time and reports whether a wake-up should be handled now.
func (w *wakeDetector) observe(now time.Time) bool {
	now = now.Round(0) // wall-clock reading: the monotonic clock may not advance while Windows sleeps
	prev := w.last
	w.last = now
	if prev.IsZero() || now.Sub(prev) <= w.gap {
		return false
	}
	if !w.lastFire.IsZero() && now.Sub(w.lastFire) < w.cooldown {
		return false
	}
	w.lastFire = now
	return true
}

// wakeLoop beats every 5 s and signals a.wake after a sleep. It does nothing else.
func (a *App) wakeLoop() {
	w := newWakeDetector()
	w.observe(time.Now())
	for range time.Tick(5 * time.Second) {
		if w.observe(time.Now()) {
			select {
			case a.wake <- struct{}{}:
			default: // one is already pending
			}
		}
	}
}
