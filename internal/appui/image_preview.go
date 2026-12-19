package appui

import (
	"errors"
	"fmt"
	"github.com/liwook/WireReq/internal/i18n"
	"mime"
	"strings"

	"github.com/egoist/mygo/ui"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
)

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
		v.imageErr = errors.New(i18n.S("图片响应为空"))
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
		v.imageErr = fmt.Errorf(i18n.S("图片解码失败：%w"), err)
		return nil, v.imageErr
	}
	v.imageSource = src
	return src, nil
}
