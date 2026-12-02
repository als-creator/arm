package tui

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/als-creator/alt_rate_mirrors/internal/aptcfg"
	"github.com/als-creator/alt_rate_mirrors/internal/i18n"
	"github.com/als-creator/alt_rate_mirrors/internal/mirrors"
	"github.com/als-creator/alt_rate_mirrors/internal/probe"
	"github.com/als-creator/alt_rate_mirrors/internal/settings"
	"github.com/als-creator/alt_rate_mirrors/internal/sysinfo"
	"github.com/als-creator/alt_rate_mirrors/internal/theme"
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

	headerTitle   *tview.TextView
	headerStatus  *tview.TextView
	headerVersion *tview.TextView
	info          *tview.TextView
	table         *tview.Table
	statusBar     *tview.TextView
	footerHelp    *tview.TextView
	themeList     *tview.List
	msgView       *tview.TextView

	modalOpen   bool
	activeModal string

	mu        sync.Mutex
	sys       sysinfo.Info
	ms        []mirrors.Mirror
	relpaths  []string
	cfg       aptcfg.Config
	results   []probe.Result
	selected  map[string]bool // key: host
	testing   bool
	testDone  int
	testTotal int
	lastMsg   string
	lastErr   string

	ctx    context.Context
	cancel context.CancelFunc
	opts   Options
}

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
	r := &Runner{
		tr: tr, app: app, version: opts.Version, th: th, themeID: th.ID,
		saveTheme: st.SaveThemeEnabled(),
		selected:  map[string]bool{}, ctx: ctx, cancel: cancel, opts: opts,
	}
	r.sys = sysinfo.Detect(opts.Branch, opts.Arch)
	r.ms = mirrors.Default()
	if opts.MirrorsFile != "" {
		if loaded, err := mirrors.LoadFile(opts.MirrorsFile); err == nil && len(loaded) > 0 {
			r.ms = loaded
		}
	}
	r.initConfig()

	app.SetRoot(r.build(), true)
	app.EnableMouse(true)
	r.render()
	r.startTest()
	go r.watchSignals()
	err := app.Run()
	cancel()
	return err
}

func (r *Runner) initConfig() {
	dir := r.opts.SourcesDir
	if dir == "" {
		dir = "/etc/apt/sources.list.d"
	}
	cfg, err := aptcfg.Parse(dir)
	if err == nil && len(cfg.Lines) > 0 {
		r.cfg = cfg
		r.relpaths = cfg.RelPaths
		return
	}
	r.relpaths = sysinfo.DefaultRelpaths(r.sys.Branch, r.sys.Arch)
	r.cfg = aptcfg.BuildDefault(dir, r.relpaths)
}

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

	r.statusBar = tview.NewTextView().SetDynamicColors(true).SetWrap(false)
	r.statusBar.SetBackgroundColor(tcell.GetColor(r.th.Background))
}

func (r *Runner) mainFlex() tview.Primitive {
	f := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(r.info, 5, 0, false).
		AddItem(r.table, 0, 1, true).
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

func (r *Runner) render() {
	r.mu.Lock()
	sys := r.sys
	results := append([]probe.Result(nil), r.results...)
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
	}
	r.info.SetText(info)

	r.renderTable(results, selected)
	r.footerHelp.SetText(r.footerText())
}

func (r *Runner) renderTable(results []probe.Result, selected map[string]bool) {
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
		return
	}
	for i, res := range results {
		row := i + 1
		mark := "[ ]"
		if selected[res.Mirror.Host] {
			mark = "[x]"
		}
		speed := "—"
		if res.OK {
			speed = r.tr.T("mbs", res.SpeedMBs)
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
			statusColor = r.th.Red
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
}

func (r *Runner) footerText() string {
	key := func(k string) string { return fmt.Sprintf("[%s::b]%s[-::-]", r.th.Highlight, k) }
	items := [][2]string{
		{"r", r.tr.T("footerRetest")},
		{"a", r.tr.T("footerApply")},
		{"b", r.tr.T("footerRollback")},
		{"Space", r.tr.T("footerToggle")},
		{"*", r.tr.T("footerAll")},
		{"-", r.tr.T("footerNone")},
		{"c", r.tr.T("footerTheme")},
		{"h", r.tr.T("footerHelp")},
		{"q", r.tr.T("footerQuit")},
	}
	parts := make([]string, 0, len(items))
	for _, it := range items {
		parts = append(parts, key(it[0])+" "+it[1])
	}
	return strings.Join(parts, " ")
}

func (r *Runner) handleKey(event *tcell.EventKey) *tcell.EventKey {
	if r.modalOpen {
		if event.Key() == tcell.KeyEscape || hotkey(event) == 'q' || hotkey(event) == 'h' {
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
			if hotkey(event) == 'k' {
				moveList(r.themeList, -1)
				return nil
			}
			if hotkey(event) == 'j' {
				moveList(r.themeList, 1)
				return nil
			}
			if hotkey(event) == 's' {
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
	case tcell.KeyRune:
	}
	switch hotkey(event) {
	case 'q':
		r.app.Stop()
		return nil
	case 'r', 't':
		r.startTest()
		return nil
	case 'a':
		r.applySelected()
		return nil
	case 'b':
		r.doRollback()
		return nil
	case ' ':
		r.toggleCurrent()
		return nil
	case '*':
		r.selectAll(true)
		return nil
	case '-':
		r.selectAll(false)
		return nil
	case 'c':
		r.openThemeModal()
		return nil
	case 'h', '?':
		r.openHelpModal()
		return nil
	}
	if event.Key() == tcell.KeyRune && event.Rune() == ' ' {
		r.toggleCurrent()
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

func (r *Runner) startTest() {
	r.mu.Lock()
	if r.cancel != nil {
		r.cancel()
	}
	r.testing = true
	r.testDone = 0
	r.testTotal = len(r.ms) * 2
	r.lastMsg = ""
	r.lastErr = ""
	r.results = nil
	r.selected = map[string]bool{}
	ctx, cancel := context.WithCancel(r.ctx)
	r.cancel = cancel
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
			mu.Unlock()
			r.app.QueueUpdateDraw(func() {
				r.mu.Lock()
				r.testDone = p.Done
				r.testTotal = p.Total
				r.mu.Unlock()
				r.render()
			})
		})
		display := probe.DedupForDisplay(raw)
		r.app.QueueUpdateDraw(func() {
			r.mu.Lock()
			r.testing = false
			r.results = display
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

func (r *Runner) toggleCurrent() {
	row, _ := r.table.GetSelection()
	if row <= 0 {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	idx := row - 1
	if idx < 0 || idx >= len(r.results) {
		return
	}
	res := r.results[idx]
	if !res.OK {
		return
	}
	r.selected[res.Mirror.Host] = !r.selected[res.Mirror.Host]
	r.render()
}

func (r *Runner) selectAll(v bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, res := range r.results {
		if res.OK {
			r.selected[res.Mirror.Host] = v
		}
	}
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
	r.mu.Unlock()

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

func (r *Runner) openHelpModal() {
	r.modalOpen = true
	r.activeModal = "help"
	r.pages.ShowPage("help")
}

func (r *Runner) closeModal() {
	if r.activeModal == "themes" {
		// restore if not applied - we apply on enter; on esc keep current
	}
	r.pages.HidePage("themes")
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

func (r *Runner) rebuild() {
	// rebuild UI with new theme
	r.app.SetRoot(r.build(), true)
	r.render()
}

func (r *Runner) buildThemeModal() tview.Primitive {
	r.themeList = r.newModalList()
	for _, th := range theme.All() {
		r.themeList.AddItem(th.Name, th.ID, 0, nil)
	}
	for i, th := range theme.All() {
		if th.ID == r.themeID {
			r.themeList.SetCurrentItem(i)
			break
		}
	}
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

func (r *Runner) buildHelpModal() tview.Primitive {
	lines := []string{
		r.tr.T("helpRetest"),
		r.tr.T("helpApply"),
		r.tr.T("helpRollback"),
		r.tr.T("helpToggle"),
		r.tr.T("helpAll"),
		r.tr.T("helpNone"),
		r.tr.T("helpTheme"),
		r.tr.T("helpHelp"),
		r.tr.T("helpQuit"),
	}
	tv := tview.NewTextView().SetDynamicColors(true).SetText(strings.Join(lines, "\n") + "\n\n[" + r.th.Muted + "]" + r.tr.T("helpHint") + "[-]")
	tv.SetBackgroundColor(tcell.GetColor(r.th.ModalBg))
	tv.SetTextColor(tcell.GetColor(r.th.Foreground))
	box := newModalBox(tv, r.tr.T("helpTitle"), r.th)
	return centeredModal(box, 72, 18, r.th.Background)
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
