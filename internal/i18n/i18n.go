// Package i18n содержит локализацию CLI/TUI (ru/en).
package i18n

import (
	"fmt"
	"os"
	"strings"
)

// Lang — язык интерфейса.
type Lang int

const (
	RU Lang = iota
	EN
)

type Translator struct{ lang Lang }

func New(lang Lang) *Translator  { return &Translator{lang: lang} }
func (t *Translator) Lang() Lang { return t.lang }

func (t *Translator) T(key string, args ...any) string {
	msg, ok := messages[key]
	if !ok {
		return key
	}
	format := msg.en
	if t.lang == RU {
		format = msg.ru
	}
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}

func Detect(explicit string) Lang {
	if lang, ok := DetectLocale(explicit); ok {
		return lang
	}
	return EN
}

func DetectLocale(explicit string) (Lang, bool) {
	switch strings.ToLower(strings.TrimSpace(explicit)) {
	case "ru":
		return RU, true
	case "en":
		return EN, true
	}
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG", "LANGUAGE"} {
		if lang, ok := parseLocale(os.Getenv(key)); ok {
			return lang, true
		}
	}
	return 0, false
}

func parseLocale(value string) (Lang, bool) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return 0, false
	}
	value, _, _ = strings.Cut(value, ":")
	value, _, _ = strings.Cut(value, ".")
	value, _, _ = strings.Cut(value, "_")
	switch value {
	case "ru":
		return RU, true
	case "en":
		return EN, true
	}
	return 0, false
}

type msg struct{ ru, en string }

var messages = map[string]msg{
	"appTitle":      {ru: "arm", en: "arm"},
	"appSubtitle":   {ru: "ALT Rate Mirrors", en: "ALT Rate Mirrors"},
	"statusReady":   {ru: "ГОТОВ", en: "READY"},
	"statusTesting": {ru: "ТЕСТ", en: "TESTING"},
	"statusDone":    {ru: "ГОТОВО", en: "DONE"},
	"statusError":   {ru: "ОШИБКА", en: "ERROR"},
	"statusApplied": {ru: "ПРИМЕНЕНО", en: "APPLIED"},

	"colNum":    {ru: "#", en: "#"},
	"colSel":    {ru: "[ ]", en: "[ ]"},
	"colHost":   {ru: "Зеркало", en: "Mirror"},
	"colProto":  {ru: "Протокол", en: "Proto"},
	"colSpeed":  {ru: "Скорость", en: "Speed"},
	"colAge":    {ru: "Возраст", en: "Age"},
	"colStatus": {ru: "Статус", en: "Status"},

	"infoBranch":  {ru: "Ветка", en: "Branch"},
	"infoArch":    {ru: "Архитектура", en: "Arch"},
	"infoSystem":  {ru: "Система", en: "System"},
	"infoMirrors": {ru: "Зеркала", en: "Mirrors"},

	"footerRetest":   {ru: "Тест", en: "Test"},
	"footerApply":    {ru: "Применить", en: "Apply"},
	"footerRollback": {ru: "Откат", en: "Rollback"},
	"footerToggle":   {ru: "Выбрать", en: "Select"},
	"footerAll":      {ru: "Все", en: "All"},
	"footerNone":     {ru: "Снять", en: "Clear"},
	"footerTheme":    {ru: "Скин", en: "Skin"},
	"footerHelp":     {ru: "Помощь", en: "Help"},
	"footerLayout":   {ru: "Макет", en: "Layout"},
	"footerOptions":  {ru: "Опции", en: "Options"},
	"footerQuit":     {ru: "Выход", en: "Quit"},

	"helpTitle":    {ru: "Горячие клавиши", en: "Hotkeys"},
	"helpRetest":   {ru: "r / t — запустить тест зеркал заново", en: "r / t — retest mirrors"},
	"helpApply":    {ru: "a — применить выбранные зеркала (нужен root)", en: "a — apply selected mirrors (root required)"},
	"helpRollback": {ru: "b — откатить к последнему бэкапу", en: "b — rollback to last backup"},
	"helpToggle":   {ru: "Space / Enter — отметить/снять зеркало", en: "Space / Enter — toggle mirror selection"},
	"helpAll":      {ru: "* — выбрать все рабочие", en: "* — select all working"},
	"helpNone":     {ru: "- — снять выбор", en: "- — clear selection"},
	"helpTheme":    {ru: "c — сменить тему", en: "c — change theme"},
	"helpHelp":     {ru: "h / ? — эта справка", en: "h / ? — this help"},
	"helpQuit":     {ru: "q / Esc — выход", en: "q / Esc — quit"},
	"helpHint":     {ru: "Esc / h / q — закрыть", en: "Esc / h / q — close"},

	"themeTitle":       {ru: "Скины", en: "Skins"},
	"modalHint":        {ru: "Enter — выбрать, Esc — отмена", en: "Enter — select, Esc — cancel"},
	"themeSaveOn":      {ru: "сохранение: вкл", en: "save: on"},
	"themeSaveOff":     {ru: "сохранение: выкл", en: "save: off"},
	"themeHint":        {ru: "Enter — выбрать, s — %s, Esc — отмена", en: "Enter — select, s — %s, Esc — cancel"},
	"applyWrongSys":    {ru: "Применение заблокировано: не обнаружена ALT Linux или не определена ветка/архитектура (%s/%s).", en: "Apply blocked: ALT Linux not detected or branch/arch unknown (%s/%s)."},
	"applyWrongBranch": {ru: "Применение заблокировано: ветка %q не похожа на Sisyphus или pN.", en: "Apply blocked: branch %q does not look like Sisyphus or pN."},
	"detailsTitle":     {ru: "Детали зеркала", en: "Mirror details"},
	"detailsNone":      {ru: "Выберите зеркало для просмотра деталей", en: "Select a mirror to view details"},
	"detailsProto":     {ru: "Протоколы", en: "Protocols"},
	"detailsBranch":    {ru: "Ветка/платформа", en: "Branch/platform"},
	"detailsDist":      {ru: "Distdir", en: "Distdir"},
	"detailsStale":     {ru: "Устаревший", en: "Stale"},
	"detailsYes":       {ru: "да", en: "yes"},
	"detailsNo":        {ru: "нет", en: "no"},
	"helpLayout":       {ru: "l — переключить макет (сплиты)", en: "l — cycle layout (splits)"},
	"helpSkin":         {ru: "s — выбрать скин/тему", en: "s — select skin/theme"},

	"testing":              {ru: "Тестирование зеркал...", en: "Testing mirrors..."},
	"testingN":             {ru: "Тестирование: %d/%d", en: "Testing: %d/%d"},
	"noMirrors":            {ru: "Нет доступных зеркал", en: "No mirrors available"},
	"noSelection":          {ru: "Не выбрано ни одного зеркала", en: "No mirrors selected"},
	"applyOk":              {ru: "Зеркала применены. Бэкап: %s", en: "Mirrors applied. Backup: %s"},
	"applyErr":             {ru: "Ошибка применения: %v", en: "Apply error: %v"},
	"rollbackOk":           {ru: "Откат выполнен из: %s", en: "Rolled back from: %s"},
	"rollbackErr":          {ru: "Ошибка отката: %v", en: "Rollback error: %v"},
	"notALT":               {ru: "Система не ALT Linux (dry-run режим)", en: "Not ALT Linux (dry-run mode)"},
	"stale":                {ru: "устарел", en: "stale"},
	"ok":                   {ru: "ok", en: "ok"},
	"fail":                 {ru: "ошибка", en: "fail"},
	"ageH":                 {ru: "%d ч.", en: "%dh"},
	"ageUnknown":           {ru: "—", en: "—"},
	"mbs":                  {ru: "%.2f МБ/с", en: "%.2f MB/s"},
	"selected":             {ru: "Выбрано: %d", en: "Selected: %d"},
	"confirmApplyTitle":    {ru: "Применить зеркала", en: "Apply mirrors"},
	"confirmApplyBody":     {ru: "Применить %d выбранных зеркал?\nПотребуются права root.", en: "Apply %d selected mirrors?\nRoot privileges required."},
	"confirmRollbackTitle": {ru: "Откат", en: "Rollback"},
	"confirmRollbackBody":  {ru: "Восстановить последний бэкап конфигурации?", en: "Restore last configuration backup?"},
	"yes":                  {ru: "Да", en: "Yes"},
	"no":                   {ru: "Нет", en: "No"},
}
