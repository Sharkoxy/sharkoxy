package main

type whatsNew struct {
	Version string   `json:"version"`
	Notes   []string `json:"notes"`
}

// changelog is shown once, in a popup, the first time a new version starts.
var changelog = map[string][]string{
	"1.9.1": {
		"New: Russian and Chinese languages (Settings > Language), also in the tray menu and installer",
		"New: first start asks for your language and short terms of use",
		"Clash dashboards and apps work out of the box - no setting to turn on",
		"The shark animation now also plays when Sharkoxy connects automatically",
		"New animation: a pixel shark dashes to the new server when Sharkoxy switches for you",
		"New animations: the Sharkoxy mascot puts on a knight helmet with sword and shield when something goes wrong, plus little mascot scenes that show what Sharkoxy is doing",
		"Fixed: clicking an empty spot could reload the window",
	},
	"1.9.0": {
		"New: Russian and Chinese languages (Settings > Language), also in the tray menu and installer",
		"New: first start asks for your language and short terms of use",
		"Clash dashboards and apps work out of the box - no setting to turn on",
		"The shark animation now also plays when Sharkoxy connects automatically",
		"New animation: a pixel shark dashes to the new server when Sharkoxy switches for you",
	},
	"1.8.0": {
		"New theme: Midnight - a minimal, terminal-style pure-black look (Settings > Appearance)",
		"Clean & Soft is now the default look",
		"New: Check for updates button in Settings; updates are checked every 2 hours",
		"Fixed: text overlapping under the speed graph",
	},
	"1.7.2": {
		"Fixed: the app window could stop loading (\"can't reach this page\") after many hours of use",
		"Fixed: false \"no internet\" and disconnects in very long sessions; the connection now repairs itself",
		"New: this \"what's new\" note after every update",
		"New: live speed graph, paste from clipboard, and add subscriptions from browser links",
	},
	"1.7.1": {
		"Fixed: after many hours the app could stop opening and show \"can't reach this page\"",
		"Fixed: false \"no internet\" and disconnects during very long sessions",
		"The connection now repairs itself if the network changes or the core gets stuck",
		"New: live speed graph on the main screen",
		"New: paste a subscription from the clipboard, or add one from a browser link (sharkoxy://)",
	},
}
