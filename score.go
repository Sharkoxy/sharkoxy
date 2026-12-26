package main

// Server scoring: what Sharkoxy knows about each server, smoothed over many samples, and the rule that
// decides when moving traffic to another server is worth it.
//
//   cost = 3 x latency + 2 x jitter + time to move 1 MB at the measured speed + loss penalty   (lower is better)
//
// Owner decision (Phase 1b): while rankBySpeed is false, cost is the smoothed latency alone (the 1.9.1
// ping-only ranking), because the speed figures cover too few servers yet (ENGINE_LOG run 2). Speed probing
// and nodestats.json keep running so the data grows. Fast connect is unchanged; the hysteresis keeps its 40 %
// gain, 2 min hold and 15 min dwell, with a 50 ms absolute floor (150 ms was sized for the speed term).
//
// Latency alone does not predict speed (baseline: three servers within 5 ms delivered 8, 50 and 0.2 Mbit/s),
// and single samples are noise (5 probes to one server spread by ~700 ms), so every input is an EWMA and a
// switch needs a large, confirmed and lasting gain.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"sort"
	"time"
)

const (
	alphaLat        = 0.3              // weight of a new latency sample
	alphaMbps       = 0.5              // weight of a new throughput sample
	mbpsFresh       = 2 * time.Hour    // older throughput figures fall back to the prior
	switchGain      = 0.6              // a candidate must cost under 60 % of the current server...
	switchAbsMS     = 150.0            // ...and at least this much less in absolute terms
	switchHold      = 2 * time.Minute  // ...for this long, on repeated evaluations
	switchDwell     = 15 * time.Minute // minimum time between two optimisation switches
	minSamples      = 3                // latency samples needed before a server may replace a working one
	defaultPrior    = 10.0             // Mbit/s assumed for an untested server when nothing is known
	switchAbsPingMS = 50.0             // switchAbsMS when ranking by latency alone (no ~800 ms speed term in the cost)
)

// rankBySpeed: use measured throughput when choosing a server. Off by owner decision until the speed data is
// wide enough; a var only so the tests can cover both rules.
var rankBySpeed = false

// nodeStat is the smoothed record of one server. Kept across restarts in nodestats.json.
type nodeStat struct {
	Lat    float64   `json:"lat"`  // ms, EWMA of successful delay tests
	Jit    float64   `json:"jit"`  // ms, EWMA of |sample - Lat|
	Loss   float64   `json:"loss"` // 0..1, EWMA of failed tests
	N      int       `json:"n"`    // successful latency samples
	Fails  int       `json:"fails"`
	Mbps   float64   `json:"mbps"`  // EWMA of measured download speed, 0 = never measured
	MbpsN  int       `json:"mbpsN"` // speed samples in the current EWMA
	MbpsAt time.Time `json:"mbpsAt"`
	OKAt   time.Time `json:"okAt"`
}

func (s *nodeStat) addLat(ms int, now time.Time) {
	x := float64(ms)
	if s.N == 0 {
		s.Lat, s.Jit = x, 0
	} else {
		s.Jit = (1-alphaLat)*s.Jit + alphaLat*math.Abs(x-s.Lat)
		s.Lat = (1-alphaLat)*s.Lat + alphaLat*x
	}
	s.Loss *= 1 - alphaLat
	s.N++
	s.Fails = 0
	s.OKAt = now
}

func (s *nodeStat) addFail() {
	s.Loss = (1-alphaLat)*s.Loss + alphaLat
	s.Fails++
}

func (s *nodeStat) addMbps(v float64, now time.Time) {
	if s.Mbps <= 0 || now.Sub(s.MbpsAt) > mbpsFresh {
		s.Mbps, s.MbpsN = v, 1
	} else {
		s.Mbps = (1-alphaMbps)*s.Mbps + alphaMbps*v
		s.MbpsN++
	}
	s.MbpsAt = now
}

func (s *nodeStat) mbpsKnown(now time.Time) bool { return s.Mbps > 0 && now.Sub(s.MbpsAt) <= mbpsFresh }

// cost in "milliseconds a typical request takes". prior is used when the speed is unknown or stale.
func (s *nodeStat) cost(prior float64, now time.Time) float64 {
	if !rankBySpeed {
		return s.Lat
	}
	mbps := prior
	if s.mbpsKnown(now) {
		mbps = s.Mbps
	}
	mbps = math.Max(mbps, 0.1)
	return 3*s.Lat + 2*s.Jit + 8000/mbps + 2000*s.Loss
}

// priorMbps: the median of the fresh speed figures we have, so an untested server is assumed to be average.
func priorMbps(stats []*nodeStat, now time.Time) float64 {
	var v []float64
	for _, s := range stats {
		if s.mbpsKnown(now) {
			v = append(v, s.Mbps)
		}
	}
	if len(v) == 0 {
		return defaultPrior
	}
	sort.Float64s(v)
	return v[len(v)/2]
}

type scored struct {
	id   string
	cost float64
	st   nodeStat
}

// rank sorts the working servers by cost, cheapest first.
func rank(ids []string, stats []*nodeStat, now time.Time) []scored {
	prior := priorMbps(stats, now)
	var out []scored
	for i, id := range ids {
		s := stats[i]
		if s.N == 0 || s.Fails > 0 {
			continue
		}
		out = append(out, scored{id, s.cost(prior, now), *s})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].cost < out[j].cost })
	return out
}

// hysteresis remembers what the switching rule needs between evaluations.
type hysteresis struct {
	betterID    string
	betterSince time.Time
	lastOpt     time.Time // last optimisation switch (fail-overs do not count)

	slowID     string               // active server whose consecutive slow speed samples are counted
	slowN      int                  // consecutive speed samples of slowID below slowFloor
	lastRescue time.Time            // last speed safety-net switch
	avoid      map[string]time.Time // servers the safety net left, and until when the ping rule skips them
}

// decide returns the servers to try, in order, or nil to stay. ranked holds only working servers.
// A dead (or no) current server: the best three, at once. A working one: only a clear, measured and
// lasting improvement, and not within switchDwell of the previous optimisation switch.
func (h *hysteresis) decide(now time.Time, cur string, curAlive bool, ranked []scored) []string {
	if !curAlive {
		h.betterID = ""
		var out []string
		for i := 0; i < len(ranked) && i < 3; i++ {
			out = append(out, ranked[i].id)
		}
		return out
	}
	if len(ranked) == 0 || ranked[0].id == cur {
		h.betterID = ""
		return nil
	}
	if h.avoided(ranked[0].id, now) { // the safety net left it for being slow: do not go back by ping
		var keep []scored
		for _, r := range ranked {
			if r.id == cur || !h.avoided(r.id, now) {
				keep = append(keep, r)
			}
		}
		if ranked = keep; len(ranked) == 0 || ranked[0].id == cur {
			h.betterID = ""
			return nil
		}
	}
	curCost := math.Inf(1)
	for _, r := range ranked {
		if r.id == cur {
			curCost = r.cost
		}
	}
	top := ranked[0]
	absMS := switchAbsPingMS
	if rankBySpeed {
		absMS = switchAbsMS
	}
	clear := top.cost < switchGain*curCost && curCost-top.cost > absMS
	// One speed sample is noise (baseline: 0.35 and 55 Mbit/s on the same server minutes apart): ask for two,
	// unless the gain is so large (over 3x) that noise cannot explain it. Ranking by latency: minSamples is the evidence.
	sure := !rankBySpeed || (top.st.mbpsKnown(now) && (top.st.MbpsN >= 2 || top.cost < curCost/3))
	if !clear || !sure || top.st.N < minSamples {
		h.betterID = ""
		return nil
	}
	if h.betterID != top.id {
		h.betterID, h.betterSince = top.id, now
		return nil
	}
	if now.Sub(h.betterSince) < switchHold || (!h.lastOpt.IsZero() && now.Sub(h.lastOpt) < switchDwell) {
		return nil
	}
	return []string{top.id}
}

// ---- speed safety net --------------------------------------------------------------
//
// Ranking stays ping-only, but a server that answers pings well and downloads at ~1 Mbit/s must not be kept
// (ENGINE_LOG run-ab3). If two speed samples of the active server in a row are below max(3 Mbit/s, 25 % of
// the best measured server), move to the best-ping server measured at 10 Mbit/s or more. At most once per
// rescueEvery, never within switchDwell of another optimisation switch, and the slow server is then left
// alone by the ping rule for slowAvoid so the two rules cannot ping-pong.

const (
	slowFloorMbps = 3.0              // below this a server is slow whatever the others do
	slowFrac      = 0.25             // ...or below this share of the best measured server
	slowSamples   = 2                // consecutive slow samples of the active server before acting
	rescueMinMbps = 10.0             // a rescue target must have been measured at least this fast
	rescueEvery   = 15 * time.Minute // at most one rescue switch per this period
	slowAvoid     = time.Hour        // the ping rule does not pick a server the safety net left, for this long
)

// slowFloor is the speed under which the active server counts as slow, given what is measured now.
func slowFloor(ranked []scored, now time.Time) float64 {
	best := 0.0
	for _, r := range ranked {
		if r.st.mbpsKnown(now) && r.st.Mbps > best {
			best = r.st.Mbps
		}
	}
	return math.Max(slowFloorMbps, slowFrac*best)
}

// noteSpeed records one raw speed sample of the active server (cur). Any other server's sample, or a
// sample at or above floor, resets the count.
func (h *hysteresis) noteSpeed(cur, id string, mbps, floor float64) {
	if id != cur {
		return
	}
	if h.slowID != cur {
		h.slowID, h.slowN = cur, 0
	}
	if mbps < floor {
		h.slowN++
	} else {
		h.slowN = 0
	}
}

// slowPending: the active server had one slow sample and needs a second opinion soon.
func (h *hysteresis) slowPending(cur string) bool { return h.slowID == cur && h.slowN > 0 }

// rescue returns the server to move to because the current one is too slow, or "" to stay.
func (h *hysteresis) rescue(now time.Time, cur string, ranked []scored) string {
	if cur == "" || h.slowID != cur || h.slowN < slowSamples {
		return ""
	}
	if !h.lastRescue.IsZero() && now.Sub(h.lastRescue) < rescueEvery {
		return ""
	}
	if !h.lastOpt.IsZero() && now.Sub(h.lastOpt) < switchDwell {
		return ""
	}
	best, bestLat := "", math.Inf(1)
	for _, r := range ranked {
		if r.id == cur || h.avoided(r.id, now) || !r.st.mbpsKnown(now) || r.st.Mbps < rescueMinMbps {
			continue
		}
		if r.st.Lat < bestLat {
			best, bestLat = r.id, r.st.Lat
		}
	}
	return best
}

// rescued records a done rescue switch away from slow.
func (h *hysteresis) rescued(now time.Time, slow string) {
	h.lastRescue, h.lastOpt, h.betterID = now, now, ""
	h.slowID, h.slowN = "", 0
	if h.avoid == nil {
		h.avoid = map[string]time.Time{}
	}
	h.avoid[slow] = now.Add(slowAvoid)
}

func (h *hysteresis) avoided(id string, now time.Time) bool { return now.Before(h.avoid[id]) }

// ---- persistence -------------------------------------------------------------------

// nodeKey is a stable name for a server across subscription refreshes (IDs like n001 are positional).
func nodeKey(link string) string {
	h := sha256.Sum256([]byte(link))
	return hex.EncodeToString(h[:8])
}

type statsFile struct {
	LastGood   string               `json:"lastGood"` // key of the last server that carried traffic
	Day        string               `json:"day"`      // local date of ProbeBytes
	ProbeBytes int64                `json:"probeBytes"`
	Stats      map[string]*nodeStat `json:"stats"`
}

func statsPath() string { return filepath.Join(dataDir, "nodestats.json") }

func loadStats() statsFile {
	f := statsFile{Stats: map[string]*nodeStat{}}
	if b, err := os.ReadFile(statsPath()); err == nil {
		_ = json.Unmarshal(b, &f)
	}
	if f.Stats == nil {
		f.Stats = map[string]*nodeStat{}
	}
	return f
}

// saveStatsLocked writes what we know about the current servers (a.mu held). Servers no longer in any
// subscription are dropped.
func (a *App) saveStatsLocked() {
	keep := map[string]*nodeStat{}
	for _, n := range a.nodes {
		if s := a.sf.Stats[n.Key]; s != nil {
			keep[n.Key] = s
		}
	}
	a.sf.Stats = keep
	b, err := json.Marshal(a.sf)
	if err != nil {
		return
	}
	tmp := statsPath() + ".tmp"
	if os.WriteFile(tmp, b, 0o600) == nil {
		_ = os.Rename(tmp, statsPath())
	}
}

// statLocked returns the record for a server ID, creating it (a.mu held). nil for an unknown ID.
func (a *App) statLocked(id string) *nodeStat {
	for _, n := range a.nodes {
		if n.ID == id {
			s := a.sf.Stats[n.Key]
			if s == nil {
				s = &nodeStat{}
				a.sf.Stats[n.Key] = s
			}
			return s
		}
	}
	return nil
}

// idOfKeyLocked maps a stable key back to the current ID ("" if that server is gone).
func (a *App) idOfKeyLocked(key string) string {
	for _, n := range a.nodes {
		if n.Key == key && key != "" {
			return n.ID
		}
	}
	return ""
}

// rankedLocked: the working servers in the engine config, cheapest first (a.mu held).
func (a *App) rankedLocked(now time.Time) []scored {
	var ids []string
	var stats []*nodeStat
	for _, n := range a.nodes {
		if !a.inCfg[n.ID] || a.delays[n.ID] <= 0 {
			continue
		}
		if s := a.sf.Stats[n.Key]; s != nil {
			ids, stats = append(ids, n.ID), append(stats, s)
		}
	}
	return rank(ids, stats, now)
}
