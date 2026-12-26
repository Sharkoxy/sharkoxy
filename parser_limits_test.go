package main

import (
	"strings"
	"testing"
)

// A malicious subscription link must not be able to crash the app with a stack overflow or build a
// giant engine config. Both parsers have hard caps now.
func TestParserDepthCap(t *testing.T) {
	// Deep block nesting: each "- " on its own line recurses through parseSeq -> parseNode.
	var block strings.Builder
	block.WriteString("proxies:\n")
	for i := 1; i <= maxYAMLDepth+10; i++ {
		block.WriteString(strings.Repeat("  ", i) + "-\n")
	}
	if _, err := parseBody(block.String()); err == nil {
		t.Fatal("deep block nesting was accepted")
	} else if !strings.Contains(err.Error(), "nesting is too deep") {
		t.Fatalf("unexpected error: %v", err)
	}

	// Deep inline flow nesting: value -> seq -> value.
	flow := "proxies:\n  - {name: x, type: ss, extra: " +
		strings.Repeat("[", maxYAMLDepth+10) + "1" + strings.Repeat("]", maxYAMLDepth+10) + "}\n"
	if _, err := parseBody(flow); err == nil {
		t.Fatal("deep inline nesting was accepted")
	} else if !strings.Contains(err.Error(), "nesting is too deep") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParserNodeCap(t *testing.T) {
	link := "trojan://p@a.example.com:443#A\n"
	nodes, err := parseBody(strings.Repeat(link, maxNodes+50))
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != maxNodes {
		t.Fatalf("plain links: got %d nodes, want cap %d", len(nodes), maxNodes)
	}

	var clash strings.Builder
	clash.WriteString("proxies:\n")
	for i := 0; i < maxNodes+50; i++ {
		clash.WriteString("  - {name: n, type: ss, server: a.example.com, port: 443, cipher: aes-128-gcm, password: p}\n")
	}
	nodes, err = parseBody(clash.String())
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != maxNodes {
		t.Fatalf("clash: got %d nodes, want cap %d", len(nodes), maxNodes)
	}
}
