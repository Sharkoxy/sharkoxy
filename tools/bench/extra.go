package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func readRun(path string) (*run, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var r run
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// signTest verdict over rounds. Ties are ignored. At least 5 rounds and 80% agreement
// are required before we call anything better or worse.
func verdict(a, b *metric) string {
	n := len(a.Rounds)
	if len(b.Rounds) < n {
		n = len(b.Rounds)
	}
	if n < 5 {
		return "cannot tell"
	}
	better, worse, ties := 0, 0, 0
	for i := 0; i < n; i++ {
		x, y := a.roundMedian(i), b.roundMedian(i)
		if x <= 0 || y <= 0 {
			ties++
			continue
		}
		if y == x {
			ties++
			continue
		}
		improved := y < x
		if !a.LowerBetter {
			improved = y > x
		}
		if improved {
			better++
		} else {
			worse++
		}
	}
	decided := better + worse
	if decided < 5 || decided*5 < (decided+ties)*4 {
		return "cannot tell"
	}
	if float64(better)/float64(decided) >= 0.8 {
		return "better"
	}
	if float64(worse)/float64(decided) >= 0.8 {
		return "worse"
	}
	return "cannot tell"
}

func cmdDiff(pa, pb string) error {
	a, err := readRun(pa)
	if err != nil {
		return err
	}
	b, err := readRun(pb)
	if err != nil {
		return err
	}
	fmt.Printf("== bench diff  %s (%s)  ->  %s (%s) ==\n",
		filepath.Base(pa), a.Context.Label, filepath.Base(pb), b.Context.Label)
	fmt.Printf("   before: %s %s core=%s active=%s | after: %s %s core=%s active=%s\n",
		a.Context.Time, a.Context.Commit, a.Context.CoreVersion, a.Context.Active,
		b.Context.Time, b.Context.Commit, b.Context.CoreVersion, b.Context.Active)
	fmt.Println("\n| metric | before | after | change | verdict |")
	fmt.Println("|---|---:|---:|---:|---|")
	keys := make([]string, 0, len(a.Metrics))
	for k := range a.Metrics {
		if _, ok := b.Metrics[k]; ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		ma, mb := a.Metrics[k], b.Metrics[k]
		ch := 0.0
		if ma.Median > 0 {
			ch = (mb.Median - ma.Median) / ma.Median * 100
		}
		fmt.Printf("| %s | %.2f | %.2f | %+.1f%% | %s |\n", k, ma.Median, mb.Median, ch, verdict(ma, mb))
	}
	fmt.Printf("\noverhead app/raw: %.2f -> %.2f | selection regret: %.2f -> %.2f\n",
		a.Overhead, b.Overhead, a.SelectionRegret, b.SelectionRegret)
	if a.Churn.Switched || b.Churn.Switched {
		fmt.Println("WARNING: the app changed server during one of these runs; compare with care")
	}
	return nil
}

func newestRun(dir string) (string, error) {
	fs, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var names []string
	for _, f := range fs {
		if !f.IsDir() && strings.HasSuffix(f.Name(), ".json") && f.Name() != "targets.json" {
			names = append(names, f.Name())
		}
	}
	if len(names) == 0 {
		return "", fmt.Errorf("no runs in %s", dir)
	}
	sort.Strings(names)
	return filepath.Join(dir, names[len(names)-1]), nil
}

func cmdNode(o *opts, hash string) error {
	p, err := newestRun(o.out)
	if err != nil {
		return err
	}
	r, err := readRun(p)
	if err != nil {
		return err
	}
	for _, s := range r.Servers {
		if strings.HasPrefix(s.Hash, hash) {
			b, _ := json.MarshalIndent(s, "", "  ")
			fmt.Printf("from %s (active %s, best %s):\n%s\n", filepath.Base(p), r.Context.Active, r.BestServer, b)
			return nil
		}
	}
	return fmt.Errorf("no server with hash prefix %s in %s", hash, filepath.Base(p))
}

func cmdSoak(o *opts) error {
	if !o.yes {
		return fmt.Errorf("soak uses about %.1f MB per minute and holds a live connection; add --yes",
			62500.0*60/1e6)
	}
	e, err := loadEngine(o)
	if err != nil {
		return err
	}
	t, err := o.loadTargets()
	if err != nil {
		return err
	}
	if o.minutes < 1 || o.minutes > 120 {
		return fmt.Errorf("--minutes must be 1..120")
	}
	fmt.Printf("== bench soak %d min | about %.0f MB | app port %d ==\n",
		o.minutes, float64(o.minutes)*62500*60/1e6, e.mixed)
	c := newClient(e.mixed, time.Duration(o.minutes*60+30)*time.Second, true)
	defer c.close()
	cuts, stalls, n := longFlow(c, t.LongFlow, o.minutes*60)
	fmt.Printf("cuts=%d stalls=%d bytes=%.1f MB\n", cuts, stalls, float64(n)/1e6)
	if cuts > 0 || stalls > 0 {
		return fmt.Errorf("long flow did not survive")
	}
	return nil
}

func cmdTTC(o *opts) error {
	if !o.yes {
		return fmt.Errorf("ttc DISCONNECTS THE LIVE APP and reconnects; add --yes")
	}
	a := newAPI(o)
	if !a.ok() {
		return fmt.Errorf("ttc needs the local API token: --token HEX or SHARKOXY_TOKEN; start the app with SHARKOXY_TOKEN=<32 hex> to use this command")
	}
	e, err := loadEngine(o)
	if err != nil {
		return err
	}
	before, err := a.state()
	if err != nil {
		return err
	}
	wasConnected := before.Connected
	n := 3
	if o.profile == "quick" {
		n = 1
	}
	fmt.Printf("== bench ttc | %d runs | app port %d ==\n", n, e.mixed)
	for i := 0; i < n; i++ {
		if err := a.post("/api/disconnect"); err != nil {
			return err
		}
		time.Sleep(400 * time.Millisecond)
		t0 := time.Now()
		if err := a.post("/api/connect"); err != nil {
			return err
		}
		connected := time.Duration(0)
		for time.Since(t0) < 60*time.Second {
			s, err := a.state()
			if err == nil && s.Connected && s.Busy == "" {
				connected = time.Since(t0)
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if connected == 0 {
			fmt.Printf("  run %d: never connected within 60 s\n", i+1)
			continue
		}
		c := newClient(e.mixed, 10*time.Second, false)
		t1 := time.Now()
		resp, err := c.c.Get("https://www.gstatic.com/generate_204")
		first := time.Duration(0)
		if err == nil {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
			_ = resp.Body.Close()
			first = time.Since(t1)
		}
		c.close()
		fmt.Printf("  run %d: connected in %d ms, first proxied request %s\n",
			i+1, connected.Milliseconds(),
			func() string {
				if first == 0 {
					return "FAILED"
				}
				return fmt.Sprintf("%d ms", first.Milliseconds())
			}())
	}
	// leave the live app the way we found it
	s, _ := a.state()
	if wasConnected && !s.Connected {
		_ = a.post("/api/connect")
	} else if !wasConnected && s.Connected {
		_ = a.post("/api/disconnect")
	}
	return nil
}
