// Package i18n содержит локализацию CLI/TUI.
// Переводы применяются по системной локали (LC_ALL/LC_MESSAGES/LANG/LANGUAGE).
// Дефолт — русский. Можно добавить JSON-файлы переводов в ~/.config/arm/locales/<lang>.json.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed locales/*.json
var localeFS embed.FS

// Lang — код языка интерфейса.
type Lang string

const (
	RU Lang = "ru"
	EN Lang = "en"
)

type Translator struct {
	lang  Lang
	extra map[string]string // loaded from locale file
}

func New(lang Lang) *Translator {
	t := &Translator{lang: lang}
	t.extra = loadLocale(string(lang))
	return t
}

func (t *Translator) Lang() Lang { return t.lang }

func (t *Translator) T(key string, args ...any) string {
	if t.extra != nil {
		if v, ok := t.extra[key]; ok && v != "" {
			if len(args) == 0 {
				return v
			}
			return fmt.Sprintf(v, args...)
		}
	}
	msg, ok := messages[key]
	if !ok {
		return key
	}
	format := msg[string(t.lang)]
	if format == "" {
		format = msg["ru"]
	}
	if format == "" {
		format = msg["en"]
	}
	if format == "" {
		return key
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
	return RU
}

func DetectLocale(explicit string) (Lang, bool) {
	if v := strings.ToLower(strings.TrimSpace(explicit)); v != "" {
		return Lang(normalizeLang(v)), true
	}
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG", "LANGUAGE"} {
		if v := os.Getenv(key); v != "" {
			if l := normalizeLang(v); l != "" {
				return Lang(l), true
			}
		}
	}
	return "", false
}

func normalizeLang(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" || value == "c" || value == "posix" {
		return ""
	}
	// take first of colon-separated LANGUAGE
	if i := strings.IndexByte(value, ':'); i >= 0 {
		value = value[:i]
	}
	value = strings.ReplaceAll(value, "-", "_")
	// keep region for pt_BR, zh_CN etc if we have it
	base, _, _ := strings.Cut(value, ".")
	full := base
	base, _, _ = strings.Cut(base, "_")
	// supported built-in/known codes
	switch base {
	case "ru", "en", "uk", "be", "kk", "de", "fr", "es", "pt", "tr", "zh":
		if base == "pt" && strings.HasPrefix(strings.ToLower(full), "pt_br") {
			return "pt_BR"
		}
		return base
	}
	return ""
}

func loadLocale(lang string) map[string]string {
	if lang == "" || lang == "ru" || lang == "en" {
		// ru/en are built-in in messages; still allow override file
	}
	// try config dir
	if dir, err := os.UserConfigDir(); err == nil {
		p := filepath.Join(dir, "arm", "locales", lang+".json")
		if m, err := readLocaleFile(p); err == nil {
			return m
		}
	}
	// try /usr/share/arm/locales
	if m, err := readLocaleFile(filepath.Join("/usr/share/arm/locales", lang+".json")); err == nil {
		return m
	}
	// embedded
	if b, err := localeFS.ReadFile("locales/" + lang + ".json"); err == nil {
		var m map[string]string
		if json.Unmarshal(b, &m) == nil {
			return m
		}
	}
	return nil
}

func readLocaleFile(p string) (map[string]string, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var m map[string]string
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return m, nil
}

type msg map[string]string

var messages = map[string]map[string]string{
	"appTitle":      {"ru": "arm", "en": "arm"},
	"appSubtitle":   {"ru": "ALT Rate Mirrors", "en": "ALT Rate Mirrors"},
	"statusReady":   {"ru": "ГОТОВ", "en": "READY"},
	"statusTesting": {"ru": "ТЕСТ", "en": "TESTING"},
	"statusDone":    {"ru": "ГОТОВО", "en": "DONE"},
	"statusError":   {"ru": "ОШИБКА", "en": "ERROR"},
	"statusApplied": {"ru": "ПРИМЕНЕНО", "en": "APPLIED"},

	"colNum":    {"ru": "#", "en": "#"},
	"colSel":    {"ru": "[ ]", "en": "[ ]"},
	"colHost":   {"ru": "Зеркало", "en": "Mirror"},
	"colProto":  {"ru": "Протокол", "en": "Proto"},
	"colSpeed":  {"ru": "Скорость", "en": "Speed"},
	"colAge":    {"ru": "Возраст", "en": "Age"},
	"colStatus": {"ru": "Статус", "en": "Status"},

	"infoBranch":  {"ru": "Ветка", "en": "Branch"},
	"infoArch":    {"ru": "Архитектура", "en": "Arch"},
	"infoSystem":  {"ru": "Система", "en": "System"},
	"infoMirrors": {"ru": "Зеркала", "en": "Mirrors"},

	"footerRetest":   {"ru": "Тест", "en": "Test"},
	"footerApply":    {"ru": "Применить", "en": "Apply"},
	"footerRollback": {"ru": "Откат", "en": "Rollback"},
	"footerToggle":   {"ru": "Выбрать", "en": "Select"},
	"footerAll":      {"ru": "Все", "en": "All"},
	"footerNone":     {"ru": "Снять", "en": "Clear"},
	"footerTheme":    {"ru": "Скин", "en": "Skin"},
	"footerHelp":     {"ru": "Помощь", "en": "Help"},
	"footerLayout":   {"ru": "Макет", "en": "Layout"},
	"footerOptions":  {"ru": "Опции", "en": "Options"},
	"footerQuit":     {"ru": "Выход", "en": "Quit"},

	"helpTitle":    {"ru": "Горячие клавиши", "en": "Hotkeys"},
	"helpRetest":   {"ru": "r / t — запустить тест зеркал заново", "en": "r / t — retest mirrors"},
	"helpApply":    {"ru": "a — применить выбранные зеркала (нужен root)", "en": "a — apply selected mirrors (root required)"},
	"helpRollback": {"ru": "b — откатить к последнему бэкапу", "en": "b — rollback to last backup"},
	"helpToggle":   {"ru": "Space / Enter — отметить/снять зеркало", "en": "Space / Enter — toggle mirror selection"},
	"helpAll":      {"ru": "* — выбрать все рабочие", "en": "* — select all working"},
	"helpNone":     {"ru": "- — снять выбор", "en": "- — clear selection"},
	"helpTheme":    {"ru": "c — сменить тему", "en": "c — change theme"},
	"helpHelp":     {"ru": "h / ? — эта справка", "en": "h / ? — this help"},
	"helpQuit":     {"ru": "q / Esc — выход", "en": "q / Esc — quit"},
	"helpHint":     {"ru": "Esc / h / q — закрыть", "en": "Esc / h / q — close"},

	"themeTitle":       {"ru": "Скины", "en": "Skins"},
	"optionsTitle":     {"ru": "Опции", "en": "Options"},
	"optMouse":         {"ru": "Поддержка мыши", "en": "Mouse support"},
	"modalHint":        {"ru": "Enter — выбрать, Esc — отмена", "en": "Enter — select, Esc — cancel"},
	"themeSaveOn":      {"ru": "сохранение: вкл", "en": "save: on"},
	"themeSaveOff":     {"ru": "сохранение: выкл", "en": "save: off"},
	"themeHint":        {"ru": "Enter — выбрать, s — %s, Esc — отмена", "en": "Enter — select, s — %s, Esc — cancel"},
	"applyWrongSys":    {"ru": "Применение заблокировано: не обнаружена ALT Linux или не определена ветка/архитектура (%s/%s).", "en": "Apply blocked: ALT Linux not detected or branch/arch unknown (%s/%s)."},
	"applyWrongBranch": {"ru": "Применение заблокировано: ветка %q не похожа на Sisyphus или pN.", "en": "Apply blocked: branch %q does not look like Sisyphus or pN."},
	"detailsTitle":     {"ru": "Детали зеркала", "en": "Mirror details"},
	"detailsNone":      {"ru": "Выберите зеркало для просмотра деталей", "en": "Select a mirror to view details"},
	"detailsProto":     {"ru": "Протоколы", "en": "Protocols"},
	"detailsBranch":    {"ru": "Ветка/платформа", "en": "Branch/platform"},
	"detailsDist":      {"ru": "Distdir", "en": "Distdir"},
	"detailsStale":     {"ru": "Устаревший", "en": "Stale"},
	"detailsYes":       {"ru": "да", "en": "yes"},
	"detailsNo":        {"ru": "нет", "en": "no"},
	"helpLayout":       {"ru": "l — переключить макет (сплиты)", "en": "l — cycle layout (splits)"},
	"helpSkin":         {"ru": "s — выбрать скин/тему", "en": "s — select skin/theme"},
	"helpOptions":      {"ru": "o — опции", "en": "o — options"},

	"testing":              {"ru": "Тестирование зеркал...", "en": "Testing mirrors..."},
	"testingN":             {"ru": "Тестирование: %d/%d", "en": "Testing: %d/%d"},
	"noMirrors":            {"ru": "Нет доступных зеркал", "en": "No mirrors available"},
	"noSelection":          {"ru": "Не выбрано ни одного зеркала", "en": "No mirrors selected"},
	"applyOk":              {"ru": "Зеркала применены. Бэкап: %s", "en": "Mirrors applied. Backup: %s"},
	"applyErr":             {"ru": "Ошибка применения: %v", "en": "Apply error: %v"},
	"rollbackOk":           {"ru": "Откат выполнен из: %s", "en": "Rolled back from: %s"},
	"rollbackErr":          {"ru": "Ошибка отката: %v", "en": "Rollback error: %v"},
	"notALT":               {"ru": "Система не ALT Linux (dry-run режим)", "en": "Not ALT Linux (dry-run mode)"},
	"stale":                {"ru": "устарел", "en": "stale"},
	"ok":                   {"ru": "ok", "en": "ok"},
	"fail":                 {"ru": "ошибка", "en": "fail"},
	"ageH":                 {"ru": "%d ч.", "en": "%dh"},
	"ageUnknown":           {"ru": "—", "en": "—"},
	"mbs":                  {"ru": "%.2f МБ/с", "en": "%.2f MB/s"},
	"selected":             {"ru": "Выбрано: %d", "en": "Selected: %d"},
	"confirmApplyTitle":    {"ru": "Применить зеркала", "en": "Apply mirrors"},
	"confirmApplyBody":     {"ru": "Применить %d выбранных зеркал?\nПотребуются права root.", "en": "Apply %d selected mirrors?\nRoot privileges required."},
	"confirmRollbackTitle": {"ru": "Откат", "en": "Rollback"},
	"confirmRollbackBody":  {"ru": "Восстановить последний бэкап конфигурации?", "en": "Restore last configuration backup?"},
	"yes":                  {"ru": "Да", "en": "Yes"},
	"no":                   {"ru": "Нет", "en": "No"},
}
