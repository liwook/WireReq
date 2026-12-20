package appui

import "testing"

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
