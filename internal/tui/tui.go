package tui

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/als-creator/arm/internal/aptcfg"
	"github.com/als-creator/arm/internal/i18n"
	"github.com/als-creator/arm/internal/mirrors"
	"github.com/als-creator/arm/internal/probe"
	"github.com/als-creator/arm/internal/settings"
	"github.com/als-creator/arm/internal/sysinfo"
	"github.com/als-creator/arm/internal/theme"
)

type Options struct {
	Version     string
	MirrorsFile string
	Branch      string
	Arch        string
	MaxTime     int
	MaxAgeHours int
	Parallel    int
	AllowStale  bool
	DryRun      bool
	SourcesDir  string
}

type Runner struct {
	tr        *i18n.Translator
	app       *tview.Application
	pages     *tview.Pages
	version   string
	th        theme.Theme
	themeID   string
	saveTheme bool
	speedUnit string

	headerTitle   *tview.TextView
	headerStatus  *tview.TextView
	headerVersion *tview.TextView
	info          *tview.TextView
	table         *tview.Table
	statusBar     *tview.TextView
	footerHelp    *tview.TextView
	detailView    *tview.TextView
	themeList     *tview.List
	optionsForm   *tview.Form
	msgView       *tview.TextView

	layout         int // 0: table, 1: table+details bottom, 2: table+details right
	mouseEnabled   bool
	legacyWarnings []aptcfg.SourceWarning
	modalOpen      bool
	activeModal    string
	updatingTable  bool // защита от рекурсивного SelectionChanged при программном Select()

	mu         sync.Mutex
	sys        sysinfo.Info
	ms         []mirrors.Mirror
	relpaths   []string
	cfg        aptcfg.Config
	results    []probe.Result
	rawResults []probe.Result
	selected   map[string]bool // key: host
	testing    bool
	testDone   int
	testTotal  int
	lastMsg    string
	lastErr    string

	ctx        context.Context
	cancel     context.CancelFunc
	testCancel context.CancelFunc
	opts       Options

	keys    map[KeyAction]rune
	keyErrs []string
}

// Run запускает TUI: загружает настройки, строит UI, стартует автотест и блокирует до выхода.
func Run(tr *i18n.Translator, opts Options) error {
	st, _ := settings.Load()
	th := theme.Default()
	if st.SaveThemeEnabled() {
		if t, ok := theme.Get(st.Theme); ok {
			th = t
		}
	}
	app := tview.NewApplication()
	ctx, cancel := context.WithCancel(context.Background())
	// Настройки из config.json применяются как значения по умолчанию для TUI.
	if opts.MaxTime <= 0 && st.MaxTimeSec > 0 {
		opts.MaxTime = st.MaxTimeSec
	}
	if opts.MaxAgeHours <= 0 && st.MaxAgeHours > 0 {
		opts.MaxAgeHours = st.MaxAgeHours
	}
	if opts.Parallel <= 0 && st.Parallel > 0 {
		opts.Parallel = st.Parallel
	}
	if !opts.AllowStale && st.AllowStale != nil {
		opts.AllowStale = *st.AllowStale
	}
	keys, keyErrs := ResolveKeyMap(st.Keys)
	r := &Runner{
		tr: tr, app: app, version: opts.Version, th: th, themeID: th.ID,
		saveTheme:    st.SaveThemeEnabled(),
		mouseEnabled: st.MouseEnabledOn(),
		speedUnit:    st.SpeedUnitOrDefault(),
		layout:       1,
		selected:     map[string]bool{}, ctx: ctx, cancel: cancel, opts: opts,
		keys:    keys,
		keyErrs: keyErrs,
	}
	r.sys = sysinfo.Detect(opts.Branch, opts.Arch)
	r.ms = mirrors.Default()
	mf := opts.MirrorsFile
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
			r.ms = loaded
		}
	}
	r.initConfig()

	app.SetRoot(r.build(), true)
	app.EnableMouse(r.mouseEnabled)
	r.render()
	r.startTest()
	go r.watchSignals()
	err := app.Run()
	cancel()
	return err
}

// initConfig читает текущий APT-конфиг; если управляемых строк нет, строит дефолт по ветке/арх.
func (r *Runner) initConfig() {
	dir := r.opts.SourcesDir
	if dir == "" {
		dir = "/etc/apt/sources.list.d"
	}
	cfg, err := aptcfg.Parse(dir)
	if err == nil && len(cfg.Lines) > 0 {
		r.cfg = cfg
		r.relpaths = cfg.RelPaths
	} else {
		r.relpaths = sysinfo.DefaultRelpaths(r.sys.Branch, r.sys.Arch)
		r.cfg = aptcfg.BuildDefault(dir, r.relpaths)
	}
	r.legacyWarnings = aptcfg.CheckLegacySourcesList("/etc/apt/sources.list", r.cfg)
}

// reloadSys переопределяет ветку/архитектуру (пусто = авто), перечитывает конфиг и сбрасывает результаты.
func (r *Runner) reloadSys() {
	r.mu.Lock()
	if r.testCancel != nil {
		r.testCancel()
		r.testCancel = nil
	}
	r.sys = sysinfo.Detect(r.opts.Branch, r.opts.Arch)
	r.initConfig()
	r.results = nil
	r.rawResults = nil
	r.selected = map[string]bool{}
	r.lastMsg = ""
	r.lastErr = ""
	r.testing = false
	r.testDone = 0
	r.testTotal = 0
	r.mu.Unlock()
	r.render()
}

// build собирает корневые страницы TUI (main/themes/options/help/msg).
func (r *Runner) build() *tview.Pages {
	header := r.buildHeader()
	r.mainBuild()
	footer := r.buildFooter()
	root := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false).
		AddItem(r.mainFlex(), 0, 1, false).
		AddItem(footer, 1, 0, false)
	root.SetBackgroundColor(tcell.GetColor(r.th.Background))

	r.pages = tview.NewPages().
		AddPage("main", root, true, true).
		AddPage("themes", r.buildThemeModal(), true, false).
		AddPage("options", r.buildOptionsModal(), true, false).
		AddPage("help", r.buildHelpModal(), true, false).
		AddPage("msg", r.buildMsgModal(), true, false)

	r.app.SetInputCapture(r.handleKey)
	r.app.SetFocus(r.table)
	return r.pages
}

func (r *Runner) buildHeader() tview.Primitive {
	r.headerTitle = tview.NewTextView().SetDynamicColors(true).SetTextAlign(tview.AlignLeft)
	r.headerTitle.SetBackgroundColor(tcell.GetColor(r.th.HeaderBg))
	r.headerStatus = tview.NewTextView().SetDynamicColors(true).SetTextAlign(tview.AlignRight)
	r.headerStatus.SetBackgroundColor(tcell.GetColor(r.th.HeaderBg))
	r.headerVersion = tview.NewTextView().SetDynamicColors(true).SetTextAlign(tview.AlignRight)
	r.headerVersion.SetBackgroundColor(tcell.GetColor(r.th.HeaderBg))
	r.headerVersion.SetText(fmt.Sprintf("[%s]v%s [-]", r.th.Muted, r.version))
	h := tview.NewFlex().
		AddItem(r.headerTitle, 0, 1, false).
		AddItem(r.headerStatus, 18, 0, false).
		AddItem(r.headerVersion, 12, 0, false)
	h.SetBackgroundColor(tcell.GetColor(r.th.HeaderBg))
	return h
}

func (r *Runner) mainBuild() {
	r.info = tview.NewTextView().SetDynamicColors(true).SetWrap(false)
	r.info.SetBorder(true).SetTitle(" " + r.tr.T("appSubtitle") + " ").
		SetTitleAlign(tview.AlignCenter).SetTitleColor(tcell.GetColor(r.th.Highlight)).
		SetBorderColor(tcell.GetColor(r.th.Borders))
	r.info.SetBackgroundColor(tcell.GetColor(r.th.Background))

	r.table = tview.NewTable().SetSelectable(true, false).SetFixed(1, 0)
	r.table.SetBorder(true).SetTitle(" " + r.tr.T("infoMirrors") + " ").
		SetTitleAlign(tview.AlignCenter).SetTitleColor(tcell.GetColor(r.th.Highlight)).
		SetBorderColor(tcell.GetColor(r.th.Borders))
	r.table.SetBackgroundColor(tcell.GetColor(r.th.Background))
	r.table.SetSelectedStyle(tcell.StyleDefault.Background(tcell.GetColor(r.th.HeaderBg)).Foreground(tcell.GetColor(r.th.Foreground)))
	r.table.SetSelectionChangedFunc(func(row, column int) {
		// Обновляем только панель деталей при переключении курсора мышью/клавишами.
		// Полный render() здесь не нужен и может вызвать лишние перестройки/зависания.
		if r.updatingTable || r.modalOpen {
			return
		}
		r.updateDetail()
	})
	r.table.SetMouseCapture(func(action tview.MouseAction, event *tcell.EventMouse) (tview.MouseAction, *tcell.EventMouse) {
		if action == tview.MouseLeftDoubleClick {
			row, _ := r.table.GetSelection()
			if row > 0 {
				r.toggleRow(row)
			}
			return action, nil
		}
		return action, event
	})

	r.statusBar = tview.NewTextView().SetDynamicColors(true).SetWrap(false)
	r.statusBar.SetBackgroundColor(tcell.GetColor(r.th.Background))

	r.detailView = tview.NewTextView().SetDynamicColors(true).SetWrap(true).SetScrollable(true)
	r.detailView.SetBorder(true).SetTitle(" " + r.tr.T("detailsTitle") + " ").
		SetTitleAlign(tview.AlignCenter).SetTitleColor(tcell.GetColor(r.th.Highlight)).
		SetBorderColor(tcell.GetColor(r.th.Borders))
	r.detailView.SetBackgroundColor(tcell.GetColor(r.th.Background))
}

func (r *Runner) mainFlex() tview.Primitive {
	// Панель деталей: минимум для графика, данных зеркала и легенды.
	detailH := 14
	var content tview.Primitive
	switch r.layout {
	case 1: // table + details bottom
		// Таблица получает лишнее пространство, детали — фиксированную высоту,
		// чтобы не было большой пустой области под деталями.
		content = tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(r.table, 0, 1, true).
			AddItem(r.detailView, detailH, 0, false)
	case 2: // table + details right
		content = tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(r.table, 0, 3, true).
			AddItem(r.detailView, 0, 2, false)
	default: // table only
		content = r.table
	}
	f := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(r.info, 5, 0, false).
		AddItem(content, 0, 1, true).
		AddItem(r.statusBar, 1, 0, false)
	f.SetBackgroundColor(tcell.GetColor(r.th.Background))
	return f
}

func (r *Runner) buildFooter() tview.Primitive {
	r.footerHelp = tview.NewTextView().SetDynamicColors(true).SetTextAlign(tview.AlignCenter).SetWrap(false)
	r.footerHelp.SetBackgroundColor(tcell.GetColor(r.th.HelpBg))
	f := tview.NewFlex().AddItem(r.footerHelp, 0, 1, false)
	f.SetBackgroundColor(tcell.GetColor(r.th.Background))
	return f
}

// render обновляет виджеты по текущему состоянию (под мутабельным lock только чтение состояния).
func (r *Runner) render() {
	r.mu.Lock()
	sys := r.sys
	results := append([]probe.Result(nil), r.results...)
	rawResults := append([]probe.Result(nil), r.rawResults...)
	selected := map[string]bool{}
	for k, v := range r.selected {
		selected[k] = v
	}
	testing := r.testing
	done, total := r.testDone, r.testTotal
	lastMsg, lastErr := r.lastMsg, r.lastErr
	r.mu.Unlock()

	r.headerTitle.SetText(fmt.Sprintf("[%s::b] arm [-::-][%s] ALT Rate Mirrors[-]", r.th.Foreground, r.th.Muted))
	status := r.tr.T("statusReady")
	if testing {
		status = r.tr.T("statusTesting")
	} else if lastErr != "" {
		status = r.tr.T("statusError")
	} else if len(results) > 0 {
		status = r.tr.T("statusDone")
	}
	r.headerStatus.SetText(fmt.Sprintf("[%s]%s[-]", r.th.Highlight, status))

	sysName := sys.Name
	if sysName == "" {
		sysName = "—"
	}
	if !sys.IsALT {
		sysName += " (" + r.tr.T("notALT") + ")"
	}
	info := fmt.Sprintf(" [%s]%s:[-] [%s]%s[-]   [%s]%s:[-] [%s]%s[-]   [%s]%s:[-] [%s]%s[-]   [%s]%s:[-] [%s]%d[-]",
		r.th.Muted, r.tr.T("infoBranch"), r.th.Highlight, sys.Branch,
		r.th.Muted, r.tr.T("infoArch"), r.th.Highlight, sys.Arch,
		r.th.Muted, r.tr.T("infoSystem"), r.th.Foreground, tview.Escape(sysName),
		r.th.Muted, r.tr.T("infoMirrors"), r.th.Foreground, len(r.ms),
	)
	if testing {
		info += fmt.Sprintf("\n [%s]%s[-]", r.th.Highlight, r.tr.T("testingN", done, total))
	} else if lastMsg != "" {
		info += fmt.Sprintf("\n [%s]%s[-]", r.th.Accent, tview.Escape(lastMsg))
	} else if lastErr != "" {
		info += fmt.Sprintf("\n [%s]%s[-]", r.th.Red, tview.Escape(lastErr))
	} else {
		selCount := 0
		for _, v := range selected {
			if v {
				selCount++
			}
		}
		info += fmt.Sprintf("\n [%s]%s[-]", r.th.Muted, r.tr.T("selected", selCount))
		if len(r.legacyWarnings) > 0 {
			dups, conflicts, legacy, cdrom := 0, 0, 0, 0
			for _, w := range r.legacyWarnings {
				switch w.Kind {
				case "duplicate":
					dups++
				case "conflict":
					conflicts++
				case "legacy":
					legacy++
				case "cdrom":
					cdrom++
				}
			}
			warn := fmt.Sprintf("sources.list: %d дубл., %d расхожд., %d legacy, %d cdrom/file — не перезаписывается, проверьте", dups, conflicts, legacy, cdrom)
			if r.tr.Lang() == i18n.EN {
				warn = fmt.Sprintf("sources.list: %d dup, %d conflict, %d legacy, %d cdrom/file — not rewritten, review it", dups, conflicts, legacy, cdrom)
			}
			info += fmt.Sprintf("\n [%s]%s[-]", r.th.Accent2, tview.Escape(warn))
		}
	}
	r.info.SetText(info)

	r.renderTable(results, selected)
	r.renderDetail(results, rawResults)
	r.footerHelp.SetText(r.footerText())
}

// updateDetail обновляет только панель деталей по текущему выбору таблицы.
// Используется при смене курсора, чтобы не перестраивать всю таблицу.
func (r *Runner) updateDetail() {
	r.mu.Lock()
	results := append([]probe.Result(nil), r.results...)
	rawResults := append([]probe.Result(nil), r.rawResults...)
	r.mu.Unlock()
	r.renderDetail(results, rawResults)
}

func (r *Runner) renderDetail(results, rawResults []probe.Result) {
	if r.detailView == nil {
		return
	}
	var b strings.Builder

	// Bar chart of working mirrors by speed
	type row struct {
		host  string
		speed float64
		ok    bool
	}
	var rows []row
	maxSpeed := 0.0
	for _, res := range results {
		rows = append(rows, row{host: res.Mirror.Host, speed: res.SpeedMBs, ok: res.OK})
		if res.OK && res.SpeedMBs > maxSpeed {
			maxSpeed = res.SpeedMBs
		}
	}
	if maxSpeed <= 0 {
		maxSpeed = 1
	}
	_, unitLabel := probe.SpeedValueLabel(1, r.speedUnit)
	graphTitle := fmt.Sprintf("График скорости (%s)", unitLabel)
	if r.tr.Lang() == i18n.EN {
		graphTitle = fmt.Sprintf("Speed chart (%s)", unitLabel)
	}
	b.WriteString(fmt.Sprintf("[%s::b]%s[-::-]\n", r.th.Highlight, graphTitle))
	// render up to 8 bars
	limit := 8
	if len(rows) < limit {
		limit = len(rows)
	}
	for i := 0; i < limit; i++ {
		rr := rows[i]
		label := rr.host
		if len(label) > 24 {
			label = label[:24]
		}
		if !rr.ok {
			b.WriteString(fmt.Sprintf("[%s]%-24s %s[-]\n", r.th.Muted, label, "—"))
			continue
		}
		width := 20
		filled := int(rr.speed / maxSpeed * float64(width))
		if filled < 0 {
			filled = 0
		}
		if filled > width {
			filled = width
		}
		bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
		val, _ := probe.SpeedValueLabel(rr.speed, r.speedUnit)
		b.WriteString(fmt.Sprintf("[%s]%-24s[-] [%s]%s[-] [%s]%6.2f[-]\n", r.th.Foreground, label, r.th.Accent, bar, r.th.Foreground, val))
	}
	if len(rows) == 0 {
		b.WriteString(fmt.Sprintf("[%s]%s[-]\n", r.th.Muted, r.tr.T("detailsNone")))
	}

	b.WriteString("\n")
	rowIdx, _ := r.table.GetSelection()
	idx := rowIdx - 1
	if idx >= 0 && idx < len(results) {
		res := results[idx]
		schemes := map[string]bool{}
		for _, rr := range rawResults {
			if rr.Mirror.Host == res.Mirror.Host && rr.OK {
				schemes[rr.Scheme] = true
			}
		}
		proto := "—"
		if len(schemes) > 0 {
			var ps []string
			if schemes["https"] {
				ps = append(ps, "https")
			}
			if schemes["http"] {
				ps = append(ps, "http")
			}
			proto = strings.Join(ps, ", ")
		} else if res.Scheme != "" {
			proto = res.Scheme
		}
		stale := r.tr.T("detailsNo")
		if res.Stale {
			stale = r.tr.T("detailsYes")
		}
		if res.FreshnessUnknown {
			stale = "unknown"
			if r.tr.Lang() == i18n.RU {
				stale = "неизвестно"
			}
		}
		if res.FreshnessMismatch {
			stale = "mismatch"
			if r.tr.Lang() == i18n.RU {
				stale = "расхождение"
			}
		}
		branchType := "Sisyphus"
		if bb := strings.ToLower(r.sys.Branch); bb != "" && bb != "sisyphus" {
			branchType = "Platform (" + r.sys.Branch + ")"
		}
		speed := "—"
		if res.SpeedMBs > 0 {
			speed = probe.FormatSpeed(res.SpeedMBs, r.speedUnit)
		}
		age := "—"
		if !res.FreshnessUnknown {
			if res.AgeHoursNewest != res.AgeHours && res.AgeHoursNewest >= 0 {
				age = fmt.Sprintf("%d..%dh", res.AgeHoursNewest, res.AgeHours)
			} else if res.AgeHours >= 0 {
				age = fmt.Sprintf("%dh", res.AgeHours)
			}
		}
		b.WriteString(fmt.Sprintf("[%s]Host:[-] %s  [%s]Dist:[-] %s\n", r.th.Muted, tview.Escape(res.Mirror.Host), r.th.Muted, tview.Escape(res.Mirror.DistDir)))
		b.WriteString(fmt.Sprintf("[%s]%s:[-] %s  [%s]%s:[-] %s  [%s]%s:[-] %s  [%s]%s:[-] %s\n", r.th.Muted, r.tr.T("detailsProto"), proto, r.th.Muted, r.tr.T("colSpeed"), speed, r.th.Muted, r.tr.T("colAge"), age, r.th.Muted, r.tr.T("detailsStale"), stale))
		if !res.OldestModTime.IsZero() {
			lm := res.OldestModTime.UTC().Format("2006-01-02 15:04 UTC")
			if !res.NewestModTime.IsZero() && !res.NewestModTime.Equal(res.OldestModTime) {
				lm = res.OldestModTime.UTC().Format("2006-01-02 15:04") + " .. " + res.NewestModTime.UTC().Format("2006-01-02 15:04 UTC")
			}
			label := "Last-Modified"
			if r.tr.Lang() == i18n.RU {
				label = "Last-Modified (min..max)"
			}
			b.WriteString(fmt.Sprintf("[%s]%s:[-] %s\n", r.th.Muted, label, lm))
		}
		b.WriteString(fmt.Sprintf("[%s]%s:[-] %s/%s  [%s]Comment:[-] %s\n", r.th.Muted, r.tr.T("detailsBranch"), tview.Escape(branchType), tview.Escape(r.sys.Arch), r.th.Muted, tview.Escape(res.Mirror.Comment)))
		if res.Mirror.Host == "mirror.yandex.ru" {
			msg := "Предупреждение: известны случаи неконсистентных реплик (Hash Sum mismatch)."
			if r.tr.Lang() == i18n.EN {
				msg = "Warning: known inconsistent replicas (Hash Sum mismatch)."
			}
			b.WriteString(fmt.Sprintf("[%s]%s[-]\n", r.th.Accent2, tview.Escape(msg)))
		}
	}

	// show full reason for selected failed mirror
	if idx >= 0 && idx < len(results) && !results[idx].OK && results[idx].Reason != "" {
		b.WriteString(fmt.Sprintf("[%s]%s:[-] %s\n", r.th.Red, r.tr.T("colStatus"), tview.Escape(results[idx].Reason)))
	}

	var legendLines []string
	if r.tr.Lang() == i18n.EN {
		legendLines = []string{
			"Statuses:",
			"  ok — working mirror",
			"  stale — index older than age limit",
			"  freshness? — missing Last-Modified (unknown freshness)",
			"  mismatch — section Last-Modified differs >24h",
			"  no section — missing repo path/file (HTTP/error)",
			"  fail — test error",
			"Peculiarities:",
			"  mirror.mephi.ru — http only",
			"  mirror.datacenter.by — Sisyphus and p11 only",
			"  mirror.yandex.ru — included, but may have inconsistent replicas (Hash Sum mismatch)",
			"  Sisyphus and p10/p11 use different repository paths",
		}
	} else {
		legendLines = []string{
			"Статусы:",
			"  ok — рабочее зеркало",
			"  устарел — индекс старше лимита возраста",
			"  свежесть? — нет Last-Modified (свежесть неизвестна)",
			"  расхожд. — Last-Modified секций расходится >24ч",
			"  нет секции — нет нужного пути/файла (HTTP/ошибка)",
			"  fail — ошибка теста",
			"Особенности:",
			"  mirror.mephi.ru — только http",
			"  mirror.datacenter.by — только Sisyphus и p11",
			"  mirror.yandex.ru — включён, но возможны неконсистентные реплики (Hash Sum mismatch)",
			"  Sisyphus и p10/p11 используют разные пути репозиториев",
		}
	}
	b.WriteString("\n[" + r.th.Muted + "]" + tview.Escape(strings.Join(legendLines, "\n")) + "[-]")
	r.detailView.SetText(b.String())
}

func (r *Runner) renderTable(results []probe.Result, selected map[string]bool) {
	selRow, _ := r.table.GetSelection()
	r.updatingTable = true
	r.table.Clear()
	headers := []string{" ", "#", r.tr.T("colHost"), r.tr.T("colProto"), r.tr.T("colSpeed"), r.tr.T("colAge"), r.tr.T("colStatus")}
	for col, h := range headers {
		cell := tview.NewTableCell(fmt.Sprintf("[::b]%s[-::-]", h)).
			SetTextColor(tcell.GetColor(r.th.Highlight)).
			SetSelectable(false).SetExpansion(0)
		if col == 2 {
			cell.SetExpansion(1)
		}
		r.table.SetCell(0, col, cell)
	}
	if len(results) == 0 {
		r.table.SetCell(1, 0, tview.NewTableCell("["+r.th.Muted+"]"+r.tr.T("testing")+"[-]").SetSelectable(false).SetExpansion(1))
		r.updatingTable = false
		return
	}
	for i, res := range results {
		row := i + 1
		mark := "[ ]"
		if selected[res.Mirror.Host] {
			mark = "[*]"
		}
		speed := "—"
		if res.OK {
			speed = probe.FormatSpeed(res.SpeedMBs, r.speedUnit)
		}
		age := r.tr.T("ageUnknown")
		if res.OK {
			age = r.tr.T("ageH", res.AgeHours)
		}
		status := r.tr.T("ok")
		statusColor := r.th.Accent
		if !res.OK {
			status = res.Reason
			if status == "" {
				status = r.tr.T("fail")
			}
			low := strings.ToLower(status)
			if strings.Contains(low, "нет секции") {
				status = "no section"
				if r.tr.Lang() == i18n.RU {
					status = "нет секции"
				}
			} else if len([]rune(status)) > 16 {
				rs := []rune(status)
				status = string(rs[:15]) + "…"
			}
			statusColor = r.th.Red
		} else if res.FreshnessUnknown {
			status = "freshness?"
			if r.tr.Lang() == i18n.RU {
				status = "свежесть?"
			}
			statusColor = r.th.Accent2
		} else if res.FreshnessMismatch {
			status = "mismatch"
			if r.tr.Lang() == i18n.RU {
				status = "расхожд."
			}
			statusColor = r.th.Accent2
		} else if res.Stale {
			status = r.tr.T("stale")
			statusColor = r.th.Accent2
		}
		hostText := res.Mirror.Host
		if res.Mirror.Comment != "" {
			hostText = hostText + " [" + r.th.Muted + "]" + tview.Escape(res.Mirror.Comment) + "[-]"
		}
		cells := []struct {
			text  string
			color string
			exp   int
		}{
			{mark, r.th.Highlight, 0},
			{fmt.Sprintf("%d", i+1), r.th.Muted, 0},
			{hostText, r.th.Foreground, 1},
			{res.Scheme, r.th.Muted, 0},
			{speed, r.th.Accent, 0},
			{age, r.th.Muted, 0},
			{tview.Escape(status), statusColor, 1},
		}
		for col, c := range cells {
			cell := tview.NewTableCell(c.text).SetTextColor(tcell.GetColor(c.color)).SetExpansion(c.exp)
			r.table.SetCell(row, col, cell)
		}
	}
	r.updatingTable = true
	if selRow > 0 && selRow < r.table.GetRowCount() {
		r.table.Select(selRow, 0)
	} else if r.table.GetRowCount() > 1 {
		r.table.Select(1, 0)
	}
	r.updatingTable = false
}

func (r *Runner) keyBindings() []keyBinding {
	ru := r.tr.Lang() == i18n.RU
	desc := func(ruText, enText string) string {
		if ru {
			return ruText
		}
		return enText
	}
	testKey := string(r.KeyFor(ActionTest))
	if r.KeyFor(ActionTest) == 'r' && r.actionForKey('t') == "" {
		testKey = "r/t"
	}
	helpKey := string(r.KeyFor(ActionHelp))
	if r.KeyFor(ActionHelp) == 'h' {
		helpKey = "h/?"
	}
	quitKey := string(r.KeyFor(ActionQuit))
	quitKey = quitKey + "/Esc"
	return []keyBinding{
		{testKey, desc("тест", "test")},
		{string(r.KeyFor(ActionApply)), desc("применить", "apply")},
		{string(r.KeyFor(ActionRollback)), desc("откат", "rollback")},
		{"Space/Enter", desc("выбрать", "toggle")},
		{"*", desc("все", "all")},
		{"-", desc("снять", "none")},
		{string(r.KeyFor(ActionTheme)), desc("скин", "skin")},
		{string(r.KeyFor(ActionLayout)) + "/Tab/←→", desc("макет", "layout")},
		{string(r.KeyFor(ActionOptions)), desc("опции", "options")},
		{helpKey, desc("справка", "help")},
		{quitKey, desc("выход", "quit")},
	}
}

func (r *Runner) footerText() string {
	key := func(k string) string { return fmt.Sprintf("[%s::b]%s[-::-]", r.th.Highlight, k) }
	parts := make([]string, 0, 12)
	for _, it := range r.keyBindings() {
		parts = append(parts, key(it.key)+" "+it.desc)
	}
	return strings.Join(parts, " ")
}

// handleKey — глобальный обработчик клавиш; нормализует хоткеи через hotkey().
func (r *Runner) handleKey(event *tcell.EventKey) *tcell.EventKey {
	if r.modalOpen {
		// В модалке настроек есть текстовые поля — не перехватываем символы.
		if r.activeModal == "options" {
			if event.Key() == tcell.KeyEscape {
				r.closeModal()
				return nil
			}
			return event
		}
		hk := hotkey(event)
		if event.Key() == tcell.KeyEscape || r.actionForKey(hk) == ActionQuit || r.actionForKey(hk) == ActionHelp || hk == 'q' || hk == 'h' {
			// Esc/quit/help закрывают модалку (q/h оставлены для совместимости).
			r.closeModal()
			return nil
		}
		if r.activeModal == "themes" {
			if event.Key() == tcell.KeyUp {
				moveList(r.themeList, -1)
				return nil
			}
			if event.Key() == tcell.KeyDown {
				moveList(r.themeList, 1)
				return nil
			}
			if event.Key() == tcell.KeyEnter {
				r.applyThemeChoice()
				return nil
			}
			if hk == 'k' {
				moveList(r.themeList, -1)
				return nil
			}
			if hk == 'j' {
				moveList(r.themeList, 1)
				return nil
			}
			if r.actionForKey(hk) == ActionTheme || hk == 's' {
				r.toggleSaveTheme()
				r.rebuild()
				r.openThemeModal()
				return nil
			}
		}
		return event
	}

	switch event.Key() {
	case tcell.KeyEscape, tcell.KeyCtrlC:
		r.app.Stop()
		return nil
	case tcell.KeyEnter:
		r.toggleCurrent()
		return nil
	case tcell.KeyTab, tcell.KeyRight:
		r.cycleLayout()
		return nil
	case tcell.KeyLeft:
		r.layout = (r.layout + 2) % 3
		r.rebuild()
		return nil
	case tcell.KeyRune:
	}
	hk := hotkey(event)
	// Спец-клавиши, не переназначаются.
	switch hk {
	case ' ':
		r.toggleCurrent()
		return nil
	case '*':
		r.selectAll(true)
		return nil
	case '-':
		r.selectAll(false)
		return nil
	case '?':
		r.openHelpModal()
		return nil
	}
	// Совместимость: 't' запускает тест, если это дефолтный алиас и не занят другим действием.
	if hk == 't' && r.KeyFor(ActionTest) == 'r' && r.actionForKey('t') == "" {
		r.startTest()
		return nil
	}
	switch r.actionForKey(hk) {
	case ActionQuit:
		r.app.Stop()
		return nil
	case ActionTest:
		r.startTest()
		return nil
	case ActionApply:
		r.applySelected()
		return nil
	case ActionRollback:
		r.doRollback()
		return nil
	case ActionTheme:
		r.openThemeModal()
		return nil
	case ActionLayout:
		r.cycleLayout()
		return nil
	case ActionOptions:
		r.openOptionsModal()
		return nil
	case ActionHelp:
		r.openHelpModal()
		return nil
	}
	return event
}

func moveList(list *tview.List, delta int) {
	n := list.GetItemCount()
	if n == 0 {
		return
	}
	i := (list.GetCurrentItem() + delta + n) % n
	list.SetCurrentItem(i)
}

// startTest запускает асинхронный тест зеркал; предыдущий тест отменяется через testCancel.
func (r *Runner) startTest() {
	r.mu.Lock()
	if r.testCancel != nil {
		r.testCancel()
	}
	r.testing = true
	r.testDone = 0
	r.testTotal = len(r.ms) * 2
	r.lastMsg = ""
	r.lastErr = ""
	r.results = nil
	r.rawResults = nil
	r.selected = map[string]bool{}
	ctx, cancel := context.WithCancel(r.ctx)
	r.testCancel = cancel
	ms := append([]mirrors.Mirror(nil), r.ms...)
	relpaths := append([]string(nil), r.relpaths...)
	maxTime := r.opts.MaxTime
	if maxTime <= 0 {
		maxTime = 15
	}
	maxAge := r.opts.MaxAgeHours
	if maxAge <= 0 {
		maxAge = 72
	}
	parallel := r.opts.Parallel
	if parallel <= 0 {
		parallel = 6
	}
	allowStale := r.opts.AllowStale
	r.mu.Unlock()
	r.render()

	go func() {
		raw := make([]probe.Result, 0, len(ms)*2)
		var mu sync.Mutex
		probe.TestAll(ctx, ms, relpaths, probe.Options{
			MaxTime:     time.Duration(maxTime) * time.Second,
			MaxAgeHours: maxAge,
			Parallel:    parallel,
			AllowStale:  allowStale,
		}, func(p probe.Progress) {
			mu.Lock()
			raw = append(raw, p.Res)
			snapshot := append([]probe.Result(nil), raw...)
			mu.Unlock()
			partial := probe.DedupForDisplay(snapshot)
			r.app.QueueUpdateDraw(func() {
				r.mu.Lock()
				r.testDone = p.Done
				r.testTotal = p.Total
				r.results = partial
				r.rawResults = snapshot
				r.mu.Unlock()
				r.render()
			})
		})
		display := probe.DedupForDisplay(raw)
		r.app.QueueUpdateDraw(func() {
			r.mu.Lock()
			r.testing = false
			r.results = display
			r.rawResults = append([]probe.Result(nil), raw...)
			// preselect top 1 working
			for _, res := range display {
				if res.OK {
					r.selected[res.Mirror.Host] = true
					break
				}
			}
			r.mu.Unlock()
			r.render()
			if r.table.GetRowCount() > 1 {
				r.table.Select(1, 0)
			}
		})
	}()
}

// toggleCurrent переключает выбор текущей строки таблицы.
func (r *Runner) toggleCurrent() {
	row, _ := r.table.GetSelection()
	r.toggleRow(row)
}

// toggleRow переключает выбор зеркала по строке таблицы (только рабочие зеркала).
func (r *Runner) toggleRow(row int) {
	if row <= 0 {
		return
	}
	r.mu.Lock()
	idx := row - 1
	if idx < 0 || idx >= len(r.results) {
		r.mu.Unlock()
		return
	}
	res := r.results[idx]
	if !res.OK {
		r.mu.Unlock()
		return
	}
	r.selected[res.Mirror.Host] = !r.selected[res.Mirror.Host]
	r.mu.Unlock()
	r.render()
}

// selectAll выбирает или снимает выбор со всех рабочих зеркал.
func (r *Runner) selectAll(v bool) {
	r.mu.Lock()
	for _, res := range r.results {
		if res.OK {
			r.selected[res.Mirror.Host] = v
		}
	}
	r.mu.Unlock()
	r.render()
}

func (r *Runner) selectedURLs() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var urls []string
	for _, res := range r.results {
		if res.OK && r.selected[res.Mirror.Host] {
			urls = append(urls, res.URL)
		}
	}
	return urls
}

// applySelected проверяет выбор/безопасность/доступность, затем применяет конфиг с бэкапом и rollback.
func (r *Runner) applySelected() {
	urls := r.selectedURLs()
	if len(urls) == 0 {
		r.showMsg(r.tr.T("noSelection"), true)
		return
	}
	r.mu.Lock()
	cfg := r.cfg
	sys := r.sys
	version := r.version
	dir := cfg.Dir
	dryRun := r.opts.DryRun
	relpaths := append([]string(nil), r.relpaths...)
	r.mu.Unlock()

	if !sys.IsALT || sys.Branch == "" || sys.Arch == "" {
		r.showMsg(r.tr.T("applyWrongSys", sys.Branch, sys.Arch), true)
		return
	}
	b := strings.ToLower(sys.Branch)
	if b != "sisyphus" {
		ok := len(b) >= 2 && b[0] == 'p'
		for i := 1; ok && i < len(b); i++ {
			if b[i] < '0' || b[i] > '9' {
				ok = false
			}
		}
		if !ok {
			r.showMsg(r.tr.T("applyWrongBranch", sys.Branch), true)
			return
		}
	}

	alive, failed := probe.CheckAlive(context.Background(), urls, relpaths, 8*time.Second)
	if len(alive) == 0 {
		msg := "Все выбранные зеркала недоступны, запись отменена."
		if r.tr.Lang() == i18n.EN {
			msg = "All selected mirrors are unavailable, write cancelled."
		}
		if len(failed) > 0 {
			msg += "\n" + fmt.Sprintf("%v", failed)
		}
		r.showMsg(msg, true)
		return
	}
	if len(failed) > 0 {
		r.mu.Lock()
		r.lastErr = fmt.Sprintf("недоступны: %d, применяю %d", len(failed), len(alive))
		r.mu.Unlock()
	}
	urls = alive

	files, err := aptcfg.Compose(cfg, urls, sys.Branch, sys.Arch, version)
	if err != nil {
		r.showMsg(r.tr.T("applyErr", err), true)
		return
	}
	if dryRun {
		var b strings.Builder
		for name, content := range files {
			b.WriteString("--- " + name + " ---\n")
			b.WriteString(content)
			b.WriteString("\n")
		}
		r.showMsg(b.String(), false)
		return
	}

	var applyErr error
	var backup string
	r.app.Suspend(func() {
		backup, applyErr = aptcfg.Apply(dir, files)
		if applyErr == nil {
			fmt.Println()
			fmt.Println("[arm] apt-get update...")
			cmd := "apt-get update"
			if e := aptcfg.Elevate(cmd); e != nil {
				fmt.Println("[arm] apt-get update failed, rolling back...")
				_, _ = aptcfg.Rollback(dir)
				applyErr = fmt.Errorf("apt-get update: %w", e)
			}
		}
		fmt.Println()
		fmt.Println("Press Enter to return to arm...")
		fmt.Scanln()
	})
	if applyErr != nil {
		r.mu.Lock()
		r.lastErr = r.tr.T("applyErr", applyErr)
		r.lastMsg = ""
		r.mu.Unlock()
		r.render()
		r.showMsg(r.tr.T("applyErr", applyErr), true)
		return
	}
	r.mu.Lock()
	r.lastMsg = r.tr.T("applyOk", backup)
	r.lastErr = ""
	r.mu.Unlock()
	r.render()
	r.showMsg(r.tr.T("applyOk", backup), false)
}

// doRollback восстанавливает последний бэкап sources.list.d.
func (r *Runner) doRollback() {
	dir := r.cfg.Dir
	var rbErr error
	var backup string
	r.app.Suspend(func() {
		backup, rbErr = aptcfg.Rollback(dir)
		fmt.Println()
		fmt.Println("Press Enter to return to arm...")
		fmt.Scanln()
	})
	if rbErr != nil {
		r.mu.Lock()
		r.lastErr = r.tr.T("rollbackErr", rbErr)
		r.lastMsg = ""
		r.mu.Unlock()
		r.render()
		r.showMsg(r.tr.T("rollbackErr", rbErr), true)
		return
	}
	r.mu.Lock()
	r.lastMsg = r.tr.T("rollbackOk", backup)
	r.lastErr = ""
	r.mu.Unlock()
	r.render()
	r.showMsg(r.tr.T("rollbackOk", backup), false)
}

func (r *Runner) watchSignals() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(ch)
	select {
	case <-ch:
		r.app.Stop()
	case <-r.ctx.Done():
	}
}

func (r *Runner) openThemeModal() {
	r.modalOpen = true
	r.activeModal = "themes"
	r.pages.ShowPage("themes")
	r.app.SetFocus(r.themeList)
}

func (r *Runner) openOptionsModal() {
	r.modalOpen = true
	r.activeModal = "options"
	// Пересобираем форму, чтобы значения (в т.ч. ветка/арх после автоопределения) были актуальны.
	if r.pages != nil {
		r.pages.RemovePage("options")
		r.pages.AddPage("options", r.buildOptionsModal(), true, true)
	}
	r.app.SetFocus(r.optionsForm)
}

func (r *Runner) openHelpModal() {
	r.modalOpen = true
	r.activeModal = "help"
	r.pages.ShowPage("help")
}

// closeModal закрывает активную модалку и возвращает фокус в таблицу.
func (r *Runner) closeModal() {
	if r.activeModal == "themes" {
		// restore if not applied - we apply on enter; on esc keep current
	}
	r.pages.HidePage("themes")
	r.pages.HidePage("options")
	r.pages.HidePage("help")
	r.pages.HidePage("msg")
	r.modalOpen = false
	r.activeModal = ""
	r.app.SetFocus(r.table)
	r.render()
}

func (r *Runner) showMsg(text string, isErr bool) {
	color := r.th.Foreground
	if isErr {
		color = r.th.Red
	}
	r.msgView.SetText(fmt.Sprintf("[%s]%s[-]", color, tview.Escape(text)))
	r.modalOpen = true
	r.activeModal = "msg"
	r.pages.ShowPage("msg")
	r.app.SetFocus(r.msgView)
}

func (r *Runner) applyThemeChoice() {
	idx := r.themeList.GetCurrentItem()
	themes := theme.All()
	if idx < 0 || idx >= len(themes) {
		return
	}
	r.themeID = themes[idx].ID
	r.th = themes[idx]
	r.persistTheme()
	r.rebuild()
	r.closeModal()
}

func (r *Runner) persistTheme() {
	v := r.saveTheme
	st := settings.Settings{SaveTheme: &v}
	if r.saveTheme {
		st.Theme = r.themeID
	}
	_ = settings.Save(st)
}

func (r *Runner) toggleSaveTheme() {
	r.saveTheme = !r.saveTheme
	r.persistTheme()
}

func (r *Runner) cycleLayout() {
	r.layout = (r.layout + 1) % 3
	r.rebuild()
}

// rebuild пересобирает UI (после смены темы/макета) и восстанавливает фокус/выбор.
func (r *Runner) rebuild() {
	row, _ := r.table.GetSelection()
	// rebuild UI with new theme/layout
	r.app.SetRoot(r.build(), true)
	if row > 0 && row < r.table.GetRowCount() {
		r.table.Select(row, 0)
	} else if r.table.GetRowCount() > 1 {
		r.table.Select(1, 0)
	}
	r.app.SetFocus(r.table)
	r.render()
}

func (r *Runner) buildThemeModal() tview.Primitive {
	r.themeList = r.newModalList()
	themes := theme.All()
	for _, th := range themes {
		r.themeList.AddItem(th.Name, th.ID, 0, nil)
	}
	for i, th := range themes {
		if th.ID == r.themeID {
			r.themeList.SetCurrentItem(i)
			break
		}
	}
	// Как в spidometr: тема применяется сразу при перемещении по списку.
	r.themeList.SetChangedFunc(func(index int, _ string, _ string, _ rune) {
		r.previewTheme(index)
	})
	saveState := r.tr.T("themeSaveOff")
	if r.saveTheme {
		saveState = r.tr.T("themeSaveOn")
	}
	hint := tview.NewTextView().SetDynamicColors(true).SetTextAlign(tview.AlignCenter).
		SetText(fmt.Sprintf("[%s]%s[-]", r.th.Muted, r.tr.T("themeHint", saveState)))
	hint.SetBackgroundColor(tcell.GetColor(r.th.ModalBg))
	content := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(r.themeList, 0, 1, true).
		AddItem(hint, 1, 0, false)
	content.SetBackgroundColor(tcell.GetColor(r.th.ModalBg))
	return centeredModal(newModalBox(content, r.tr.T("themeTitle"), r.th), 60, 16, r.th.Background)
}

// previewTheme применяет тему под курсором сразу, не закрывая модалку.
// Не сохраняет на диск: сохранение только по Enter (applyThemeChoice) при включённом save_theme.
func (r *Runner) previewTheme(index int) {
	all := theme.All()
	if index < 0 || index >= len(all) {
		return
	}
	th, ok := theme.Get(all[index].ID)
	if !ok || th.ID == r.themeID {
		return
	}
	r.themeID = th.ID
	r.th = th
	r.rebuild()
	// rebuild() возвращает фокус на таблицу; возвращаем фокус в модалку тем.
	r.openThemeModal()
}

func (r *Runner) buildOptionsModal() tview.Primitive {
	r.optionsForm = tview.NewForm()
	r.optionsForm.SetBackgroundColor(tcell.GetColor(r.th.ModalBg))
	r.optionsForm.SetFieldBackgroundColor(tcell.GetColor(r.th.HeaderBg))
	r.optionsForm.SetFieldTextColor(tcell.GetColor(r.th.Foreground))
	r.optionsForm.SetLabelColor(tcell.GetColor(r.th.Foreground))
	r.optionsForm.SetButtonBackgroundColor(tcell.GetColor(r.th.HeaderBg))
	r.optionsForm.SetButtonTextColor(tcell.GetColor(r.th.Foreground))

	// Значения редактируются в форме и сохраняются по OK.
	mouse := r.mouseEnabled
	saveTheme := r.saveTheme
	allowStale := r.opts.AllowStale
	maxAge := r.opts.MaxAgeHours
	if maxAge <= 0 {
		maxAge = 72
	}
	maxTime := r.opts.MaxTime
	if maxTime <= 0 {
		maxTime = 15
	}
	parallel := r.opts.Parallel
	if parallel <= 0 {
		parallel = 6
	}

	lblMouse := r.tr.T("optMouse")
	lblSaveTheme := "Сохранять тему"
	lblAllowStale := "Показывать устаревшие"
	lblMaxAge := "Макс. возраст (часы)"
	lblMaxTime := "Таймаут теста (сек)"
	lblParallel := "Параллельные тесты"
	lblSpeedUnit := "Единица скорости"
	lblCfg := "Конфиг"
	if r.tr.Lang() == i18n.EN {
		lblSaveTheme = "Save theme"
		lblAllowStale = "Allow stale mirrors"
		lblMaxAge = "Max age (hours)"
		lblMaxTime = "Test timeout (sec)"
		lblParallel = "Parallel tests"
		lblSpeedUnit = "Speed unit"
		lblCfg = "Config"
	}
	r.optionsForm.AddCheckbox(lblMouse, mouse, func(v bool) { mouse = v })
	r.optionsForm.AddCheckbox(lblSaveTheme, saveTheme, func(v bool) { saveTheme = v })
	r.optionsForm.AddCheckbox(lblAllowStale, allowStale, func(v bool) { allowStale = v })
	r.optionsForm.AddInputField(lblMaxAge, strconv.Itoa(maxAge), 6, func(text string, _ rune) bool { return len(text) <= 6 }, func(v string) {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			maxAge = n
		}
	})
	r.optionsForm.AddInputField(lblMaxTime, strconv.Itoa(maxTime), 6, func(text string, _ rune) bool { return len(text) <= 6 }, func(v string) {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			maxTime = n
		}
	})
	r.optionsForm.AddInputField(lblParallel, strconv.Itoa(parallel), 4, func(text string, _ rune) bool { return len(text) <= 4 }, func(v string) {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			parallel = n
		}
	})

	speedOptions := []string{"Mbit/s", "MB/s", "Kbit/s", "KB/s"}
	speedValues := []string{"mbit", "mbs", "kbit", "kbs"}
	speedIdx := 0
	for i, v := range speedValues {
		if v == r.speedUnit {
			speedIdx = i
			break
		}
	}
	selectedSpeed := r.speedUnit
	r.optionsForm.AddDropDown(lblSpeedUnit, speedOptions, speedIdx, func(_ string, index int) {
		if index >= 0 && index < len(speedValues) {
			selectedSpeed = speedValues[index]
		}
	})

	// Ветка/архитектура: пустое значение = автоопределение.
	lblBranch := "Ветка (пусто=авто)"
	lblArch := "Архитектура (пусто=авто)"
	if r.tr.Lang() == i18n.EN {
		lblBranch = "Branch (empty=auto)"
		lblArch = "Arch (empty=auto)"
	}
	branchVal := r.opts.Branch
	archVal := r.opts.Arch
	r.optionsForm.AddInputField(lblBranch, branchVal, 16, nil, func(v string) { branchVal = strings.TrimSpace(v) })
	r.optionsForm.AddInputField(lblArch, archVal, 16, nil, func(v string) { archVal = strings.TrimSpace(v) })

	// Переназначение клавиш (один символ). Пусто = дефолт.
	keyVals := map[KeyAction]string{}
	for _, d := range keyDefs {
		cur := r.KeyFor(d.Action)
		keyVals[d.Action] = string(cur)
		label := d.LabelRU
		if r.tr.Lang() == i18n.EN {
			label = d.LabelEN
		}
		label = "Клавиша: " + label
		if r.tr.Lang() == i18n.EN {
			label = "Key: " + d.LabelEN
		}
		action := d.Action
		r.optionsForm.AddInputField(label, keyVals[action], 4, func(text string, _ rune) bool { return len([]rune(text)) <= 1 }, func(v string) {
			keyVals[action] = strings.TrimSpace(v)
		})
	}

	cfgPath, _ := settings.ConfigPath()
	r.optionsForm.AddTextView(lblCfg, cfgPath, 0, 1, true, false)

	r.optionsForm.AddButton("OK", func() {
		if maxAge < 1 {
			maxAge = 1
		}
		if maxTime < 1 {
			maxTime = 1
		}
		if parallel < 1 {
			parallel = 1
		}
		if parallel > 32 {
			parallel = 32
		}
		// Валидация переназначения клавиш: конфликты не применяются.
		overrides := map[string]string{}
		for a, v := range keyVals {
			v = strings.TrimSpace(v)
			if v == "" {
				continue
			}
			overrides[string(a)] = v
		}
		newKeys, keyErrs := ResolveKeyMap(overrides)
		if len(keyErrs) > 0 {
			r.showMsg(strings.Join(keyErrs, "\n"), true)
			return
		}
		// Если параметры теста или ветка/арх изменились — перезапускаем тест/перезагружаем конфиг.
		needRetest := r.opts.AllowStale != allowStale || r.opts.MaxAgeHours != maxAge || r.opts.MaxTime != maxTime || r.opts.Parallel != parallel
		needReload := r.opts.Branch != branchVal || r.opts.Arch != archVal
		r.mouseEnabled = mouse
		r.saveTheme = saveTheme
		r.opts.AllowStale = allowStale
		r.opts.MaxAgeHours = maxAge
		r.opts.MaxTime = maxTime
		r.opts.Parallel = parallel
		r.speedUnit = selectedSpeed
		r.opts.Branch = branchVal
		r.opts.Arch = archVal
		r.keys = newKeys
		r.keyErrs = nil
		r.app.EnableMouse(mouse)
		st, _ := settings.Load()
		st.MouseEnabled = &mouse
		st.SaveTheme = &saveTheme
		st.AllowStale = &allowStale
		st.MaxAgeHours = maxAge
		st.MaxTimeSec = maxTime
		st.Parallel = parallel
		st.SpeedUnit = selectedSpeed
		// Сохраняем только нестандартные клавиши.
		st.Keys = map[string]string{}
		defs := DefaultKeyMap()
		for a, rv := range newKeys {
			if def, ok := defs[a]; !ok || def != rv {
				st.Keys[string(a)] = string(rv)
			}
		}
		if len(st.Keys) == 0 {
			st.Keys = nil
		}
		if !saveTheme {
			st.Theme = ""
		} else {
			st.Theme = r.themeID
		}
		_ = settings.Save(st)
		r.closeModal()
		if needReload {
			r.reloadSys()
		}
		if needRetest || needReload {
			r.startTest()
		}
	})
	cancelLabel := "Отмена"
	if r.tr.Lang() == i18n.EN {
		cancelLabel = "Cancel"
	}
	r.optionsForm.AddButton(cancelLabel, func() { r.closeModal() })
	r.optionsForm.SetCancelFunc(func() { r.closeModal() })
	box := newModalBox(r.optionsForm, r.tr.T("optionsTitle"), r.th)
	return centeredModal(box, 76, 28, r.th.Background)
}

func (r *Runner) buildHelpModal() tview.Primitive {
	ru := r.tr.Lang() == i18n.RU
	// Клавиши берём из общего списка (тот же источник, что и футер), чтобы не расходились.
	keyLines := []string{}
	if ru {
		keyLines = append(keyLines, "[::b]Горячие клавиши[-::-]")
	} else {
		keyLines = append(keyLines, "[::b]Hotkeys[-::-]")
	}
	for _, b := range r.keyBindings() {
		keyLines = append(keyLines, fmt.Sprintf("  %-14s — %s", b.key, b.desc))
	}
	if ru {
		keyLines = append(keyLines, fmt.Sprintf("  (в модалке тем: %s — сохранять скин вкл/выкл)", string(r.KeyFor(ActionTheme))))
	} else {
		keyLines = append(keyLines, "  (in theme modal: s toggles save skin)")
	}

	var lines []string
	if ru {
		lines = append([]string{}, keyLines...)
		lines = append(lines,
			"",
			"[::b]Мышь[-::-]",
			"  Двойной клик по строке — выбрать/снять зеркало.",
			"  Колесо/клик — навигация по таблице (если мышь включена в опциях).",
			"",
			"[::b]Настройки (o)[-::-]",
			"  Мышь, сохранение темы, allow-stale, макс. возраст, таймаут теста, параллельность, единица скорости.",
			"  Путь конфига показывается в окне опций; настройки сохраняются в config.json.",
			"",
			"[::b]Тестирование[-::-]",
			"  При запуске автоматически тестируются все зеркала (как spidometr).",
			"  Проверка: полнота секций (pkglist.classic.xz), свежесть Last-Modified",
			"  по всем relpath, скорость скачивания pkglist.classic.xz.",
			"  Скорость: скачивается реальный pkglist.classic.xz основного relpath в течение",
			"  окна --max-time (по умолчанию 15с); MB/s = байты / время (включая соединение).",
			"  Свежесть: unknown если нет Last-Modified; mismatch если расхождение >24ч;",
			"  возраст считается по самой старой секции. stale по умолчанию не в топе.",
			"",
			"[::b]Статусы[-::-]",
			"  ok — рабочее; устарел — индекс старше лимита; свежесть? — нет Last-Modified;",
			"  расхожд. — расхождение дат секций; нет секции — нет пути/файла; fail — ошибка.",
			"  Полный reason ошибки виден в панели деталей по курсору.",
			"",
			"[::b]Применение и безопасность[-::-]",
			"  Применяются только отмеченные [*] рабочие зеркала. Конфиг пишется в",
			"  /etc/apt/sources.list.d с бэкапом .bak-YYYYMMDD-HHMMSS, затем apt-get update.",
			"  При ошибке update — автооткат. Применение блокируется, если не ALT или",
			"  ветка/арх не определены, или ветка не sisyphus/pN. Sisyphus и pN имеют",
			"  разные пути — arm применяет только для текущей ветки/архитектуры.",
			"",
			"[::b]Зеркала[-::-]",
			"  Источники: --mirrors-file, ~/.config/arm/mirrors.txt, встроенный список",
			"  internal/mirrors/mirrors.go, пример mirrors.txt в репозитории.",
			"  Формат строки: host|distdir|comment (host без http://, distdir с /).",
			"  Особенности: mirror.mephi.ru — только http; mirror.datacenter.by — Sisyphus+p11;",
			"  mirror.yandex.ru — включён, возможны неконсистентные реплики.",
		)
	} else {
		lines = append([]string{}, keyLines...)
		lines = append(lines,
			"",
			"[::b]Mouse[-::-]",
			"  Double click on row toggles mirror selection.",
			"  Wheel/click navigates table when mouse is enabled in options.",
			"",
			"[::b]Settings (o)[-::-]",
			"  Mouse, save theme, allow-stale, max age, test timeout, parallelism, speed unit.",
			"  Config path is shown in options; settings are saved to config.json.",
			"",
			"[::b]Testing[-::-]",
			"  On startup all mirrors are tested automatically (spidometr-like).",
			"  Checks: section completeness (pkglist.classic.xz), Last-Modified freshness",
			"  across all relpaths, download speed of pkglist.classic.xz.",
			"  Speed: downloads real pkglist.classic.xz of the main relpath for up to",
			"  --max-time window (default 15s); MB/s = bytes / elapsed (incl. connect).",
			"  Freshness: unknown if no Last-Modified; mismatch if sections differ >24h;",
			"  age uses oldest section. Stale is excluded from top by default.",
			"",
			"[::b]Statuses[-::-]",
			"  ok — working; stale — index older than limit; freshness? — no Last-Modified;",
			"  mismatch — section date mismatch; no section — missing path/file; fail — error.",
			"  Full error reason is shown in details pane for cursor row.",
			"",
			"[::b]Apply and safety[-::-]",
			"  Only selected [*] working mirrors are applied. Config is written to",
			"  /etc/apt/sources.list.d with .bak-YYYYMMDD-HHMMSS backup, then apt-get update.",
			"  On update error — auto rollback. Apply is blocked if not ALT, branch/arch",
			"  unknown, or branch not sisyphus/pN. Sisyphus and pN have different paths;",
			"  arm applies only for current branch/arch.",
			"",
			"[::b]Mirrors[-::-]",
			"  Sources: --mirrors-file, ~/.config/arm/mirrors.txt, built-in",
			"  internal/mirrors/mirrors.go, mirrors.txt example in repo.",
			"  Line format: host|distdir|comment (host without http://, distdir starts with /).",
			"  Peculiarities: mirror.mephi.ru — http only; mirror.datacenter.by — Sisyphus+p11;",
			"  mirror.yandex.ru — included but may have inconsistent replicas.",
		)
	}
	tv := tview.NewTextView().SetDynamicColors(true).SetScrollable(true).SetWordWrap(true)
	tv.SetText(strings.Join(lines, "\n"))
	tv.SetBackgroundColor(tcell.GetColor(r.th.ModalBg))
	tv.SetTextColor(tcell.GetColor(r.th.Foreground))
	box := newModalBox(tv, r.tr.T("helpTitle"), r.th)
	return centeredModal(box, 94, 38, r.th.Background)
}

var _ = fmt.Sprintf // keep

func (r *Runner) buildMsgModal() tview.Primitive {
	r.msgView = tview.NewTextView().SetDynamicColors(true).SetWrap(true).SetScrollable(true)
	r.msgView.SetBackgroundColor(tcell.GetColor(r.th.ModalBg))
	r.msgView.SetTextColor(tcell.GetColor(r.th.Foreground))
	r.msgView.SetDoneFunc(func(key tcell.Key) {
		r.closeModal()
	})
	box := newModalBox(r.msgView, "arm", r.th)
	return centeredModal(box, 76, 20, r.th.Background)
}

func (r *Runner) newModalList() *tview.List {
	list := tview.NewList().SetWrapAround(true).SetHighlightFullLine(true)
	bg := tcell.GetColor(r.th.ModalBg)
	list.SetBackgroundColor(bg)
	list.SetMainTextStyle(tcell.StyleDefault.Background(bg).Foreground(tcell.GetColor(r.th.Foreground)))
	list.SetSecondaryTextStyle(tcell.StyleDefault.Background(bg).Foreground(tcell.GetColor(r.th.Muted)))
	list.SetSelectedStyle(tcell.StyleDefault.Background(tcell.GetColor(r.th.Highlight)).Foreground(tcell.GetColor(r.th.Background)))
	return list
}

func (r *Runner) modalHint() *tview.TextView {
	hint := tview.NewTextView().SetDynamicColors(true).SetTextAlign(tview.AlignCenter).
		SetText(fmt.Sprintf("[%s]%s[-]", r.th.Muted, r.tr.T("modalHint")))
	hint.SetBackgroundColor(tcell.GetColor(r.th.ModalBg))
	return hint
}

type modalBox struct {
	*tview.Box
	content tview.Primitive
	bg      string
}

func newModalBox(content tview.Primitive, title string, th theme.Theme) *modalBox {
	m := &modalBox{Box: tview.NewBox(), content: content, bg: th.ModalBg}
	m.SetBorder(true)
	m.SetTitle(" " + title + " ")
	m.SetTitleColor(tcell.GetColor(th.Highlight))
	m.SetTitleAlign(tview.AlignCenter)
	m.SetBorderColor(tcell.GetColor(th.Highlight))
	m.SetBackgroundColor(tcell.GetColor(th.ModalBg))
	return m
}

func (m *modalBox) Draw(screen tcell.Screen) {
	mx, my, mw, mh := m.GetRect()
	style := tcell.StyleDefault.Background(tcell.GetColor(m.bg))
	for yy := my; yy < my+mh; yy++ {
		for xx := mx; xx < mx+mw; xx++ {
			screen.SetContent(xx, yy, ' ', nil, style)
		}
	}
	m.Box.DrawForSubclass(screen, m)
	x, y, w, h := m.GetInnerRect()
	if w > 2 && h > 2 {
		x++
		y++
		w -= 2
		h -= 2
	}
	m.content.SetRect(x, y, w, h)
	m.content.Draw(screen)
}

func (m *modalBox) Focus(delegate func(p tview.Primitive)) { delegate(m.content) }
func (m *modalBox) HasFocus() bool                         { return m.content.HasFocus() }
func (m *modalBox) InputHandler() func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
	return m.content.InputHandler()
}
func (m *modalBox) MouseHandler() func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (consumed bool, capture tview.Primitive) {
	return m.content.MouseHandler()
}

func centeredModal(p tview.Primitive, width, height int, bg string) tview.Primitive {
	row := tview.NewFlex().AddItem(nil, 0, 1, false).AddItem(p, width, 0, true).AddItem(nil, 0, 1, false)
	outer := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).AddItem(row, height, 0, true).AddItem(nil, 0, 1, false)
	outer.SetBackgroundColor(tcell.GetColor(bg))
	return outer
}
