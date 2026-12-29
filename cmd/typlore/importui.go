package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
	"github.com/Kasull-454/typlore/core/importer"
)

// importState is the settings' import from Logseq: the graph chosen, the
// options, and how it went.
type importState struct {
	src     string   // the graph's folder
	dirs    []string // more folders of its images
	lists   bool     // every block a list item, as Logseq
	running bool
	done    int
	total   int
	report  *importer.Report
	err     error
}

// pickFolder asks for a folder, then calls set with it on the main thread.
func (a *app) pickFolder(title string, set func(string)) {
	win := a.k.Window
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: win, Title: title, Directory: true, ButtonLabel: "Scegli"})
		if err != nil || len(paths) == 0 {
			return
		}
		if win != nil {
			win.Update(func() { set(paths[0]) })
		} else {
			set(paths[0])
		}
	}()
}

// importRows are the settings' rows of the import.
func (a *app) importRows(c *ui.Context, pc *kirigo.PageContext, f *kirigo.Form) {
	pal := pc.Palette
	st := &a.imp
	f.Section("Importa")
	f.Row("Grafo di Logseq", func() {
		shown := st.src
		if shown == "" {
			shown = "La cartella con pages/ e journals/"
		}
		ui.Text(c, shown).TextColor(pal.MutedText).Grow(1).Shrink(1).Ellipsis("…")
		if ui.Button(c, "Scegli…").Clicked() && !st.running {
			a.pickFolder("Il grafo di Logseq da importare", func(p string) {
				st.src, st.report, st.err = p, nil, nil
				if !importer.IsGraph(p) {
					st.err = fmt.Errorf("in %s non c'è un grafo di Logseq (pages/, journals/ o logseq/config.edn)", p)
				}
			})
		}
	})
	if st.src == "" {
		return
	}
	f.Row("Immagini anche in", func() {
		shown := "Solo nella cartella assets/ del grafo"
		if len(st.dirs) > 0 {
			shown = strings.Join(st.dirs, ", ")
		}
		ui.Text(c, shown).TextColor(pal.MutedText).Grow(1).Shrink(1).Ellipsis("…")
		if len(st.dirs) > 0 && ui.Button(c, "Togli").Clicked() {
			st.dirs = nil
		}
		if ui.Button(c, "Aggiungi…").Clicked() {
			a.pickFolder("Dove cercare le immagini del grafo", func(p string) { st.dirs = append(st.dirs, p) })
		}
	})
	f.Row("Blocchi", func() {
		ui.Switch(c, &st.lists)
		note := "Paragrafi, ed elenchi solo dove un blocco ne ha altri sotto"
		if st.lists {
			note = "Tutti punti di un elenco, come in Logseq"
		}
		ui.Text(c, note).TextColor(pal.MutedText).Shrink(1)
	})
	f.Row("", func() {
		if st.running {
			pct := 0
			if st.total > 0 {
				pct = st.done * 100 / st.total
			}
			ui.Text(c, fmt.Sprintf("Importo… %d%%", pct)).TextColor(pal.ViewText)
			return
		}
		b := ui.Button(c, "Importa")
		if st.err != nil && st.report == nil {
			b.Opacity(0.4)
		} else if b.Clicked() {
			a.runImport()
		}
		ui.Text(c, "Le pagine che la wiki ha già restano com'erano.").TextColor(pal.MutedText).Shrink(1)
	})
}

// importResult is the import's report, under the settings' form.
func (a *app) importResult(c *ui.Context, pc *kirigo.PageContext) {
	st := &a.imp
	if st.err != nil {
		kirigo.InlineMessage(c.Key("import-error"), pc, kirigo.Error, st.err.Error())
	}
	r := st.report
	if r == nil {
		return
	}
	msg := fmt.Sprintf("Importate %d %s e %d journal, con %d %s.", r.Pages, plural(r.Pages, "pagina", "pagine"), r.Journals, r.Assets, plural(r.Assets, "immagine", "immagini"))
	if len(r.Skipped) > 0 {
		msg += fmt.Sprintf(" %d c'erano già e sono rimaste com'erano.", len(r.Skipped))
	}
	if len(r.Renamed) > 0 {
		msg += fmt.Sprintf(" %d avevano lo stesso nome di un'altra a meno delle maiuscole: sono «… (2)».", len(r.Renamed))
	}
	if len(r.Favorites) > 0 {
		msg += fmt.Sprintf(" I preferiti di Logseq (%d) sono tra i Preferiti.", len(r.Favorites))
	}
	kirigo.InlineMessage(c.Key("import-done"), pc, kirigo.Positive, msg)
	if len(r.Warnings) > 0 {
		keys := make([]string, 0, len(r.Warnings))
		for k := range r.Warnings {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var lines []string
		for _, k := range keys {
			lines = append(lines, fmt.Sprintf("%s: %d pagine", k, r.Warnings[k]))
		}
		kirigo.InlineMessage(c.Key("import-warn"), pc, kirigo.Information, "Rimasti com'erano — "+strings.Join(lines, "; ")+".")
	}
	if len(r.Failed) > 0 {
		kirigo.InlineMessage(c.Key("import-failed"), pc, kirigo.Warning, "Non importati: "+strings.Join(r.Failed, "; "))
	}
}

// runImport imports the graph chosen, in the background, then commits it
// as one version.
func (a *app) runImport() {
	st := &a.imp
	st.running, st.done, st.total, st.report, st.err = true, 0, 0, nil, nil
	src, opts := st.src, importer.Options{Lists: st.lists, AssetDirs: append([]string(nil), st.dirs...)}
	win := a.k.Window
	update := func(f func()) {
		if win != nil {
			win.Update(f)
		} else {
			f()
		}
	}
	go func() {
		rep, err := importer.Graph(src, a.w, opts, func(done, total int) {
			update(func() { st.done, st.total = done, total })
		})
		if err == nil && a.hist != nil {
			if _, cerr := a.hist.CommitAll("Importazione da Logseq: " + src); cerr != nil {
				err = cerr
			}
		}
		update(func() {
			st.running = false
			st.report, st.err = &rep, err
			for _, f := range rep.Favorites {
				if p := a.w.Page(f); p != nil {
					a.favs.add(p.Name) // Logseq's favorites, the sidebar's Preferiti
				}
			}
			a.drawer()
		})
	}()
}
