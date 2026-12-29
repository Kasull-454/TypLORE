package importer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/Kasull-454/typlore/core/render"
	"github.com/Kasull-454/typlore/core/wiki"
)

func TestGraph(t *testing.T) {
	src := t.TempDir()
	os.MkdirAll(filepath.Join(src, "pages"), 0o755)
	os.MkdirAll(filepath.Join(src, "journals"), 0o755)
	os.MkdirAll(filepath.Join(src, "assets"), 0o755)
	os.WriteFile(filepath.Join(src, "pages", "Mondo___Città.md"), []byte("- vedi [[Anna]] ![](../assets/mappa.png)\n"), 0o644)
	os.WriteFile(filepath.Join(src, "pages", "Anna.md"), []byte("- {{embed [[Mondo/Città]]}}\n"), 0o644)
	os.WriteFile(filepath.Join(src, "journals", "2024_04_26.md"), []byte("- TODO scrivere\n"), 0o644)
	os.WriteFile(filepath.Join(src, "assets", "mappa.png"), []byte("png"), 0o644)
	os.MkdirAll(filepath.Join(src, "logseq"), 0o755)
	os.WriteFile(filepath.Join(src, "logseq", "config.edn"), []byte("{:favorites [\"anna\" \"Nessuna\"]\n :hidden []}"), 0o644)
	os.WriteFile(filepath.Join(src, "pages", "luca.md"), []byte("- uno\n"), 0o644)
	os.WriteFile(filepath.Join(src, "pages", "Luca.md"), []byte("- due\n"), 0o644)

	w, err := wiki.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(w.Root, "pages", "Anna.typ"), []byte(wiki.ImportLine+"\nmia\n"), 0o644)
	w.Rescan()
	rep, err := Graph(src, w, Options{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Favorites) != 1 || rep.Favorites[0] != "anna" {
		t.Errorf("favorites %q", rep.Favorites)
	}
	if len(rep.Renamed) != 1 || w.Page("Luca (2)") == nil {
		t.Errorf("renamed %q", rep.Renamed)
	}
	if rep.Pages != 3 || rep.Journals != 1 || rep.Assets != 1 || len(rep.Skipped) != 1 || rep.Skipped[0] != "Anna" {
		t.Errorf("report %+v", rep)
	}
	if p := w.Page("Mondo/Città"); p == nil || len(p.Links) != 1 {
		t.Errorf("Mondo/Città: %+v", p)
	}
	if b, _ := os.ReadFile(filepath.Join(w.Root, "pages", "Anna.typ")); !strings.Contains(string(b), "mia") {
		t.Error("the wiki's own Anna was overwritten")
	}
	if _, err := os.Stat(filepath.Join(w.Root, "assets", "mappa.png")); err != nil {
		t.Error("asset not copied")
	}
}

// TestRealGraph imports the graph at $TYPLORE_GRAPH in a new wiki and
// lays every page out with typst, counting what fails by kind: it prints
// no page's text.
func TestRealGraph(t *testing.T) {
	src := os.Getenv("TYPLORE_GRAPH")
	if src == "" {
		t.Skip("TYPLORE_GRAPH non dato")
	}
	root := os.Getenv("TYPLORE_GRAPH_OUT")
	if root == "" {
		root = t.TempDir()
	}
	w, err := wiki.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	if d := os.Getenv("TYPLORE_GRAPH_ASSETS"); d != "" {
		dirs = append(dirs, d)
	}
	rep, err := Graph(src, w, Options{AssetDirs: dirs}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("pagine %d, journal %d, assets %d, saltate %d, rinominate %d, fallite %d", rep.Pages, rep.Journals, rep.Assets, len(rep.Skipped), len(rep.Renamed), len(rep.Failed))
	for k, n := range rep.Warnings {
		t.Logf("  %3d pagine: %s", n, k)
	}
	r := render.New(root)
	r.Cache = filepath.Join(root, ".cache")
	if !r.Available() {
		t.Skip("typst non installato")
	}
	kinds := map[string]int{}
	var bad []string
	lineRe := regexp.MustCompile(`riga \d+:\d+`)
	for _, p := range w.Pages() {
		src, _ := p.Source()
		_, err := r.Render(context.Background(), src, nil)
		var te *render.Error
		if errors.As(err, &te) {
			first := strings.SplitN(te.Message, "\n", 2)[0]
			kinds[lineRe.ReplaceAllString(first, "")]++
			bad = append(bad, filepath.Base(p.Path))
		} else if err != nil {
			kinds[err.Error()]++
		}
	}
	type kv struct {
		k string
		n int
	}
	var list []kv
	for k, n := range kinds {
		list = append(list, kv{k, n})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].n > list[j].n })
	t.Logf("impaginate %d pagine, con errori %d", len(w.Pages()), len(bad))
	for _, e := range list {
		t.Logf("  %3d × %s", e.n, e.k)
	}
	if out := os.Getenv("TYPLORE_GRAPH_BAD"); out != "" {
		os.WriteFile(out, []byte(strings.Join(bad, "\n")), 0o644)
	}
}
