package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
	"github.com/Kasull-454/typlore/core/render"
	"github.com/Kasull-454/typlore/core/wiki"
)

// ---- links in the page ----------------------------------------------------

// pageImage draws the page's SVG at w×h, its images (which MyGO's SVG
// leaves out) and its links over it: a click
// on one follows it, and an anchor the app waits for (scrollTo) comes into
// view.
func (a *app) pageImage(c *ui.Context, pc *kirigo.PageContext, p *wiki.Page, svg *ui.SVG, links []render.Link, pics []pic, vw float64, w, h float32) {
	pal := pc.Palette
	scale := float32(1)
	if vw > 0 {
		scale = w / float32(vw)
	}
	raw, _ := p.Source()
	ui.Row(c.Key("picture-row")).Shrink(0).Children(func() {
		ui.Column(c.Key("fold-margin")).Width(foldMargin).Height(h).Shrink(0).Children(func() {
			if !strings.Contains(p.Path, "@") {
				a.foldArrows(c, pal.Text, pal.MutedText, p, raw, links, scale)
			}
		})
		ui.Column(c.Key("picture")).Width(w).Height(h).Shrink(0).Children(func() {
			ui.Image(c, svg).Width(w).Height(h)
			for i, im := range pics {
				ui.Image(c.Key(fmt.Sprint("pic-", i)), im.src).Absolute().
					Left(float32(im.x) * scale).Top(float32(im.y) * scale).
					Width(float32(im.w) * scale).Height(float32(im.h) * scale)
			}
			for i, l := range links {
				x, y := float32(l.X)*scale, float32(l.Y)*scale
				lw, lh := float32(l.W)*scale, float32(l.H)*scale
				if strings.HasPrefix(l.Href, render.Anchor) {
					name := strings.TrimPrefix(l.Href, render.Anchor)
					if a.pg == p && a.scrollTo != "" && strings.EqualFold(strings.TrimSpace(name), a.scrollTo) {
						// as tall as the rest of the page, so that the section
						// comes to the top, not to the bottom
						ui.Column(c.Key(fmt.Sprint("anchor-", i))).Absolute().Left(0).Top(max(y-8, 0)).
							Width(1).Height(max(h-y+8, lh)).ScrollIntoView()
						a.scrollTo = ""
					}
					continue
				}
				b := ui.ButtonBase(c.Key(fmt.Sprint("link-", i))).Absolute().Left(x).Top(y).Size(lw, lh).
					Radius(3).Cursor(ui.CursorPointer).Label(linkLabel(l.Href)).
					Tooltip(linkLabel(l.Href) + " · Ctrl+clic: in una scheda nuova · Maiusc+clic: accanto")
				if b.Hovered() {
					b.Background(pal.Link.Alpha(0.15))
				}
				if b.Clicked() {
					a.follow(p, l.Href, b.ClickModifiers())
				}
			}
		})
	})
}

// linkLabel is what a link of the page says it does, for its tooltip.
func linkLabel(href string) string {
	rest, ok := strings.CutPrefix(href, "typlore:")
	if !ok {
		return "Apri " + href
	}
	page, section, _ := strings.Cut(rest, "#")
	switch {
	case page == "":
		return "Vai a «" + section + "»"
	case section == "":
		return "Apri «" + page + "»"
	default:
		return "Apri «" + page + "», a «" + section + "»"
	}
}

// follow goes where href of page from leads: another page of the wiki,
// a section of it or of this page, or a web address in the browser.
func (a *app) follow(from *wiki.Page, href string, mods ui.Modifiers) {
	rest, ok := strings.CutPrefix(href, "typlore:")
	if !ok {
		go func() {
			if err := mygo.Shell.OpenExternal(href); err != nil {
				log.Print(err)
			}
		}()
		return
	}
	page, section, _ := strings.Cut(rest, "#")
	if page == "" || strings.EqualFold(page, from.Name) {
		a.focus(from)
		a.scrollTo = strings.TrimSpace(section)
		a.sync()
		return
	}
	a.openNameWith(page, mods)
	a.scrollTo = strings.TrimSpace(section)
	a.invalidate()
}

// ---- deleting pages -------------------------------------------------------

// pageMenu is page p's menu: in its header's "Altro" and on its card.
func (a *app) pageMenu(m *ui.Menu, p *wiki.Page) {
	fav := "Aggiungi ai preferiti"
	if a.favs.has(p.Name) {
		fav = "Togli dai preferiti"
	}
	if m.Item(fav).Chosen() {
		a.toggleFavorite(p)
	}
	if a.hist != nil && m.Item("Cronologia…").Chosen() {
		a.openHistory(p)
	}
	if m.Item("Rinomina…").Chosen() {
		a.askRename(p)
	}
	m.Separator()
	if m.Item("Comprimi tutte le sezioni").Chosen() {
		a.foldAll(p, true)
	}
	if m.Item("Espandi tutte le sezioni").Chosen() {
		a.foldAll(p, false)
	}
	m.Separator()
	if m.Item("Apri in una scheda nuova").Chosen() {
		a.newTab(place{page: p.Name})
	}
	if m.Item("Apri accanto").Chosen() {
		a.openSide(p)
	}
	m.Separator()
	if m.Item("Elimina la pagina…").Chosen() {
		a.deleting, a.notice = p, ""
		if a.pg != p && a.section != "all" {
			a.open(p, false)
		}
		a.invalidate()
	}
}

// banners are the messages over a page: the question before deleting one,
// what went wrong.
func (a *app) banners(c *ui.Context, pc *kirigo.PageContext) {
	if a.notice != "" {
		kirigo.InlineMessage(c, pc, kirigo.Error, a.notice)
	}
	p := a.deleting
	if p == nil {
		return
	}
	back := len(a.w.Backlinks(p.Name))
	text := fmt.Sprintf("Eliminare «%s»? Il file va nel cestino, da dove si può recuperare.", p.Name)
	if back > 0 {
		text += fmt.Sprintf(" %d %s qui: i loro collegamenti resteranno, verso una pagina che non c'è.", back, plural(back, "pagina porta", "pagine portano"))
	}
	kirigo.InlineMessage(c.Key("delete-question"), pc, kirigo.Warning, text)
	ui.Row(c.Key("delete-buttons")).Gap(8).Justify(ui.End).Children(func() {
		if ui.Button(c, "Annulla").Clicked() {
			a.deleting = nil
			a.invalidate()
		}
		if ui.Button(c, "Elimina").Clicked() {
			a.deleting = nil
			a.deletePage(p)
		}
	})
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// deletePage moves p to the trash and takes it out of the window.
func (a *app) deletePage(p *wiki.Page) {
	a.deleting = nil
	if a.pg == p {
		a.editing, a.dirty = false, false // nothing to save of a page going away
	}
	if err := a.w.Delete(p, a.trash); err != nil {
		a.notice = "Non ho potuto eliminare «" + p.Name + "»: " + err.Error()
		a.invalidate()
		return
	}
	a.recent.remove(p.Name)
	a.favs.remove(p.Name)
	a.versionedNow(p.Path, "Eliminata: "+p.Name)
	a.mu.Lock()
	delete(a.shown, p.Path)
	a.mu.Unlock()
	delete(a.kpages, p.Path)
	switch {
	case a.section == "all":
		a.pg = nil
		a.show("all", a.allPages())
	case p.Journal && p.Name == wiki.JournalName(time.Now()):
		a.show("all", a.allPages()) // today's journal would come back at once
	default:
		a.home()
	}
}

// ---- images ---------------------------------------------------------------

// imageTypes are the images typst puts in a page.
var imageTypes = []string{"png", "jpg", "jpeg", "gif", "svg", "webp"}

// pickImage asks for an image, copies it in the wiki's assets and writes
// its #image where the caret is.
func (a *app) pickImage() {
	win := a.k.Window
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: win, Title: "Aggiungi un'immagine", ButtonLabel: "Aggiungi",
			Filters: []mygo.FileFilter{{Name: "Immagini", Extensions: imageTypes}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		path, err := a.w.AddAsset(paths[0])
		update := func(f func()) {
			if win != nil {
				win.Update(f)
			} else {
				f()
			}
		}
		if err != nil {
			update(func() { a.notice = "Non ho potuto aggiungere l'immagine: " + err.Error() })
			return
		}
		update(func() { a.useTool(imageTool(path)) })
	}()
}

// imageTool writes the image at path (as a page writes it, "/assets/…"),
// as wide as the page, on a line of its own.
func imageTool(path string) tool {
	return tool{insert: "#image(\"" + strings.ReplaceAll(path, `"`, `\"`) + "\", width: 100%)\n‸"}
}

// toggleFavorite puts page p among the sidebar's Preferiti, or takes it
// out.
func (a *app) toggleFavorite(p *wiki.Page) {
	if p == nil {
		return
	}
	if a.favs.has(p.Name) {
		a.favs.remove(p.Name)
	} else {
		a.favs.add(p.Name)
	}
	a.drawer()
}
