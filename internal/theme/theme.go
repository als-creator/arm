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
	{
		ID: "alabaster", Name: "Alabaster",
		Background: "#0e1415", Foreground: "#b7b8b8", Borders: "#515556",
		Highlight: "#71ade7", HeaderBg: "#262c2c", HelpBg: "#262c2c",
		HelpFg: "#b7b8b8", ModalBg: "#1c2223", Muted: "#787a7b",
		Accent: "#95cb82", Accent2: "#cc8bc9", Red: "#e06c65", Green: "#95cb82",
	},
	{
		ID: "amoled", Name: "AMOLED",
		Background: "#000000", Foreground: "#e0e0e0", Borders: "#595959",
		Highlight: "#b388ff", HeaderBg: "#1a1a1a", HelpBg: "#1a1a1a",
		HelpFg: "#e0e0e0", ModalBg: "#0f0f0f", Muted: "#8c8c8c",
		Accent: "#18ffff", Accent2: "#ff4081", Red: "#ff1744", Green: "#00ff88",
	},
	{
		ID: "aura", Name: "Aura",
		Background: "#15141b", Foreground: "#d3d2d5", Borders: "#616065",
		Highlight: "#a277ff", HeaderBg: "#2c2c32", HelpBg: "#2c2c32",
		HelpFg: "#d3d2d5", ModalBg: "#232229", Muted: "#8c8b8f",
		Accent: "#82e2ff", Accent2: "#ff6767", Red: "#ff6767", Green: "#61ffca",
	},
	{
		ID: "carbonfox", Name: "Carbonfox",
		Background: "#393939", Foreground: "#dcdee1", Borders: "#7a7a7c",
		Highlight: "#33b1ff", HeaderBg: "#4d4d4d", HelpBg: "#4d4d4d",
		HelpFg: "#dcdee1", ModalBg: "#454545", Muted: "#9fa0a2",
		Accent: "#78a9ff", Accent2: "#ff8389", Red: "#ff8389", Green: "#42be65",
	},
	{
		ID: "catppuccin-frappe", Name: "Catppuccin Frappe",
		Background: "#303446", Foreground: "#b4bde0", Borders: "#646b83",
		Highlight: "#8caaee", HeaderBg: "#454858", HelpBg: "#454858",
		HelpFg: "#b4bde0", ModalBg: "#3c4051", Muted: "#828aa6",
		Accent: "#81c8be", Accent2: "#f4b8e4", Red: "#e78284", Green: "#a6d189",
	},
	{
		ID: "catppuccin-macchiato", Name: "Catppuccin Macchiato",
		Background: "#24273a", Foreground: "#b6bedf", Borders: "#5e637b",
		Highlight: "#8aadf4", HeaderBg: "#3a3d4e", HelpBg: "#3a3d4e",
		HelpFg: "#b6bedf", ModalBg: "#313446", Muted: "#7f86a1",
		Accent: "#8bd5ca", Accent2: "#f5bde6", Red: "#ed8796", Green: "#a6da95",
	},
	{
		ID: "catppuccin", Name: "Catppuccin",
		Background: "#1e1e2e", Foreground: "#b8c0dc", Borders: "#5b5e73",
		Highlight: "#b4befe", HeaderBg: "#343443", HelpBg: "#343443",
		HelpFg: "#b8c0dc", ModalBg: "#2c2c3b", Muted: "#7e839b",
		Accent: "#89dceb", Accent2: "#f38ba8", Red: "#f38ba8", Green: "#a6e3a1",
	},
	{
		ID: "cobalt2", Name: "Cobalt2",
		Background: "#193549", Foreground: "#e3e7e9", Borders: "#6a7c89",
		Highlight: "#0088ff", HeaderBg: "#30495b", HelpBg: "#30495b",
		HelpFg: "#e3e7e9", ModalBg: "#274154", Muted: "#98a4ad",
		Accent: "#ff9d00", Accent2: "#2affdf", Red: "#ff0088", Green: "#9eff80",
	},
	{
		ID: "cursor", Name: "Cursor",
		Background: "#181818", Foreground: "#cccccc", Borders: "#5f5f5f",
		Highlight: "#88c0d0", HeaderBg: "#2f2f2f", HelpBg: "#2f2f2f",
		HelpFg: "#cccccc", ModalBg: "#262626", Muted: "#888888",
		Accent: "#81a1c1", Accent2: "#88c0d0", Red: "#e34671", Green: "#3fa266",
	},
	{
		ID: "cyberdream", Name: "Cyberdream",
		Background: "#16181a", Foreground: "#e3e3e4", Borders: "#68696a",
		Highlight: "#5ea1ff", HeaderBg: "#2d2f31", HelpBg: "#2d2f31",
		HelpFg: "#e3e3e4", ModalBg: "#242628", Muted: "#969798",
		Accent: "#5ef1ff", Accent2: "#bd5eff", Red: "#ff6e5e", Green: "#5eff6c",
	},
	{
		ID: "dune", Name: "Dune",
		Background: "#1b1811", Foreground: "#d6d0be", Borders: "#666156",
		Highlight: "#e6b450", HeaderBg: "#322f29", HelpBg: "#322f29",
		HelpFg: "#d6d0be", ModalBg: "#29261f", Muted: "#908b7d",
		Accent: "#73c4c9", Accent2: "#e8835c", Red: "#eb6b5e", Green: "#95c76f",
	},
	{
		ID: "eink", Name: "E-Ink",
		Background: "#171716", Foreground: "#cdccc8", Borders: "#5f5f5d",
		Highlight: "#a8a8ad", HeaderBg: "#2e2e2d", HelpBg: "#2e2e2d",
		HelpFg: "#cdccc8", ModalBg: "#252524", Muted: "#898885",
		Accent: "#8ab89a", Accent2: "#c2c2c7", Red: "#cf8a8a", Green: "#8ab89a",
	},
	{
		ID: "espresso", Name: "Espresso",
		Background: "#1e1612", Foreground: "#d6c9bd", Borders: "#675d56",
		Highlight: "#e09052", HeaderBg: "#342d2a", HelpBg: "#342d2a",
		HelpFg: "#d6c9bd", ModalBg: "#2c2420", Muted: "#91867d",
		Accent: "#7ec2cf", Accent2: "#d98ca3", Red: "#e86f61", Green: "#8ec479",
	},
	{
		ID: "everforest", Name: "Everforest",
		Background: "#2d353b", Foreground: "#bfb59d", Borders: "#676862",
		Highlight: "#a7c080", HeaderBg: "#42494f", HelpBg: "#42494f",
		HelpFg: "#bfb59d", ModalBg: "#3a4147", Muted: "#888578",
		Accent: "#83c092", Accent2: "#d699b6", Red: "#e67e80", Green: "#a7c080",
	},
	{
		ID: "flexoki", Name: "Flexoki",
		Background: "#100F0F", Foreground: "#b7b6ad", Borders: "#52524e",
		Highlight: "#DA702C", HeaderBg: "#282727", HelpBg: "#282727",
		HelpFg: "#b7b6ad", ModalBg: "#1e1d1d", Muted: "#787872",
		Accent: "#3AA99F", Accent2: "#8B7EC8", Red: "#D14D41", Green: "#879A39",
	},
	{
		ID: "github", Name: "GitHub",
		Background: "#0d1117", Foreground: "#b2bac2", Borders: "#4f545b",
		Highlight: "#58a6ff", HeaderBg: "#25292e", HelpBg: "#25292e",
		HelpFg: "#b2bac2", ModalBg: "#1c1f25", Muted: "#747b82",
		Accent: "#d29922", Accent2: "#39c5cf", Red: "#f85149", Green: "#3fb950",
	},
	{
		ID: "gruvbox", Name: "Gruvbox",
		Background: "#282828", Foreground: "#d4c6a1", Borders: "#6c6758",
		Highlight: "#83a598", HeaderBg: "#3e3e3e", HelpBg: "#3e3e3e",
		HelpFg: "#d4c6a1", ModalBg: "#353535", Muted: "#938a74",
		Accent: "#d3869b", Accent2: "#fb4934", Red: "#fb4934", Green: "#b8bb26",
	},
	{
		ID: "kanagawa", Name: "Kanagawa",
		Background: "#1F1F28", Foreground: "#c5c1a8", Borders: "#615f5b",
		Highlight: "#7E9CD8", HeaderBg: "#35353e", HelpBg: "#35353e",
		HelpFg: "#c5c1a8", ModalBg: "#2c2c35", Muted: "#878478",
		Accent: "#76946A", Accent2: "#D27E99", Red: "#E82424", Green: "#98BB6C",
	},
	{
		ID: "lucent-orng", Name: "Lucent Orng",
		Background: "#2a1a15", Foreground: "#d6d5d4", Borders: "#6f6461",
		Highlight: "#EC5B2B", HeaderBg: "#3f312c", HelpBg: "#3f312c",
		HelpFg: "#d6d5d4", ModalBg: "#372823", Muted: "#968f8c",
		Accent: "#56b6c2", Accent2: "#FFF7F1", Red: "#e06c75", Green: "#6ba1e6",
	},
	{
		ID: "material", Name: "Material",
		Background: "#263238", Foreground: "#d6e6e7", Borders: "#6c7a7e",
		Highlight: "#82aaff", HeaderBg: "#3c464c", HelpBg: "#3c464c",
		HelpFg: "#d6e6e7", ModalBg: "#333e44", Muted: "#94a3a5",
		Accent: "#ffcb6b", Accent2: "#89ddff", Red: "#f07178", Green: "#c3e88d",
	},
	{
		ID: "matrix", Name: "Matrix",
		Background: "#0a0e0a", Foreground: "#57e283", Borders: "#29623a",
		Highlight: "#2eff6a", HeaderBg: "#222622", HelpBg: "#222622",
		HelpFg: "#57e283", ModalBg: "#191c19", Muted: "#3a9356",
		Accent: "#30b3ff", Accent2: "#c770ff", Red: "#ff4b4b", Green: "#62ff94",
	},
	{
		ID: "mercury", Name: "Mercury",
		Background: "#171721", Foreground: "#c5c5cd", Borders: "#5c5c66",
		Highlight: "#8da4f5", HeaderBg: "#2e2e37", HelpBg: "#2e2e37",
		HelpFg: "#c5c5cd", ModalBg: "#25252e", Muted: "#84848d",
		Accent: "#77becf", Accent2: "#8da4f5", Red: "#fc92b4", Green: "#77c599",
	},
	{
		ID: "modus", Name: "Modus",
		Background: "#000000", Foreground: "#e0e0e0", Borders: "#595959",
		Highlight: "#2fafff", HeaderBg: "#1a1a1a", HelpBg: "#1a1a1a",
		HelpFg: "#e0e0e0", ModalBg: "#0f0f0f", Muted: "#8c8c8c",
		Accent: "#00d3d0", Accent2: "#b6a0ff", Red: "#ff5f59", Green: "#44bc44",
	},
	{
		ID: "monokai", Name: "Monokai",
		Background: "#272822", Foreground: "#dfdfd9", Borders: "#70716b",
		Highlight: "#ae81ff", HeaderBg: "#3d3e38", HelpBg: "#3d3e38",
		HelpFg: "#dfdfd9", ModalBg: "#34352f", Muted: "#9a9a94",
		Accent: "#66d9ef", Accent2: "#f92672", Red: "#f92672", Green: "#a6e22e",
	},
	{
		ID: "nightowl", Name: "Night Owl",
		Background: "#011627", Foreground: "#bcc6d3", Borders: "#4c5c6c",
		Highlight: "#82aaff", HeaderBg: "#1a2d3d", HelpBg: "#1a2d3d",
		HelpFg: "#bcc6d3", ModalBg: "#102434", Muted: "#768493",
		Accent: "#c5e478", Accent2: "#f78c6c", Red: "#ef5350", Green: "#c5e478",
	},
	{
		ID: "oc-2", Name: "OC-2",
		Background: "#1f1f1f", Foreground: "#d8d3d0", Borders: "#686765",
		Highlight: "#fab283", HeaderBg: "#353535", HelpBg: "#353535",
		HelpFg: "#d8d3d0", ModalBg: "#2c2c2c", Muted: "#92908e",
		Accent: "#edb2f1", Accent2: "#fab283", Red: "#fc533a", Green: "#12c905",
	},
	{
		ID: "one-dark", Name: "One Dark",
		Background: "#282c34", Foreground: "#9ba2ae", Borders: "#565b65",
		Highlight: "#61afef", HeaderBg: "#3e4148", HelpBg: "#3e4148",
		HelpFg: "#9ba2ae", ModalBg: "#353940", Muted: "#707680",
		Accent: "#d19a66", Accent2: "#56b6c2", Red: "#e06c75", Green: "#98c379",
	},
	{
		ID: "onedarkpro", Name: "One Dark Pro",
		Background: "#1e222a", Foreground: "#9aa1ad", Borders: "#4f545e",
		Highlight: "#61afef", HeaderBg: "#34383f", HelpBg: "#34383f",
		HelpFg: "#9aa1ad", ModalBg: "#2c2f37", Muted: "#6c717c",
		Accent: "#56b6c2", Accent2: "#e06c75", Red: "#e06c75", Green: "#98c379",
	},
	{
		ID: "orng", Name: "Orng",
		Background: "#0a0a0a", Foreground: "#d3d3d3", Borders: "#5a5a5a",
		Highlight: "#EC5B2B", HeaderBg: "#222222", HelpBg: "#222222",
		HelpFg: "#d3d3d3", ModalBg: "#191919", Muted: "#878787",
		Accent: "#56b6c2", Accent2: "#FFF7F1", Red: "#e06c75", Green: "#6ba1e6",
	},
	{
		ID: "osaka-jade", Name: "Osaka Jade",
		Background: "#111c18", Foreground: "#acb088", Borders: "#4f5744",
		Highlight: "#2DD5B7", HeaderBg: "#29332f", HelpBg: "#29332f",
		HelpFg: "#acb088", ModalBg: "#1f2a26", Muted: "#72785e",
		Accent: "#549e6a", Accent2: "#549e6a", Red: "#FF5345", Green: "#549e6a",
	},
	{
		ID: "oxocarbon", Name: "Oxocarbon",
		Background: "#161616", Foreground: "#d8d9dd", Borders: "#636465",
		Highlight: "#33b1ff", HeaderBg: "#2d2d2d", HelpBg: "#2d2d2d",
		HelpFg: "#d8d9dd", ModalBg: "#242424", Muted: "#8f9092",
		Accent: "#3ddbd9", Accent2: "#be95ff", Red: "#ee5396", Green: "#42be65",
	},
	{
		ID: "palenight", Name: "Palenight",
		Background: "#292d3e", Foreground: "#979dbc", Borders: "#555970",
		Highlight: "#82aaff", HeaderBg: "#3e4251", HelpBg: "#3e4251",
		HelpFg: "#979dbc", ModalBg: "#363a4a", Muted: "#6e738d",
		Accent: "#f78c6c", Accent2: "#89ddff", Red: "#f07178", Green: "#c3e88d",
	},
	{
		ID: "poimandres", Name: "Poimandres",
		Background: "#1b1e28", Foreground: "#ccd7e2", Borders: "#616872",
		Highlight: "#5de4c7", HeaderBg: "#32343e", HelpBg: "#32343e",
		HelpFg: "#ccd7e2", ModalBg: "#292c35", Muted: "#8a929c",
		Accent: "#89ddff", Accent2: "#add7ff", Red: "#d0679d", Green: "#5de4c7",
	},
	{
		ID: "rosepine", Name: "Rose Pine",
		Background: "#191724", Foreground: "#c8c6db", Borders: "#5f5d6d",
		Highlight: "#9ccfd8", HeaderBg: "#302e3a", HelpBg: "#302e3a",
		HelpFg: "#c8c6db", ModalBg: "#272531", Muted: "#868496",
		Accent: "#31748f", Accent2: "#ebbcba", Red: "#eb6f92", Green: "#31748f",
	},
	{
		ID: "sakura", Name: "Sakura",
		Background: "#24141f", Foreground: "#dfcfd8", Borders: "#6f5e68",
		Highlight: "#f26cb2", HeaderBg: "#3a2c35", HelpBg: "#3a2c35",
		HelpFg: "#dfcfd8", ModalBg: "#31222c", Muted: "#998992",
		Accent: "#ffa6d8", Accent2: "#d58cff", Red: "#ff6b8b", Green: "#7ddba6",
	},
	{
		ID: "shadesofpurple", Name: "Shades of Purple",
		Background: "#1a102b", Foreground: "#dbd5e6", Borders: "#675e75",
		Highlight: "#c792ff", HeaderBg: "#312840", HelpBg: "#312840",
		HelpFg: "#dbd5e6", ModalBg: "#281e38", Muted: "#928ba0",
		Accent: "#7dd4ff", Accent2: "#ff7ac6", Red: "#ff7ac6", Green: "#7be0b0",
	},
	{
		ID: "solarized", Name: "Solarized",
		Background: "#002b36", Foreground: "#819394", Borders: "#33545b",
		Highlight: "#6c71c4", HeaderBg: "#1a404a", HelpBg: "#1a404a",
		HelpFg: "#819394", ModalBg: "#0f3842", Muted: "#516c71",
		Accent: "#2aa198", Accent2: "#d33682", Red: "#dc322f", Green: "#859900",
	},
	{
		ID: "synthwave84", Name: "Synthwave '84",
		Background: "#262335", Foreground: "#e5e5e7", Borders: "#72707c",
		Highlight: "#36f9f6", HeaderBg: "#3c3949", HelpBg: "#3c3949",
		HelpFg: "#e5e5e7", ModalBg: "#333041", Muted: "#9d9ca4",
		Accent: "#ff8b39", Accent2: "#b084eb", Red: "#fe4450", Green: "#72f1b8",
	},
	{
		ID: "vercel", Name: "Vercel",
		Background: "#000000", Foreground: "#d1d1d1", Borders: "#535353",
		Highlight: "#0070F3", HeaderBg: "#1a1a1a", HelpBg: "#1a1a1a",
		HelpFg: "#d1d1d1", ModalBg: "#0f0f0f", Muted: "#828282",
		Accent: "#52A8FF", Accent2: "#8E4EC6", Red: "#E5484D", Green: "#46A758",
	},
	{
		ID: "vesper", Name: "Vesper",
		Background: "#101010", Foreground: "#e2e2e2", Borders: "#646464",
		Highlight: "#FFC799", HeaderBg: "#282828", HelpBg: "#282828",
		HelpFg: "#e2e2e2", ModalBg: "#1e1e1e", Muted: "#939393",
		Accent: "#99FFE4", Accent2: "#FF8080", Red: "#FF8080", Green: "#99FFE4",
	},
	{
		ID: "vscode", Name: "VS Code",
		Background: "#1f1f1f", Foreground: "#b7b7b7", Borders: "#5c5c5c",
		Highlight: "#0078d4", HeaderBg: "#353535", HelpBg: "#353535",
		HelpFg: "#b7b7b7", ModalBg: "#2c2c2c", Muted: "#7e7e7e",
		Accent: "#3794ff", Accent2: "#c586c0", Red: "#f14c4c", Green: "#4ec9b0",
	},
	{
		ID: "witchhazel", Name: "Witch Hazel",
		Background: "#282236", Foreground: "#dfdedb", Borders: "#716d78",
		Highlight: "#ceb1ff", HeaderBg: "#3e384a", HelpBg: "#3e384a",
		HelpFg: "#dfdedb", ModalBg: "#352f42", Muted: "#9a989d",
		Accent: "#1bc5e0", Accent2: "#ffb8d1", Red: "#ff6e8e", Green: "#c2ffdf",
	},
	{
		ID: "zenburn", Name: "Zenburn",
		Background: "#3f3f3f", Foreground: "#c9c9bb", Borders: "#767670",
		Highlight: "#8cd0d3", HeaderBg: "#525252", HelpBg: "#525252",
		HelpFg: "#c9c9bb", ModalBg: "#4b4b4b", Muted: "#95958d",
		Accent: "#dfaf8f", Accent2: "#93e0e3", Red: "#cc9393", Green: "#7f9f7f",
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
