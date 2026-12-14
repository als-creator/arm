package probe

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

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

func TestFormatSpeed(t *testing.T) {
	cases := []struct {
		mbs  float64
		unit string
		want string
	}{
		{1, "mbit", "8.00 Mbit/s"},
		{1, "mbs", "1.00 MB/s"},
		{1, "kbit", "8000.00 Kbit/s"},
		{1, "kbs", "1000.00 KB/s"},
		{1, "", "8.00 Mbit/s"},
	}
	for _, c := range cases {
		if got := FormatSpeed(c.mbs, c.unit); got != c.want {
			t.Fatalf("FormatSpeed(%v,%q)=%q want %q", c.mbs, c.unit, got, c.want)
		}
	}
}

func TestRankFiltersAndDedups(t *testing.T) {
	host := func(h string) mirrors.Mirror { return mirrors.Mirror{Host: h, DistDir: "/altlinux"} }
	in := []Result{
		{Mirror: host("a"), Scheme: "https", OK: true, Complete: true, SpeedMBs: 2},
		{Mirror: host("a"), Scheme: "http", OK: true, Complete: true, SpeedMBs: 3},
		{Mirror: host("b"), Scheme: "https", OK: true, Complete: true, SpeedMBs: 1, Stale: true},
		{Mirror: host("c"), Scheme: "https", OK: false, Complete: true, SpeedMBs: 99},
		{Mirror: host("d"), Scheme: "https", OK: true, Complete: false, SpeedMBs: 99},
		{Mirror: host("e"), Scheme: "https", OK: true, Complete: true, SpeedMBs: 5, FreshnessUnknown: true},
		{Mirror: host("f"), Scheme: "https", OK: true, Complete: true, SpeedMBs: 4, FreshnessMismatch: true},
	}
	out := rank(in, false)
	if len(out) != 1 || out[0].Mirror.Host != "a" {
		t.Fatalf("unexpected rank result: %+v", out)
	}
	if out[0].SpeedMBs != 3 {
		t.Fatalf("expected faster http picked for same host, got %+v", out[0])
	}

	out2 := rank(in, true)
	if len(out2) != 4 {
		t.Fatalf("allowStale expected 4, got %d: %+v", len(out2), out2)
	}
	if out2[0].Mirror.Host != "e" || out2[1].Mirror.Host != "f" || out2[2].Mirror.Host != "a" || out2[3].Mirror.Host != "b" {
		t.Fatalf("unexpected order: %+v", out2)
	}
}

func TestRankPrefersHTTPSOnTie(t *testing.T) {
	host := mirrors.Mirror{Host: "a", DistDir: "/altlinux"}
	out := rank([]Result{
		{Mirror: host, Scheme: "http", OK: true, Complete: true, SpeedMBs: 5, ConnSec: 1},
		{Mirror: host, Scheme: "https", OK: true, Complete: true, SpeedMBs: 5, ConnSec: 2},
	}, false)
	if len(out) != 1 || out[0].Scheme != "https" {
		t.Fatalf("expected https on tie: %+v", out)
	}
}

func TestAllResultsSort(t *testing.T) {
	out := AllResults([]Result{
		{Mirror: mirrors.Mirror{Host: "b"}, OK: false, SpeedMBs: 10},
		{Mirror: mirrors.Mirror{Host: "a"}, OK: true, SpeedMBs: 1},
		{Mirror: mirrors.Mirror{Host: "c"}, OK: true, SpeedMBs: 3},
	})
	if len(out) != 3 || out[0].Mirror.Host != "c" || out[1].Mirror.Host != "a" || out[2].Mirror.Host != "b" {
		t.Fatalf("unexpected order: %+v", out)
	}
}

func TestCheckAlive(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/altlinux/p11/branch/x86_64/base/pkglist.classic.xz" {
			w.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
			w.WriteHeader(206)
			_, _ = w.Write([]byte("x"))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	alive, failed := CheckAlive(context.Background(), []string{srv.URL + "/altlinux", "http://127.0.0.1:1/nope"}, []string{"p11/branch/x86_64"}, time.Second)
	if len(alive) != 1 || alive[0] != srv.URL+"/altlinux" {
		t.Fatalf("alive=%v failed=%v", alive, failed)
	}
	if len(failed) != 1 {
		t.Fatalf("failed=%v", failed)
	}
}

func TestTestOneAndTestAll(t *testing.T) {
	body := make([]byte, 256*1024)
	for i := range body {
		body[i] = 'a'
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method", 405)
			return
		}
		// pkglist exists for expected paths
		switch r.URL.Path {
		case "/altlinux/p11/branch/x86_64/base/pkglist.classic.xz",
			"/altlinux/p11/branch/noarch/base/pkglist.classic.xz":
			w.Header().Set("Last-Modified", time.Now().Add(-2*time.Hour).UTC().Format(http.TimeFormat))
			if r.Header.Get("Range") == "bytes=0-0" {
				w.Header().Set("Content-Range", "bytes 0-0/1")
				w.WriteHeader(206)
				_, _ = w.Write([]byte("x"))
				return
			}
			w.WriteHeader(200)
			_, _ = w.Write(body)
			return
		default:
			http.NotFound(w, r)
			return
		}
	}))
	defer srv.Close()

	m := mirrors.Mirror{Host: srv.Listener.Addr().String(), DistDir: "/altlinux"}
	// testOne is unexported but same package.
	res := testOne(context.Background(), srv.Client(), m, "http", []string{"p11/branch/x86_64", "p11/branch/noarch"}, Options{MaxTime: 2 * time.Second, MaxAgeHours: 72})
	if !res.OK || !res.Complete {
		t.Fatalf("unexpected result: %+v", res)
	}
	if res.SpeedMBs <= 0 || res.Bytes <= 0 {
		t.Fatalf("expected speed/bytes: %+v", res)
	}
	if res.FreshnessUnknown || res.FreshnessMismatch || res.Stale {
		t.Fatalf("unexpected freshness flags: %+v", res)
	}

	results := TestAll(context.Background(), []mirrors.Mirror{m}, []string{"p11/branch/x86_64"}, Options{MaxTime: 2 * time.Second, MaxAgeHours: 72, Parallel: 1, Protocols: []string{"http"}}, nil)
	if len(results) != 1 || !results[0].OK {
		t.Fatalf("TestAll: %+v", results)
	}
}

func TestTestOneMissingSection(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	m := mirrors.Mirror{Host: srv.Listener.Addr().String(), DistDir: "/altlinux"}
	res := testOne(context.Background(), srv.Client(), m, "http", []string{"p11/branch/x86_64"}, Options{MaxTime: time.Second, MaxAgeHours: 72})
	if res.OK || res.Complete {
		t.Fatalf("expected failure: %+v", res)
	}
	if res.Reason == "" {
		t.Fatalf("expected reason: %+v", res)
	}
}
