package main

// Shared UI text. i18n/en.json is the source of truth; zh.json and ru.json must have the same keys
// (i18n_test.go enforces it). The new UI imports the same files, so tray, notifications and pages agree.

import (
	"embed"
	"encoding/json"
	"strings"
)

//go:embed i18n/*.json
var i18nFS embed.FS

var langs = []string{"en", "zh", "ru"}

var catalogs = loadCatalogs()

func loadCatalogs() map[string]map[string]string {
	out := map[string]map[string]string{}
	for _, l := range langs {
		m := map[string]string{}
		if b, err := i18nFS.ReadFile("i18n/" + l + ".json"); err == nil {
			_ = json.Unmarshal(b, &m)
		}
		out[l] = m
	}
	return out
}

// tr returns the text for key in lang (English, then the key itself, if missing) with {name} parameters
// filled from kv pairs: tr("ru", "unit.ms", "value", "42").
func tr(lang, key string, kv ...string) string {
	s, ok := catalogs[lang][key]
	if !ok {
		if s, ok = catalogs["en"][key]; !ok {
			return key
		}
	}
	for i := 0; i+1 < len(kv); i += 2 {
		s = strings.ReplaceAll(s, "{"+kv[i]+"}", kv[i+1])
	}
	return s
}
