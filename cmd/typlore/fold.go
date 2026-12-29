package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/typlore/core/render"
	"github.com/Kasull-454/typlore/core/wiki"
)

// heading is a Typst heading of a page's source: its line, level, text.
type heading struct {
	line, level int
	text        string
}

var headingLineRe = regexp.MustCompile(`^(=+)\s+(.*?)\s*(<[\w:.-]+>)?\s*$`)

// headings is src's headings, in its order: lines starting with "=", out
// of raw blocks and comments.
func headings(src string) []heading {
	var out []heading
	fence := false
	inComment := false
	for i, l := range strings.Split(src, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "```") {
			fence = !fence
			continue
		}
		if strings.Contains(l, "/*") {
			inComment = true
		}
		if inComment {
			if strings.Contains(l, "*/") {
				inComment = false
			}
			continue
		}
		if fence || !strings.HasPrefix(l, "=") {
			continue
		}
		if m := headingLineRe.FindStringSubmatch(l); m != nil {
			out = append(out, heading{i, len(m[1]), strings.TrimSpace(m[2])})
		}
	}
	return out
}

// foldSource is src as typst gets it: each heading with an anchor of its
// own ("§n", where its arrow goes), and the sections folded, the heading
// to the next one of its level or higher, commented out but for the
// heading, which says "…". The lines stay where they are, so that typst's
// errors still say the file's line.
func foldSource(src string, folded map[string]bool) string {
	hs := headings(src)
	if len(hs) == 0 {
		return src
	}
	lines := strings.Split(src, "\n")
	hidden := map[int]bool{} // the lines of folded sections
	for n, h := range hs {
		if hidden[h.line] {
			continue // inside a folded section: no arrow
		}
		l := lines[h.line]
		mark := ` #ancora("§` + strconv.Itoa(n) + `")`
		if folded[h.text] {
			mark += ` #text(fill: muted, weight: "regular")[ …]`
			end := len(lines)
			for _, k := range hs[n+1:] {
				if k.level <= h.level {
					end = k.line
					break
				}
			}
			for i := h.line + 1; i < end; i++ {
				lines[i] = "// " + lines[i]
				hidden[i] = true
			}
		}
		// before the label, which must end the heading
		if m := headingLineRe.FindStringSubmatchIndex(l); m != nil && m[6] >= 0 {
			l = l[:m[6]] + strings.TrimLeft(mark, " ") + " " + l[m[6]:]
		} else {
			l += mark
		}
		lines[h.line] = l
	}
	return strings.Join(lines, "\n")
}

// folds are the sections folded, by page path and heading text; kept in
// the wiki's .typlore/sezioni (path, tab, heading, a line each), not in
// the pages: folding is no change of a page, nor a version.
type folds struct {
	file string
	m    map[string]map[string]bool
}

func (f *folds) load(root string) {
	f.file, f.m = filepath.Join(root, ".typlore", "sezioni"), map[string]map[string]bool{}
	b, err := os.ReadFile(f.file)
	if err != nil {
		return
	}
	for _, l := range strings.Split(string(b), "\n") {
		if path, h, ok := strings.Cut(l, "\t"); ok {
			f.set(filepath.Join(root, path), h, true)
		}
	}
}

func (f *folds) of(path string) map[string]bool { return f.m[path] }

func (f *folds) set(path, h string, on bool) {
	if f.m[path] == nil {
		f.m[path] = map[string]bool{}
	}
	if on {
		f.m[path][h] = true
	} else {
		delete(f.m[path], h)
	}
}

func (f *folds) save() {
	if f.file == "" {
		return
	}
	root := filepath.Dir(filepath.Dir(f.file))
	var b strings.Builder
	for path, hs := range f.m {
		rel, err := filepath.Rel(root, path)
		if err != nil {
			continue
		}
		for h := range hs {
			b.WriteString(rel + "\t" + h + "\n")
		}
	}
	if os.MkdirAll(filepath.Dir(f.file), 0o755) == nil {
		os.WriteFile(f.file, []byte(b.String()), 0o644)
	}
}

// toggleFold folds the section of heading h of page p, or opens it.
func (a *app) toggleFold(p *wiki.Page, h string) {
	a.folds.set(p.Path, h, !a.folds.of(p.Path)[h])
	a.folds.save()
	a.invalidate()
}

// foldAll folds every section of p, or opens them all.
func (a *app) foldAll(p *wiki.Page, on bool) {
	src, err := p.Source()
	if err != nil {
		return
	}
	for _, h := range headings(src) {
		a.folds.set(p.Path, h.text, on)
	}
	a.folds.save()
	a.invalidate()
}

// foldArrows are the arrows by the headings, in the margin left of the
// picture: their anchors "§n" say where.
func (a *app) foldArrows(c *ui.Context, pal ui.Color, muted ui.Color, p *wiki.Page, src string, links []render.Link, scale float32) {
	hs := headings(src)
	folded := a.folds.of(p.Path)
	for _, l := range links {
		name, ok := strings.CutPrefix(l.Href, render.Anchor+"§")
		if !ok {
			continue
		}
		n, err := strconv.Atoi(name)
		if err != nil || n >= len(hs) {
			continue
		}
		h := hs[n]
		arrow, label := "▾", "Comprimi la sezione «"+h.text+"»"
		if folded[h.text] {
			arrow, label = "▸", "Espandi la sezione «"+h.text+"»"
		}
		size := float32(20)
		b := ui.ButtonBase(c.Key("fold-"+name)).Absolute().Left(0).Top(max(float32(l.Y)*scale-2, 0)).
			Size(size, size).Radius(4).Center().Cursor(ui.CursorPointer).Label(label).Tooltip(label)
		if b.Hovered() {
			b.Background(pal.Alpha(0.15))
		}
		b.Children(func() { ui.Text(c, arrow).FontSize(14).TextColor(muted) })
		if b.Clicked() {
			a.toggleFold(p, h.text)
		}
	}
}

// foldMargin is the room left of a page's picture for the arrows.
const foldMargin = 24
