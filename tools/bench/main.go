// tools/bench - measured speed and stability for Sharkoxy.
//
// Go standard library only. It never prints server names, hosts, links or credentials: servers are
// stable short hashes of their config tag. It reads the running engine's config.json (mixed port,
// Clash controller, outbounds) and can optionally use the local HTTP API for state/events when a
// token is supplied with --token or SHARKOXY_TOKEN.
//
// Usage: go run ./tools/bench <command> [flags]   (see "help")
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

type opts struct {
	data, core, config, out, token, label, profile string
	port, rounds, minutes                          int
	yes                                            bool
}

func (o *opts) dataDir() string {
	if o.data != "" {
		return o.data
	}
	if d := os.Getenv("SHARKOXY_DATA"); d != "" {
		return d
	}
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, "Sharkoxy")
}

func (o *opts) apiToken() string {
	if o.token != "" {
		return o.token
	}
	return os.Getenv("SHARKOXY_TOKEN")
}

func (o *opts) corePath() string {
	if o.core != "" {
		return o.core
	}
	if p := os.Getenv("SHARKOXY_CORE"); p != "" {
		return p
	}
	name := "sing-box"
	if runtime.GOOS == "windows" {
		name = "sing-box.exe"
	}
	cands := []string{filepath.Join(o.dataDir(), "core", name)}
	if la := os.Getenv("LOCALAPPDATA"); la != "" {
		cands = append(cands, filepath.Join(la, "Programs", "Sharkoxy", name))
	}
	for _, p := range cands {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

// targets is deliberately small and overridable: nothing is hard-wired in the measurement code.
type targets struct {
	SmallForeign    string   `json:"smallForeign"`
	SmallWarm       string   `json:"smallWarm"`
	SmallDomestic   string   `json:"smallDomestic"`
	Download        string   `json:"download"`
	DomesticDown    string   `json:"domesticDownload"`
	Upload          string   `json:"upload"`
	Trace           string   `json:"trace"`
	LongFlow        string   `json:"longFlow"`
	DNSNames        []string `json:"dnsNames"`
	BlockedDirectOK bool     `json:"blockedDirectOk"`
}

func defaultTargets() targets {
	return targets{
		SmallForeign:  "https://www.gstatic.com/generate_204",
		SmallWarm:     "https://www.gstatic.com/generate_204",
		SmallDomestic: "https://www.baidu.com/",
		Download:      "https://speed.cloudflare.com/__down?bytes={bytes}",
		DomesticDown:  "https://mirrors.cloud.tencent.com/ubuntu/ls-lR.gz",
		Upload:        "https://speed.cloudflare.com/__up",
		Trace:         "https://www.cloudflare.com/cdn-cgi/trace",
		LongFlow:      "https://speed.cloudflare.com/__down?bytes=100000000",
		DNSNames: []string{
			"www.baidu.com", "www.qq.com", "www.cloudflare.com",
			"github.com", "www.gstatic.com",
		},
		BlockedDirectOK: true,
	}
}

func (o *opts) loadTargets() (targets, error) {
	t := defaultTargets()
	p := o.config
	if p == "" {
		p = filepath.Join(o.out, "targets.json")
	}
	b, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) && o.config == "" {
			return t, nil
		}
		return t, err
	}
	if err := json.Unmarshal(b, &t); err != nil {
		return t, fmt.Errorf("targets file %s: %w", p, err)
	}
	return t, nil
}

func (t targets) downloadURL(bytes int64) string {
	return strings.ReplaceAll(t.Download, "{bytes}", strconv.FormatInt(bytes, 10))
}

// ---- masking and statistics ----

// hashID gives a stable short handle for a server without leaking its name or address.
func hashID(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])[:8]
}

var hostRe = regexp.MustCompile(`(https?://)?[A-Za-z0-9.-]+\.[A-Za-z]{2,}(:\d+)?|\d+\.\d+\.\d+\.\d+(:\d+)?`)

func trimErr(err error) string {
	if err == nil {
		return ""
	}
	s := hostRe.ReplaceAllString(err.Error(), "<host>")
	if len(s) > 90 {
		s = s[:90]
	}
	return s
}

func median(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	if len(s)%2 == 1 {
		return s[len(s)/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}

func pct(v []float64, p float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	return s[int(float64(len(s)-1)*p+0.5)]
}

func dist(v []float64) string {
	if len(v) == 0 {
		return "n=0"
	}
	return fmt.Sprintf("n=%d min=%.2f p50=%.2f p90=%.2f max=%.2f",
		len(v), pct(v, 0), pct(v, .5), pct(v, .9), pct(v, 1))
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func ms(d time.Duration) float64 { return float64(d.Milliseconds()) }

// ---- CLI ----

func usage() {
	fmt.Print(`tools/bench - measured speed and stability for Sharkoxy (stdlib only)

  bench run   [--profile quick|full] [--label before] [--rounds N]
  bench diff  <a.json> <b.json>
  bench node  <hash>                      (per-server detail from the newest run)
  bench soak  --minutes N --yes           (long-flow survival only; high data use)
  bench ttc   --yes                       (disconnects the LIVE app; needs --token)
  bench targets                          (print the default targets JSON)
  bench help

Global flags (after the command):
  --data DIR     Sharkoxy data dir        (default %APPDATA%/Sharkoxy or SHARKOXY_DATA)
  --port N       local API port           (default 17800 or SHARKOXY_UI_PORT)
  --core PATH    sing-box.exe for raw     (default <data>/core/sing-box.exe)
  --config FILE  targets override JSON    (default <out>/targets.json)
  --out DIR      run output               (default internal-notes/bench)
  --token HEX    local API token          (or SHARKOXY_TOKEN; needed for events/ttc)
  --yes          confirm destructive / high-data commands

Paths: direct (no proxy), app (running Sharkoxy), raw (own throwaway sing-box, one server,
no rules). Servers are printed as short hashes only. Nothing is written to the app's data dir.
`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		return
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	o := &opts{}
	fs.StringVar(&o.data, "data", "", "Sharkoxy data dir")
	fs.IntVar(&o.port, "port", 0, "local API port")
	fs.StringVar(&o.core, "core", "", "path to sing-box for the raw path")
	fs.StringVar(&o.config, "config", "", "targets JSON")
	fs.StringVar(&o.out, "out", "internal-notes/bench", "run output dir")
	fs.StringVar(&o.token, "token", "", "local API token")
	fs.StringVar(&o.label, "label", "run", "run label")
	fs.StringVar(&o.profile, "profile", "quick", "quick or full")
	fs.IntVar(&o.rounds, "rounds", 0, "override round count")
	fs.IntVar(&o.minutes, "minutes", 10, "soak length")
	fs.BoolVar(&o.yes, "yes", false, "confirm")
	if err := fs.Parse(os.Args[2:]); err != nil {
		return
	}
	if o.port == 0 {
		o.port = 17800
		if p, err := strconv.Atoi(os.Getenv("SHARKOXY_UI_PORT")); err == nil && p > 1023 && p < 65536 {
			o.port = p
		}
	}
	if o.profile != "quick" && o.profile != "full" {
		fmt.Println("profile must be quick or full")
		return
	}
	args := fs.Args()

	var err error
	switch cmd {
	case "help", "-h", "--help":
		usage()
	case "targets":
		b, _ := json.MarshalIndent(defaultTargets(), "", "  ")
		fmt.Println(string(b))
	case "run":
		err = cmdRun(o)
	case "diff":
		if len(args) != 2 {
			fmt.Println("usage: bench diff <a.json> <b.json>")
			return
		}
		err = cmdDiff(args[0], args[1])
	case "node":
		if len(args) != 1 {
			fmt.Println("usage: bench node <hash>")
			return
		}
		err = cmdNode(o, args[0])
	case "soak":
		err = cmdSoak(o)
	case "ttc":
		err = cmdTTC(o)
	default:
		usage()
	}
	if err != nil {
		fmt.Println("error:", trimErr(err))
		os.Exit(1)
	}
}
