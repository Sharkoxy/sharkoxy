package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Plain HTTP: one fewer handshake than HTTPS, so the number is close to the real round trip.
const defaultTestURL = "http://www.gstatic.com/generate_204"
const oldTestURL = "https://www.gstatic.com/generate_204"

// Domains sent straight out (no proxy) in smart mode.
var bypassSuffixes = []string{
	"cn", "local", "localhost",
	"baidu.com", "bdstatic.com", "qq.com", "weixin.com", "wechat.com", "tencent.com", "gtimg.com", "myqcloud.com", "qpic.cn",
	"taobao.com", "tmall.com", "alipay.com", "alicdn.com", "aliyun.com", "aliyuncs.com", "1688.com", "alibaba.com", "dingtalk.com",
	"163.com", "126.net", "netease.com", "weibo.com", "sinaimg.com", "zhihu.com", "zhimg.com", "bilibili.com", "hdslb.com", "bilivideo.com",
	"douyin.com", "douyinpic.com", "douyincdn.com", "bytedance.com", "toutiao.com", "byteimg.com", "jd.com", "360buyimg.com",
	"xiaohongshu.com", "meituan.com", "dianping.com", "mi.com", "xiaomi.com", "huawei.com", "hicloud.com", "sogou.com",
	"csdn.net", "cnblogs.com", "iqiyi.com", "youku.com", "qiyi.com", "kuaishou.com", "pinduoduo.com", "ctrip.com", "didiglobal.com",
	"tsinghua.edu", "edu.cn", "gov.cn", "360.com", "so.com", "ximalaya.com", "douban.com", "xunlei.com", "cctv.com", "people.com",
	"mmstat.com", "gtimg.com", "sf-express.com", "12306.com", "chinaz.com", "microsoftonline.cn", "windows.net.cn",
}

// cleanDomains turns a free-form list (one per line, or comma separated) into domain suffixes.
func cleanDomains(text string) []string {
	var out []string
	seen := map[string]bool{}
	for _, f := range strings.FieldsFunc(text, func(r rune) bool { return r == '\n' || r == '\r' || r == ',' || r == ';' || r == ' ' || r == '\t' }) {
		d := strings.ToLower(strings.TrimSpace(f))
		d = strings.TrimPrefix(strings.TrimPrefix(d, "https://"), "http://")
		if i := strings.IndexAny(d, "/?#:"); i >= 0 {
			d = d[:i]
		}
		d = strings.TrimPrefix(strings.TrimPrefix(d, "*."), ".")
		if d != "" && !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	return out
}

// versionAtLeast parses "1.12.3" style strings. Unknown versions count as new.
func versionAtLeast(v string, major, minor int) bool {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if v == "" {
		return true
	}
	parts := strings.Split(v, ".")
	if len(parts) < 2 {
		return true
	}
	ma, e1 := strconv.Atoi(parts[0])
	digits := strings.TrimRightFunc(parts[1], func(r rune) bool { return r < '0' || r > '9' })
	mi, e2 := strconv.Atoi(digits)
	if e1 != nil || e2 != nil {
		return true
	}
	return ma > major || (ma == major && mi >= minor)
}

// probe > 0 adds a local port routed through the "sharkoxy-probe" selector, used for speed tests (probe.go).
// dashboardOrigins may call the Clash controller from a browser. A page from any other origin is refused by
// CORS, and every request still needs the secret.
var dashboardOrigins = []string{
	"https://metacubex.github.io", "https://d.metacubex.one", "https://yacd.metacubex.one",
	"https://yacd.haishan.me", "https://board.zash.run.place",
}

func buildConfig(nodes []Node, set Settings, mixed, api, probe int, secret string, coreVer string, tp torPorts) ([]byte, error) {
	if len(nodes) == 0 {
		return nil, errors.New("no nodes to configure")
	}
	var outs []any
	ids := make([]string, 0, len(nodes))
	for _, n := range nodes {
		o := make(map[string]any, len(n.Out)+1)
		for k, v := range n.Out {
			o[k] = v
		}
		o["tag"] = n.ID
		outs = append(outs, o)
		ids = append(ids, n.ID)
	}
	testURL := set.TestURL
	if testURL == "" {
		testURL = defaultTestURL
	}
	outs = append(outs,
		// The app does the testing and picks the node itself; the selector just switches traffic.
		// Existing connections are NOT cut on a switch (that would drop downloads and calls for a small
		// gain); the app closes them itself only when the old server is actually dead.
		map[string]any{"type": "selector", "tag": "proxy", "outbounds": ids, "default": ids[0],
			"interrupt_exist_connections": false},
		map[string]any{"type": "direct", "tag": "direct"},
	)
	if probe > 0 {
		outs = append(outs, map[string]any{"type": "selector", "tag": probeSelector, "outbounds": ids, "default": ids[0],
			"interrupt_exist_connections": true})
	}

	rules := []any{map[string]any{"ip_is_private": true, "outbound": "direct"}}
	if probe > 0 {
		rules = append([]any{map[string]any{"inbound": []string{"probe-in"}, "outbound": probeSelector}}, rules...)
	}
	if d := cleanDomains(set.ProxyList); len(d) > 0 {
		rules = append(rules, map[string]any{"domain_suffix": d, "outbound": "proxy"})
	}
	if d := cleanDomains(set.DirectList); len(d) > 0 {
		rules = append(rules, map[string]any{"domain_suffix": d, "outbound": "direct"})
	}
	if set.Bypass {
		rules = append(rules, map[string]any{"domain_suffix": bypassSuffixes, "outbound": "direct"})
	}
	if isAndroid && versionAtLeast(coreVer, 1, 11) {
		// Browsers try QUIC (UDP 443) first. Through a proxy that is slow or blocked, so refuse it here
		// and the browser switches to normal HTTPS at once. (Domestic sites are already sent direct above.)
		rules = append(rules, map[string]any{"network": "udp", "port": 443, "action": "reject"})
	}
	// Tor mode (tor.go): what would go to a server goes to Tor; Tor's own connections (tor-up) go to the server.
	// Tor carries no UDP, so UDP that is not sent direct above is refused (browsers then use TCP).
	final := "proxy"
	if tp.Socks > 0 {
		final = "tor"
		for _, r := range rules {
			if m, ok := r.(map[string]any); ok && m["outbound"] == "proxy" {
				m["outbound"] = "tor"
			}
		}
		rules = append([]any{map[string]any{"inbound": []string{"tor-up"}, "outbound": "proxy"}}, rules...)
		rules = append(rules, map[string]any{"network": "udp", "action": "reject"})
		outs = append(outs, map[string]any{"type": "socks", "tag": "tor", "server": "127.0.0.1", "server_port": tp.Socks, "version": "5"})
	}
	route := map[string]any{"rules": rules, "final": final}

	listen := "127.0.0.1"
	if set.LAN {
		listen = "0.0.0.0"
	}
	clash := map[string]any{
		"external_controller": fmt.Sprintf("127.0.0.1:%d", api),
		"secret":              secret,
	}
	if set.ClashAPI { // let the well-known hosted Clash dashboards connect (not any web page: no "*")
		clash["access_control_allow_origin"] = dashboardOrigins
		clash["access_control_allow_private_network"] = true
	}
	inbounds := []any{map[string]any{"type": "mixed", "tag": "mixed-in", "listen": listen, "listen_port": mixed}}
	if probe > 0 {
		inbounds = append(inbounds, map[string]any{"type": "mixed", "tag": "probe-in", "listen": "127.0.0.1", "listen_port": probe})
	}
	if tp.Up > 0 {
		inbounds = append(inbounds, map[string]any{"type": "socks", "tag": "tor-up", "listen": "127.0.0.1", "listen_port": tp.Up})
	}
	cfg := map[string]any{
		"log":          map[string]any{"level": "warn", "timestamp": true},
		"inbounds":     inbounds,
		"outbounds":    outs,
		"route":        route,
		"experimental": map[string]any{"clash_api": clash},
	}
	// sing-box 1.12+ wants an explicit resolver for server domain names.
	if versionAtLeast(coreVer, 1, 12) {
		server := map[string]any{"type": "local", "tag": "local-dns"}
		if isAndroid {
			// The engine cannot find Android's own DNS settings, so ask a public resolver directly.
			server = map[string]any{"type": "udp", "tag": "local-dns", "server": androidDNS()}
		}
		cfg["dns"] = map[string]any{
			"servers": []any{server},
			"final":   "local-dns",
		}
		route["default_domain_resolver"] = "local-dns"
	}
	return json.MarshalIndent(cfg, "", "  ")
}
