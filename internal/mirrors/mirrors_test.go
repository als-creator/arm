package mirrors

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "mirrors.txt")
	data := "# comment\nmirror.yandex.ru|/altlinux|Yandex\n\nftp.altlinux.org|/pub/distributions/ALTLinux|ALT\nbadline\n"
	if err := os.WriteFile(p, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
	ms, err := LoadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 2 {
		t.Fatalf("got %d", len(ms))
	}
	if ms[0].Host != "mirror.yandex.ru" || ms[0].DistDir != "/altlinux" {
		t.Fatalf("bad first: %+v", ms[0])
	}
}

func TestLoadFileSkipsInvalid(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "mirrors.txt")
	data := "ok.example.org|/altlinux|ok\nhttp://bad.example.org|/altlinux|bad\nbad host|/altlinux|bad\nok2.example.org|badpath|bad\nok3.example.org|/ok/path|ok\n"
	if err := os.WriteFile(p, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
	ms, err := LoadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 2 {
		t.Fatalf("got %d: %+v", len(ms), ms)
	}
	if ms[0].Host != "ok.example.org" || ms[1].Host != "ok3.example.org" {
		t.Fatalf("%+v", ms)
	}
}

func TestValidate(t *testing.T) {
	good := []Mirror{{Host: "ftp.altlinux.org", DistDir: "/pub/distributions/ALTLinux"}}
	for _, m := range good {
		if err := m.Validate(); err != nil {
			t.Fatalf("good rejected: %v", err)
		}
	}
	bad := []Mirror{
		{Host: "", DistDir: "/alt"},
		{Host: "http://x.org", DistDir: "/alt"},
		{Host: "x.org/evil", DistDir: "/alt"},
		{Host: "x org", DistDir: "/alt"},
		{Host: "x.org", DistDir: "alt"},
		{Host: "x.org", DistDir: "/a b"},
		{Host: "x.org", DistDir: "/a/../b"},
	}
	for _, m := range bad {
		if err := m.Validate(); err == nil {
			t.Fatalf("bad accepted: %+v", m)
		}
	}
}

func TestNormalizeURL(t *testing.T) {
	u, err := NormalizeURL("https://ftp.altlinux.org/pub/distributions/ALTLinux/")
	if err != nil || u != "https://ftp.altlinux.org/pub/distributions/ALTLinux" {
		t.Fatalf("%q %v", u, err)
	}
	for _, bad := range []string{"ftp://x.org/a", "https://u:p@x.org/a", "https://x.org/a?q=1", "https://x.org/a#f", "javascript:alert(1)", "https://x.org/a/../b"} {
		if _, err := NormalizeURL(bad); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestDefaultHasYandex(t *testing.T) {
	for _, m := range Default() {
		if m.Host == "mirror.yandex.ru" {
			return
		}
	}
	t.Fatal("mirror.yandex.ru missing from Default()")
}
