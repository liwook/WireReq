package appui

import (
	"fmt"
	"github.com/liwook/WireReq/locales"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	methodBadgeBase = s.Of(
		s.Width(56), s.Height(22), s.Radius(radiusSm), s.Align(s.Center), s.Justify(s.Center),
		s.NoShrink(true),
	)
	methodBadgeText = s.Of(fontSize(11), s.FontWeight(s.Semibold), s.SingleLine(true))
	statusBadgeBase = s.Of(
		s.Height(20), s.Padding(0, 6), s.Radius(4), s.Align(s.Center), s.Justify(s.Center),
		s.NoShrink(true),
	)
	statusBadgeText = s.Of(fontSize(11), s.FontWeight(s.Semibold), s.SingleLine(true))
	tagBase         = s.Of(
		s.Height(20), s.Padding(0, 7), s.Radius(4), s.Align(s.Center), s.Justify(s.Center),
		s.NoShrink(true),
	)
	tagText = s.Of(fontSize(11), s.FontWeight(s.Semibold), s.SingleLine(true))
)

func methodColor(method string) s.Color {
	switch strings.ToUpper(method) {
	case "GET":
		return s.LightDark(s.Hex("#16a34a"), s.Hex("#4ade80"))
	case "POST":
		return s.LightDark(s.Hex("#d97706"), s.Hex("#fbbf24"))
	case "PUT":
		return s.LightDark(s.Hex("#2563eb"), s.Hex("#60a5fa"))
	case "PATCH":
		return s.LightDark(s.Hex("#c026d3"), s.Hex("#e879f9"))
	case "DELETE":
		return s.LightDark(s.Hex("#dc2626"), s.Hex("#f87171"))
	case "WS":
		return s.LightDark(s.Hex("#0d9488"), s.Hex("#2dd4bf"))
	case "GQL":
		return s.LightDark(s.Hex("#7c3aed"), s.Hex("#a78bfa"))
	case "GRPC":
		return s.LightDark(s.Hex("#4f46e5"), s.Hex("#818cf8"))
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

// neutralBadge keeps history and WebSocket rows neutral: method color is
// reserved for the collection tree and the Method selector.
func neutralBadge(text func() string) ui.Element {
	badge := ui.Box().Style(methodBadgeBase)
	badge.Style(s.Background(s.Palette.Surface), s.TextColor(s.Palette.TextMuted))
	badge.Children(func() {
		ui.Text(text).Style(methodBadgeText).Style(s.TextColor(s.Palette.TextMuted))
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

func statusReason(code int) string {
	switch code {
	case 200:
		return "OK"
	case 201:
		return "Created"
	case 202:
		return "Accepted"
	case 204:
		return "No Content"
	case 301:
		return "Moved Permanently"
	case 302:
		return "Found"
	case 304:
		return "Not Modified"
	case 400:
		return "Bad Request"
	case 401:
		return "Unauthorized"
	case 403:
		return "Forbidden"
	case 404:
		return "Not Found"
	case 405:
		return "Method Not Allowed"
	case 408:
		return "Request Timeout"
	case 409:
		return "Conflict"
	case 422:
		return "Unprocessable Entity"
	case 429:
		return "Too Many Requests"
	case 500:
		return "Internal Server Error"
	case 502:
		return "Bad Gateway"
	case 503:
		return "Service Unavailable"
	case 504:
		return "Gateway Timeout"
	default:
		return ""
	}
}

func statusLabel(code int) string {
	if reason := statusReason(code); reason != "" {
		return fmt.Sprintf("%d %s", code, reason)
	}
	return fmt.Sprintf("%d", code)
}

func statusBadge(code int) ui.Element {
	c := statusColor(code)
	return ui.Box().Style(statusBadgeBase).
		Style(s.Background(c.Alpha(0.13)), s.TextColor(c)).
		Children(func() {
			ui.Text(fmt.Sprintf("%d", code)).Style(statusBadgeText).Style(s.TextColor(c))
		})
}

// variantDisplayName is the one label used for a saved variant in the card
// and its accessible name. A variant name already carries the status code
// (for example "200 OK"), so rendering statusLabel as well duplicates it.
func variantDisplayName(v *responseVariant) string {
	if v == nil {
		return ""
	}
	if v.name != "" {
		return v.name
	}
	return statusLabel(v.status)
}

// variantNameNote is the extra name shown beside the status line. When the
// name is just the status label, the status line already says it.
func variantNameNote(v *responseVariant) string {
	name := variantDisplayName(v)
	status := statusLabel(v.status)
	if name == status {
		return ""
	}
	if rest := strings.TrimPrefix(name, status); rest != name {
		return strings.TrimSpace(rest)
	}
	return name
}

// responseMetaText joins response metadata rows, adding the content type only
// when the response declares one. An absent type never surfaces as locales.Msg0328().
func responseMetaText(contentType string, parts ...string) string {
	if strings.TrimSpace(contentType) != "" {
		parts = append(parts, contentTypeLabel(contentType))
	}
	return strings.Join(parts, " · ")
}

func tag(text string, color s.Color) ui.Element {
	return tagValue(text, color)
}

func tagValue[V ui.StringValue](value V, color s.Color) ui.Element {
	return ui.Box().Style(tagBase).
		Style(s.Background(color.Alpha(0.12)), s.TextColor(color)).
		Children(func() {
			ui.Text(value).Style(tagText).Style(s.TextColor(color))
		})
}

func formatDuration(ms int) string {
	if ms < 1000 {
		return fmt.Sprintf("%d ms", ms)
	}
	return fmt.Sprintf("%.2f s", float64(ms)/1000)
}

func formatBytes(n int) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	}
}

func contentTypeLabel(contentType string) string {
	ct := strings.ToLower(contentType)
	switch {
	case strings.Contains(ct, "json"):
		return "JSON"
	case strings.Contains(ct, "xml"):
		return "XML"
	case strings.Contains(ct, "html"):
		return "HTML"
	case strings.Contains(ct, "text"):
		return "TEXT"
	case strings.Contains(ct, "image"):
		return "IMAGE"
	}
	if contentType != "" {
		return contentType
	}
	return locales.Msg0328()
}

func emptyState[T ui.StringValue, U ui.StringValue](glyph string, title T, body U) {
	ui.Column().Style(emptyBoxStyle).Children(func() {
		ui.Box().Style(emptyGlyphBoxStyle).Children(func() {
			ui.Text(glyph).Style(emptyGlyphStyle)
		})
		ui.Text(title).Style(emptyTitleStyle)
		ui.Text(body).Style(emptyTextStyle)
	})
}

func inlineDivider() ui.Element {
	return ui.Box().Style(s.Width(1), s.Height(14), s.Background(s.Palette.Border))
}
