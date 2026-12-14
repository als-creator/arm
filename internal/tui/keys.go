package tui

import "github.com/gdamore/tcell/v2"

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
