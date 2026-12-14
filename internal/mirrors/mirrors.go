// Package mirrors содержит список зеркал ALT Linux.
package mirrors

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
)

var hostRe = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9.-]*[a-zA-Z0-9])?$`)

// Mirror описывает зеркало репозитория ALT Linux.
type Mirror struct {
	Host    string `json:"host"`
	DistDir string `json:"distdir"`
	Comment string `json:"comment,omitempty"`
}

// Validate проверяет, что зеркало безопасно для использования в конфиге APT.
func (m Mirror) Validate() error {
	h := strings.TrimSpace(m.Host)
	if h == "" {
		return fmt.Errorf("empty host")
	}
	if strings.Contains(h, "://") || strings.ContainsAny(h, "/\\ \t\r\n") {
		return fmt.Errorf("invalid host %q", m.Host)
	}
	if !hostRe.MatchString(h) {
		return fmt.Errorf("invalid host %q", m.Host)
	}
	d := strings.TrimSpace(m.DistDir)
	if d == "" || !strings.HasPrefix(d, "/") {
		return fmt.Errorf("invalid distdir %q", m.DistDir)
	}
	if strings.ContainsAny(d, " \t\r\n") {
		return fmt.Errorf("invalid distdir %q", m.DistDir)
	}
	if strings.Contains(d, "..") {
		return fmt.Errorf("invalid distdir %q", m.DistDir)
	}
	if _, err := url.Parse("https://" + h + d); err != nil {
		return fmt.Errorf("invalid mirror %s: %w", h, err)
	}
	return nil
}

// NormalizeURL нормализует URL зеркала и проверяет схему/формат.
func NormalizeURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("unsupported scheme %q", u.Scheme)
	}
	if u.Host == "" {
		return "", fmt.Errorf("empty host")
	}
	if u.User != nil {
		return "", fmt.Errorf("userinfo not allowed")
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("query/fragment not allowed")
	}
	host := u.Hostname()
	if host == "" || strings.ContainsAny(host, "/\\ \t\r\n") {
		return "", fmt.Errorf("invalid host")
	}
	p := u.EscapedPath()
	if p == "" {
		p = "/"
	}
	if !strings.HasPrefix(p, "/") || strings.Contains(p, "..") {
		return "", fmt.Errorf("invalid path")
	}
	return u.Scheme + "://" + u.Host + strings.TrimRight(p, "/"), nil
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
		if err := m.Validate(); err != nil {
			continue
		}
		out = append(out, m)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
