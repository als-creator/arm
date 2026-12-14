// Package aptcfg читает и пишет конфигурацию APT-зеркал ALT Linux.
package aptcfg

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Line — строка rpm из sources.list.d.
type Line struct {
	File    string
	Raw     string
	Managed bool
	Label   string
	URL     string
	RelPath string
	Comps   string
}

// Config — разобранная конфигурация.
type Config struct {
	Dir      string
	Lines    []Line
	SrcFiles []string
	RelPaths []string
}

// isManagedRelPath ограничивает управляемые пути ALT: sisyphus/* и pN/*.
// Это предотвращает случайный захват нестандартных/ports путей.
func isManagedRelPath(rp string) bool {
	l := strings.ToLower(rp)
	if strings.HasPrefix(l, "sisyphus/") {
		return true
	}
	if len(l) < 2 || l[0] != 'p' {
		return false
	}
	i := 1
	for i < len(l) && l[i] >= '0' && l[i] <= '9' {
		i++
	}
	return i > 1 && i < len(l) && l[i] == '/'
}

// parseRPM разбирает rpm/rpm-src строку ALT sources.list.
// Формат: rpm [label] URL relpath comps...
func parseRPM(line string) (typ, label, url, relpath, comps string, ok bool) {
	fields := strings.Fields(line)
	if len(fields) < 4 || (fields[0] != "rpm" && fields[0] != "rpm-src") {
		return "", "", "", "", "", false
	}
	typ = fields[0]
	idx := 1
	if strings.HasPrefix(fields[idx], "[") {
		label = fields[idx]
		idx++
	} else {
		label = "[alt]"
	}
	if idx >= len(fields) {
		return "", "", "", "", "", false
	}
	url = fields[idx]
	idx++
	if idx >= len(fields) {
		return "", "", "", "", "", false
	}
	relpath = fields[idx]
	idx++
	if idx < len(fields) {
		comps = strings.Join(fields[idx:], " ")
	}
	return typ, label, url, relpath, comps, true
}

// normalizeURL убирает завершающий слэш для сравнения URL.
func normalizeURL(u string) string { return strings.TrimRight(strings.TrimSpace(u), "/") }

// Parse читает управляемые rpm-строки из dir/*.list.
func Parse(dir string) (Config, error) {
	cfg := Config{Dir: dir}
	entries, err := filepath.Glob(filepath.Join(dir, "*.list"))
	if err != nil {
		return cfg, err
	}
	sort.Strings(entries)
	relSeen := map[string]bool{}
	srcSeen := map[string]bool{}
	for _, file := range entries {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		hasManaged := false
		for _, raw := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
			if strings.TrimSpace(raw) == "" {
				continue
			}
			_, label, u, rp, comps, ok := parseRPM(raw)
			if !ok || !strings.HasPrefix(u, "http") || !isManagedRelPath(rp) {
				continue
			}
			cfg.Lines = append(cfg.Lines, Line{
				File: file, Raw: raw, Managed: true,
				Label: label, URL: u, RelPath: rp, Comps: comps,
			})
			hasManaged = true
			if !relSeen[rp] {
				relSeen[rp] = true
				cfg.RelPaths = append(cfg.RelPaths, rp)
			}
		}
		if hasManaged && !srcSeen[file] {
			srcSeen[file] = true
			cfg.SrcFiles = append(cfg.SrcFiles, file)
		}
	}
	return cfg, nil
}

// BuildDefault строит синтетическую конфигурацию, если управляемых строк нет.
func BuildDefault(dir string, relpaths []string) Config {
	file := filepath.Join(dir, "alt.list")
	cfg := Config{Dir: dir, SrcFiles: []string{file}, RelPaths: append([]string(nil), relpaths...)}
	for _, rp := range relpaths {
		raw := fmt.Sprintf("rpm [alt] <URL> %s classic", rp)
		cfg.Lines = append(cfg.Lines, Line{File: file, Raw: raw, Managed: true, Label: "[alt]", URL: "<URL>", RelPath: rp, Comps: "classic"})
	}
	return cfg
}

// Compose генерирует содержимое файлов *.list для выбранных URL зеркал.
// Возвращает map[basename]content.
func Compose(cfg Config, mirrorURLs []string, branch, arch, version string) (map[string]string, error) {
	if len(mirrorURLs) == 0 {
		return nil, fmt.Errorf("не выбрано ни одного зеркала")
	}
	clean := make([]string, 0, len(mirrorURLs))
	seen := map[string]bool{}
	for _, raw := range mirrorURLs {
		u, err := normalizeMirrorURL(raw)
		if err != nil {
			return nil, fmt.Errorf("некорректный URL зеркала %q: %w", raw, err)
		}
		if seen[u] {
			continue
		}
		seen[u] = true
		clean = append(clean, u)
	}
	mirrorURLs = clean
	out := map[string]string{}
	for _, src := range cfg.SrcFiles {
		base := filepath.Base(src)
		var b strings.Builder
		fmt.Fprintf(&b, "# Файл перегенерирован arm v%s %s\n", version, time.Now().Format("2006-01-02 15:04:05"))
		fmt.Fprintf(&b, "# Ветка: %s, архитектура: %s\n", branch, arch)
		b.WriteString("# Зеркала выбраны по скорости и свежести индексов.\n\n")

		// Сохраняем неуправляемые строки из оригинала
		if data, err := os.ReadFile(src); err == nil {
			for _, raw := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
				managed := false
				for _, l := range cfg.Lines {
					if l.File == src && l.Raw == raw {
						managed = true
						break
					}
				}
				if !managed {
					b.WriteString(raw)
					b.WriteString("\n")
				}
			}
		}
		b.WriteString("\n")
		for _, u := range mirrorURLs {
			host := hostFromURL(u)
			fmt.Fprintf(&b, "# --- %s ---\n", host)
			for _, l := range cfg.Lines {
				if l.File != src {
					continue
				}
				fmt.Fprintf(&b, "rpm %s %s %s %s\n", l.Label, u, l.RelPath, l.Comps)
			}
		}
		out[base] = b.String()
	}
	return out, nil
}

func normalizeMirrorURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("unsupported scheme %q", u.Scheme)
	}
	if u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("invalid url")
	}
	h := u.Hostname()
	if h == "" || strings.ContainsAny(h, " /\\\t\r\n") {
		return "", fmt.Errorf("invalid host")
	}
	p := u.EscapedPath()
	if p == "" || !strings.HasPrefix(p, "/") || strings.Contains(p, "..") {
		return "", fmt.Errorf("invalid path")
	}
	return u.Scheme + "://" + u.Host + strings.TrimRight(p, "/"), nil
}

// hostFromURL извлекает host из URL для человекочитаемых заголовков в конфиге.
func hostFromURL(u string) string {
	u = strings.TrimPrefix(u, "https://")
	u = strings.TrimPrefix(u, "http://")
	if i := strings.IndexByte(u, '/'); i >= 0 {
		return u[:i]
	}
	return u
}

// SourceWarning — предупреждение о legacy /etc/apt/sources.list.
type SourceWarning struct {
	Kind    string // "legacy", "duplicate", "conflict", "cdrom"
	File    string
	Line    string
	RelPath string
	Detail  string
}

// CheckLegacySourcesList проверяет /etc/apt/sources.list на дубли/расхождения
// с управляемыми строками из cfg (sources.list.d). Не переписывает файл.
func CheckLegacySourcesList(path string, cfg Config) []SourceWarning {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	type key struct{ typ, relpath, comps string }
	managed := map[key]Line{}
	for _, l := range cfg.Lines {
		t, _, _, rp, comps, ok := parseRPM(l.Raw)
		if !ok {
			t = "rpm"
		}
		managed[key{t, rp, comps}] = l
	}
	var warns []SourceWarning
	hasCDROM := false
	for _, raw := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		trim := strings.TrimSpace(raw)
		if trim == "" || strings.HasPrefix(trim, "#") {
			continue
		}
		typ, _, u, rp, comps, ok := parseRPM(trim)
		if !ok {
			// active cdrom/file rpm?
			f := strings.Fields(trim)
			if len(f) >= 3 && f[0] == "rpm" {
				if strings.HasPrefix(f[1], "cdrom:") || strings.HasPrefix(f[1], "file:") || (len(f) > 2 && (strings.HasPrefix(f[2], "cdrom:") || strings.HasPrefix(f[2], "file:"))) {
					hasCDROM = true
				}
			}
			continue
		}
		if !isManagedRelPath(rp) {
			continue
		}
		k := key{typ, rp, comps}
		if m, exists := managed[k]; exists {
			if normalizeURL(u) == normalizeURL(m.URL) {
				warns = append(warns, SourceWarning{Kind: "duplicate", File: path, Line: trim, RelPath: rp, Detail: m.File})
			} else {
				warns = append(warns, SourceWarning{Kind: "conflict", File: path, Line: trim, RelPath: rp, Detail: m.URL + " vs " + u})
			}
		} else {
			warns = append(warns, SourceWarning{Kind: "legacy", File: path, Line: trim, RelPath: rp, Detail: "управляемая ALT-строка вне sources.list.d"})
		}
	}
	if hasCDROM {
		warns = append(warns, SourceWarning{Kind: "cdrom", File: path, Detail: "активный cdrom/file источник — проверьте, не конфликтует с сетевыми зеркалами"})
	}
	return warns
}

// Elevate runs a shell command as root.
// Supports sudo, doas, run0, su (like gofm privileged flow).
func Elevate(cmd string) error {
	if os.Geteuid() == 0 {
		c := exec.Command("sh", "-c", cmd)
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		return c.Run()
	}
	if p, err := exec.LookPath("sudo"); err == nil {
		c := exec.Command(p, "sh", "-c", cmd)
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		c.Stdin = os.Stdin
		return c.Run()
	}
	if p, err := exec.LookPath("doas"); err == nil {
		c := exec.Command(p, "sh", "-c", cmd)
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		c.Stdin = os.Stdin
		return c.Run()
	}
	if p, err := exec.LookPath("run0"); err == nil {
		c := exec.Command(p, "sh", "-c", cmd)
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		c.Stdin = os.Stdin
		return c.Run()
	}
	if _, err := exec.LookPath("su"); err == nil {
		c := exec.Command("su", "-", "root", "-c", cmd)
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		c.Stdin = os.Stdin
		return c.Run()
	}
	return fmt.Errorf("не найден sudo/doas/run0/su для повышения прав")
}

// Apply пишет файлы в dir, делая бэкап. Возвращает путь бэкапа.
func Apply(dir string, files map[string]string) (string, error) {
	stamp := time.Now().Format("20060102-150405")
	backup := dir + ".bak-" + stamp
	// write temp files
	tmpDir, err := os.MkdirTemp("", "arm-apt-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)
	var installParts []string
	for base, content := range files {
		p := filepath.Join(tmpDir, base)
		if err := os.WriteFile(p, []byte(content), 0644); err != nil {
			return "", err
		}
		installParts = append(installParts, fmt.Sprintf("install -m 644 '%s' '%s'", p, filepath.Join(dir, base)))
	}
	cmd := fmt.Sprintf("cp -a '%s' '%s' && %s", dir, backup, strings.Join(installParts, " && "))
	if err := Elevate(cmd); err != nil {
		return "", fmt.Errorf("не удалось записать конфигурацию: %w", err)
	}
	return backup, nil
}

// FindLatestBackup ищет последний бэкап.
func FindLatestBackup(dir string) string {
	matches, _ := filepath.Glob(dir + ".bak-*")
	if len(matches) == 0 {
		return ""
	}
	sort.Strings(matches)
	return matches[len(matches)-1]
}

// Rollback восстанавливает последний бэкап.
func Rollback(dir string) (string, error) {
	backup := FindLatestBackup(dir)
	if backup == "" {
		return "", fmt.Errorf("бэкапов %s.bak-* не найдено", dir)
	}
	stamp := time.Now().Format("20060102-150405")
	broken := dir + ".broken-" + stamp
	cmd := fmt.Sprintf("mv '%s' '%s' && cp -a '%s' '%s'", dir, broken, backup, dir)
	if err := Elevate(cmd); err != nil {
		return "", err
	}
	return backup, nil
}
