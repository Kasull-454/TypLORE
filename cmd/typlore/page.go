package main

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
	"github.com/Kasull-454/typlore/core/render"
	"github.com/Kasull-454/typlore/core/wiki"
)

// page is the row's page of wiki page p; sync keeps its header buttons
// in step with the app.
func (a *app) page(p *wiki.Page) *kirigo.Page {
	kp := &kirigo.Page{
		Title:   p.Name,
		Key:     "page:" + p.Path,
		Content: func(c *ui.Context, pc *kirigo.PageContext) { a.pageContent(c, pc, p) },
	}
	a.kpages[p.Path] = kp
	return kp
}

// sync puts the state in the pages' header buttons: the formatting bar's
// toggle before the title, the editor's after it.
func (a *app) sync() {
	for path, kp := range a.kpages {
		p := a.w.Page(kp.Title)
		if p == nil || p.Path != path {
			continue
		}
		on := a.pg == p
		kp.Leading = []kirigo.Action{{
			Text: "Barra di formattazione", Icon: "draw-text", Checked: on && a.toolbar,
			Do: func() { a.focus(p); a.toggleToolbar() },
		}}
		if kp == a.mainKP {
			kp.Leading = append(a.navActions(), kp.Leading...)
		}
		main := kp == a.mainKP
		star, starText := "non-starred", "Aggiungi ai preferiti (Ctrl+D)"
		if a.favs.has(p.Name) {
			star, starText = "starred", "Togli dai preferiti (Ctrl+D)"
		}
		kp.Actions = []kirigo.Action{{
			Text: starText, Icon: star, Checked: a.favs.has(p.Name),
			Do: func() { a.toggleFavorite(p) },
		}, {
			Text: "Modifica", Icon: "document-edit", Checked: on && a.editing,
			Do: func() { a.focus(p); a.toggleEditing() },
		}, {
			Text: "Altro", Icon: "overflow-menu",
			Menu: func(m *ui.Menu) { a.pageMenu(m, p) },
		}}
		if main {
			kp.Actions = append([]kirigo.Action{a.searchAction()}, kp.Actions...)
		}
	}
	a.invalidate()
}

// focus makes p the page being worked on, of those in the row.
func (a *app) focus(p *wiki.Page) {
	if a.pg != p {
		a.leaveEditing()
		a.pg = p
	}
}

func (a *app) toggleToolbar() {
	a.toolbar = !a.toolbar
	a.sync()
}

func (a *app) toggleEditing() {
	if a.pg == nil {
		return
	}
	if a.editing {
		a.leaveEditing()
	} else {
		src, err := a.pg.Source()
		if err != nil {
			log.Print(err)
			return
		}
		a.draft, a.dirty, a.editing = src, false, true
		n := len([]rune(src))
		a.sel, a.setSel = [2]int{n, n}, true
	}
	a.sync()
}

func (a *app) leaveEditing() {
	if a.editing && a.dirty {
		a.save()
	}
	a.editing = false
}

func (a *app) save() {
	if a.pg == nil || !a.editing || !a.dirty {
		return
	}
	if err := a.w.Save(a.pg, a.draft); err != nil {
		log.Print(err)
		return
	}
	a.versioned(a.pg.Path, "Modifica: "+a.pg.Name)
	a.dirty = false
	a.invalidate()
}

func (a *app) pageContent(c *ui.Context, pc *kirigo.PageContext, p *wiki.Page) {
	pal := pc.Palette
	here := a.pg == p
	src := a.draft
	if !a.editing || !here {
		s, err := p.Source()
		if err != nil {
			kirigo.InlineMessage(c, pc, kirigo.Error, err.Error())
			return
		}
		src = s
	}

	if a.mainKP != nil && a.mainKP.Key == "page:"+p.Path {
		a.searchBar(c, pc)
	}
	a.banners(c, pc)
	a.renameDialog(c, pc)
	if here && a.toolbar {
		a.formatBar(c, pc)
	}
	if a.editing && here {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			label := "Salvato"
			if a.dirty {
				label = "Modificato"
			}
			ui.Text(c, "Typst · "+label).TextColor(pal.MutedText)
			ui.Spacer(c)
			if ui.Button(c, "Salva").Clicked() {
				a.save()
			}
			if ui.Button(c, "Fine").Clicked() {
				a.toggleEditing()
			}
		})
		ed := ui.TextArea(c.Key("editor"), &a.draft).Font("monospace").MinHeight(260).
			OnTextKey(a.completionKey)
		if a.setSel {
			ed.Focus().SetTextSelection(a.sel[0], a.sel[1])
			a.setSel = false
		} else {
			a.sel[0], a.sel[1] = ed.TextSelection()
		}
		if ed.Changed() {
			a.dirty = true
			a.later()
		}
		a.updateCompletion()
		a.completionList(c, pc)
	}

	a.picture(c, pc, p, src)

	if links := p.Links; len(links) > 0 {
		kirigo.Heading(c, pc, "Collegamenti", 4)
		ui.Row(c).Gap(6).Wrap().Children(func() {
			for i, l := range links {
				if b := ui.Button(c.Key(i), l).Tooltip("Ctrl+clic: in una scheda nuova · Maiusc+clic: accanto"); b.Clicked() {
					a.openNameWith(l, b.ClickModifiers())
				}
			}
		})
	}
	back := a.w.Backlinks(p.Name)
	kirigo.Heading(c, pc, fmt.Sprintf("Riferimenti (%d)", len(back)), 4)
	if len(back) == 0 {
		ui.Text(c, "Nessuna pagina porta qui.").TextColor(pal.MutedText)
	}
	for i, b := range back {
		card := kirigo.Card(c.Key(i), pc, func() {
			ui.Text(c, b.Name).TextColor(pal.ViewText)
		}).Cursor(ui.CursorPointer)
		if card.Clicked() {
			a.openWith(b, card.ClickModifiers())
		}
	}
	a.unlinkedSection(c, pc, p)
}

// later renders the draft after a pause in the typing.
func (a *app) later() {
	a.lastEdit = time.Now()
	if a.debounce != nil {
		a.debounce.Stop()
	}
	a.debounce = time.AfterFunc(pause+10*time.Millisecond, a.invalidate)
}

// pause is how long the typing stops before the page is laid out again.
const pause = 400 * time.Millisecond

// picture draws the SVG of src, starting its compilation where it is
// missing or stale (keeping the last good one meanwhile).
func (a *app) picture(c *ui.Context, pc *kirigo.PageContext, p *wiki.Page, src string) {
	pal := pc.Palette
	// the sections folded, the headings' anchors: what typst lays out
	if !strings.Contains(p.Path, "@") { // not an old version of the history
		src = foldSource(src, a.folds.of(p.Path))
	}
	inputs := map[string]string{
		"title":  p.Name,
		"fg":     hex(pal.ViewText),
		"muted":  hex(pal.MutedText),
		"accent": hex(pal.Accent),
		"link":   hex(pal.Link),
	}
	look := inputs["fg"] + inputs["accent"] + inputs["link"]

	a.mu.Lock()
	s := a.shown[p.Path]
	if s == nil {
		s = &shown{}
		a.shown[p.Path] = s
	}
	typing := a.editing && a.pg == p && time.Since(a.lastEdit) < pause
	stale := (s.src != src || a.look != look) && !s.busy && !typing
	if stale {
		s.busy = true
		a.look = look
		go a.compile(p.Path, src, inputs)
	}
	svg, err, busy := s.svg, s.err, s.busy
	a.mu.Unlock()

	if err != nil {
		kind := kirigo.Error
		if err == render.ErrNoTypst {
			kind = kirigo.Warning
		}
		kirigo.InlineMessage(c, pc, kind, err.Error())
	}
	switch {
	case svg != nil:
		w, h := svg.Size()
		if max := pc.Width - 32 - foldMargin; w > max && max > 0 {
			w, h = max, h*max/w
		}
		a.mu.Lock()
		links, pics, vw := s.links, s.pics, s.vw
		a.mu.Unlock()
		a.pageImage(c, pc, p, svg, links, pics, vw, w, h)
	case busy:
		ui.Text(c, "Impagino…").TextColor(pal.MutedText)
	case !a.editing:
		// no typst: the text as it is
		ui.Text(c, src).Font("monospace").TextColor(pal.ViewText)
	}
}

func (a *app) compile(path, src string, inputs map[string]string) {
	b, err := a.r.Render(context.Background(), src, inputs)
	var svg *ui.SVG
	var links []render.Link
	var pics []pic
	var vw float64
	if err == nil {
		svg, err = ui.ParseSVG(unclip(b))
		var raw []render.Picture
		links, raw, vw, _ = render.Scan(b)
		for _, r := range raw {
			if src, derr := ui.DecodeImage(r.Data); derr == nil {
				pics = append(pics, pic{src, r.X, r.Y, r.W, r.H})
			}
		}
	}
	a.mu.Lock()
	s := a.shown[path]
	s.busy = false
	s.src = src
	if err == nil {
		s.svg, s.links, s.pics, s.vw, s.err = svg, links, pics, vw, nil
	} else {
		s.err = err // the last good picture stays
	}
	a.mu.Unlock()
	a.invalidate()
}

// unclip makes typst's glyphs, <symbol overflow="visible"> drawn by <use>,
// plain groups: MyGO clips a symbol to its viewport whatever its overflow,
// which cuts the letters under the baseline (g, p, q). A symbol without a
// viewBox and with overflow visible draws as a group does.
func unclip(svg []byte) []byte {
	s := strings.ReplaceAll(string(svg), `<symbol `, `<g `)
	return []byte(strings.ReplaceAll(s, `</symbol>`, `</g>`))
}

func (a *app) allPages() *kirigo.Page {
	return &kirigo.Page{
		Title: "Tutte le pagine",
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			pal := pc.Palette
			a.banners(c, pc)
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.TextInput(c, &a.goTo).Grow(1)
				if ui.Button(c, "Apri o crea").Clicked() && strings.TrimSpace(a.goTo) != "" {
					a.openName(a.goTo)
					a.goTo = ""
				}
			})
			for i, p := range a.w.Pages() {
				card := kirigo.Card(c.Key(i), pc, func() {
					ui.Row(c).Gap(8).Children(func() {
						ui.Text(c, p.Name).TextColor(pal.ViewText).Grow(1)
						if p.Journal {
							ui.Text(c, "journal").TextColor(pal.MutedText)
						}
						if n := len(a.w.Backlinks(p.Name)); n > 0 {
							ui.Text(c, fmt.Sprintf("%d rif.", n)).TextColor(pal.MutedText)
						}
					})
				}).Cursor(ui.CursorPointer).PopoverMenu(func(m *ui.Menu) { a.pageMenu(m, p) })
				if card.Clicked() {
					a.openWith(p, card.ClickModifiers())
				}
			}
		},
	}
}

func (a *app) tagsPage() *kirigo.Page {
	return &kirigo.Page{
		Title: "Tag",
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			tags := a.w.Tags()
			names := make([]string, 0, len(tags))
			for t := range tags {
				names = append(names, t)
			}
			sort.Strings(names)
			if len(names) == 0 {
				kirigo.PlaceholderMessage(c, pc, "tag", "Nessun tag", `Scrivi #tag("nome") in una pagina.`)
			}
			ui.Row(c).Gap(6).Wrap().Children(func() {
				for i, t := range names {
					if ui.Button(c.Key(i), fmt.Sprintf("#%s (%d)", t, tags[t])).Clicked() {
						a.openName(t)
					}
				}
			})
		},
	}
}
