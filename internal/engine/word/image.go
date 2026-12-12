package word

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"path"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
)

// ImageData retains the original encoded bytes for saving without recompression.
type ImageData struct {
	Part              string
	Bytes             []byte
	WidthPx, HeightPx int
	Ext               string
}

// NewImageAttachment decodes a PNG or JPEG and retains its encoded bytes.
func NewImageAttachment(filename string, data []byte) (*richtext.Attachment, error) {
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if format != "png" && format != "jpeg" {
		return nil, fmt.Errorf("unsupported image format %q", format)
	}
	data = bytes.Clone(data)
	bitmap, err := ui.DecodeBitmap(data)
	if err != nil {
		return nil, err
	}
	name := filepath.Base(filename)
	ext := format
	if format == "jpeg" && strings.EqualFold(path.Ext(name), ".jpg") {
		ext = "jpg"
	}
	w := min(float32(config.Width), 520)
	return &richtext.Attachment{Name: name, URL: "media/" + name, Image: bitmap, Width: w, Height: w * float32(config.Height) / float32(config.Width), Data: &ImageData{Bytes: data, WidthPx: config.Width, HeightPx: config.Height, Ext: ext}}, nil
}
