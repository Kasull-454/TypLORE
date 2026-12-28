package wiki

import (
	"os"
	"path/filepath"
	"reflect"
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
