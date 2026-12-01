// Package mirrors содержит список зеркал ALT Linux.
package mirrors

import (
	"bufio"
	"os"
	"strings"
)

// Mirror описывает зеркало репозитория ALT Linux.
type Mirror struct {
	Host    string
	DistDir string
	Comment string
}

// Default возвращает встроенный список зеркал.
// Включает mirror.yandex.ru по запросу пользователя.
func Default() []Mirror {
	return []Mirror{
		{Host: "ftp.altlinux.org", DistDir: "/pub/distributions/ALTLinux", Comment: "Официальное зеркало ALT Linux Team (Москва)"},
		{Host: "mirror.yandex.ru", DistDir: "/altlinux", Comment: "Яндекс"},
		{Host: "mirror.datacenter.by", DistDir: "/pub/ALTLinux", Comment: "Белтелеком (Минск, Беларусь)"},
		{Host: "distrib-coffee.ipsl.jussieu.fr", DistDir: "/pub/linux/altlinux", Comment: "IPSL (Париж, Франция)"},
		{Host: "mirror.truenetwork.ru", DistDir: "/altlinux", Comment: "TrueNetwork"},
		{Host: "mirror.cs.msu.ru", DistDir: "/alt", Comment: "МГУ им. Ломоносова"},
		{Host: "mirror.eterfund.ru", DistDir: "/mirror.yandex.ru/altlinux", Comment: "EterFund (зеркало Яндекса)"},
		{Host: "mirror.mephi.ru", DistDir: "/ALTLinux", Comment: "НИЯУ МИФИ (только http)"},
		{Host: "download.basealt.ru", DistDir: "/pub/distributions/ALTLinux", Comment: "Базальт СПО"},
		{Host: "download.etersoft.ru", DistDir: "/pub/ALTLinux", Comment: "Etersoft"},
	}
}

// LoadFile читает зеркала из файла формата "host|distdir|comment".
func LoadFile(path string) ([]Mirror, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var out []Mirror
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "|", 3)
		if len(parts) < 2 {
			continue
		}
		m := Mirror{Host: strings.TrimSpace(parts[0]), DistDir: strings.TrimSpace(parts[1])}
		if len(parts) == 3 {
			m.Comment = strings.TrimSpace(parts[2])
		}
		if m.Host != "" {
			out = append(out, m)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
