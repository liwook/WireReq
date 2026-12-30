package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/i18n"
	"github.com/liwook/WireReq/internal/workspace"
)

const (
	accentPurple = "purple"
	accentBlue   = "blue"
	accentCyan   = "cyan"
	accentGreen  = "green"
	accentOrange = "orange"
	accentPink   = "pink"

	backgroundStandard = "standard"
	backgroundCharcoal = "charcoal"
	backgroundBlack    = "black"
	backgroundLight    = "light"
	backgroundSepia    = "sepia"

	densityStandard = "standard"
	densityCompact  = "compact"

	closeExit = "exit"
	closeAsk  = "ask"
	closeTray = "tray"

	fontScaleMin            = 0.6
	fontScaleMax            = 1.4
	defaultFontScale        = 1.0
	defaultRequestTimeoutMs = int64(30000)
)

func normalizeAccent(value string) string {
	switch value {
	case accentBlue, accentCyan, accentGreen, accentOrange, accentPink:
		return value
	default:
		return accentPurple
	}
}

func normalizeBackground(value string) string {
	switch value {
	case backgroundCharcoal, backgroundBlack, backgroundLight, backgroundSepia:
		return value
	default:
		return backgroundStandard
	}
}

func normalizeDensity(value string) string {
	if value == densityCompact {
		return densityCompact
	}
	return densityStandard
}

func normalizeOnWindowClose(value string) string {
	if value == closeAsk || value == closeTray {
		return value
	}
	return closeExit
}

func clampFontScale(value float64) float64 {
	if value < fontScaleMin || value > fontScaleMax {
		return defaultFontScale
	}
	return value
}

func boolPointer(value bool) *bool    { return &value }
func int64Pointer(value int64) *int64 { return &value }

func normalizePanelWidths(in workspace.PanelWidths) workspace.PanelWidths {
	out := in
	if out.Sidebar <= 0 {
		out.Sidebar = sidebarWidthDefault
	}
	if out.Sidebar < 220 {
		out.Sidebar = 220
	}
	if out.Sidebar > 380 {
		out.Sidebar = 380
	}
	if out.RequestHeight <= 0 {
		out.RequestHeight = requestHeightDefault
	}
	if out.RequestHeight < 220 {
		out.RequestHeight = 220
	}
	if out.RequestHeight > 520 {
		out.RequestHeight = 520
	}
	return out
}

func normalizePreferences(in workspace.Preferences, language i18n.Language, theme string) workspace.Preferences {
	prefs := in
	prefs.Language = string(language)
	prefs.Theme = normalizeTheme(theme)
	prefs.Accent = normalizeAccent(prefs.Accent)
	prefs.Background = normalizeBackground(prefs.Background)
	prefs.FontScale = clampFontScale(prefs.FontScale)
	if prefs.RequestTimeoutMs == nil {
		prefs.RequestTimeoutMs = int64Pointer(defaultRequestTimeoutMs)
	}
	if prefs.FollowRedirects == nil {
		prefs.FollowRedirects = boolPointer(true)
	}
	prefs.OnWindowClose = normalizeOnWindowClose(prefs.OnWindowClose)
	prefs.Density = normalizeDensity(prefs.Density)
	prefs.PanelWidths = normalizePanelWidths(prefs.PanelWidths)
	return prefs
}

type palettePair struct {
	light, dark s.Color
}

var accentPalettes = map[string]palettePair{
	accentPurple: {s.Hex("#7c3aed"), s.Hex("#a78bfa")},
	accentBlue:   {s.Hex("#2563eb"), s.Hex("#60a5fa")},
	accentCyan:   {s.Hex("#0891b2"), s.Hex("#22d3ee")},
	accentGreen:  {s.Hex("#16a34a"), s.Hex("#4ade80")},
	accentOrange: {s.Hex("#ea580c"), s.Hex("#fb923c")},
	accentPink:   {s.Hex("#db2777"), s.Hex("#f472b6")},
}

func accentColors(value string) palettePair {
	if pair, ok := accentPalettes[value]; ok {
		return pair
	}
	return accentPalettes[accentPurple]
}

type backgroundPalette struct {
	lightBackground, lightSurface, lightBorder, lightText, lightMuted s.Color
	darkBackground, darkSurface, darkBorder, darkText, darkMuted      s.Color
}

var backgroundPalettes = map[string]backgroundPalette{
	backgroundStandard: {
		lightBackground: s.Hex("#ffffff"), lightSurface: s.Hex("#f4f4f5"), lightBorder: s.Hex("#d9d9de"), lightText: s.Hex("#18181b"), lightMuted: s.Hex("#71717a"),
		darkBackground: s.Hex("#18181b"), darkSurface: s.Hex("#27272a"), darkBorder: s.Hex("#3f3f46"), darkText: s.Hex("#f4f4f5"), darkMuted: s.Hex("#a1a1aa"),
	},
	backgroundCharcoal: {
		lightBackground: s.Hex("#f4f4f5"), lightSurface: s.Hex("#e4e4e7"), lightBorder: s.Hex("#d4d4d8"), lightText: s.Hex("#18181b"), lightMuted: s.Hex("#52525b"),
		darkBackground: s.Hex("#27272a"), darkSurface: s.Hex("#3f3f46"), darkBorder: s.Hex("#52525b"), darkText: s.Hex("#f4f4f5"), darkMuted: s.Hex("#b4b4bb"),
	},
	backgroundBlack: {
		lightBackground: s.Hex("#ffffff"), lightSurface: s.Hex("#f4f4f5"), lightBorder: s.Hex("#d9d9de"), lightText: s.Hex("#18181b"), lightMuted: s.Hex("#71717a"),
		darkBackground: s.Hex("#000000"), darkSurface: s.Hex("#18181b"), darkBorder: s.Hex("#3f3f46"), darkText: s.Hex("#f4f4f5"), darkMuted: s.Hex("#a1a1aa"),
	},
	backgroundLight: {
		lightBackground: s.Hex("#ffffff"), lightSurface: s.Hex("#fafafa"), lightBorder: s.Hex("#e4e4e7"), lightText: s.Hex("#18181b"), lightMuted: s.Hex("#52525b"),
		darkBackground: s.Hex("#f4f4f5"), darkSurface: s.Hex("#ffffff"), darkBorder: s.Hex("#d4d4d8"), darkText: s.Hex("#18181b"), darkMuted: s.Hex("#52525b"),
	},
	backgroundSepia: {
		lightBackground: s.Hex("#faf7ef"), lightSurface: s.Hex("#f1ebdf"), lightBorder: s.Hex("#e3dac8"), lightText: s.Hex("#3f341f"), lightMuted: s.Hex("#7a6a4f"),
		darkBackground: s.Hex("#2b261f"), darkSurface: s.Hex("#3a332a"), darkBorder: s.Hex("#514737"), darkText: s.Hex("#f5eddc"), darkMuted: s.Hex("#c9b99a"),
	},
}

func backgroundPreview(key string) s.Color {
	switch normalizeBackground(key) {
	case backgroundCharcoal:
		return s.Hex("#27272a")
	case backgroundBlack:
		return s.Hex("#000000")
	case backgroundLight:
		return s.Hex("#ffffff")
	case backgroundSepia:
		return s.Hex("#faf7ef")
	default:
		return s.Hex("#18181b")
	}
}

func accentPreview(key string) s.Color {
	if pair, ok := accentPalettes[normalizeAccent(key)]; ok {
		return pair.light
	}
	return accentPalettes[accentPurple].light
}

// buildThemes creates the light and dark theme pair for the saved appearance.
// Each background preset defines both variants so follow-system still works.
func buildThemes(prefs workspace.Preferences) (*ui.Theme, *ui.Theme) {
	palette := backgroundPalettes[normalizeBackground(prefs.Background)]
	light := ui.LightTheme()
	light.Background = palette.lightBackground
	light.Surface = palette.lightSurface
	light.SurfaceHover = palette.lightSurface
	light.SurfacePressed = palette.lightBorder
	light.Border = palette.lightBorder
	light.Text = palette.lightText
	light.TextMuted = palette.lightMuted

	dark := ui.DarkTheme()
	dark.Background = palette.darkBackground
	dark.Surface = palette.darkSurface
	dark.SurfaceHover = palette.darkSurface
	dark.SurfacePressed = palette.darkBorder
	dark.Border = palette.darkBorder
	dark.Text = palette.darkText
	dark.TextMuted = palette.darkMuted

	accents := accentColors(normalizeAccent(prefs.Accent))
	light = light.WithAccent(accents.light)
	dark = dark.WithAccent(accents.dark)

	scale := float32(clampFontScale(prefs.FontScale))
	light.FontSize = 13 * scale
	dark.FontSize = 13 * scale
	if normalizeDensity(prefs.Density) == densityCompact {
		light.Spacing = 3
		dark.Spacing = 3
	}
	return light, dark
}

var (
	fontScaleSignal = ui.NewSignal(defaultFontScale)
	densitySignal   = ui.NewSignal(densityStandard)
)

func setFontScale(value float64) {
	scale := clampFontScale(value)
	if fontScaleSignal.Peek() != scale {
		fontScaleSignal.Set(scale)
	}
}

func setDensity(value string) {
	density := normalizeDensity(value)
	if densitySignal.Peek() != density {
		densitySignal.Set(density)
	}
}

func fontSize(base float32) s.Attr {
	return s.Dynamic(func() s.Attr {
		return s.FontSize(base * float32(fontScaleSignal.Get()))
	})
}

func editorFontSize() float32 {
	return 13 * float32(fontScaleSignal.Peek())
}

func densityScale() float32 {
	if densitySignal.Peek() == densityCompact {
		return 0.88
	}
	return 1
}

func densityHeight(base float32) s.Attr {
	return s.Dynamic(func() s.Attr {
		return s.Height(base * densityScale())
	})
}

func densityPadding(top, right, bottom, left float32) s.Attr {
	return s.Dynamic(func() s.Attr {
		k := densityScale()
		return s.Padding(top*k, right*k, bottom*k, left*k)
	})
}
