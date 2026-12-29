package main

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
	"github.com/Kasull-454/typlore/core/wiki"
)

// maxResults is how many pages the search shows.
const maxResults = 12

// searchIndex is the wiki's text for the search: each page's, as words
// (the markup taken away), folded (lower case, no accents), kept until the
// page's file changes.
type searchIndex struct {
	pages map[string]indexed // by path
}

type indexed struct {
	mtime int64
	plain string // as shown, more or less
	fold  string
}

var markupRe = regexp.MustCompile(`#[a-z]+\(|[\[\]*_#$"()=` + "`" + `]|\\`)

// plainText is a page's source as words: comments and raw taken away, and
// most of the markup.
func plainText(src string) string {
	src = strings.Replace(wiki.Strip(src), wiki.ImportLine, "", 1)
	src = markupRe.ReplaceAllString(src, " ")
	return strings.Join(strings.Fields(src), " ")
}

func (ix *searchIndex) text(p *wiki.Page) indexed {
	if ix.pages == nil {
		ix.pages = map[string]indexed{}
	}
	info, err := os.Stat(p.Path)
	if err != nil {
		return indexed{}
	}
	if e, ok := ix.pages[p.Path]; ok && e.mtime == info.ModTime().UnixNano() {
		return e
	}
	src, _ := p.Source()
	plain := plainText(src)
	e := indexed{info.ModTime().UnixNano(), plain, fold(plain)}
	ix.pages[p.Path] = e
	return e
}

// result is a page the search found: by its name, or by its text, with
// the words around what was found.
type result struct {
	page    *wiki.Page
	byName  bool
	snippet string
}

// search is the pages whose name or text has q, the names first.
func (a *app) search(q string) []result {
	fq := fold(strings.TrimSpace(q))
	if fq == "" {
		return nil
	}
	var names, texts []result
	for _, p := range a.w.Pages() {
		if strings.Contains(fold(p.Name), fq) {
			names = append(names, result{page: p, byName: true})
			continue
		}
		e := a.index.text(p)
		if i := strings.Index(e.fold, fq); i >= 0 {
			texts = append(texts, result{page: p, snippet: snippet(e.plain, e.fold, i, len(fq))})
		}
	}
	sort.SliceStable(names, func(i, j int) bool {
		return strings.HasPrefix(fold(names[i].page.Name), fq) && !strings.HasPrefix(fold(names[j].page.Name), fq)
	})
	out := append(names, texts...)
	if len(out) > maxResults {
		out = out[:maxResults]
	}
	return out
}

// snippet is the words of plain around the match at i (in folded bytes,
// which are plain's but for the accents: so in runes).
func snippet(plain, folded string, i, n int) string {
	r := []rune(plain)
	at := len([]rune(folded[:i]))
	from, to := max(at-40, 0), min(at+len([]rune(folded[i:i+n]))+60, len(r))
	s := string(r[from:to])
	if from > 0 {
		s = "…" + s
	}
	if to < len(r) {
		s += "…"
	}
	return s
}

// searchBar is the search, at the top of the main view while it is open
// (the header's Cerca, Ctrl+K), its results under it. Esc closes it.
func (a *app) searchBar(c *ui.Context, pc *kirigo.PageContext) {
	if !a.searchOpen {
		return
	}
	pal := pc.Palette
	var in ui.Element
	ui.Row(c.Key("search-bar")).Gap(8).AlignItems(ui.Center).Children(func() {
		if svg := kirigo.Icon("edit-find", 16); svg != nil {
			ui.Icon(c, svg).Size(16, 16).TextColor(pal.MutedText)
		}
		in = ui.TextInput(c.Key("search"), &a.query).Placeholder("Cerca pagine e testo").Grow(1).
			OnTextKey(func(k ui.TextKey) bool {
				res := a.search(k.Text())
				switch {
				case k.Key == ui.KeyEscape:
					k.SetText("")
					a.query, a.searchOpen = "", false
				case k.Key == ui.KeyDown && len(res) > 0:
					a.searchChosen = (a.searchChosen + 1) % len(res)
				case k.Key == ui.KeyUp && len(res) > 0:
					a.searchChosen = (a.searchChosen + len(res) - 1) % len(res)
				case k.Key == ui.KeyEnter && len(res) > 0:
					p := res[min(a.searchChosen, len(res)-1)].page
					k.SetText("")
					a.query, a.searchChosen, a.searchOpen = "", 0, false
					a.openWith(p, k.Mods)
				default:
					return false
				}
				a.invalidate()
				return true
			})
		if ui.Button(c, "Chiudi").Clicked() {
			a.query, a.searchOpen = "", false
		}
	})
	if a.wantSearch {
		in.Focus()
		a.wantSearch = false
	}
	if in.Changed() {
		a.searchChosen = 0
	}
	if strings.TrimSpace(a.query) == "" {
		return
	}
	res := a.search(a.query)
	ui.Column(c.Key("search-results")).Padding(6).Gap(2).Radius(8).Background(pal.Window).
		BorderWidth(1).BorderColor(pal.Separator).KeepFocus().Children(func() {
		if len(res) == 0 {
			ui.Text(c, "Nessuna pagina ha «"+a.query+"».").FontSize(12).TextColor(pal.MutedText).Padding(6)
			return
		}
		ui.Text(c, "↑ ↓ per scegliere · Invio apre · Ctrl+Invio in una scheda nuova · Maiusc+Invio accanto").
			FontSize(11.5).TextColor(pal.MutedText).Padding(2, 6)
		for i, r := range res {
			b := ui.ButtonBase(c.Key(fmt.Sprint("res-", i))).Column().Padding(6, 8).Radius(6).Cursor(ui.CursorPointer).Label(r.page.Name)
			if i == a.searchChosen {
				b.Background(pal.Accent.Alpha(0.25))
			} else if b.Hovered() {
				b.Background(pal.Hover.Alpha(0.35))
			}
			b.Children(func() {
				ui.Text(c, r.page.Name).Bold().TextColor(pal.Text)
				if r.snippet != "" {
					ui.Text(c, r.snippet).FontSize(12).TextColor(pal.MutedText).SingleLine().Ellipsis("…")
				}
			})
			if b.Clicked() {
				a.query, a.searchChosen, a.searchOpen = "", 0, false
				a.openWith(r.page, b.ClickModifiers())
			}
		}
	})
}

// searchAction is the header's Cerca.
func (a *app) searchAction() kirigo.Action {
	return kirigo.Action{Text: "Cerca (Ctrl+K)", Icon: "edit-find", Checked: a.searchOpen, Do: func() {
		if a.searchOpen {
			a.query, a.searchOpen = "", false
			a.sync()
			return
		}
		a.focusSearch()
	}}
}

// focusSearch puts the keyboard in the search (Ctrl+K).
func (a *app) focusSearch() {
	a.searchOpen, a.wantSearch = true, true
	a.sync()
}
