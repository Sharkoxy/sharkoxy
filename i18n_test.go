package main

import (
	"regexp"
	"sort"
	"strings"
	"testing"
)

// Plural forms each language must define (CLDR, as used by Intl.PluralRules in the UI).
var pluralForms = map[string][]string{"en": {"one", "other"}, "zh": {"other"}, "ru": {"one", "few", "many", "other"}}

var paramRe = regexp.MustCompile(`\{[a-zA-Z]+\}`)

func params(s string) string {
	p := paramRe.FindAllString(s, -1)
	sort.Strings(p)
	return strings.Join(slicesCompact(p), ",")
}

func slicesCompact(p []string) []string {
	out := p[:0]
	for i, s := range p {
		if i == 0 || s != p[i-1] {
			out = append(out, s)
		}
	}
	return out
}

// splitPlural turns "home.servers.few" into ("home.servers", "few").
func splitPlural(k string) (string, string) {
	for _, f := range []string{"zero", "one", "two", "few", "many", "other"} {
		if strings.HasSuffix(k, "."+f) {
			return strings.TrimSuffix(k, "."+f), f
		}
	}
	return k, ""
}

func TestCatalogsComplete(t *testing.T) {
	en := catalogs["en"]
	if len(en) == 0 {
		t.Fatal("i18n/en.json is empty or invalid")
	}
	// plain keys and plural groups in the source language
	plain, plural := map[string]string{}, map[string]string{}
	for k, v := range en {
		if base, f := splitPlural(k); f != "" {
			if f == "other" {
				plural[base] = params(v)
			}
		} else {
			plain[k] = params(v)
		}
	}
	for _, l := range langs {
		c := catalogs[l]
		if len(c) == 0 {
			t.Errorf("%s: catalog is empty or invalid JSON", l)
			continue
		}
		for k, p := range plain {
			v, ok := c[k]
			if !ok {
				t.Errorf("%s: missing key %q", l, k)
			} else if params(v) != p {
				t.Errorf("%s: %q has parameters [%s], English has [%s]", l, k, params(v), p)
			}
		}
		for base, p := range plural {
			for _, f := range pluralForms[l] {
				v, ok := c[base+"."+f]
				if !ok {
					t.Errorf("%s: missing plural form %q", l, base+"."+f)
				} else if params(v) != p {
					t.Errorf("%s: %q has parameters [%s], English has [%s]", l, base+"."+f, params(v), p)
				}
			}
		}
		for k := range c {
			base, f := splitPlural(k)
			if _, ok := plain[k]; ok {
				continue
			}
			if _, ok := plural[base]; ok && f != "" {
				continue
			}
			t.Errorf("%s: key %q is not in en.json", l, k)
		}
	}
}

func TestTr(t *testing.T) {
	if got := tr("ru", "unit.ms", "value", "42"); got != "42 мс" {
		t.Errorf("tr ru unit.ms = %q", got)
	}
	if got := tr("xx", "action.connect"); got != "Connect" {
		t.Errorf("fallback to English = %q", got)
	}
	if got := tr("en", "no.such.key"); got != "no.such.key" {
		t.Errorf("missing key = %q", got)
	}
}
