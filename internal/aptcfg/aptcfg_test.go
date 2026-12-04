package aptcfg

import "testing"

func TestComposeRejectsBadURL(t *testing.T) {
	cfg := BuildDefault("/etc/apt/sources.list.d", []string{"p11/branch/x86_64"})
	_, err := Compose(cfg, []string{"javascript:alert(1)"}, "p11", "x86_64", "test")
	if err == nil {
		t.Fatal("expected error")
	}
	_, err = Compose(cfg, []string{"https://ok.example.org/altlinux", "https://ok.example.org/altlinux"}, "p11", "x86_64", "test")
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}

func TestIsManagedRelPath(t *testing.T) {
	if !isManagedRelPath("p11/branch/x86_64") {
		t.Fatal("p11 should be managed")
	}
	if !isManagedRelPath("Sisyphus/x86_64") {
		t.Fatal("sisyphus should be managed")
	}
	if isManagedRelPath("ports/riscv64") {
		t.Fatal("ports should not be managed")
	}
	if isManagedRelPath("p") {
		t.Fatal("p alone should not be managed")
	}
}
