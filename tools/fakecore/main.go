package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"sync"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Println("sing-box version 1.12.0\n\nEnvironment: go1.24 linux/amd64")
		return
	}
	var cfgPath string
	for i, a := range os.Args {
		if a == "-c" {
			cfgPath = os.Args[i+1]
		}
	}
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "FATAL read config:", err)
		os.Exit(1)
	}
	var cfg struct {
		Outbounds []struct {
			Type      string   `json:"type"`
			Tag       string   `json:"tag"`
			Outbounds []string `json:"outbounds"`
		} `json:"outbounds"`
		Experimental struct {
			Clash struct {
				Ctl    string `json:"external_controller"`
				Secret string `json:"secret"`
			} `json:"clash_api"`
		} `json:"experimental"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		fmt.Fprintln(os.Stderr, "FATAL bad config:", err)
		os.Exit(1)
	}
	var ids []string
	for _, o := range cfg.Outbounds {
		if o.Tag == "proxy" {
			ids = o.Outbounds
		}
	}
	var mu sync.Mutex
	delay := map[string]int{}
	selected := ids[0]
	_ = func() map[string]int {
		var test int
		_ = test
		calls := 0
		calls++
		res := map[string]int{}
		for i, id := range ids {
			if i%4 == 3 { // every 4th node "times out"
				delay[id] = 0
				continue
			}
			d := 60 + ((i+calls)%len(ids))*17 // the fastest server rotates on every test
			delay[id] = d
			res[id] = d
		}
		best := ""
		for _, id := range ids {
			if delay[id] > 0 && (best == "" || delay[id] < delay[best]) {
				best = id
			}
		}
		_ = best
		return res
	}
	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+cfg.Experimental.Clash.Secret {
				http.Error(w, "unauthorized", 401)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			h(w, r)
		}
	}
	http.HandleFunc("/version", auth(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"version":"sing-box 1.12.0"}`) }))
	http.HandleFunc("/proxies", auth(func(w http.ResponseWriter, r *http.Request) {
		ps := map[string]any{}
		keys := append([]string(nil), ids...)
		sort.Strings(keys)
		for _, id := range keys {
			h := []map[string]any{}
			if d, ok := delay[id]; ok {
				h = append(h, map[string]any{"time": "now", "delay": d})
			}
			ps[id] = map[string]any{"name": id, "history": h}
		}
		ps["proxy"] = map[string]any{"name": "proxy", "now": selected, "history": []any{}}
		json.NewEncoder(w).Encode(map[string]any{"proxies": ps})
	}))
	seen := map[string]int{}
	dead := map[string]bool{}
	puts, deletes := 0, 0
	lag := 0
	fmt.Sscanf(os.Getenv("FAKE_LAG"), "%d", &lag)
	slow := map[string]int{}
	http.HandleFunc("/__ctl", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		dead = map[string]bool{}
		for _, id := range splitComma(r.URL.Query().Get("dead")) {
			dead[id] = true
		}
		if v := r.URL.Query().Get("slow"); v != "" { // id:ms,id:ms
			slow = map[string]int{}
			for _, kv := range splitComma(v) {
				var id string
				var ms int
				fmt.Sscanf(kv, "%4s:%d", &id, &ms)
				slow[id] = ms
			}
		}
		if v := r.URL.Query().Get("lag"); v != "" {
			fmt.Sscanf(v, "%d", &lag)
		}
		fmt.Fprint(w, "ok")
	})
	http.HandleFunc("/__stats", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		fmt.Fprintf(w, `{"selected":%q,"puts":%d,"deletes":%d}`, selected, puts, deletes)
	})
	http.HandleFunc("/connections", auth(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "DELETE" {
			deletes++
		}
		w.WriteHeader(204)
	}))
	http.HandleFunc("/proxies/", auth(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path[len("/proxies/"):]
		if p == "proxy" {
			var b struct {
				Name string `json:"name"`
			}
			json.NewDecoder(r.Body).Decode(&b)
			selected = b.Name
			puts++
			w.WriteHeader(204)
			return
		}
		id := p[:len(p)-len("/delay")]
		idx := -1
		for i, x := range ids {
			if x == id {
				idx = i
			}
		}
		mu.Unlock()
		sleepMs(40 + lag)
		mu.Lock()
		if idx < 0 || idx%4 == 3 || dead[id] {
			http.Error(w, `{"message":"timeout"}`, 504)
			return
		}
		seen[id]++
		d := 70 + ((idx*7)%11)*19 // idx 0 -> 70 ... varied
		if idx == 5 {
			d = 55
		}
		if seen[id] == 1 {
			d += 160
		} // cold first request is slower
		if v, ok := slow[id]; ok {
			d = v
		}
		fmt.Fprintf(w, `{"delay":%d}`, d)
	}))
	http.HandleFunc("/traffic", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+cfg.Experimental.Clash.Secret {
			http.Error(w, "unauthorized", 401)
			return
		}
		f, _ := w.(http.Flusher)
		for i := 0; i < 600; i++ {
			fmt.Fprintf(w, "{\"up\":%d,\"down\":%d}\n", 84000+i*10, 2400000+i*1000)
			if f != nil {
				f.Flush()
			}
			select {
			case <-r.Context().Done():
				return
			default:
			}
			sleepMs(1000)
		}
	})
	fmt.Fprintln(os.Stderr, "fakecore listening on", cfg.Experimental.Clash.Ctl)
	if err := http.ListenAndServe(cfg.Experimental.Clash.Ctl, nil); err != nil {
		fmt.Fprintln(os.Stderr, "FATAL:", err)
		os.Exit(1)
	}
}

func splitComma(s string) []string {
	var out []string
	cur := ""
	for _, c := range s {
		if c == ',' {
			if cur != "" {
				out = append(out, cur)
			}
			cur = ""
		} else {
			cur += string(c)
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}
