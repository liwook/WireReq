package appui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/liwook/WireReq/internal/i18n"
	"github.com/liwook/WireReq/internal/workspace"
)

func TestNormalizePreferencesExtended(t *testing.T) {
	prefs := workspace.Preferences{
		Language:      "fr-FR",
		Theme:         "neon",
		Accent:        "chartreuse",
		Background:    "unknown",
		FontScale:     9,
		OnWindowClose: "unknown",
		Density:       "unknown",
		PanelWidths:   workspace.PanelWidths{Sidebar: 10, RequestHeight: 9999},
	}
	got := normalizePreferences(prefs, i18n.Chinese, "neon")
	if got.Language != "zh-CN" || got.Theme != themeSystem || got.Accent != accentPurple ||
		got.Background != backgroundStandard || got.FontScale != defaultFontScale ||
		got.OnWindowClose != closeExit || got.Density != densityStandard ||
		got.PanelWidths.Sidebar != 220 || got.PanelWidths.RequestHeight != 520 {
		t.Errorf("normalized = %+v", got)
	}
	if got.RequestTimeoutMs == nil || *got.RequestTimeoutMs != defaultRequestTimeoutMs {
		t.Errorf("timeout = %v", got.RequestTimeoutMs)
	}
	if got.FollowRedirects == nil || !*got.FollowRedirects {
		t.Errorf("defaults = %+v", got)
	}
}

func TestBuildThemesAppliesAppearance(t *testing.T) {
	prefs := workspace.Preferences{
		Accent:     accentBlue,
		Background: backgroundBlack,
		FontScale:  1.2,
		Density:    densityCompact,
	}
	prefs.RequestTimeoutMs = int64Pointer(defaultRequestTimeoutMs)
	prefs.FollowRedirects = boolPointer(true)

	light, dark := buildThemes(prefs)
	if light.FontSize != 15.6 || dark.FontSize != 15.6 {
		t.Errorf("font sizes = %v / %v", light.FontSize, dark.FontSize)
	}
	if light.Spacing != 3 || dark.Spacing != 3 {
		t.Errorf("spacing = %v / %v", light.Spacing, dark.Spacing)
	}
	if light.Accent != s.Hex("#2563eb") {
		t.Errorf("light accent = %v", light.Accent)
	}
	if dark.Background != s.Hex("#000000") {
		t.Errorf("dark background = %v", dark.Background)
	}
}
func TestFontScaleClampAndEditorSize(t *testing.T) {
	old := fontScaleSignal.Peek()
	t.Cleanup(func() { fontScaleSignal.Set(old) })

	setFontScale(9)
	if fontScaleSignal.Peek() != defaultFontScale {
		t.Errorf("high scale = %v", fontScaleSignal.Peek())
	}
	setFontScale(1.2)
	if editorFontSize() != 15.6 {
		t.Errorf("editor size = %v", editorFontSize())
	}
	setFontScale(0.1)
	if fontScaleSignal.Peek() != defaultFontScale {
		t.Errorf("low scale = %v", fontScaleSignal.Peek())
	}
}

func TestDensityNormalize(t *testing.T) {
	if normalizeDensity("compact") != densityCompact {
		t.Fatal("compact not normalized")
	}
	if normalizeDensity("other") != densityStandard {
		t.Fatal("invalid density should fall back to standard")
	}
}
