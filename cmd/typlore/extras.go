package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
	"github.com/Kasull-454/typlore/core/wiki"
)

// ---- unlinked references --------------------------------------------------

// unlinked is a page that names another without linking it: where, and
// the words around.
type unlinked struct {
	page    *wiki.Page
	at      int // the byte of the name in the page's source
	match   string
	snippet string
}

// mentionAt is where src names name as a word, outside [[ ]], comments,
// raw text and code strings; -1 where it does not.
func mentionAt(src, name string) (int, string) {
	re, err := regexp.Compile(`(?i)(^|[^\p{L}\p{N}_])(` + regexp.QuoteMeta(name) + `)($|[^\p{L}\p{N}_])`)
	if err != nil {
		return -1, ""
	}
	hidden := hiddenRanges(src)
	for _, m := range re.FindAllStringSubmatchIndex(src, -1) {
		at := m[4]
		if !inRanges(hidden, at) {
			return at, src[m[4]:m[5]]
		}
	}
	return -1, ""
}

var hiddenRes = []*regexp.Regexp{
	regexp.MustCompile(`\[\[[^\]]*\]\]`),              // links
	regexp.MustCompile(`(?s)/\*.*?\*/`),               // block comments
	regexp.MustCompile(`(?m)//.*$`),                   // line comments
	regexp.MustCompile("(?s)```.*?```|`[^`\n]*`"),     // raw
	regexp.MustCompile(`"(?:[^"\\\n]|\\.)*"`),         // strings of code
	regexp.MustCompile(`#[a-z]+\([^)\n]*\)`),          // calls on a line
	regexp.MustCompile(`#import "/typlore\.typ": \*`), // the import
}

func hiddenRanges(src string) [][]int {
	var out [][]int
	for _, re := range hiddenRes {
		out = append(out, re.FindAllStringIndex(src, -1)...)
	}
	return out
}

func inRanges(rs [][]int, at int) bool {
	for _, r := range rs {
		if at >= r[0] && at < r[1] {
			return true
		}
	}
	return false
}

// unlinkedTo is the pages naming p without a link to it.
func (a *app) unlinkedTo(p *wiki.Page) []unlinked {
	var out []unlinked
	linking := map[string]bool{}
	for _, b := range a.w.Backlinks(p.Name) {
		linking[b.Path] = true
	}
	for _, q := range a.w.Pages() {
		if q == p || linking[q.Path] {
			continue
		}
		e := a.index.text(q)
		if !strings.Contains(e.fold, fold(p.Name)) {
			continue
		}
		src, err := q.Source()
		if err != nil {
			continue
		}
		at, match := mentionAt(src, p.Name)
		if at < 0 {
			continue
		}
		from, to := max(at-50, 0), min(at+len(match)+50, len(src))
		for from > 0 && !utf8Start(src[from]) {
			from--
		}
		for to < len(src) && !utf8Start(src[to]) {
			to++
		}
		out = append(out, unlinked{q, at, match, "…" + plainText(src[from:to]) + "…"})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].page.Name < out[j].page.Name })
	return out
}

func utf8Start(b byte) bool { return b&0xC0 != 0x80 }

// link makes u's mention a [[link]], in its page.
func (a *app) link(u unlinked) error {
	src, err := u.page.Source()
	if err != nil {
		return err
	}
	if u.at+len(u.match) > len(src) || src[u.at:u.at+len(u.match)] != u.match {
		return fmt.Errorf("«%s» è cambiata", u.page.Name)
	}
	src = src[:u.at] + "[[" + u.match + "]]" + src[u.at+len(u.match):]
	if err := a.w.Save(u.page, src); err != nil {
		return err
	}
	a.versioned(u.page.Path, "Collegamento a «"+u.match+"»: "+u.page.Name)
	return nil
}

// unlinkedSection is under the references: closed, as it reads the whole
// wiki; open, the pages that name this one, each with Collega.
func (a *app) unlinkedSection(c *ui.Context, pc *kirigo.PageContext, p *wiki.Page) {
	pal := pc.Palette
	open := a.unlinkedOpen[p.Path]
	label := "▸ Riferimenti non collegati"
	if open {
		label = "▾ Riferimenti non collegati"
	}
	b := ui.ButtonBase(c.Key("unlinked-head")).AlignSelf(ui.Start).Cursor(ui.CursorPointer).Label(label)
	b.Children(func() { ui.Text(c, label).Bold().FontSize(14).TextColor(pal.ViewText) })
	if b.Clicked() {
		a.unlinkedOpen[p.Path] = !open
		a.unlinkedCache = nil
	}
	if !open {
		return
	}
	if a.unlinkedCache == nil || a.unlinkedFor != p.Path {
		a.unlinkedCache, a.unlinkedFor = a.unlinkedTo(p), p.Path
	}
	if len(a.unlinkedCache) == 0 {
		ui.Text(c, "Nessuna pagina nomina questa senza collegarla.").TextColor(pal.MutedText)
	}
	for i, u := range a.unlinkedCache {
		kirigo.Card(c.Key(fmt.Sprint("unl-", i)), pc, func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Children(func() {
					nb := ui.ButtonBase(c.Key("n")).Cursor(ui.CursorPointer).Label(u.page.Name)
					nb.Children(func() { ui.Text(c, u.page.Name).TextColor(pal.Link) })
					if nb.Clicked() {
						a.openWith(u.page, nb.ClickModifiers())
					}
					ui.Text(c, u.snippet).FontSize(12).TextColor(pal.MutedText).Shrink(1)
				})
				if ui.Button(c, "Collega").Tooltip("Mette [[ ]] attorno a «" + u.match + "» in «" + u.page.Name + "»").Clicked() {
					if err := a.link(u); err != nil {
						a.notice = err.Error()
					}
					a.unlinkedCache = nil
				}
			})
		})
	}
}

// ---- renaming -------------------------------------------------------------

// renameDialog asks a page's new name, over the page, while renaming is
// set.
func (a *app) renameDialog(c *ui.Context, pc *kirigo.PageContext) {
	if a.renaming == nil {
		return
	}
	p := a.renaming
	pal := pc.Palette
	open := true
	ui.Modal(c.Key("rename"), &open, func() {
		ui.Column(c).Width(460).MaxWidth(pc.Width - 64).Gap(12).Children(func() {
			ui.Text(c, "Rinomina «"+p.Name+"»").FontSize(17).Bold().TextColor(pal.Text)
			back := len(a.w.Backlinks(p.Name))
			ui.Text(c, fmt.Sprintf("I collegamenti a lei (in %d %s) diranno il nome nuovo.", back, plural(back, "pagina", "pagine"))).
				TextColor(pal.MutedText)
			in := ui.TextInput(c.Key("name"), &a.newName).Grow(1).OnTextKey(func(k ui.TextKey) bool {
				if k.Key == ui.KeyEnter && k.Mods == 0 {
					a.newName = k.Text()
					a.rename()
					return true
				}
				return false
			})
			if a.renameFocus {
				in.Focus()
				a.renameFocus = false
			}
			if a.renameErr != "" {
				ui.Text(c, a.renameErr).TextColor(pal.Negative)
			}
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if ui.Button(c, "Annulla").Clicked() {
					a.renaming = nil
				}
				if ui.Button(c, "Rinomina").Clicked() {
					a.rename()
				}
			})
		})
	})
	if !open {
		a.renaming = nil
	}
}

func (a *app) askRename(p *wiki.Page) {
	if p.Journal {
		a.notice = "Un journal non si rinomina: il suo nome è la sua data."
		return
	}
	a.renaming, a.newName, a.renameErr, a.renameFocus = p, p.Name, "", true
	a.invalidate()
}

// rename gives the page its new name, the links to it with it.
func (a *app) rename() {
	p := a.renaming
	if p == nil {
		return
	}
	old := p.Name
	if a.pg == p && a.editing {
		a.leaveEditing()
	}
	changed, err := a.w.Rename(p, a.newName)
	if err != nil {
		a.renameErr = err.Error()
		return
	}
	a.renaming = nil
	q := a.w.Page(a.newName)
	if q == nil {
		return
	}
	if a.recent.has(old) {
		a.recent.remove(old)
		a.recent.add(q.Name)
	}
	if a.favs.has(old) {
		a.favs.remove(old)
		a.favs.add(q.Name)
	}
	for _, t := range a.tabStates {
		for _, pl := range append(append([]*place{&t.here}, ptrs(t.back)...), ptrs(t.fwd)...) {
			if strings.EqualFold(pl.page, old) {
				pl.page = q.Name
			}
		}
	}
	a.mu.Lock()
	a.shown = map[string]*shown{}
	a.mu.Unlock()
	if a.hist != nil && len(changed) > 0 {
		a.hist.Flush()
		if _, err := a.hist.Commit("Rinominata: "+old+" → "+q.Name, changed...); err != nil {
			a.notice = "git: " + err.Error()
		}
	}
	a.open(q, true)
}

func ptrs(ps []place) []*place {
	out := make([]*place, len(ps))
	for i := range ps {
		out[i] = &ps[i]
	}
	return out
}

// ---- templates --------------------------------------------------------------

// templates are the pages with a #prop(template: …) (as Logseq's
// template::, which the import brings) or #prop(modello: …), by name.
func (a *app) templates() []*wiki.Page {
	var out []*wiki.Page
	for _, p := range a.w.Pages() {
		if _, ok := p.Props["template"]; ok {
			out = append(out, p)
		} else if _, ok := p.Props["modello"]; ok {
			out = append(out, p)
		}
	}
	return out
}

var templatePropRe = regexp.MustCompile(`(?m)^\s*#prop\([^\n]*\b(template|modello)\s*:[^\n]*\)\s*\n?`)

// templateText is what a template puts in a page: its text, without the
// import line and its #prop(template: …).
func templateText(src string) string {
	src = strings.Replace(src, wiki.ImportLine+"\n", "", 1)
	src = templatePropRe.ReplaceAllString(src, "")
	return strings.Trim(src, "\n") + "\n"
}

// templateMenu is the formatting bar's "Modello" menu.
func (a *app) templateMenu(m *ui.Menu) {
	ts := a.templates()
	if len(ts) == 0 {
		m.Item(`Nessun modello: una pagina con #prop(modello: "…") lo è`).Disabled(true)
		return
	}
	for _, p := range ts {
		if m.Item(p.Name).Chosen() {
			src, err := p.Source()
			if err != nil {
				a.notice = err.Error()
				return
			}
			a.useTool(tool{insert: templateText(src) + "‸"})
		}
	}
}
