package excel

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/lgqfhwy/my_office/internal/core/ooxml"
)

const officeRels = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
const packageRels = "http://schemas.openxmlformats.org/package/2006/relationships"
const spreadsheetType = "application/vnd.openxmlformats-officedocument.spreadsheetml."
const bookRelsPart = "xl/_rels/workbook.xml.rels"

func readOr(pkg *ooxml.Package, path, fallback string) []byte {
	if b, e := pkg.ReadPart(path); e == nil {
		return b
	}
	return []byte(fallback)
}

func bookSheets(pkg *ooxml.Package) []xmlPart {
	raw, _ := pkg.ReadPart("xl/workbook.xml")
	_, _, groups := parts(raw)
	for _, g := range groups {
		if g.Name.Local == "sheets" {
			_, _, ss := parts(g.raw)
			return ss
		}
	}
	return nil
}

func (wb *Workbook) prepareSheetParts(pkg *ooxml.Package) {
	used := map[string]bool{}
	ids := map[int]bool{}
	rels := map[string]bool{}
	raw, _ := pkg.ReadPart(bookRelsPart)
	_, _, existing := parts(raw)
	for _, k := range existing {
		rels[attr(k.StartElement, "Id")] = true
	}
	for _, sheet := range bookSheets(pkg) {
		ids[atoi(attr(sheet.StartElement, "sheetId"))] = true
	}
	for _, s := range wb.Sheets {
		used[s.Part] = true
		ids[s.sheetID] = true
		rels[s.relID] = true
	}
	for _, s := range wb.Sheets {
		if s.Part == "" {
			for i := 1; ; i++ {
				name := "xl/worksheets/sheet" + strconv.Itoa(i) + ".xml"
				if !used[name] && !pkg.HasPart(name) {
					s.Part = name
					used[name] = true
					break
				}
			}
		}
		if s.relID == "" {
			s.relID = freeID(rels)
		}
		if s.sheetID == 0 {
			for i := 1; ; i++ {
				if !ids[i] {
					s.sheetID = i
					ids[i] = true
					break
				}
			}
		}
	}
}

func freeID(used map[string]bool) string {
	for i := 1; ; i++ {
		s := "rId" + strconv.Itoa(i)
		if !used[s] {
			used[s] = true
			return s
		}
	}
}

func (wb *Workbook) writeBookParts(pkg *ooxml.Package) {
	book := readOr(pkg, "xl/workbook.xml", `<workbook xmlns="`+smlNS+`"></workbook>`)
	original := bookSheets(pkg)
	byID := make(map[string]*Sheet)
	for _, s := range wb.Sheets {
		byID[s.relID] = s
	}
	rel := readOr(pkg, bookRelsPart, `<Relationships xmlns="`+packageRels+`"></Relationships>`)
	head, tail, kids := parts(rel)
	worksheetIDs := map[string]bool{}
	for _, k := range kids {
		if attr(k.StartElement, "Type") == officeRels+"/worksheet" {
			worksheetIDs[attr(k.StartElement, "Id")] = true
		}
	}
	var sh strings.Builder
	sh.WriteString(`<sheets xmlns:r="` + officeRels + `">`)
	live := map[string]bool{}
	writeSheet := func(s *Sheet, state string) {
		fmt.Fprintf(&sh, `<sheet name="%s" sheetId="%d" r:id="%s"`, esc(s.Name), s.sheetID, esc(s.relID))
		if state != "" {
			fmt.Fprintf(&sh, ` state="%s"`, esc(state))
		}
		sh.WriteString("/>")
		live[s.Part] = true
	}
	// Chart sheets and other unedited sheet types retain their entry and relationship.
	for _, item := range original {
		id := attr(item.StartElement, "id")
		if s := byID[id]; s != nil {
			writeSheet(s, attr(item.StartElement, "state"))
		} else if !worksheetIDs[id] {
			sh.Write(item.raw)
		}
	}
	for _, s := range wb.Sheets {
		if !live[s.Part] {
			writeSheet(s, "")
		}
	}
	sh.WriteString("</sheets>")
	pkg.SetPart("xl/workbook.xml", patchChildren(book, "fileVersion fileSharing workbookPr workbookProtection bookViews sheets", map[string]string{"sheets": sh.String()}))
	var b strings.Builder
	b.WriteString(head)
	used := map[string]bool{}
	for _, k := range kids {
		typ := attr(k.StartElement, "Type")
		if typ == officeRels+"/worksheet" || typ == officeRels+"/calcChain" {
			continue
		}
		if typ == officeRels+"/styles" || typ == officeRels+"/sharedStrings" {
			continue
		}
		used[attr(k.StartElement, "Id")] = true
		b.Write(k.raw)
	}
	relationship := func(id, typ, target string) {
		fmt.Fprintf(&b, `<Relationship Id="%s" Type="%s/%s" Target="%s"/>`, esc(id), officeRels, typ, esc(target))
	}
	for _, s := range wb.Sheets {
		used[s.relID] = true
		relationship(s.relID, "worksheet", strings.TrimPrefix(s.Part, "xl/"))
	}
	relationship(freeID(used), "styles", "styles.xml")
	relationship(freeID(used), "sharedStrings", "sharedStrings.xml")
	b.WriteString(tail)
	pkg.SetPart(bookRelsPart, []byte(b.String()))
	ct := readOr(pkg, "[Content_Types].xml", `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"></Types>`)
	head, tail, kids = parts(ct)
	b.Reset()
	b.WriteString(head)
	present := map[string]bool{}
	for _, k := range kids {
		part := strings.TrimPrefix(attr(k.StartElement, "PartName"), "/")
		typ := attr(k.StartElement, "ContentType")
		if typ == spreadsheetType+"worksheet+xml" && !live[part] || typ == spreadsheetType+"calcChain+xml" {
			pkg.DeletePart(part)
			continue
		}
		b.Write(k.raw)
		present[part] = true
		if k.Name.Local == "Default" {
			present["ext:"+attr(k.StartElement, "Extension")] = true
		}
	}
	for _, d := range [][2]string{{"xml", "application/xml"}, {"rels", "application/vnd.openxmlformats-package.relationships+xml"}} {
		if !present["ext:"+d[0]] {
			fmt.Fprintf(&b, `<Default Extension="%s" ContentType="%s"/>`, d[0], d[1])
		}
	}
	override := func(path, typ string) {
		if !present[path] {
			fmt.Fprintf(&b, `<Override PartName="/%s" ContentType="%s%s+xml"/>`, esc(path), spreadsheetType, typ)
		}
	}
	override("xl/workbook.xml", "sheet.main")
	override("xl/styles.xml", "styles")
	override("xl/sharedStrings.xml", "sharedStrings")
	for _, s := range wb.Sheets {
		override(s.Part, "worksheet")
	}
	b.WriteString(tail)
	pkg.SetPart("[Content_Types].xml", []byte(b.String()))
}
