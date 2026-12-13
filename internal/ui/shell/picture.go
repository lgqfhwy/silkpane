package shell

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/engine/textdoc"
)

var pictureExtensions = []string{"jpg", "jpeg", "jpe", "jfif", "png", "bmp", "webp", "gif", "svg"}

func pictureExt(path string) string {
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
}

func isPicturePath(path string) bool {
	ext := pictureExt(path)
	// Keep known, unsupported binary formats out of editable text buffers.
	switch ext {
	case "tif", "tiff", "heic", "heif", "avif", "apng", "ico", "jxl", "dng", "psd", "svgz", "icns", "cr2", "cr3", "nef", "arw", "orf", "raf", "rw2":
		return true
	}
	return slices.Contains(pictureExtensions, ext)
}

// Recognize common bitmaps even if a download has lost its extension.
// Only check the header of a file we would otherwise open as editable text.
func pictureHeader(data []byte) bool {
	if len(data) < 12 {
		return false
	}
	return string(data[:8]) == "\x89PNG\r\n\x1a\n" || string(data[:3]) == "\xff\xd8\xff" ||
		string(data[:6]) == "GIF87a" || string(data[:6]) == "GIF89a" ||
		string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" ||
		string(data[:2]) == "BM" && string(data[6:10]) == "\x00\x00\x00\x00" ||
		string(data[:4]) == "II*\x00" || string(data[:4]) == "MM\x00*" ||
		string(data[4:8]) == "ftyp" && slices.Contains([]string{"avif", "avis", "heic", "heix", "mif1"}, string(data[8:12]))
}

// MyGo decodes the full bitmap even for a thumbnail. Bound that allocation
// before decoding, and serialize it across tabs and Markdown images.
const (
	maxPictureBytes  = 32 << 20
	maxSVGBytes      = 1 << 20
	maxPicturePixels = 25_000_000
	maxPictureSide   = 8192
)

var pictureSlot = make(chan struct{}, 1)

type pictureRequest struct {
	path      string
	thumbnail int     // Maximum side for a Markdown thumbnail, zero for the viewer.
	root      string  // Markdown paths must stay inside this root, including through symlinks.
	source    *string // SVG snapshot from the editor, including unsaved changes.
}

func (r pictureRequest) read(limit int64) ([]byte, error) {
	if r.source != nil {
		if int64(len(*r.source)) > limit {
			return nil, fmt.Errorf("SVG preview limit is 1 MiB")
		}
		return []byte(*r.source), nil
	}
	stat, open := os.Stat, os.Open
	if r.root != "" {
		root, err := os.OpenRoot(r.root)
		if err != nil {
			return nil, err
		}
		defer root.Close()
		stat, open = root.Stat, root.Open
	}
	info, err := stat(r.path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("Expected an image file")
	}
	if info.Size() > limit {
		return nil, fmt.Errorf("Image exceeds the %d MiB limit", limit>>20)
	}
	f, err := open(r.path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data := make([]byte, info.Size())
	if _, err = io.ReadFull(f, data); err != nil {
		return nil, err
	}
	return data, nil
}

func (r pictureRequest) decode(ctx context.Context) (ui.ImageSource, error) {
	select {
	case pictureSlot <- struct{}{}:
		defer func() { <-pictureSlot }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ext := pictureExt(r.path)
	if isPicturePath(r.path) && !slices.Contains(pictureExtensions, ext) {
		return nil, fmt.Errorf("Preview unavailable for .%s images", ext)
	}
	limit := int64(maxPictureBytes)
	if ext == "svg" {
		limit = maxSVGBytes
	}
	data, err := r.read(limit)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if ext == "svg" {
		svg, err := ui.ParseSVG(data)
		if err != nil {
			return nil, fmt.Errorf("Cannot display this SVG: %w", err)
		}
		w, h := svg.Size()
		if !(w > 0 && h > 0 && w <= 32768 && h <= 32768) {
			return nil, fmt.Errorf("Invalid SVG dimensions")
		}
		if unsupported := svg.Unsupported(); len(unsupported) > 0 {
			return nil, fmt.Errorf("Unsupported SVG feature: %.80s", unsupported[0])
		}
		return svg, nil
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("Cannot read this image: %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxPictureSide || cfg.Height > maxPictureSide || cfg.Width > maxPicturePixels/cfg.Height {
		return nil, fmt.Errorf("Image too large (%d × %d). Maximum 25 MP and 8192 pixels per side.", cfg.Width, cfg.Height)
	}
	var img *ui.Bitmap
	if r.thumbnail > 0 {
		img, err = ui.DecodeBitmapScaled(data, r.thumbnail)
	} else {
		img, err = ui.DecodeBitmap(data)
	}
	if err != nil {
		return nil, fmt.Errorf("Cannot display this image: %w", err)
	}
	return img, nil
}

// An SVG stays in a single tab. Retain its editor, undo stack and dirty
// state when displaying the current source as an image.
func (d *TabDoc) toggleSVG() error {
	if d.picture != nil {
		if d.Editor == nil {
			raw, err := (pictureRequest{path: d.Path}).read(textdoc.LargeFileThreshold)
			if err != nil {
				return err
			}
			if pictureHeader(raw) {
				return fmt.Errorf("This file contains a binary image")
			}
			text, encoding := textdoc.DetectAndDecode(raw)
			d.Encoding = encoding
			d.Editor = newTextEditor(d.Path, text)
			d.configureCode()
		}
		d.picture.release()
		d.picture = nil
		d.Kind, d.focusEditor = KindCode, true
	} else {
		d.Dirty = d.Editor.Buffer.Modified()
		d.Kind, d.picture = KindImage, &pictureView{fit: true}
	}
	return nil
}
