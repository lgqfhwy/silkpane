// Package textdoc implements high-performance TXT/LOG (mmap + SWAR), JSON/JSONL
// (tidwall/gjson + pretty + collapsible tree), and HTML5 (golang.org/x/net/html) engines.
package textdoc

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	xunicode "golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"

	"github.com/lgqfhwy/silkpane/internal/platform/osutil"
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
		dec := xunicode.UTF16(xunicode.LittleEndian, xunicode.UseBOM).NewDecoder()
		if b, err := io.ReadAll(transform.NewReader(bytes.NewReader(raw), dec)); err == nil {
			return string(b), "UTF-16 LE"
		}
	}
	// UTF-16 BE BOM
	if bytes.HasPrefix(raw, []byte{0xFE, 0xFF}) {
		dec := xunicode.UTF16(xunicode.BigEndian, xunicode.UseBOM).NewDecoder()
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
		return xunicode.UTF16(xunicode.LittleEndian, xunicode.UseBOM).NewEncoder().Bytes(data)
	case "UTF-16 BE":
		return xunicode.UTF16(xunicode.BigEndian, xunicode.UseBOM).NewEncoder().Bytes(data)
	case "GB18030":
		return simplifiedchinese.GB18030.NewEncoder().Bytes(data)
	default:
		return nil, fmt.Errorf("unsupported source encoding %q", encoding)
	}
}

// LargeTextIndex provides O(1) random line access over multi-gigabyte TXT/LOG files
// using POSIX mmap and 64-bit SWAR parallel newline indexing.
type LargeTextIndex struct {
	searchMu sync.RWMutex // a search holds the mapping until its last byte is read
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
	return l.SearchContext(context.Background(), query, maxHits)
}

// SearchContext allows a superseded search to release its mapping promptly.
// Canceled queries return no partial results.
func (l *LargeTextIndex) SearchContext(ctx context.Context, query string, maxHits int) []int {
	if l == nil || query == "" || maxHits <= 0 {
		return nil
	}
	l.searchMu.RLock()
	defer l.searchMu.RUnlock()
	data := l.mapped.Bytes()
	if len(data) == 0 {
		return nil
	}
	matcher := lineMatcher{query: []byte(strings.ToLower(query))}
	var hits []int
	for i := 0; i < len(l.offsets) && len(hits) < maxHits; i++ {
		if i%128 == 0 && ctx.Err() != nil {
			return nil
		}
		raw := osutil.LineSlice(data, l.offsets, i)
		if matcher.contains(ctx, raw, l.encoding == "GB18030") {
			hits = append(hits, i)
		}
	}
	if ctx.Err() != nil {
		return nil
	}
	return hits
}

const searchChunk = 32 << 10

type lineMatcher struct {
	query, folded, decoded []byte
}

// Keep only the overlap needed to match across chunks, even on a single
// multi-megabyte line. Fold before measuring overlap (K becomes k).
func (m *lineMatcher) contains(ctx context.Context, raw []byte, legacy bool) bool {
	// Most records fit in one chunk and need no rune conversion or overlap.
	if len(raw) <= searchChunk {
		if cap(m.folded) < len(raw) {
			m.folded = make([]byte, len(raw))
		}
		folded := m.folded[:len(raw)]
		var high byte
		for i, c := range raw {
			high |= c
			if c-'A' < 26 {
				c += 'a' - 'A'
			}
			folded[i] = c
		}
		if high < utf8.RuneSelf {
			return bytes.Contains(folded, m.query)
		}
	}
	m.folded = m.folded[:0]
	var dec transform.Transformer
	if legacy && !utf8.Valid(raw) {
		dec = simplifiedchinese.GB18030.NewDecoder()
		if m.decoded == nil {
			m.decoded = make([]byte, searchChunk)
		}
	}
	for len(raw) > 0 {
		part := raw
		if dec != nil {
			n, used, err := dec.Transform(m.decoded, raw, true)
			if err != nil && err != transform.ErrShortDst {
				return false
			}
			part, raw = m.decoded[:n], raw[used:]
		} else {
			n := min(searchChunk, len(raw))
			// Do not split a UTF-8 rune. Bound the walk on malformed input.
			for n < len(raw) && n > searchChunk-utf8.UTFMax && !utf8.RuneStart(raw[n]) {
				n--
			}
			part, raw = raw[:n], raw[n:]
		}
		for i := 0; i < len(part); {
			c := part[i]
			if c >= utf8.RuneSelf {
				r, size := utf8.DecodeRune(part[i:])
				m.folded = utf8.AppendRune(m.folded, unicode.ToLower(r))
				i += size
				continue
			}
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			m.folded = append(m.folded, c)
			i++
		}
		if bytes.Contains(m.folded, m.query) {
			return true
		}
		if len(raw) > 0 {
			if ctx.Err() != nil {
				return false
			}
			keep := min(len(m.folded), len(m.query)-1)
			copy(m.folded, m.folded[len(m.folded)-keep:])
			m.folded = m.folded[:keep]
		}
	}
	return false
}

// Close waits for active searches before unmapping the underlying file.
func (l *LargeTextIndex) Close() error {
	if l == nil {
		return nil
	}
	l.searchMu.Lock()
	defer l.searchMu.Unlock()
	return l.mapped.Close()
}
