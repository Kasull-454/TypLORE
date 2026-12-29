package main

import (
	"fmt"
	"log"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
	"github.com/Kasull-454/typlore/core/history"
	"github.com/Kasull-454/typlore/core/wiki"
)

// startHistory opens the wiki's git repository where the settings want
// the versions, with a first commit of what is there.
func (a *app) startHistory() {
	a.hist = nil
	if !a.opts.git {
		return
	}
	h, err := history.Open(a.w.Root)
	if err != nil {
		a.notice = "Le versioni con git non partono: " + err.Error()
		return
	}
	h.OnError = func(err error) { log.Print("git: ", err) }
	a.hist = h
	// what changed while TypLORE was closed (or all, the first time): now,
	// before a save could end up in this commit
	msg := "Modifiche fatte fuori da TypLORE"
	if vs, _ := h.Log(a.w.Root + "/" + "typlore.typ"); len(vs) == 0 {
		msg = "Le pagine com'erano"
	}
	if _, err := h.CommitAll(msg); err != nil {
		log.Print("git: ", err)
	}
}

// versioned commits the page at path in a few seconds, with the saves
// that come meanwhile.
func (a *app) versioned(path, message string) {
	if a.hist != nil {
		a.hist.Later(path, message)
	}
}

// versionedNow commits it at once: a page deleted.
func (a *app) versionedNow(path, message string) {
	if a.hist == nil {
		return
	}
	if err := a.hist.Flush(); err != nil {
		log.Print("git: ", err)
	}
	if _, err := a.hist.Commit(message, path); err != nil {
		log.Print("git: ", err)
	}
}

// historyState is the history page's: the versions and the one shown.
type historyState struct {
	page     *wiki.Page
	versions []history.Version
	err      error
	chosen   int    // the version shown, -1 none
	src      string // its text
	restored string
}

// openHistory shows page p's versions, after the page.
func (a *app) openHistory(p *wiki.Page) {
	if err := a.hist.Flush(); err != nil {
		log.Print("git: ", err)
	}
	st := &historyState{page: p, chosen: -1}
	st.versions, st.err = a.hist.Log(p.Path)
	if len(st.versions) > 0 {
		a.chooseVersion(st, 0)
	}
	a.focus(p)
	a.k.Pages.PushAfter(a.k.Pages.Top(), &kirigo.Page{
		Title:   "Cronologia di " + p.Name,
		Key:     "history:" + p.Path,
		Content: func(c *ui.Context, pc *kirigo.PageContext) { a.historyContent(c, pc, st) },
	})
	a.invalidate()
}

func (a *app) chooseVersion(st *historyState, i int) {
	st.chosen, st.src, st.restored = i, "", ""
	if v := st.versions[i]; !v.Deleted {
		src, err := a.hist.Content(st.page.Path, v.Hash)
		if err != nil {
			st.err = err
			return
		}
		st.src = src
	}
}

func (a *app) historyContent(c *ui.Context, pc *kirigo.PageContext, st *historyState) {
	pal := pc.Palette
	if st.err != nil {
		kirigo.InlineMessage(c, pc, kirigo.Error, st.err.Error())
	}
	if len(st.versions) == 0 {
		kirigo.PlaceholderMessage(c, pc, "view-history", "Nessuna versione", "La prima arriva qualche secondo dopo il salvataggio.")
		return
	}
	if st.restored != "" {
		kirigo.InlineMessage(c, pc, kirigo.Positive, st.restored)
	}
	for i, v := range st.versions {
		card := kirigo.Card(c.Key(i), pc, func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, when(v.When)).TextColor(pal.ViewText).Bold().Width(150)
				msg := v.Message
				if i == 0 && !v.Deleted {
					msg += " · quella di adesso"
				}
				ui.Text(c, msg).TextColor(pal.MutedText).Grow(1).Shrink(1).Ellipsis("…")
			})
		}).Cursor(ui.CursorPointer)
		if i == st.chosen {
			card.Border(1, pal.Accent)
		}
		if card.Clicked() {
			a.chooseVersion(st, i)
		}
		if i != st.chosen {
			continue
		}
		if v.Deleted {
			ui.Text(c, "In questa versione la pagina era stata eliminata.").TextColor(pal.MutedText)
			continue
		}
		if i > 0 {
			ui.Row(c).Justify(ui.End).Children(func() {
				if ui.Button(c, "Ripristina questa versione").Clicked() {
					a.restoreVersion(st, v)
				}
			})
		}
		// the version, laid out by typst as the page is
		old := &wiki.Page{Name: st.page.Name, Path: st.page.Path + "@" + v.Hash, Journal: st.page.Journal}
		a.picture(c, pc, old, st.src)
	}
}

// restoreVersion puts version v back as the page's text: a new version,
// the others kept.
func (a *app) restoreVersion(st *historyState, v history.Version) {
	p := st.page
	if a.pg == p && a.editing {
		a.editing, a.dirty = false, false
	}
	if err := a.w.Save(p, st.src); err != nil {
		st.err = err
		return
	}
	a.versionedNow(p.Path, "Ripristinata: "+p.Name+" com'era il "+when(v.When))
	st.versions, st.err = a.hist.Log(p.Path)
	a.chooseVersion(st, 0)
	st.restored = "Ripristinata la versione del " + when(v.When) + "."
	a.invalidate()
}

// when is a time as the history shows it: "29 dic 2026, 18:04".
func when(t time.Time) string {
	return fmt.Sprintf("%s, %02d:%02d", wiki.JournalName(t), t.Hour(), t.Minute())
}
