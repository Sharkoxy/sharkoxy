package main

import (
	"os"
	"testing"
)

// The 1.99.1 label is used for the safe "use it tonight" build: it must be newer than 1.9.1 (so the
// updater never offers a downgrade) and older than the real 2.0.0 release (so that release updates it).
// `go build` labels the app with -ldflags "-X main.version=1.99.1". `go test` compiles this
// package as a library, so proving the label in a test needs the module path instead:
//
//	SHARKOXY_EXPECT_VERSION=1.99.1 go test -ldflags "-X sharkoxy.version=1.99.1" -run TestVersionLabelIsOverridable
func TestVersionLabelIsOverridable(t *testing.T) {
	want := os.Getenv("SHARKOXY_EXPECT_VERSION")
	if want == "" {
		t.Skip("set SHARKOXY_EXPECT_VERSION to check a -X labelled build")
	}
	if version != want {
		t.Fatalf("compiled version = %q, want %q", version, want)
	}
}

func TestPreReleaseVersionLabel(t *testing.T) {
	cases := []struct {
		candidate, current string
		want               bool
	}{
		{"1.99.1", "1.9.1", true},   // the nightly is NOT offered as a downgrade to 1.9.1
		{"2.0.0", "1.99.1", true},   // the real release updates the nightly
		{"1.9.1", "1.99.1", false},  // no downgrade offer to the nightly
		{"1.9.0", "1.99.1", false},  // nor to anything older
		{"1.99.1", "1.99.1", false}, // equal versions are never offered
		{"1.99.1", "2.0.0", false},  // the release is newer than the nightly
		{"v2.0.0", "1.99.1", true},  // tag-style "v" prefix is stripped by cmpVersion
	}
	for _, c := range cases {
		if got := newerVersion(c.candidate, c.current); got != c.want {
			t.Errorf("newerVersion(%q,%q)=%v want %v", c.candidate, c.current, got, c.want)
		}
	}
	if got := cmpVersion("1.99.1", "1.9.1"); got != 1 {
		t.Errorf("cmpVersion(1.99.1,1.9.1)=%d want 1", got)
	}
	if got := cmpVersion("2.0.0", "1.99.1"); got != 1 {
		t.Errorf("cmpVersion(2.0.0,1.99.1)=%d want 1", got)
	}
}
