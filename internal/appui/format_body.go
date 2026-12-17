package appui

import (
	"html"
	"regexp"
	"strings"
)

// formatBodyByKind prettifies a text body. "text" returns it unchanged; the
// caller still gets syntax highlighting from the editor's language.
func formatBodyByKind(body, kind string) (string, bool) {
	switch kind {
	case "json":
		return formatJSONBody(body)
	case "html":
		return formatHTMLBody(body)
	case "text":
		return body, true
	default:
		return "", false
	}
}

var (
	voidTags = map[string]bool{
		"area": true, "base": true, "br": true, "col": true, "embed": true,
		"hr": true, "img": true, "input": true, "link": true, "meta": true,
		"param": true, "source": true, "track": true, "wbr": true,
	}
	tagToken = regexp.MustCompile(`(<\s*/?\s*[a-zA-Z][^>]*>|<\?[^>]*\?>|<!DOCTYPE[^>]*>)`)
)

// formatHTMLBody does a lightweight tag-based indent. It is deliberately
// forgiving: a malformed fragment is returned unchanged rather than mangled.
func formatHTMLBody(body string) (string, bool) {
	trimmed := strings.TrimSpace(body)
	if trimmed == "" {
		return "", false
	}
	// Verify it is XML-ish before indenting; HTML containing unescaped
	// entities may fail, so fall back to a token pass without strict checks.
	tokens := tagToken.FindAllString(trimmed, -1)
	if len(tokens) == 0 {
		return "", false
	}
	var out strings.Builder
	depth := 0
	last := 0
	for _, tok := range tokens {
		idx := strings.Index(trimmed[last:], tok)
		if idx < 0 {
			return "", false
		}
		idx += last
		text := strings.TrimSpace(trimmed[last:idx])
		if text != "" {
			writeIndent(&out, depth)
			out.WriteString(html.EscapeString(unescapeForDisplay(text)))
			out.WriteByte('\n')
		}
		name, closing, special := htmlTokenInfo(tok)
		if special {
			writeIndent(&out, depth)
			out.WriteString(tok)
			out.WriteByte('\n')
		} else if closing {
			if depth > 0 {
				depth--
			}
			writeIndent(&out, depth)
			out.WriteString(tok)
			out.WriteByte('\n')
		} else {
			writeIndent(&out, depth)
			out.WriteString(tok)
			out.WriteByte('\n')
			if !voidTags[name] && !strings.HasSuffix(tok, "/>") {
				depth++
			}
		}
		last = idx + len(tok)
	}
	tail := strings.TrimSpace(trimmed[last:])
	if tail != "" {
		writeIndent(&out, depth)
		out.WriteString(html.EscapeString(unescapeForDisplay(tail)))
		out.WriteByte('\n')
	}
	return strings.TrimRight(out.String(), "\n"), true
}

func htmlTokenInfo(tok string) (name string, closing, special bool) {
	if strings.HasPrefix(tok, "<!") || strings.HasPrefix(tok, "<?") {
		return "", false, true
	}
	s := strings.TrimSpace(tok)
	closing = strings.HasPrefix(s, "</")
	s = strings.TrimPrefix(strings.TrimPrefix(s, "</"), "<")
	s = strings.TrimSuffix(strings.TrimSpace(s), ">")
	if i := strings.IndexAny(s, " \t\r\n/>"); i >= 0 {
		s = s[:i]
	}
	return strings.ToLower(s), closing, false
}

func writeIndent(b *strings.Builder, depth int) {
	if depth > 16 {
		depth = 16
	}
	for i := 0; i < depth; i++ {
		b.WriteString("  ")
	}
}

// unescapeForDisplay decodes entities so re-escaping produces one canonical
// form, keeping the text readable instead of doubling &amp;.
func unescapeForDisplay(s string) string {
	return html.UnescapeString(s)
}
