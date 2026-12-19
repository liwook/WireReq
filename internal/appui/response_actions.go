package appui

import (
	"encoding/base64"
	"fmt"
	"github.com/liwook/WireReq/internal/i18n"
	"mime"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (a *App) copyResponseBody(v *responseVariant) {
	if v == nil {
		return
	}
	clipboard := ui.Current().Clipboard()
	if v.binary {
		clipboard.SetText(base64.StdEncoding.EncodeToString([]byte(v.body)))
		a.notice.Set(i18n.S("已复制二进制响应的 Base64 文本"))
		return
	}
	clipboard.SetText(v.body)
	a.notice.Set(i18n.S("已复制响应正文"))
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
				a.notice.Set(i18n.S("保存响应失败：") + err.Error())
			case path != "":
				a.notice.Set(i18n.S("响应已保存到 ") + path)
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
