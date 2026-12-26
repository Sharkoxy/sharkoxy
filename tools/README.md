# Test tools
- `fakecore/` - a stand-in for sing-box that speaks just enough of the Clash API (`/proxies`, `/proxies/{id}/delay`, `/connections`) and
  lets a test kill servers (`/__ctl?dead=n001`) or slow them down (`slow=n001:900`).
- `bench/` - measured speed and stability on the owner's PC with his real subscription. Go standard
  library only. Interleaves `direct` / `app` / `raw` paths and repeats them, because a single speed
  number on a shared line is noise. Never prints server names, hosts, links or credentials (servers
  are stable 8-char hashes). Writes `internal-notes/bench/<timestamp>-<label>.json` and prints a
  markdown table. Design and cost limits: `internal-notes/BENCH_SPEC.md`.
- `stability_e2e.py` - drives a running Sharkoxy against it: picks fastest, fail-over when the active server dies, core crash recovery,
  hysteresis, no-flapping when everything is down.

```
go build -o /tmp/fakecore/sing-box ./tools/fakecore
SHARKOXY_NETCHECK=off SHARKOXY_DATA=/tmp/sx SHARKOXY_CORE=/tmp/fakecore/sing-box go run . -nobrowser &
python3 tools/stability_e2e.py
```
(edit the `SP`/`D` paths at the top of the script). `SHARKOXY_NETCHECK=off` makes the "is the internet up" probe always say yes.

## bench

```
go test ./tools/bench                                  # deterministic tests, no network
go run ./tools/bench run --profile quick --label before
#   ...change one behaviour...
go run ./tools/bench run --profile quick --label after
go run ./tools/bench diff internal-notes/bench/<before>.json internal-notes/bench/<after>.json
go run ./tools/bench node <hash>                      # detail for one server from the newest run
go run ./tools/bench targets > internal-notes/bench/targets.json   # then edit to override targets
```

`quick` is about 2-3 minutes and ~40-60 MB; `full` is about 10 minutes and ~200 MB. `soak` and `ttc`
need `--yes` (`ttc` disconnects the live app). `run` reads `<data>/config.json` for the mixed port,
the Clash controller and the outbounds, and starts its own throwaway sing-box on free ports for the
`raw` path; it never writes to the app's data folder. Event-log churn and `ttc` additionally need the
local API token (`--token` / `SHARKOXY_TOKEN`); the normal Wails window keeps that token in-process,
so start the app with `SHARKOXY_TOKEN=<32 hex>` if you want those two features.

Interpretation: `overhead app/raw` should be about 1.0 (anything else is a routing/DNS/mux config
problem), `selection regret` is the app's server / best sampled server, `gap to direct` is
`download.mbps` app vs direct on targets reachable both ways. `bench diff` needs at least 5 rounds
and calls anything ambiguous "cannot tell".
