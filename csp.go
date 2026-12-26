package main

import "net/http"

// windowCSP is sent with every response the app's own web views load. No remote content: scripts,
// styles, fonts, images and network calls all come from the app itself (or data: URLs). The one inline
// script is the pre-paint theme picker, so 'unsafe-inline' stays for scripts, but eval stays off.
const windowCSP = "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data:; font-src 'self' data:; connect-src 'self'; object-src 'none'; " +
	"base-uri 'none'; frame-ancestors 'none'; form-action 'none'"

// cspMiddleware hardens every response served to a window, including the in-process API bridge.
// It is used both by the local HTTP server (classic window) and Wails' AssetServer (default window).
func cspMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", windowCSP)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}
