package main

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/typlore/core/render"
	"github.com/Kasull-454/typlore/core/wiki"
)

// TestTypstSVG checks that MyGO draws what typst makes: every SVG feature
// of a page with the preamble's pieces is one MyGO knows. SNAP_OUT gets
// the PNG.
func TestTypstSVG(t *testing.T) {
	root := t.TempDir()
	if _, err := wiki.Open(root); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(root, "pages", "Città.typ"), []byte(wiki.ImportLine+"\nUna pagina inclusa.\n"), 0o644)
	r := render.New(root)
	r.Cache = filepath.Join(root, ".cache")
	if !r.Available() {
		t.Skip("typst non installato")
	}
	src := wiki.ImportLine + `
#prop(stato: "bozza", personaggi: ("Anna", "Luca"))

= Scena 1
- [[Anna]] incontra [[Luca|il fratello]] #tag("idea")
  - *grassetto*, _corsivo_ e $sum_(i=1)^n x_i^2$
- #table(columns: 3, table.cell(colspan: 2)[Unita], [C], [1], [2], [3])
- #embed("Città")
`
	b, err := r.Render(context.Background(), src, map[string]string{"title": "27 dic 2026"})
	b = unclip(b)
	if err != nil {
		t.Fatal(err)
	}
	svg, err := ui.ParseSVG(b)
	if err != nil {
		t.Fatal(err)
	}
	if w, h := svg.Size(); w < 100 || h < 100 {
		t.Errorf("size %v×%v", w, h)
	}
	out := os.Getenv("SNAP_OUT")
	if out == "" {
		return
	}
	// the app itself, with the page open, as the window shows it
	w, err := wiki.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	p, _ := w.Ensure("Scena")
	if err := w.Save(p, src); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(root, "pages", "Anna.typ"), []byte(wiki.ImportLine+"\n- sorella di [[Luca]] #tag(\"personaggio\")\n"), 0o644)
	os.WriteFile(filepath.Join(root, "pages", "Luca.typ"), []byte(wiki.ImportLine+"\n- vive a [[Città]] #tag(\"personaggio\")\n"), 0o644)
	w.Rescan()
	p = w.Page("Scena")
	a := newApp(w)
	a.k.Menu = a.menu()
	a.r = r
	a.open(p, true)
	a.toolbar = true
	a.sync()
	snap := func(name string, width int) {
		tt := ui.NewTester(a.k.View, width, 900)
		tt.Frame()
		for i := 0; i < 100; i++ {
			a.mu.Lock()
			s := a.shown[a.pg.Path]
			busy := s != nil && s.busy
			a.mu.Unlock()
			if !busy {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		tt.Frame()
		tt.Frame()
		f, err := os.Create(filepath.Join(out, "typlore-"+name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		png.Encode(f, tt.Image())
		f.Close()
	}
	snap("app", 1000)
	a.useTool(tools[0][0]) // bold, with the editor opening
	snap("edit", 1000)
	a.leaveEditing()
	a.show("graph", a.graphPage())
	a.k.Sidebar.Collapsed = true
	snap("graph", 1000)
}
