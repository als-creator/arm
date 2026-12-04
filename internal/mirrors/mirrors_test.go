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

func TestDefaultHasYandex(t *testing.T) {
	for _, m := range Default() {
		if m.Host == "mirror.yandex.ru" {
			return
		}
	}
	t.Fatal("mirror.yandex.ru missing from Default()")
}
