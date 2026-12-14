package probe

import (
	"testing"

	"github.com/als-creator/arm/internal/mirrors"
)

func TestDedupForDisplay(t *testing.T) {
	m := mirrors.Mirror{Host: "example.org", DistDir: "/altlinux"}
	results := []Result{
		{Mirror: m, Scheme: "http", OK: true, SpeedMBs: 1.0},
		{Mirror: m, Scheme: "https", OK: true, SpeedMBs: 2.0},
		{Mirror: mirrors.Mirror{Host: "bad.org"}, Scheme: "https", OK: false, Reason: "err"},
	}
	out := DedupForDisplay(results)
	if len(out) != 2 {
		t.Fatalf("got %d", len(out))
	}
	if out[0].Mirror.Host != "example.org" || out[0].Scheme != "https" {
		t.Fatalf("best not picked: %+v", out[0])
	}
}
