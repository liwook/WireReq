package appui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/locales"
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

const (
	keyboardSVG      = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="5" width="20" height="14" rx="2"/><path d="M6 9h.01M10 9h.01M14 9h.01M18 9h.01M6 13h.01M10 13h.01M14 13h.01M18 13h.01M8 16h8"/></svg>`
	importSVG        = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3v12m0 0 4-4m-4 4-4-4"/><path d="M4 17v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2"/></svg>`
	infoSVG          = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/></svg>`
	appearanceSVG    = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"/></svg>`
	gearSVG          = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .34 1.88l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06A1.7 1.7 0 0 0 15 19.4a1.7 1.7 0 0 0-1 1.56V21a2 2 0 1 1-4 0v-.09A1.7 1.7 0 0 0 9 19.4a1.7 1.7 0 0 0-1.88.34l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.7 1.7 0 0 0 4.6 15a1.7 1.7 0 0 0-1.56-1H3a2 2 0 1 1 0-4h.09A1.7 1.7 0 0 0 4.6 9a1.7 1.7 0 0 0-.34-1.88l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.7 1.7 0 0 0 9 4.6a1.7 1.7 0 0 0 1-1.56V3a2 2 0 1 1 4 0v.09A1.7 1.7 0 0 0 15 4.6a1.7 1.7 0 0 0 1.88-.34l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.7 1.7 0 0 0 19.4 9v.07a1.7 1.7 0 0 0 1.56 1H21a2 2 0 1 1 0 4h-.09a1.7 1.7 0 0 0-1.51 1Z"/></svg>`
	closeSVG         = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 6l12 12M18 6L6 18"/></svg>`
	minimizeSVG      = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M5 12h14"/></svg>`
	maximizeSVG      = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><rect x="5" y="5" width="14" height="14" rx="1"/></svg>`
	restoreSVG       = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><rect x="8" y="5" width="11" height="11" rx="1"/><path d="M5 8v10a1 1 0 0 0 1 1h10"/></svg>`
	terminalSVG      = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="4" width="20" height="16" rx="2"/><path d="m6 9 3 3-3 3M12 15h6"/></svg>`
	copySVG          = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="12" height="12" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>`
	globeSVG         = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M2 12h20"/><path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z"/></svg>`
	bidirectionalSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m7 7-4 4 4 4M17 7l4 4-4 4M3 11h18"/></svg>`
	folderSVG        = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 20H4a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h5l2 2h9a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2z"/></svg>`
	graphqlSVG       = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3 19 7v10l-7 4-7-4V7l7-4z"/><circle cx="12" cy="3" r="1.2"/><circle cx="19" cy="7" r="1.2"/><circle cx="19" cy="17" r="1.2"/><circle cx="12" cy="21" r="1.2"/><circle cx="5" cy="17" r="1.2"/><circle cx="5" cy="7" r="1.2"/></svg>`
	grpcSVG          = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 9h16v10H4z"/><path d="m2 9 2-4h16l2 4"/><path d="M8 13h.01M12 13h.01M16 13h.01"/><path d="M8 16h8"/></svg>`
)

var (
	gearIcon              = ui.MustParseSVG([]byte(gearSVG))
	closeIcon             = ui.MustParseSVG([]byte(closeSVG))
	minimizeIcon          = ui.MustParseSVG([]byte(minimizeSVG))
	maximizeIcon          = ui.MustParseSVG([]byte(maximizeSVG))
	restoreIcon           = ui.MustParseSVG([]byte(restoreSVG))
	appearanceIcon        = ui.MustParseSVG([]byte(appearanceSVG))
	keyboardIcon          = ui.MustParseSVG([]byte(keyboardSVG))
	importIcon            = ui.MustParseSVG([]byte(importSVG))
	infoIcon              = ui.MustParseSVG([]byte(infoSVG))
	terminalIcon          = ui.MustParseSVG([]byte(terminalSVG))
	copyIcon              = ui.MustParseSVG([]byte(copySVG))
	globeMenuIcon         = mustMenuIcon(globeSVG)
	bidirectionalMenuIcon = mustMenuIcon(bidirectionalSVG)
	folderMenuIcon        = mustMenuIcon(folderSVG)
	graphqlMenuIcon       = mustMenuIcon(graphqlSVG)
	grpcMenuIcon          = mustMenuIcon(grpcSVG)
)

func mustMenuIcon(doc string) *mygo.MenuIcon {
	icon, err := mygo.NewMenuIconSVG(ui.MustParseSVG([]byte(doc)), true)
	if err != nil {
		panic(err)
	}
	return icon
}
