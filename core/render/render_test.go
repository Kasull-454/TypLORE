package render

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kasull-454/typlore/core/wiki"
)

func TestShiftLines(t *testing.T) {
	got := shiftLines("error: unknown variable\n  ┌─ <stdin>:5:3\n", 2)
	if want := "error: unknown variable\n  ┌─ riga 3:3\n"; got != want {
		t.Errorf("shiftLines = %q, want %q", got, want)
	}
}

func TestNoTypst(t *testing.T) {
	r := New(t.TempDir())
	r.Typst = "typst-che-non-esiste"
	if _, err := r.Render(context.Background(), "ciao", nil); !errors.Is(err, ErrNoTypst) {
		t.Errorf("err = %v, want ErrNoTypst", err)
	}
}

// TestRender compiles a page for real, where typst is installed.
func TestRender(t *testing.T) {
	root := t.TempDir()
	if _, err := wiki.Open(root); err != nil {
		t.Fatal(err)
	}
	r := New(root)
	r.Cache = filepath.Join(root, ".cache")
	if !r.Available() {
		t.Skip("typst non installato")
	}
	src := wiki.ImportLine + "\n#prop(stato: \"bozza\")\n= Titolo\n- [[Anna]] #tag(\"idea\") $x^2$\n"
	svg, err := r.Render(context.Background(), src, map[string]string{"title": "Prova"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(svg), "<svg") {
		t.Fatalf("not an SVG: %.200s", svg)
	}
	if out := os.Getenv("SNAP_OUT"); out != "" {
		os.WriteFile(filepath.Join(out, "typlore-page.svg"), svg, 0o644)
	}
	_, err = r.Render(context.Background(), wiki.ImportLine+"\n#nonesiste\n", nil)
	var te *Error
	if !errors.As(err, &te) || !strings.Contains(te.Message, "riga 2") {
		t.Errorf("err = %v, want a typst error at riga 2", err)
	}
}

func TestLinks(t *testing.T) {
	svg := `<svg viewBox="0 0 400 100" xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">
<g transform="translate(10 20)"><g transform="matrix(1 0 0 1 5 5)">
<a transform="translate(2 3)" href="typlore:Anna" xlink:href="typlore:Anna"><rect width="30" height="12" fill="transparent"/></a>
</g></g>
<use xlink:href="#glyph"/>
<a href="https://typst.app"><rect x="1" y="2" width="3" height="4"/></a>
<g transform="translate(0 50)"><image transform="translate(4 0)" xlink:href="data:image/png;base64,aGVsbG8=" width="20" height="10"/></g>
</svg>`
	links, pics, vw, vh := Scan([]byte(svg))
	if len(pics) != 1 || string(pics[0].Data) != "hello" || pics[0].X != 4 || pics[0].Y != 50 || pics[0].W != 20 {
		t.Errorf("pictures = %+v", pics)
	}
	if vw != 400 || vh != 100 {
		t.Errorf("viewBox %v×%v", vw, vh)
	}
	want := []Link{{"typlore:Anna", 17, 28, 30, 12}, {"https://typst.app", 1, 2, 3, 4}}
	if len(links) != len(want) {
		t.Fatalf("links = %+v", links)
	}
	for i := range want {
		if links[i] != want[i] {
			t.Errorf("link %d = %+v, want %+v", i, links[i], want[i])
		}
	}
}

// TestLinksOfTypst finds the preamble's links and anchors in what typst makes.
func TestLinksOfTypst(t *testing.T) {
	root := t.TempDir()
	if _, err := wiki.Open(root); err != nil {
		t.Fatal(err)
	}
	r := New(root)
	r.Cache = filepath.Join(root, ".cache")
	if !r.Available() {
		t.Skip("typst non installato")
	}
	svg, err := r.Render(context.Background(), wiki.ImportLine+"\n= Uno\n[[Anna]] [[> Due]] [[Anna > Infanzia]] #link(<due>)[giù]\n== Due <due>\n", nil)
	if err != nil {
		t.Fatal(err)
	}
	links, _, _ := Links(svg)
	got := map[string]bool{}
	for _, l := range links {
		got[l.Href] = true
		if l.W <= 0 || l.H <= 0 || l.Y < 0 {
			t.Errorf("box of %q: %+v", l.Href, l)
		}
	}
	for _, h := range []string{"typlore:Anna", "typlore:#Due", "typlore:Anna#Infanzia", "typlore:#due", Anchor + "Uno", Anchor + "Due", Anchor + "due"} {
		if !got[h] {
			t.Errorf("no link %q in %v", h, got)
		}
	}
}
