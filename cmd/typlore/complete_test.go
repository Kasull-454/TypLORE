package main

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/typlore/core/wiki"
)

func TestCompletion(t *testing.T) {
	text := "Vedi [[Ann e #tag(\"pers"
	cm := completionAt(text, len([]rune("Vedi [[Ann")))
	if cm.kind != "page" || cm.query != "Ann" || cm.start != 7 {
		t.Errorf("page: %+v", cm)
	}
	out, caret := complete(text, 10, cm, "Anna")
	if out != "Vedi [[Anna]] e #tag(\"pers" || caret != 13 {
		t.Errorf("complete = %q, %d", out, caret)
	}
	cm = completionAt(text, len([]rune(text)))
	if cm.kind != "tag" || cm.query != "pers" {
		t.Errorf("tag: %+v", cm)
	}
	if out, _ := complete(text, len([]rune(text)), cm, "personaggio"); out != "Vedi [[Ann e #tag(\"personaggio\")" {
		t.Errorf("tag complete = %q", out)
	}
	for _, s := range []string{"[[Anna]] ", "[[Anna|lei", "[[Anna > Sez", "riga\n[[x]]"} {
		if cm := completionAt(s, len([]rune(s))); cm.kind != "" {
			t.Errorf("%q wants %+v", s, cm)
		}
	}
	// an already closed link: the name replaced, the ]] kept
	if out, _ := complete("[[An]] dopo", 4, completionAt("[[An]] dopo", 4), "Anna"); out != "[[Anna]] dopo" {
		t.Errorf("closed = %q", out)
	}
	names := []string{"Città", "Luca", "Anna", "Annalisa", "La cittadella"}
	if got := suggest(names, "citta"); !reflect.DeepEqual(got, []string{"Città", "La cittadella"}) {
		t.Errorf("suggest = %q", got)
	}
	if got := suggest(names, "ann"); !reflect.DeepEqual(got, []string{"Anna", "Annalisa"}) {
		t.Errorf("suggest = %q", got)
	}
}

func TestCompletionInEditor(t *testing.T) {
	root := t.TempDir()
	w, err := wiki.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	w.Ensure("Anna")
	w.Ensure("Annalisa")
	p, _ := w.Ensure("Scena")
	a := newApp(w)
	a.opts = loadPrefs(filepath.Join(root, "typlorerc"))
	a.hist = nil
	a.open(p, true)
	a.toggleEditing()
	a.draft = wiki.ImportLine + "\n"
	n := len([]rune(a.draft))
	a.sel, a.setSel = [2]int{n, n}, true
	tt := ui.NewTester(a.k.View, 1000, 800)
	tt.Frame()
	tt.Type("Vedi [[Anna")
	tt.Frame()
	tt.Frame()
	if len(a.comp.list) != 2 || a.comp.list[0] != "Anna" {
		t.Fatalf("suggestions %q (draft %q, sel %v)", a.comp.list, a.draft, a.sel)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if want := wiki.ImportLine + "\nVedi [[Annalisa]]"; a.draft != want {
		t.Errorf("draft = %q, want %q", a.draft, want)
	}

	// Indietro and Avanti, and the favorites
	anna := w.Page("Anna")
	a.open(anna, true)
	a.show("all", a.allPages())
	a.goBack()
	if a.pg != anna || a.cur().here.page != "Anna" {
		t.Errorf("back: at %+v", a.cur().here)
	}
	a.goBack()
	if a.cur().here.page != "Scena" {
		t.Errorf("back again: at %+v", a.cur().here)
	}
	a.goForward()
	a.goForward()
	if a.cur().here.section != "all" {
		t.Errorf("forward: at %+v", a.cur().here)
	}
	a.toggleFavorite(anna)
	if !a.favs.has("Anna") || a.k.Drawer[len(a.k.Drawer)-1].Text == "" {
		t.Error("not a favorite")
	}
	b := newApp(w)
	if !b.favs.has("anna") {
		t.Error("favorites not kept")
	}
}
