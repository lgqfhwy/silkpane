package shell

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui/command"
	"github.com/egoist/mygo/ui/editor"
	"github.com/lgqfhwy/silkpane/internal/core/highlight"
)

const (
	plainText      = "Plain Text"
	autoDetect     = "Auto Detect"
	changeLanguage = "Change Language Mode…"
)

// MyGo detects file names, compound extensions and script interpreters.
// JSON Lines uses the same tokenizer as JSON, without parsing the document.
func codeLanguage(filename, text string) *editor.Language {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".jsonl", ".ndjson":
		return editor.LanguageNamed("JSON")
	}
	return editor.LanguageForText(filename, text)
}

// Keep the buffer, selection and undo history when switching language.
func (d *TabDoc) setLanguage(lang *editor.Language) {
	d.CodeLang = plainText
	if lang != nil {
		d.CodeLang = lang.Name
	}
	d.headings = nil
	if d.Editor != nil {
		d.Editor.Buffer.SetLanguage(lang)
		d.Editor.NoIndentGuides = lang == nil
	} else {
		d.largeSyntax = highlight.LangPlain
		if lang != nil && len(lang.Extensions) > 0 {
			d.largeSyntax = highlight.Detect(lang.Extensions[0])
		}
	}
}

func (d *TabDoc) detectLanguage() {
	// A shebang only needs a short prefix, even for a multi-megabyte first line.
	var prefix string
	if d.Editor != nil {
		b := d.Editor.Buffer
		prefix = b.Slice(0, min(512, b.Len()))
	} else if d.LargeText != nil {
		prefix = d.LargeText.PreviewLine(0, 512)
	}
	d.setLanguage(codeLanguage(d.filename(), prefix))
}

// Build search aliases only when the user opens the language picker.
func (a *App) chooseLanguage(d *TabDoc) {
	a.languageDoc = d
	languages := editor.Languages()
	a.languageItems = make([]command.Item, 1, len(languages)+2)
	a.languageItems[0] = command.Item{ID: autoDetect, Title: autoDetect, Detail: d.filename()}
	add := func(name, extensions string) {
		item := command.Item{ID: name, Title: name, Detail: extensions, Keywords: extensions}
		if d.CodeLang == name {
			item.Detail = "Current mode  ·  " + extensions
		}
		a.languageItems = append(a.languageItems, item)
	}
	add(plainText, ".txt .log")
	for _, lang := range languages {
		extensions := strings.Join(lang.Extensions, " ")
		if lang.Name == "JSON" {
			extensions += " .jsonl .ndjson"
		}
		add(lang.Name, extensions)
	}
	a.OpenPalette()
}
