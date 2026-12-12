// Package textdoc implements high-performance TXT/LOG (mmap + SWAR), JSON/JSONL
// (tidwall/gjson + pretty + collapsible tree), and HTML5 (golang.org/x/net/html) engines.
package textdoc

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"

	"github.com/lgqfhwy/my_office/internal/platform/osutil"
)

// LargeFileThreshold defines when text and code switch to zero-copy mmap + SWAR virtual mode.
const LargeFileThreshold = 10 << 20 // 10 MiB

// DetectAndDecode detects UTF-8 BOM, UTF-8, UTF-16 LE/BE, or GB18030/GBK and decodes to UTF-8.
func DetectAndDecode(raw []byte) (text string, encoding string) {
	if len(raw) == 0 {
		return "", "UTF-8"
	}
	// UTF-8 BOM
	if bytes.HasPrefix(raw, []byte{0xEF, 0xBB, 0xBF}) {
		return string(raw[3:]), "UTF-8 BOM"
	}
	// UTF-16 LE BOM
	if bytes.HasPrefix(raw, []byte{0xFF, 0xFE}) {
		dec := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewDecoder()
		if b, err := io.ReadAll(transform.NewReader(bytes.NewReader(raw), dec)); err == nil {
			return string(b), "UTF-16 LE"
		}
	}
	// UTF-16 BE BOM
	if bytes.HasPrefix(raw, []byte{0xFE, 0xFF}) {
		dec := unicode.UTF16(unicode.BigEndian, unicode.UseBOM).NewDecoder()
		if b, err := io.ReadAll(transform.NewReader(bytes.NewReader(raw), dec)); err == nil {
			return string(b), "UTF-16 BE"
		}
	}
	if utf8.Valid(raw) {
		return string(raw), "UTF-8"
	}
	// Fallback to GB18030 (superset of GBK/GB2312) for legacy CJK text files.
	dec := simplifiedchinese.GB18030.NewDecoder()
	if b, err := io.ReadAll(transform.NewReader(bytes.NewReader(raw), dec)); err == nil {
		return string(b), "GB18030"
	}
	return string(raw), "Binary/Raw"
}

// Encode restores the source encoding after editing decoded text.
func Encode(data []byte, encoding string) ([]byte, error) {
	switch encoding {
	case "UTF-8":
		return data, nil
	case "UTF-8 BOM":
		return append([]byte{0xef, 0xbb, 0xbf}, data...), nil
	case "UTF-16 LE":
		return unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewEncoder().Bytes(data)
	case "UTF-16 BE":
		return unicode.UTF16(unicode.BigEndian, unicode.UseBOM).NewEncoder().Bytes(data)
	case "GB18030":
		return simplifiedchinese.GB18030.NewEncoder().Bytes(data)
	default:
		return nil, fmt.Errorf("unsupported source encoding %q", encoding)
	}
}

// LargeTextIndex provides O(1) random line access over multi-gigabyte TXT/LOG files
// using POSIX mmap and 64-bit SWAR parallel newline indexing.
type LargeTextIndex struct {
	mapped   *osutil.MappedFile
	offsets  []int64
	encoding string
	size     int64
}

// OpenLargeText maps path and builds its SWAR line offset table.
func OpenLargeText(path string) (*LargeTextIndex, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	mf, err := osutil.OpenMapped(path)
	if err != nil {
		return nil, err
	}
	data := mf.Bytes()
	offsets := osutil.IndexLines(data)
	enc := "UTF-8"
	sample := data
	if len(sample) > 8192 {
		sample = sample[:8192]
	}
	if !utf8.Valid(sample) {
		enc = "GB18030"
	}
	return &LargeTextIndex{
		mapped:   mf,
		offsets:  offsets,
		encoding: enc,
		size:     info.Size(),
	}, nil
}

// LineCount returns the total number of lines indexed.
func (l *LargeTextIndex) LineCount() int {
	if l == nil {
		return 0
	}
	return len(l.offsets)
}

// FileSize returns the file size in bytes.
func (l *LargeTextIndex) FileSize() int64 {
	if l == nil {
		return 0
	}
	return l.size
}

// Encoding returns the detected encoding label.
func (l *LargeTextIndex) Encoding() string {
	if l == nil {
		return "UTF-8"
	}
	return l.encoding
}

// Reader streams decoded text from the open mapping, including line endings.
// The reader is valid until the index is closed.
func (l *LargeTextIndex) Reader() io.Reader {
	r := bytes.NewReader(l.mapped.Bytes())
	if l.encoding == "GB18030" {
		return transform.NewReader(r, simplifiedchinese.GB18030.NewDecoder())
	}
	return r
}

// Line returns line idx as UTF-8 string without allocating the rest of the file.
func (l *LargeTextIndex) Line(idx int) string {
	return l.PreviewLine(idx, -1)
}

// PreviewLine bounds the bytes decoded for display, even for a single-line minified file.
func (l *LargeTextIndex) PreviewLine(idx, limit int) string {
	if l == nil || l.mapped == nil {
		return ""
	}
	raw := osutil.LineSlice(l.mapped.Bytes(), l.offsets, idx)
	suffix := ""
	if limit >= 0 && len(raw) > limit {
		if l.encoding == "UTF-8" {
			for limit > 0 && !utf8.RuneStart(raw[limit]) {
				limit--
			}
		}
		raw = raw[:limit]
		suffix = "…"
	}
	if l.encoding == "GB18030" && !utf8.Valid(raw) {
		s, _ := DetectAndDecode(raw)
		return s + suffix
	}
	return string(raw) + suffix
}

// Search scans for case-insensitive substring hits and returns up to maxHits 0-based line indices.
func (l *LargeTextIndex) Search(query string, maxHits int) []int {
	if l == nil || query == "" || maxHits <= 0 {
		return nil
	}
	q := strings.ToLower(query)
	var hits []int
	for i := 0; i < len(l.offsets) && len(hits) < maxHits; i++ {
		if strings.Contains(strings.ToLower(l.Line(i)), q) {
			hits = append(hits, i)
		}
	}
	return hits
}

// Close unmaps the underlying file.
func (l *LargeTextIndex) Close() error {
	if l == nil || l.mapped == nil {
		return nil
	}
	return l.mapped.Close()
}
