package appui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	methodBadgeBase = s.Of(
		s.Width(54), s.Height(20), s.Radius(4), s.Align(s.Center), s.Justify(s.Center),
		s.NoShrink(true),
	)
	methodBadgeText = s.Of(s.FontSize(10.5), s.FontWeight(s.Semibold), s.SingleLine(true))
	statusBadgeBase = s.Of(
		s.Height(20), s.Padding(0, 6), s.Radius(4), s.Align(s.Center), s.Justify(s.Center),
		s.NoShrink(true),
	)
	statusBadgeText = s.Of(s.FontSize(11), s.FontWeight(s.Semibold), s.SingleLine(true))
)

func methodColor(method string) s.Color {
	switch strings.ToUpper(method) {
	case "GET":
		return s.Palette.Success
	case "POST":
		return s.Palette.Accent
	case "PUT":
		return s.Palette.Warning
	case "PATCH":
		return purple
	case "DELETE":
		return s.Palette.Danger
	case "WS":
		return purple
	case "HEAD", "OPTIONS":
		return cyan
	default:
		return s.Palette.TextMuted
	}
}

func methodBadge(method func() string) ui.Element {
	badge := ui.Box().Style(methodBadgeBase)
	badge.Style(s.Dynamic(func() s.Attr {
		c := methodColor(method())
		return s.Of(s.Background(c.Alpha(0.13)), s.TextColor(c))
	}))
	badge.Children(func() {
		ui.Text(func() string { return method() }).Style(methodBadgeText).Style(s.Dynamic(func() s.Attr {
			return s.TextColor(methodColor(method()))
		}))
	})
	return badge
}

func statusColor(code int) s.Color {
	switch {
	case code >= 200 && code < 300:
		return s.Palette.Success
	case code >= 300 && code < 400:
		return s.Palette.Accent
	case code >= 400 && code < 500:
		return s.Palette.Warning
	case code >= 500:
		return s.Palette.Danger
	default:
		return s.Palette.TextMuted
	}
}

func statusBadge(code int) ui.Element {
	c := statusColor(code)
	return ui.Box().Style(statusBadgeBase).
		Style(s.Background(c.Alpha(0.13)), s.TextColor(c)).
		Children(func() {
			ui.Text(fmt.Sprintf("%d", code)).Style(statusBadgeText).Style(s.TextColor(c))
		})
}

func emptyState(glyph, title, body string) {
	ui.Column().Style(emptyBoxStyle).Children(func() {
		ui.Box().Style(emptyGlyphBoxStyle).Children(func() {
			ui.Text(glyph).Style(emptyGlyphStyle)
		})
		ui.Text(title).Style(emptyTitleStyle)
		ui.Text(body).Style(emptyTextStyle)
	})
}
