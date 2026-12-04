// Command arm — TUI для тестирования и применения зеркал ALT Linux.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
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
	maxTime := flag.Int("max-time", 15, "max seconds per mirror speed test")
	maxAge := flag.Int("max-age-hours", 72, "max index age in hours")
	parallel := flag.Int("parallel", 6, "parallel tests")
	allowStale := flag.Bool("allow-stale", false, "allow stale mirrors")
	dryRun := flag.Bool("dry-run", false, "do not write config")
	rollback := flag.Bool("rollback", false, "restore latest backup")
	noTUI := flag.Bool("plain", false, "plain text output")
	showVersion := flag.Bool("version", false, "show version")
	list := flag.Bool("list", false, "list mirrors")
	jsonOut := flag.Bool("json", false, "JSON output (for --list/--plain)")
	printConfig := flag.Bool("print-config-path", false, "print config path and exit")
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
		dir := "/etc/apt/sources.list.d"
		backup, err := aptcfg.Rollback(dir)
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
			DryRun: *dryRun,
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	// plain mode: для не-TTY/скриптов — печатает рейтинг в stdout без tview.
	runPlain(tr, *mirrorsFile, *branch, *arch, *maxTime, *maxAge, *parallel, *allowStale, *jsonOut)
}

// runPlain выполняет тест зеркал в текстовом режиме и печатает рейтинг.
// Не применяет изменения: только диагностика/выбор.
func runPlain(tr *i18n.Translator, mirrorsFile, branch, arch string, maxTime, maxAge, parallel int, allowStale bool, jsonOut bool) {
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
	dir := "/etc/apt/sources.list.d"
	cfg, err := aptcfg.Parse(dir)
	relpaths := sysinfo.DefaultRelpaths(sys.Branch, sys.Arch)
	if err == nil && len(cfg.Lines) > 0 {
		relpaths = cfg.RelPaths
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
	if jsonOut {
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
		fmt.Printf("%2d. %-35s %-5s %8.2f MB/s  %s\n", i+1, r.Mirror.Host, r.Scheme, r.SpeedMBs, status)
	}
}
