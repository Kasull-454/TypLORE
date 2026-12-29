package wiki

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	src := `#import "/typlore.typ": *
#prop(stato: "bozza", personaggi: ("Anna", "Luca"), atto: 2)

= Scena 1
- [[Anna]] incontra [[Luca|il fratello]] #tag("idea")
  - di nuovo [[anna]] e #tag( "trama" )
// [[Commento]] #tag("no")
/* [[Blocco]] */
` + "`[[Raw]]`" + `
- vedi https://typst.app e [[Mondo/Città]]
`
	links, tags, props := Parse(src)
	if want := []string{"Anna", "Luca", "Mondo/Città"}; !reflect.DeepEqual(links, want) {
		t.Errorf("links = %q, want %q", links, want)
	}
	if want := []string{"idea", "trama"}; !reflect.DeepEqual(tags, want) {
		t.Errorf("tags = %q, want %q", tags, want)
	}
	want := map[string]string{"stato": "bozza", "personaggi": "Anna, Luca", "atto": "2"}
	if !reflect.DeepEqual(props, want) {
		t.Errorf("props = %q, want %q", props, want)
	}
}

func TestFileNames(t *testing.T) {
	for _, name := range []string{"Anna", "Mondo/Città", "Che cosa? Sì: \"no\""} {
		f := FileOfName(name)
		if got := NameOfFile(f); got != name {
			t.Errorf("NameOfFile(FileOfName(%q)) = %q (file %q)", name, got, f)
		}
	}
	if got := FileOfName("Mondo/Città"); got != "Mondo___Città" {
		t.Errorf("FileOfName = %q", got)
	}
}

func TestWiki(t *testing.T) {
	root := t.TempDir()
	w, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, PreambleName)); err != nil {
		t.Fatal("preamble not written:", err)
	}
	day := time.Date(2026, 12, 27, 0, 0, 0, 0, time.Local)
	j, err := w.Journal(day)
	if err != nil {
		t.Fatal(err)
	}
	if j.Name != "27 dic 2026" || filepath.Base(j.Path) != "2026_12_27.typ" {
		t.Errorf("journal %q at %q", j.Name, j.Path)
	}
	if err := w.Save(j, ImportLine+"\n- scritto [[Anna]] #tag(\"idea\")\n"); err != nil {
		t.Fatal(err)
	}
	a, err := w.Ensure("anna")
	if err != nil {
		t.Fatal(err)
	}
	if back := w.Backlinks(a.Name); len(back) != 1 || back[0] != j {
		t.Errorf("backlinks of anna = %v", back)
	}
	if back := w.Backlinks("idea"); len(back) != 1 {
		t.Errorf("backlinks of tag idea = %v", back)
	}

	w2, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if ps := w2.Pages(); len(ps) != 2 || !ps[0].Journal {
		t.Errorf("pages after reopening = %v", ps)
	}
}

func TestDeleteAndAssets(t *testing.T) {
	root := t.TempDir()
	w, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	p, _ := w.Ensure("Bozza")
	var trashed string
	if err := w.Delete(p, func(path string) error { trashed = path; return os.Remove(path) }); err != nil {
		t.Fatal(err)
	}
	if trashed != p.Path || w.Page("Bozza") != nil {
		t.Errorf("trashed %q, page still there: %v", trashed, w.Page("Bozza") != nil)
	}
	q, _ := w.Ensure("Altra")
	if err := w.Delete(q, nil); err != nil { // no system trash: the wiki's
		t.Fatal(err)
	}
	if m, _ := filepath.Glob(filepath.Join(root, TrashDir, "Altra.*.typ")); len(m) != 1 {
		t.Errorf("not in the wiki's trash: %v", m)
	}

	src := filepath.Join(t.TempDir(), "la foto.png")
	os.WriteFile(src, []byte("uno"), 0o644)
	a, err := w.AddAsset(src)
	if err != nil || a != "/assets/la_foto.png" {
		t.Fatalf("AddAsset = %q, %v", a, err)
	}
	if again, _ := w.AddAsset(src); again != a {
		t.Errorf("the same file again = %q", again)
	}
	os.WriteFile(src, []byte("due"), 0o644)
	if other, _ := w.AddAsset(src); other != "/assets/la_foto-2.png" {
		t.Errorf("another file of that name = %q", other)
	}
	links, _, _ := Parse(`[[Anna > Infanzia]] [[> Qui]] [[Luca|lui]]`)
	if !reflect.DeepEqual(links, []string{"Anna", "Luca"}) {
		t.Errorf("links = %q", links)
	}
}

func TestPreambleUpgrade(t *testing.T) {
	root := t.TempDir()
	pre := filepath.Join(root, PreambleName)
	if oldPreambles[sha(Preamble)] {
		t.Fatal("this version's preamble is among the old ones")
	}
	// a preamble the user wrote stays
	os.WriteFile(pre, []byte("// mio"), 0o644)
	if _, err := Open(root); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(pre); string(b) != "// mio" {
		t.Errorf("the user's preamble was replaced")
	}
}

func TestRename(t *testing.T) {
	w, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	anna, _ := w.Ensure("Anna")
	w.Save(anna, ImportLine+"\nIo sono [[anna]].\n")
	luca, _ := w.Ensure("Luca")
	w.Save(luca, ImportLine+"\n[[Anna]], [[Anna|lei]], [[Anna > Infanzia]], #embed(\"Anna\"), #tag(\"anna\"), [[Annalisa]]\n")
	changed, err := w.Rename(anna, "Anna Rossi")
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 3 {
		t.Errorf("changed %q", changed)
	}
	src, _ := w.Page("Luca").Source()
	want := `[[Anna Rossi]], [[Anna Rossi|lei]], [[Anna Rossi > Infanzia]], #embed("Anna Rossi"), #tag("Anna Rossi"), [[Annalisa]]`
	if !strings.Contains(src, want) {
		t.Errorf("Luca:\n%s", src)
	}
	if w.Page("Anna") != nil || w.Page("Anna Rossi") == nil {
		t.Error("not renamed in the index")
	}
	if back := w.Backlinks("Anna Rossi"); len(back) != 1 {
		t.Errorf("backlinks %v", back)
	}
	if _, err := w.Rename(w.Page("Luca"), "anna rossi"); err == nil {
		t.Error("renamed over another page")
	}
}
