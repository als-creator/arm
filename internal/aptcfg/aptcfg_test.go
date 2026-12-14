package aptcfg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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

func TestParseAndCompose(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "alt.list")
	orig := "# comment\nrpm [p11] http://old.example/alt p11/branch/x86_64 classic\nrpm [p11] http://old.example/alt p11/branch/noarch classic\ndeb http://bad ignored\n"
	if err := os.WriteFile(src, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Parse(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Lines) != 2 {
		t.Fatalf("lines=%d", len(cfg.Lines))
	}
	if len(cfg.RelPaths) != 2 || cfg.RelPaths[0] != "p11/branch/x86_64" {
		t.Fatalf("relpaths=%v", cfg.RelPaths)
	}
	files, err := Compose(cfg, []string{"https://mirror.example.org/altlinux/"}, "p11", "x86_64", "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	out := files["alt.list"]
	if !strings.Contains(out, "rpm [p11] https://mirror.example.org/altlinux p11/branch/x86_64 classic") {
		t.Fatalf("missing rewritten line:\n%s", out)
	}
	if !strings.Contains(out, "# comment") || !strings.Contains(out, "deb http://bad ignored") {
		t.Fatalf("non-managed lines lost:\n%s", out)
	}
	if strings.Contains(out, "http://old.example/alt") {
		t.Fatalf("old mirror leaked:\n%s", out)
	}
}

func TestBuildDefault(t *testing.T) {
	cfg := BuildDefault("/etc/apt/sources.list.d", []string{"Sisyphus/x86_64", "Sisyphus/noarch"})
	if len(cfg.SrcFiles) != 1 || filepath.Base(cfg.SrcFiles[0]) != "alt.list" {
		t.Fatalf("srcfiles=%v", cfg.SrcFiles)
	}
	if len(cfg.Lines) != 2 {
		t.Fatalf("lines=%d", len(cfg.Lines))
	}
}

func TestCheckLegacySourcesList(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, "sources.list")
	managed := Config{Lines: []Line{{
		File:    "/etc/apt/sources.list.d/alt.list",
		Raw:     "rpm [alt] https://mirror.example/alt p11/branch/x86_64 classic",
		Managed: true,
		Label:   "[alt]",
		URL:     "https://mirror.example/alt",
		RelPath: "p11/branch/x86_64",
		Comps:   "classic",
	}}}
	content := strings.Join([]string{
		"# comment",
		"rpm [p11] https://mirror.example/alt p11/branch/x86_64 classic",
		"rpm [p11] http://other.example/alt p11/branch/x86_64 classic",
		"rpm [p11] https://mirror.example/alt p11/branch/noarch classic",
		"rpm [p11] cdrom://cdrom p11/branch/x86_64 classic",
		"",
	}, "\n")
	if err := os.WriteFile(legacy, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	warns := CheckLegacySourcesList(legacy, managed)
	kinds := map[string]int{}
	for _, w := range warns {
		kinds[w.Kind]++
	}
	// duplicate: same URL; conflict: different URL; legacy: unmanaged relpath not in managed keys;
	// cdrom line is parsed as rpm and mismatches managed URL => conflict (not cdrom warning).
	if kinds["duplicate"] != 1 || kinds["conflict"] != 2 || kinds["legacy"] != 1 {
		t.Fatalf("warns=%+v kinds=%v", warns, kinds)
	}
}

func TestFindLatestBackupAndRollbackNoBackup(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "sources.list.d")
	if err := os.MkdirAll(base, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := FindLatestBackup(base); got != "" {
		t.Fatalf("got=%q", got)
	}
	if _, err := Rollback(base); err == nil {
		t.Fatal("expected error")
	}
	// create fake backups
	for _, s := range []string{"sources.list.d.bak-20260101-000000", "sources.list.d.bak-20260201-000000"} {
		if err := os.MkdirAll(filepath.Join(dir, s), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if got := filepath.Base(FindLatestBackup(base)); got != "sources.list.d.bak-20260201-000000" {
		t.Fatalf("got=%q", got)
	}
}

func TestNormalizeAndHost(t *testing.T) {
	u, err := normalizeMirrorURL("https://example.org/altlinux/")
	if err != nil || u != "https://example.org/altlinux" {
		t.Fatalf("u=%q err=%v", u, err)
	}
	if _, err := normalizeMirrorURL("ftp://example.org/alt"); err == nil {
		t.Fatal("expected scheme error")
	}
	if hostFromURL("https://mirror.example.org/altlinux") != "mirror.example.org" {
		t.Fatal("hostFromURL")
	}
}
