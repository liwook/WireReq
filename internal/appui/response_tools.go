package appui

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"mime"
	"regexp"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/i18n"
	"github.com/liwook/WireReq/locales"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
)

const binaryPreviewBytes = 256

func isBinaryResponse(contentType, body string) bool {
	mediaType := ""
	if parsed, _, err := mime.ParseMediaType(contentType); err == nil {
		mediaType = strings.ToLower(parsed)
	}
	switch {
	case strings.HasPrefix(mediaType, "text/"):
		return false
	case mediaType == "application/json" || strings.HasSuffix(mediaType, "+json"):
		return false
	case mediaType == "application/xml" || strings.HasSuffix(mediaType, "+xml"):
		return false
	case mediaType == "image/svg+xml":
		return false
	case mediaType == "application/javascript" || mediaType == "application/ecmascript" || mediaType == "application/x-javascript":
		return false
	case mediaType == "application/x-www-form-urlencoded" || mediaType == "application/graphql" || mediaType == "application/x-ndjson" || mediaType == "application/ndjson":
		return false
	case mediaType == "application/octet-stream":
		return true
	case strings.HasPrefix(mediaType, "image/") || strings.HasPrefix(mediaType, "audio/") || strings.HasPrefix(mediaType, "video/"):
		return true
	case strings.HasPrefix(mediaType, "font/"):
		return true
	case mediaType == "application/pdf" || mediaType == "application/zip" || mediaType == "application/gzip" || mediaType == "application/x-gzip" || mediaType == "application/x-tar" || mediaType == "application/wasm":
		return true
	}
	return looksBinary(body)
}

func looksBinary(body string) bool {
	if body == "" {
		return false
	}
	sample := body
	if len(sample) > 512 {
		sample = sample[:512]
	}
	control := 0
	for i := 0; i < len(sample); i++ {
		b := sample[i]
		if b == 0 {
			return true
		}
		if (b < 0x20 && b != '\t' && b != '\n' && b != '\r') || b == 0x7f {
			control++
		}
	}
	return control > 0 && control*10 > len(sample)
}

func hexPreview(body string) string {
	if body == "" {
		return ""
	}
	data := body
	if len(data) > binaryPreviewBytes {
		data = data[:binaryPreviewBytes]
	}
	preview := hex.Dump([]byte(data))
	if len(data) < len(body) {
		preview += "…\n"
	}
	return preview
}

func redirectInfoLines(v *responseVariant) []string {
	if v == nil || len(v.redirects) == 0 {
		return nil
	}
	lines := make([]string, 0, len(v.redirects))
	for i, target := range v.redirects {
		lines = append(lines, locales.Msg0234(i+1, target))
	}
	return lines
}

func formatJSONBody(body string) (string, bool) {
	if !json.Valid([]byte(body)) {
		return "", false
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, []byte(body), "", "  "); err != nil {
		return "", false
	}
	return buf.String(), true
}

func isJSONResponse(contentType, body string) bool {
	mediaType := ""
	if parsed, _, err := mime.ParseMediaType(contentType); err == nil {
		mediaType = strings.ToLower(parsed)
	}
	if strings.Contains(mediaType, "json") || strings.HasSuffix(mediaType, "+json") {
		return true
	}
	trimmed := strings.TrimSpace(body)
	if !strings.HasPrefix(trimmed, "{") && !strings.HasPrefix(trimmed, "[") {
		return false
	}
	return json.Valid([]byte(body))
}

func isImageResponse(contentType string) bool {
	mediaType := ""
	if parsed, _, err := mime.ParseMediaType(contentType); err == nil {
		mediaType = strings.ToLower(parsed)
	}
	return strings.HasPrefix(mediaType, "image/")
}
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

const imagePreviewMaxSide = 2048

func (v *responseVariant) imagePreview() (ui.ImageSource, error) {
	if v == nil {
		return nil, errors.New("empty response")
	}
	if v.imageTried {
		return v.imageSource, v.imageErr
	}
	v.imageTried = true
	if strings.TrimSpace(v.body) == "" {
		v.imageErr = errors.New(locales.Msg0150())
		return nil, v.imageErr
	}

	mediaType := ""
	if parsed, _, err := mime.ParseMediaType(v.contentType); err == nil {
		mediaType = strings.ToLower(parsed)
	}
	var (
		src ui.ImageSource
		err error
	)
	if mediaType == "image/svg+xml" {
		src, err = ui.DecodeImage([]byte(v.body))
	} else {
		src, err = ui.DecodeBitmapScaled([]byte(v.body), imagePreviewMaxSide)
	}
	if err != nil {
		v.imageErr = i18n.Wrap(err, locales.Msg0151(err.Error()))
		return nil, v.imageErr
	}
	v.imageSource = src
	return src, nil
}
func (a *App) copyResponseBody(v *responseVariant) {
	if v == nil {
		return
	}
	clipboard := ui.Current().Clipboard()
	if v.binary {
		clipboard.SetText(base64.StdEncoding.EncodeToString([]byte(v.body)))
		a.notice.Set(locales.Msg0230())
		return
	}
	clipboard.SetText(v.body)
	a.notice.Set(locales.Msg0231())
}

func (a *App) saveResponseBody(v *responseVariant) {
	if v == nil || a.saveFile == nil {
		return
	}
	c := ui.Current()
	name := suggestedResponseName(v)
	data := []byte(v.body)
	go func() {
		path, err := a.saveFile(name, data)
		c.Post(func() {
			switch {
			case err != nil:
				a.logger.Error("save response failed", "name", name, "err", err)
				a.notice.Set(locales.Msg0232() + err.Error())
			case path != "":
				a.notice.Set("响应已保存到 " + path)
			}
		})
	}()
}

func suggestedResponseName(v *responseVariant) string {
	extension := ".bin"
	if mediaType, _, err := mime.ParseMediaType(v.contentType); err == nil {
		mediaType = strings.ToLower(mediaType)
		switch {
		case mediaType == "application/json" || strings.HasSuffix(mediaType, "+json") ||
			mediaType == "application/x-ndjson" || mediaType == "application/ndjson":
			extension = ".json"
		case mediaType == "application/xml" || strings.HasSuffix(mediaType, "+xml"):
			extension = ".xml"
		case mediaType == "text/html":
			extension = ".html"
		case mediaType == "text/css":
			extension = ".css"
		case mediaType == "text/csv":
			extension = ".csv"
		case mediaType == "application/javascript" || mediaType == "application/ecmascript" || mediaType == "application/x-javascript":
			extension = ".js"
		case strings.HasPrefix(mediaType, "text/"):
			extension = ".txt"
		case mediaType == "image/png":
			extension = ".png"
		case mediaType == "image/jpeg":
			extension = ".jpg"
		case mediaType == "image/gif":
			extension = ".gif"
		case mediaType == "image/webp":
			extension = ".webp"
		case mediaType == "image/svg+xml":
			extension = ".svg"
		case mediaType == "application/pdf":
			extension = ".pdf"
		case mediaType == "application/zip":
			extension = ".zip"
		case mediaType == "application/gzip" || mediaType == "application/x-gzip":
			extension = ".gz"
		case mediaType == "application/wasm":
			extension = ".wasm"
		}
	}
	if extension == ".bin" && !v.binary {
		extension = ".txt"
	}
	return fmt.Sprintf("response-%d%s", v.status, extension)
}
