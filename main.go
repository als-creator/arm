// Command arm — TUI для тестирования и применения зеркал ALT Linux.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/als-creator/arm/internal/aptcfg"
	"github.com/als-creator/arm/internal/i18n"
	"github.com/als-creator/arm/internal/mirrors"
	"github.com/als-creator/arm/internal/probe"
	"github.com/als-creator/arm/internal/settings"
	"github.com/als-creator/arm/internal/sysinfo"
	"github.com/als-creator/arm/internal/tui"
)

// version задаётся при сборке (-ldflags -X main.version=...), по умолчанию для dev-сборок.
var version = "1.0.2"

func main() {
	tr := i18n.New(i18n.Detect(""))
	mirrorsFile := flag.String("mirrors-file", "", "path to mirrors file")
	branch := flag.String("branch", "", "branch override (sisyphus, p11, ...)")
	arch := flag.String("arch", "", "arch override (x86_64, aarch64, ...)")
	sourcesDir := flag.String("sources-dir", "/etc/apt/sources.list.d", "apt sources.list.d directory")
	maxTime := flag.Int("max-time", 15, "max seconds per mirror speed test")
	maxAge := flag.Int("max-age-hours", 72, "max index age in hours")
	parallel := flag.Int("parallel", 6, "parallel tests")
	allowStale := flag.Bool("allow-stale", false, "allow stale mirrors")
	dryRun := flag.Bool("dry-run", false, "do not write config; print generated config in plain mode")
	topN := flag.Int("top", 1, "number of best mirrors for --dry-run config")
	rollback := flag.Bool("rollback", false, "restore latest backup")
	noTUI := flag.Bool("plain", false, "plain text output")
	showVersion := flag.Bool("version", false, "show version")
	list := flag.Bool("list", false, "list mirrors")
	jsonOut := flag.Bool("json", false, "JSON output (for --list/--plain)")
	printConfig := flag.Bool("print-config-path", false, "print config path and exit")
	doctor := flag.Bool("doctor", false, "print diagnostics and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("arm v%s\n", version)
		return
	}
	if *printConfig {
		p, err := settings.ConfigPath()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(p)
		return
	}
	if *doctor {
		runDoctor(tr, *mirrorsFile, *branch, *arch, *sourcesDir, *jsonOut)
		return
	}
	if *list {
		ms := mirrors.Default()
		if *jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(ms)
			return
		}
		for _, m := range ms {
			fmt.Printf("%s\t%s\t%s\n", m.Host, m.DistDir, m.Comment)
		}
		return
	}
	if *rollback {
		backup, err := aptcfg.Rollback(*sourcesDir)
		if err != nil {
			fmt.Fprintln(os.Stderr, "rollback:", err)
			os.Exit(1)
		}
		fmt.Println("restored from", backup)
		return
	}

	if !*noTUI && term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) {
		err := tui.Run(tr, tui.Options{
			Version:     version,
			MirrorsFile: *mirrorsFile,
			Branch:      *branch, Arch: *arch,
			MaxTime: *maxTime, MaxAgeHours: *maxAge,
			Parallel: *parallel, AllowStale: *allowStale,
			DryRun:     *dryRun,
			SourcesDir: *sourcesDir,
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	// plain mode: для не-TTY/скриптов — печатает рейтинг в stdout без tview.
	runPlain(tr, *mirrorsFile, *branch, *arch, *sourcesDir, *maxTime, *maxAge, *parallel, *allowStale, *dryRun, *topN, *jsonOut)
}

// runDoctor печатает диагностику окружения/конфига без изменений системы.
func runDoctor(tr *i18n.Translator, mirrorsFile, branch, arch, sourcesDir string, jsonOut bool) {
	sys := sysinfo.Detect(branch, arch)
	ms := mirrors.Default()
	mf := mirrorsFile
	userMF := ""
	if mf == "" {
		if dir, err := os.UserConfigDir(); err == nil {
			cand := filepath.Join(dir, "arm", "mirrors.txt")
			userMF = cand
			if _, err := os.Stat(cand); err == nil {
				mf = cand
			}
		}
	} else {
		userMF = mf
	}
	if mf != "" {
		if loaded, err := mirrors.LoadFile(mf); err == nil && len(loaded) > 0 {
			ms = loaded
		}
	}
	cfgPath, _ := settings.ConfigPath()
	if sourcesDir == "" {
		sourcesDir = "/etc/apt/sources.list.d"
	}
	legacy := "/etc/apt/sources.list"
	cfg, _ := aptcfg.Parse(sourcesDir)
	relpaths := sysinfo.DefaultRelpaths(sys.Branch, sys.Arch)
	if len(cfg.RelPaths) > 0 {
		relpaths = cfg.RelPaths
	}
	legacyWarns := aptcfg.CheckLegacySourcesList(legacy, cfg)
	_, aptErr := os.Stat("/usr/bin/apt-get")
	_, sourcesDirErr := os.Stat(sourcesDir)
	_, legacyErr := os.Stat(legacy)
	_, cfgErr := os.Stat(cfgPath)
	_, mfErr := os.Stat(userMF)
	sourcesDirWritable := false
	if sourcesDirErr == nil {
		// Проверка прав записи без изменения данных (создаём и удаляем временный файл).
		tmp := filepath.Join(sourcesDir, ".arm-write-test")
		f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			_ = f.Close()
			_ = os.Remove(tmp)
			sourcesDirWritable = true
		}
	}

	type diag struct {
		ALT                bool     `json:"alt"`
		Branch             string   `json:"branch"`
		Arch               string   `json:"arch"`
		System             string   `json:"system"`
		ConfigPath         string   `json:"config_path"`
		ConfigExists       bool     `json:"config_exists"`
		SourcesDir         string   `json:"sources_dir"`
		SourcesDirExists   bool     `json:"sources_dir_exists"`
		SourcesDirWritable bool     `json:"sources_dir_writable"`
		LegacySources      string   `json:"legacy_sources"`
		LegacyExists       bool     `json:"legacy_sources_exists"`
		LegacyWarnings     int      `json:"legacy_warnings"`
		AptGetExists       bool     `json:"apt_get_exists"`
		MirrorsCount       int      `json:"mirrors_count"`
		MirrorsFile        string   `json:"mirrors_file"`
		MirrorsFileExists  bool     `json:"mirrors_file_exists"`
		ManagedLines       int      `json:"managed_lines"`
		Relpaths           []string `json:"relpaths"`
		Notes              []string `json:"notes"`
	}
	d := diag{
		ALT: sys.IsALT, Branch: sys.Branch, Arch: sys.Arch, System: sys.Name,
		ConfigPath: cfgPath, ConfigExists: cfgErr == nil,
		SourcesDir: sourcesDir, SourcesDirExists: sourcesDirErr == nil, SourcesDirWritable: sourcesDirWritable,
		LegacySources: legacy, LegacyExists: legacyErr == nil,
		LegacyWarnings: len(legacyWarns), AptGetExists: aptErr == nil,
		MirrorsCount: len(ms), MirrorsFile: userMF, MirrorsFileExists: mfErr == nil,
		ManagedLines: len(cfg.Lines), Relpaths: relpaths,
	}
	if !sys.IsALT {
		d.Notes = append(d.Notes, "not ALT Linux (apply blocked in TUI)")
	}
	if sys.Branch == "" || sys.Arch == "" {
		d.Notes = append(d.Notes, "branch/arch not fully detected")
	}
	if sourcesDirErr != nil {
		d.Notes = append(d.Notes, "sources.list.d not found")
	}
	if aptErr != nil {
		d.Notes = append(d.Notes, "apt-get not found")
	}
	if len(legacyWarns) > 0 {
		d.Notes = append(d.Notes, fmt.Sprintf("legacy sources.list has %d warning(s)", len(legacyWarns)))
	}
	if len(cfg.Lines) == 0 {
		d.Notes = append(d.Notes, "no managed apt lines found; default config would be generated")
	}

	if jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(d)
		return
	}
	fmt.Printf("arm v%s doctor\n", version)
	fmt.Printf("system: %s (alt=%v)\n", d.System, d.ALT)
	fmt.Printf("branch: %s  arch: %s\n", d.Branch, d.Arch)
	fmt.Printf("config: %s (exists=%v)\n", d.ConfigPath, d.ConfigExists)
	fmt.Printf("sources.list.d: %s (exists=%v writable=%v)\n", d.SourcesDir, d.SourcesDirExists, d.SourcesDirWritable)
	fmt.Printf("sources.list: %s (exists=%v warnings=%d)\n", d.LegacySources, d.LegacyExists, d.LegacyWarnings)
	fmt.Printf("apt-get: %v\n", d.AptGetExists)
	fmt.Printf("mirrors: %d (file=%s exists=%v)\n", d.MirrorsCount, d.MirrorsFile, d.MirrorsFileExists)
	fmt.Printf("managed lines: %d\n", d.ManagedLines)
	fmt.Printf("relpaths: %s\n", strings.Join(d.Relpaths, ", "))
	for _, n := range d.Notes {
		fmt.Println("note:", n)
	}
}

func runPlain(tr *i18n.Translator, mirrorsFile, branch, arch, sourcesDir string, maxTime, maxAge, parallel int, allowStale, dryRun bool, topN int, jsonOut bool) {
	st, _ := settings.Load()
	speedUnit := st.SpeedUnitOrDefault()
	sys := sysinfo.Detect(branch, arch)
	ms := mirrors.Default()
	mf := mirrorsFile
	if mf == "" {
		if dir, err := os.UserConfigDir(); err == nil {
			cand := filepath.Join(dir, "arm", "mirrors.txt")
			if _, err := os.Stat(cand); err == nil {
				mf = cand
			}
		}
	}
	if mf != "" {
		if loaded, err := mirrors.LoadFile(mf); err == nil && len(loaded) > 0 {
			ms = loaded
		}
	}
	if sourcesDir == "" {
		sourcesDir = "/etc/apt/sources.list.d"
	}
	cfg, err := aptcfg.Parse(sourcesDir)
	relpaths := sysinfo.DefaultRelpaths(sys.Branch, sys.Arch)
	if err == nil && len(cfg.Lines) > 0 {
		relpaths = cfg.RelPaths
	} else if err != nil || len(cfg.Lines) == 0 {
		cfg = aptcfg.BuildDefault(sourcesDir, relpaths)
	}
	fmt.Printf("arm v%s\n", version)
	fmt.Printf("branch=%s arch=%s mirrors=%d\n", sys.Branch, sys.Arch, len(ms))
	ctx := context.Background()
	results := probe.TestAll(ctx, ms, relpaths, probe.Options{
		MaxTime:     time.Duration(maxTime) * time.Second,
		MaxAgeHours: maxAge,
		Parallel:    parallel,
		AllowStale:  allowStale,
	}, func(p probe.Progress) {
		fmt.Fprintf(os.Stderr, "\r%d/%d", p.Done, p.Total)
	})
	fmt.Fprintln(os.Stderr)
	display := probe.DedupForDisplay(results)
	if jsonOut && !dryRun {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(display)
		return
	}
	for i, r := range display {
		status := "ok"
		if !r.OK {
			status = r.Reason
		}
		if r.OK && r.Stale {
			status = "stale"
		}
		fmt.Printf("%2d. %-35s %-5s %10s  %s\n", i+1, r.Mirror.Host, r.Scheme, probe.FormatSpeed(r.SpeedMBs, speedUnit), status)
	}

	// --dry-run: сгенерировать конфиг для лучшего рабочего зеркала и вывести в stdout.
	// Ничего не записывает на диск.
	if !dryRun {
		return
	}
	if topN < 1 {
		topN = 1
	}
	var selected []string
	for i := range display {
		r := display[i]
		if r.OK && r.Complete {
			selected = append(selected, r.URL)
			if len(selected) >= topN {
				break
			}
		}
	}
	if len(selected) == 0 {
		fmt.Fprintln(os.Stderr, "dry-run: no working mirror found")
		os.Exit(1)
	}
	files, err := aptcfg.Compose(cfg, selected, sys.Branch, sys.Arch, version)
	if err != nil {
		fmt.Fprintln(os.Stderr, "dry-run:", err)
		os.Exit(1)
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	if jsonOut {
		out := map[string]any{"selected": selected, "files": files}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(out)
		return
	}
	for _, name := range names {
		fmt.Printf("----- %s -----\n%s", name, files[name])
		if !strings.HasSuffix(files[name], "\n") {
			fmt.Println()
		}
	}
}
