package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/gdamore/tcell/v2"
)

// KeyAction — идентификатор действия, которое можно привязать к клавише.
type KeyAction string

const (
	ActionTest     KeyAction = "test"
	ActionApply    KeyAction = "apply"
	ActionRollback KeyAction = "rollback"
	ActionTheme    KeyAction = "theme"
	ActionLayout   KeyAction = "layout"
	ActionOptions  KeyAction = "options"
	ActionHelp     KeyAction = "help"
	ActionQuit     KeyAction = "quit"
)

// keyBinding описывает действие для футера/справки.
type keyBinding struct {
	key  string
	desc string
}

// keyDef — описание переназначаемого действия.
type keyDef struct {
	Action  KeyAction
	Default rune
	LabelRU string
	LabelEN string
}

var keyDefs = []keyDef{
	{Action: ActionTest, Default: 'r', LabelRU: "Тест", LabelEN: "Test"},
	{Action: ActionApply, Default: 'a', LabelRU: "Применить", LabelEN: "Apply"},
	{Action: ActionRollback, Default: 'b', LabelRU: "Откат", LabelEN: "Rollback"},
	{Action: ActionTheme, Default: 's', LabelRU: "Скин", LabelEN: "Skin"},
	{Action: ActionLayout, Default: 'l', LabelRU: "Макет", LabelEN: "Layout"},
	{Action: ActionOptions, Default: 'o', LabelRU: "Опции", LabelEN: "Options"},
	{Action: ActionHelp, Default: 'h', LabelRU: "Справка", LabelEN: "Help"},
	{Action: ActionQuit, Default: 'q', LabelRU: "Выход", LabelEN: "Quit"},
}

var reservedHotkeys = map[rune]bool{
	' ': true, '*': true, '-': true, '?': true, '/': true,
	'j': true, 'k': true, // навигация в модалках
}

// cyrillicHotkeys сопоставляет клавиши в RU/UA раскладке с латинскими хоткеями.
var cyrillicHotkeys = map[rune]rune{
	'й': 'q', 'ц': 'w', 'у': 'e', 'к': 'r', 'е': 't', 'н': 'y', 'г': 'u',
	'ш': 'i', 'щ': 'o', 'з': 'p', 'ф': 'a', 'ы': 's', 'в': 'd', 'а': 'f',
	'п': 'g', 'р': 'h', 'о': 'j', 'л': 'k', 'д': 'l', 'я': 'z', 'ч': 'x',
	'с': 'c', 'м': 'v', 'и': 'b', 'т': 'n', 'ь': 'm',
	'Й': 'q', 'Ц': 'w', 'У': 'e', 'К': 'r', 'Е': 't', 'Н': 'y', 'Г': 'u',
	'Ш': 'i', 'Щ': 'o', 'З': 'p', 'Ф': 'a', 'Ы': 's', 'В': 'd', 'А': 'f',
	'П': 'g', 'Р': 'h', 'О': 'j', 'Л': 'k', 'Д': 'l', 'Я': 'z', 'Ч': 'x',
	'С': 'c', 'М': 'v', 'И': 'b', 'Т': 'n', 'Ь': 'm',
	'і': 's', 'І': 's',
}

// hotkey нормализует клавишу в нижний регистр и переводит RU/UA символы в латинский хоткей.
func hotkey(event *tcell.EventKey) rune {
	if event.Key() != tcell.KeyRune {
		return 0
	}
	r := event.Rune()
	if mapped, ok := cyrillicHotkeys[r]; ok {
		return mapped
	}
	if r >= 'A' && r <= 'Z' {
		return r + ('a' - 'A')
	}
	return r
}

// normalizeKeyRune нормализует одиночную руну для биндинга (нижний регистр, RU/UA -> латиница).
func normalizeKeyRune(r rune) (rune, error) {
	if mapped, ok := cyrillicHotkeys[r]; ok {
		r = mapped
	}
	if r >= 'A' && r <= 'Z' {
		r = r + ('a' - 'A')
	}
	if r < 'a' || r > 'z' {
		return 0, fmt.Errorf("unsupported key %q", string(r))
	}
	if reservedHotkeys[r] {
		return 0, fmt.Errorf("key %q is reserved", string(r))
	}
	return r, nil
}

// parseKeyOverride парсит значение из конфига (строка с одной руной).
func parseKeyOverride(v string) (rune, error) {
	v = strings.TrimSpace(strings.ToLower(v))
	if v == "" {
		return 0, fmt.Errorf("empty key")
	}
	rs := []rune(v)
	if len(rs) != 1 {
		return 0, fmt.Errorf("key must be a single character")
	}
	return normalizeKeyRune(rs[0])
}

// DefaultKeyMap возвращает дефолтные биндинги action->rune.
func DefaultKeyMap() map[KeyAction]rune {
	m := make(map[KeyAction]rune, len(keyDefs))
	for _, d := range keyDefs {
		m[d.Action] = d.Default
	}
	return m
}

// ResolveKeyMap применяет пользовательские overrides к дефолтам.
// Невалидные/конфликтующие overrides игнорируются с ошибками (не молча перезаписывают).
func ResolveKeyMap(overrides map[string]string) (map[KeyAction]rune, []string) {
	m := DefaultKeyMap()
	var errs []string
	if len(overrides) == 0 {
		return m, nil
	}
	// детерминированный порядок
	keys := make([]string, 0, len(overrides))
	for k := range overrides {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// текущие занятые клавиши
	used := map[rune]KeyAction{}
	for a, r := range m {
		used[r] = a
	}
	for _, k := range keys {
		action := KeyAction(strings.TrimSpace(k))
		def, ok := defByAction(action)
		if !ok {
			errs = append(errs, fmt.Sprintf("unknown action %q", k))
			continue
		}
		rv, err := parseKeyOverride(overrides[k])
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", action, err))
			continue
		}
		// если клавиша уже занята другим действием — конфликт
		if other, exists := used[rv]; exists && other != action {
			errs = append(errs, fmt.Sprintf("%s: key %q conflicts with %s", action, string(rv), other))
			continue
		}
		// освобождаем старую клавишу действия
		if old, ok := m[action]; ok {
			delete(used, old)
		}
		m[action] = rv
		used[rv] = action
		_ = def
	}
	return m, errs
}

func defByAction(a KeyAction) (keyDef, bool) {
	for _, d := range keyDefs {
		if d.Action == a {
			return d, true
		}
	}
	return keyDef{}, false
}

// KeyFor возвращает настроенную клавишу действия.
func (r *Runner) KeyFor(a KeyAction) rune {
	if r != nil && r.keys != nil {
		if v, ok := r.keys[a]; ok {
			return v
		}
	}
	if d, ok := defByAction(a); ok {
		return d.Default
	}
	return 0
}

// actionForKey возвращает действие для клавиши (или пусто).
func (r *Runner) actionForKey(k rune) KeyAction {
	if r == nil || r.keys == nil {
		return ""
	}
	for a, v := range r.keys {
		if v == k {
			return a
		}
	}
	return ""
}
