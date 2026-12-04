// Package theme содержит цветовые схемы TUI.
package theme

// Theme — полный набор цветов интерфейса.
// Поля соответствуют ролям в TUI; значения — hex-цвета tcell.
type Theme struct {
	ID         string
	Name       string
	Background string
	Foreground string
	Borders    string
	Highlight  string
	HeaderBg   string
	HelpBg     string
	HelpFg     string
	ModalBg    string
	Muted      string
	Accent     string
	Accent2    string
	Red        string
	Green      string
}

var all = []Theme{
	{
		ID: "classic", Name: "Original",
		Background: "#0f172a", Foreground: "#a9b6cc", Borders: "#475569",
		Highlight: "#a5b4fc", HeaderBg: "#1e293b", HelpBg: "#1e293b",
		HelpFg: "#94a3b8", ModalBg: "#111827", Muted: "#94a3b8",
		Accent: "#2dd4bf", Accent2: "#f472b6", Red: "#f87171", Green: "#34d399",
	},
	{
		ID: "dracula", Name: "Dracula",
		Background: "#282a36", Foreground: "#c6c6bf", Borders: "#6272a4",
		Highlight: "#ff79c6", HeaderBg: "#44475a", HelpBg: "#44475a",
		HelpFg: "#f8f8f2", ModalBg: "#21222c", Muted: "#6272a4",
		Accent: "#50fa7b", Accent2: "#bd93f9", Red: "#ff5555", Green: "#50fa7b",
	},
	{
		ID: "ayu", Name: "Ayu",
		Background: "#0b0e14", Foreground: "#a8a69f", Borders: "#6c7380",
		Highlight: "#e6b450", HeaderBg: "#0f131a", HelpBg: "#0f131a",
		HelpFg: "#acb6bf", ModalBg: "#0d1017", Muted: "#565b66",
		Accent: "#aad94c", Accent2: "#d2a6ff", Red: "#d95757", Green: "#aad94c",
	},
	{
		ID: "tokyonight", Name: "Tokyo Night",
		Background: "#1a1b26", Foreground: "#a9b1d6", Borders: "#414868",
		Highlight: "#7aa2f7", HeaderBg: "#24283b", HelpBg: "#24283b",
		HelpFg: "#c0caf5", ModalBg: "#1f2335", Muted: "#606b9a",
		Accent: "#9ece6a", Accent2: "#bb9af7", Red: "#f7768e", Green: "#9ece6a",
	},
	{
		ID: "orange", Name: "Orange",
		Background: "#1a1b26", Foreground: "#b0b9d8", Borders: "#737aa2",
		Highlight: "#ff966c", HeaderBg: "#1e2030", HelpBg: "#1e2030",
		HelpFg: "#c8d3f5", ModalBg: "#222436", Muted: "#828bb8",
		Accent: "#c3e88d", Accent2: "#c099ff", Red: "#ff757f", Green: "#c3e88d",
	},
	{
		ID: "nord", Name: "Nord",
		Background: "#2e3440", Foreground: "#bcc4d1", Borders: "#4c566a",
		Highlight: "#88c0d0", HeaderBg: "#3b4252", HelpBg: "#434c5e",
		HelpFg: "#d8dee9", ModalBg: "#3b4252", Muted: "#81a1c1",
		Accent: "#8fbcbb", Accent2: "#b48ead", Red: "#bf616a", Green: "#a3be8c",
	},
	{
		ID: "highcontrast", Name: "High Contrast",
		Background: "#000000", Foreground: "#f0f0f0", Borders: "#ffffff",
		Highlight: "#00ffff", HeaderBg: "#101010", HelpBg: "#101010",
		HelpFg: "#ffffff", ModalBg: "#0a0a0a", Muted: "#b0b0b0",
		Accent: "#00ff00", Accent2: "#ff00ff", Red: "#ff5555", Green: "#55ff55",
	},
}

// All возвращает копию списка тем, чтобы вызывающий не мог мутировать глобальный срез.
func All() []Theme { return append([]Theme(nil), all...) }

// Get ищет тему по ID.
func Get(id string) (Theme, bool) {
	for _, t := range all {
		if t.ID == id {
			return t, true
		}
	}
	return Theme{}, false
}

// Default возвращает базовую тему.
func Default() Theme { t, _ := Get("classic"); return t }

// Next циклически переключает тему.
func Next(current string) Theme {
	for i, t := range all {
		if t.ID == current {
			return all[(i+1)%len(all)]
		}
	}
	return Default()
}
