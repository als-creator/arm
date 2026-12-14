// Package sysinfo определяет параметры системы ALT Linux.
package sysinfo

import (
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
)

// Info — информация о системе.
type Info struct {
	IsALT  bool
	Name   string
	Branch string
	Arch   string
}

// Detect определяет систему, ветку и архитектуру.
// override используется для --branch/--arch и тестов; пустые значения — автоопределение.
func Detect(branchOverride, archOverride string) Info {
	info := Info{}
	info.IsALT, info.Name = detectALT()
	info.Branch = detectBranch(branchOverride)
	info.Arch = detectArch(archOverride)
	return info
}

// detectALT проверяет признаки ALT Linux через /etc/altrelease и /etc/os-release.
func detectALT() (bool, string) {
	name := ""
	if data, err := os.ReadFile("/etc/altrelease"); err == nil {
		name = strings.TrimSpace(string(data))
	}
	isALT := name != ""
	if data, err := os.ReadFile("/etc/os-release"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "ID=") {
				v := strings.Trim(strings.TrimPrefix(line, "ID="), "\"")
				if v == "altlinux" {
					isALT = true
				}
			}
			if strings.HasPrefix(line, "PRETTY_NAME=") && name == "" {
				name = strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), "\"")
			}
		}
	}
	return isALT, name
}

// detectBranch определяет ветку (sisyphus/p10/p11/...) через rpm macro или altrelease.
func detectBranch(override string) string {
	if override != "" {
		return strings.ToLower(override)
	}
	if out, err := exec.Command("rpm", "--eval", "%_priority_distbranch").Output(); err == nil {
		b := strings.TrimSpace(string(out))
		if b != "" && !strings.HasPrefix(b, "%") {
			return strings.ToLower(b)
		}
	}
	if data, err := os.ReadFile("/etc/altrelease"); err == nil {
		rel := string(data)
		lower := strings.ToLower(rel)
		if strings.Contains(lower, "sisyphus") {
			return "sisyphus"
		}
		re := regexp.MustCompile(`(?i)\b(p[0-9]{1,2})\b`)
		if m := re.FindStringSubmatch(rel); len(m) > 1 {
			return strings.ToLower(m[1])
		}
	}
	return "sisyphus"
}

// detectArch определяет архитектуру через rpm macro, с fallback на runtime.GOARCH.
func detectArch(override string) string {
	if override != "" {
		return override
	}
	if out, err := exec.Command("rpm", "--eval", "%_arch").Output(); err == nil {
		a := strings.TrimSpace(string(out))
		if a != "" && !strings.HasPrefix(a, "%") {
			return a
		}
	}
	a := runtime.GOARCH
	if a == "amd64" {
		return "x86_64"
	}
	if a == "arm64" {
		return "aarch64"
	}
	if a != "" {
		return a
	}
	return "x86_64"
}

// DefaultRelpaths возвращает стандартные relpath для ветки/архитектуры.
func DefaultRelpaths(branch, arch string) []string {
	if strings.ToLower(branch) == "sisyphus" {
		rp := []string{"Sisyphus/" + arch}
		if arch == "x86_64" {
			rp = append(rp, "Sisyphus/x86_64-i586")
		}
		return append(rp, "Sisyphus/noarch")
	}
	b := branch
	rp := []string{b + "/branch/" + arch}
	if arch == "x86_64" {
		rp = append(rp, b+"/branch/x86_64-i586")
	}
	return append(rp, b+"/branch/noarch")
}
