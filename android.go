package main

import (
	"context"
	"net"
	"os"
	"time"
)

// isAndroid is true when the app runs inside the Android APK (the Kotlin shell sets SHARKOXY_ANDROID).
var isAndroid = os.Getenv("SHARKOXY_ANDROID") != ""

// initAndroid fixes what a plain Linux binary lacks on Android: there is no /etc/resolv.conf,
// so name lookups need an explicit DNS server.
func initAndroid() {
	if !isAndroid {
		return
	}
	net.DefaultResolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			d := net.Dialer{Timeout: 4 * time.Second}
			return d.DialContext(ctx, network, androidDNS()+":53")
		},
	}
}

// tokenOrRandom lets the Android shell choose the API token, so it can talk to the backend too.
func tokenOrRandom() string {
	if t := os.Getenv("SHARKOXY_TOKEN"); t != "" {
		return t
	}
	return randHex(16)
}

// androidDNS is the resolver used on Android (SHARKOXY_DNS can override it).
func androidDNS() string {
	if d := os.Getenv("SHARKOXY_DNS"); d != "" {
		return d
	}
	return "223.5.5.5"
}
