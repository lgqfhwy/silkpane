package ppt

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lgqfhwy/silkpane/internal/core/ooxml"
)

func TestEmbeddedVideoRelationships(t *testing.T) {
	pkg := ooxml.NewPackage()
	const name = "ppt/media/clip.mp4"
	pkg.SetPart(name, []byte("movie"))
	pkg.SetPart("ppt/media/poster.png", picture(t, "png"))
	const slide = "ppt/slides/slide1.xml"
	const shape = `<p:pic><p:nvPicPr><p:cNvPr id="2" name="Video"/><p:cNvPicPr/><p:nvPr>VIDEO</p:nvPr></p:nvPicPr><p:blipFill><a:blip r:embed="poster"/></p:blipFill><p:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="600000" cy="500000"/></a:xfrm></p:spPr></p:pic>`
	for _, test := range []struct {
		tag, typ, mode string
		playable       bool
	}{
		{`<a:videoFile r:link="clip"/>`, "video", "", true},
		{`<p:extLst><p:ext><p14:media r:embed="clip"/></p:ext></p:extLst>`, "media", "", true},
		{`<a:videoFile r:link="clip"/>`, "video", "External", false},
		{`<a:videoFile r:link="clip"/>`, "image", "", false},
		{`<a:videoFile r:link="missing"/>`, "video", "", false},
	} {
		pkg.SetPart(slide, []byte(`<p:sld xmlns:p="p" xmlns:a="a" xmlns:r="r" xmlns:p14="p14"><p:cSld><p:spTree>`+strings.Replace(shape, "VIDEO", test.tag, 1)+`</p:spTree></p:cSld></p:sld>`))
		pkg.SetPart(relPath(slide), []byte(`<Relationships><Relationship Id="poster" Type="r/image" Target="../media/poster.png"/><Relationship Id="clip" Type="r/`+test.typ+`" TargetMode="`+test.mode+`" Target="../media/clip.mp4"/></Relationships>`))
		raw, err := pkg.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		d, err := OpenPPTXBytes(raw)
		if err != nil || len(d.Slides[0].Shapes) != 1 {
			t.Fatal("missing poster", err)
		}
		sh := d.Slides[0].Shapes[0]
		if (sh.VideoPart == name) != test.playable || sh.ImagePart != "ppt/media/poster.png" {
			t.Fatal(test, sh.VideoPart)
		}
		if !test.playable {
			continue
		}
		if d.PasteShape(0, sh.Clone()).VideoPart != name {
			t.Fatal("lost in-deck clip")
		}
		if NewBlankDeck().PasteShape(0, sh.Clone()).VideoPart != "" {
			t.Fatal("reused clip in foreign deck")
		}
		saved := saveOpen(t, d)
		b, err := saved.Pkg.ReadPart(name)
		if err != nil || !bytes.Equal(b, []byte("movie")) || saved.Slides[0].Shapes[0].VideoPart != name {
			t.Fatal("lost video on save", err)
		}
		for _, p := range []*ooxml.Package{pkg, d.Pkg} {
			if _, err := p.ReadPartLimit(name, 4); err == nil {
				t.Fatal("accepted oversized part")
			}
			if _, err := p.ReadPartLimit(name, 5); err != nil {
				t.Fatal(err)
			}
		}
	}
}
