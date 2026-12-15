package appui

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"mime"
	"strings"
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

func variantBodyPreview(v *responseVariant) string {
	if v.binary {
		return "二进制响应"
	}
	return bodyPreview(v.body)
}

func redirectInfoLines(v *responseVariant) []string {
	if v == nil || (v.finalURL == "" && len(v.redirects) == 0) {
		return nil
	}
	lines := make([]string, 0, len(v.redirects)+1)
	if v.finalURL != "" {
		lines = append(lines, "最终 URL: "+v.finalURL)
	}
	for i, target := range v.redirects {
		lines = append(lines, fmt.Sprintf("重定向 %d: %s", i+1, target))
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
