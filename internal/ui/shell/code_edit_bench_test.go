package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Use identical bytes across modes. Both edits keep the file modified so the
// cost of toggling the title's edit marker is separate from continuous typing.
func BenchmarkCodeEditFrame(b *testing.B) {
	const line = `{"id":1,"label":"Silkpane","active":true}`
	src := "[\n" + strings.Repeat(line+",\n", 9999) + line + "\n]"
	pos := strings.Index(src, "1")
	for _, ext := range []string{"json", "log", "txt", "go"} {
		b.Run(ext, func(b *testing.B) {
			path := filepath.Join(b.TempDir(), "file."+ext)
			if err := os.WriteFile(path, []byte(src), 0644); err != nil {
				b.Fatal(err)
			}
			app := NewApp()
			app.OpenPath(path)
			d := app.activeDoc()
			defer d.Close()
			tt := ui.NewTester(app.View, 1180, 780)
			tt.Frame()
			buf := d.Editor.Buffer
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				buf.Edit(editor.Edit{Start: pos, End: pos + 1, Text: []string{"2", "3"}[i%2]})
				tt.Frame()
			}
		})
	}
}
