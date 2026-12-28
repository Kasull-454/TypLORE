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
