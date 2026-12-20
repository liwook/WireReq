package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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
