// Source offsets keep namespace declarations, comments and extension XML intact.
package word

import (
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	wNS   = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"
	relNS = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	wpNS  = "http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"
	aNS   = "http://schemas.openxmlformats.org/drawingml/2006/main"
	picNS = "http://schemas.openxmlformats.org/drawingml/2006/picture"
)

type element struct {
	xml.StartElement
	raw                     string
	start, open, close, end int
	text                    string
	kids                    []*element
}

func readXML(raw string) (*element, error) {
	dec := xml.NewDecoder(strings.NewReader(raw))
	var root *element
	var stack []*element
	for {
		pos := int(dec.InputOffset())
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch v := tok.(type) {
		case xml.StartElement:
			n := &element{StartElement: v.Copy(), raw: raw, start: pos, open: int(dec.InputOffset())}
			if len(stack) > 0 {
				p := stack[len(stack)-1]
				p.kids = append(p.kids, n)
			} else if root != nil {
				return nil, fmt.Errorf("multiple XML roots")
			} else {
				root = n
			}
			stack = append(stack, n)
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text += string(v)
			} else if strings.TrimSpace(string(v)) != "" {
				return nil, fmt.Errorf("text outside XML root")
			}
		case xml.EndElement:
			n := stack[len(stack)-1]
			n.close = pos
			n.end = int(dec.InputOffset())
			stack = stack[:len(stack)-1]
		}
	}
	if root == nil {
		return nil, fmt.Errorf("missing XML root")
	}
	return root, nil
}

func (n *element) attr(key string) string {
	if n != nil {
		for _, a := range n.Attr {
			if a.Name.Local == key {
				return a.Value
			}
		}
	}
	return ""
}

func (n *element) child(name string) *element {
	if n != nil {
		for _, c := range n.kids {
			if c.Name.Local == name && c.Name.Space == n.Name.Space {
				return c
			}
		}
	}
	return nil
}

func (n *element) find(space, local string) *element {
	if n != nil {
		if n.Name.Space == space && n.Name.Local == local {
			return n
		}
		for _, c := range n.kids {
			if v := c.find(space, local); v != nil {
				return v
			}
		}
	}
	return nil
}

func (n *element) xml() string {
	if n == nil {
		return ""
	}
	return n.raw[n.start:n.end]
}

func (n *element) tag() string {
	s := n.raw[n.start+1 : n.open]
	return s[:strings.IndexAny(s, " />\t\r\n")]
}

func (n *element) rewrite(edits map[*element]string, tail string) string {
	if n.end == n.open {
		if tail == "" {
			return n.xml()
		}
		return n.raw[n.start:n.open-2] + ">" + tail + "</" + n.tag() + ">"
	}
	var b strings.Builder
	pos := n.start
	for _, c := range n.kids {
		if v, ok := edits[c]; ok {
			b.WriteString(n.raw[pos:c.start])
			b.WriteString(v)
			pos = c.end
		}
	}
	b.WriteString(n.raw[pos:n.close])
	b.WriteString(tail)
	b.WriteString(n.raw[n.close:n.end])
	return b.String()
}

func escape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func number(s string) int          { i, _ := strconv.Atoi(s); return i }
func prop(name, val string) string { return "<w:" + name + " w:val=\"" + escape(val) + "\"/>" }
