package excel

import (
	"bytes"
	"encoding/xml"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Direct child slices retain original namespace prefixes and opaque XML verbatim.
// Skip walks over large sheetData blocks without constructing a worksheet DOM.
type xmlPart struct {
	xml.StartElement
	raw     []byte
	leading []byte // preserve comments and whitespace even when replacing the element
}

func parts(raw []byte) (head, tail string, children []xmlPart) {
	d := xml.NewDecoder(bytes.NewReader(raw))
	opened := false
	var previous int64
	for {
		start := d.InputOffset()
		tok, err := d.Token()
		if err != nil {
			break
		}
		switch el := tok.(type) {
		case xml.StartElement:
			if !opened {
				opened = true
				previous = d.InputOffset()
				head = string(raw[:d.InputOffset()])
				// Generated SpreadsheetML children use the default namespace even when a producer prefixes its root.
				if (el.Name.Space == smlNS || el.Name.Space == packageRels || el.Name.Space == "http://schemas.openxmlformats.org/package/2006/content-types") && !slices.ContainsFunc(el.Attr, func(a xml.Attr) bool { return a.Name.Local == "xmlns" && a.Name.Space == "" }) {
					at := len(head) - 1
					if strings.HasSuffix(head, "/>") {
						at--
					}
					head = head[:at] + ` xmlns="` + el.Name.Space + `"` + head[at:]
				}
				continue
			}
			if d.Skip() != nil {
				return
			}
			children = append(children, xmlPart{el, raw[start:d.InputOffset()], raw[previous:start]})
			previous = d.InputOffset()
		case xml.EndElement:
			if start == d.InputOffset() {
				head = strings.TrimSuffix(head, "/>") + ">"
				tag := head[strings.LastIndex(head, "<")+1:]
				tag = tag[:strings.IndexAny(tag, " \t\r\n>")]
				tail = "</" + tag + ">"
			} else {
				tail = string(raw[previous:])
			}
			return
		}
	}
	return
}

func attr(el xml.StartElement, name string) string {
	for _, a := range el.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

func atoi(s string) int { i, _ := strconv.Atoi(s); return i }

func esc(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// Replace managed children in schema order and retain every other element.
func patchChildren(raw []byte, order string, replacements map[string]string) []byte {
	head, tail, kids := parts(raw)
	names := strings.Fields(order)
	var b strings.Builder
	b.WriteString(head)
	next := 0
	emit := func(end int) {
		for ; next < end; next++ {
			b.WriteString(replacements[names[next]])
		}
	}
	for _, k := range kids {
		pos := len(names)
		for i, n := range names {
			if n == k.Name.Local {
				pos = i
				break
			}
		}
		emit(pos)
		b.Write(k.leading)
		if _, ok := replacements[k.Name.Local]; !ok {
			b.Write(k.raw)
		} else if next == pos {
			emit(pos + 1)
		}
	}
	emit(len(names))
	b.WriteString(tail)
	return []byte(b.String())
}

func parseXML(raw []byte) error {
	d := xml.NewDecoder(bytes.NewReader(raw))
	for {
		_, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// Rebuild only the opening tag, keeping the original qualified attribute names.
func rootTag(raw []byte, overrides map[string]string) string {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var b strings.Builder
	qname := func(n xml.Name) string {
		if n.Space != "" {
			return n.Space + ":" + n.Local
		}
		return n.Local
	}
	for {
		tok, err := dec.RawToken()
		if err != nil {
			return ""
		}
		el, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		todo := maps.Clone(overrides)
		b.WriteString("<" + qname(el.Name))
		for _, a := range el.Attr {
			key := qname(a.Name)
			v := a.Value
			if override, ok := overrides[key]; ok {
				delete(todo, key)
				v = override
				if v == "" {
					continue
				}
			}
			b.WriteString(" " + key + `="` + esc(v) + `"`)
		}
		for _, key := range slices.Sorted(maps.Keys(todo)) {
			if v := todo[key]; v != "" {
				b.WriteString(" " + key + `="` + esc(v) + `"`)
			}
		}
		b.WriteByte('>')
		return b.String()
	}
}
