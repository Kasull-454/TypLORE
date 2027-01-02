package main

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/typlore/core/render"
	"github.com/Kasull-454/typlore/core/wiki"

	"github.com/Kasull-454/libchiyuki/kirigo"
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
	// an image of the wiki's assets: a dusk gradient
	img := image.NewRGBA(image.Rect(0, 0, 320, 80))
	for x := 0; x < 320; x++ {
		for y := 0; y < 80; y++ {
			img.Set(x, y, color.RGBA{uint8(240 - x/3), uint8(90 + y/4), uint8(150 - x/8), 255})
		}
	}
	os.MkdirAll(filepath.Join(root, "assets"), 0o755)
	if f, err := os.Create(filepath.Join(root, "assets", "tramonto.png")); err == nil {
		png.Encode(f, img)
		f.Close()
	}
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
- vai a [[> Scena 2]] o a [[Anna > Infanzia]], e su https://typst.app

= Scena 2
#image("/assets/tramonto.png", width: 60%)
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
	a.opts = loadPrefs(filepath.Join(root, "typlorerc")) // not the user's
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
	a.mu.Lock()
	var hrefs []string
	for _, l := range a.shown[p.Path].links {
		hrefs = append(hrefs, l.Href)
	}
	a.mu.Unlock()
	for _, h := range []string{"typlore:Anna", "typlore:#Scena 2", "typlore:Anna#Infanzia", "https://typst.app", render.Anchor + "Scena 2"} {
		if !slices.Contains(hrefs, h) {
			t.Errorf("no link %q among %q", h, hrefs)
		}
	}
	a.toggleFold(p, "Scena 1")
	snap("folded", 1100)
	a.toggleFold(p, "Scena 1")
	a.searchOpen, a.query = true, "pagina"
	a.sync()
	snap("search", 1100)
	a.searchOpen, a.query = false, ""
	a.openWith(w.Page("Anna"), ui.Ctrl) // a tab more
	a.tabs.Select(0)
	a.openWith(w.Page("Anna"), ui.Shift) // and Anna beside
	snap("tabs", 1300)
	a.open(p, true)
	a.follow(p, "typlore:#Scena 2", 0)
	if a.scrollTo != "Scena 2" {
		t.Errorf("scrollTo = %q", a.scrollTo)
	}
	snap("section", 1000)
	if a.scrollTo != "" {
		t.Errorf("the section was not shown: scrollTo = %q", a.scrollTo)
	}
	a.askRename(p)
	snap("rename", 1000)
	a.renaming = nil
	a.deleting = p
	snap("delete", 1000)
	a.trash = nil // no app loop here: the wiki's own trash
	a.deletePage(p)
	if w.Page("Scena") != nil {
		t.Error("Scena still in the wiki")
	}
	p = w.Page("Anna")
	a.open(p, true)
	a.useTool(tools[0][0]) // bold, with the editor opening
	snap("edit", 1000)
	a.leaveEditing()
	a.show("graph", a.graphPage())
	a.k.Sidebar.Collapsed = true
	snap("graph", 1000)
	a.k.Sidebar.Collapsed = false
	a.opts.journal = false
	a.opts.setKey("graph", "CmdOrCtrl+Shift+G")
	a.drawer()
	a.show("settings", settingsAsPage(a, "general"))
	snap("settings", 1000)
	// versions: a page saved twice, its history, a version put back
	a.keysOpen = false
	a.opts.git = true
	a.startHistory()
	a.hist.Flush()
	if _, err := a.hist.CommitAll("Inizio"); err != nil {
		t.Fatal(err)
	}
	luca := w.Page("Luca")
	a.open(luca, true)
	for _, text := range []string{"\n= Luca\n- vive a [[Città]]\n- ha una sorella, [[Anna]]\n", "\n= Luca\n- vive a Roma\n"} {
		a.toggleEditing()
		a.draft, a.dirty = wiki.ImportLine+text, true
		a.save()
		a.leaveEditing()
		a.hist.Flush()
	}
	a.openHistory(luca)
	snap("history", 1000)
	var hs *historyState
	if vs, _ := a.hist.Log(luca.Path); len(vs) != 3 {
		t.Fatalf("versions of Luca: %+v", vs)
	} else {
		hs = &historyState{page: luca, versions: vs}
		a.chooseVersion(hs, 1)
		a.restoreVersion(hs, vs[1])
	}
	if src, _ := luca.Source(); !strings.Contains(src, "sorella") {
		t.Errorf("not restored: %q", src)
	}

	// an import from a Logseq graph
	graph := t.TempDir()
	os.MkdirAll(filepath.Join(graph, "pages"), 0o755)
	os.WriteFile(filepath.Join(graph, "pages", "Mondo.md"), []byte("- ## Luoghi\n\t- **Roma**, dove vive [[Luca]] #luogo\n"), 0o644)
	a.imp.src = graph
	a.runImport()
	for i := 0; i < 100 && a.imp.running; i++ {
		time.Sleep(20 * time.Millisecond)
	}
	if a.imp.report == nil || a.imp.report.Pages != 1 || w.Page("Mondo") == nil {
		t.Errorf("import: %+v, %v", a.imp.report, a.imp.err)
	}
	a.show("settings", settingsAsPage(a, "general"))
	snap("import", 1000)
	a.keysOpen = true
	a.startCapture("toolbar")
	snap("keys", 1000)
	// the keys pressed in the dialog become the shortcut
	tt := ui.NewTester(a.k.View, 1000, 900)
	tt.Frame()
	tt.Key(ui.Ctrl|ui.Alt, ui.KeyT)
	tt.Frame()
	if got := a.opts.key("toolbar"); got != "CmdOrCtrl+Alt+T" || a.capturing != "" {
		t.Errorf("recorded %q, still capturing %q", got, a.capturing)
	}
}

// settingsAsPage is a section of the settings as a page of the main
// window, for the pictures: the window of their own is kiriGO's.
func settingsAsPage(a *app, key string) *kirigo.Page {
	for _, sec := range a.k.Settings.Sections {
		if sec.Key == key {
			return &kirigo.Page{Title: sec.Title, Content: sec.Content}
		}
	}
	return nil
}
