package sysinfo

import "testing"

func TestDefaultRelpathsSisyphus(t *testing.T) {
	rp := DefaultRelpaths("sisyphus", "x86_64")
	want := []string{"Sisyphus/x86_64", "Sisyphus/x86_64-i586", "Sisyphus/noarch"}
	if len(rp) != len(want) {
		t.Fatalf("got %v", rp)
	}
	for i := range want {
		if rp[i] != want[i] {
			t.Fatalf("got %v", rp)
		}
	}
}

func TestDefaultRelpathsP11(t *testing.T) {
	rp := DefaultRelpaths("p11", "aarch64")
	want := []string{"p11/branch/aarch64", "p11/branch/noarch"}
	if len(rp) != len(want) {
		t.Fatalf("got %v", rp)
	}
	for i := range want {
		if rp[i] != want[i] {
			t.Fatalf("got %v", rp)
		}
	}
}
