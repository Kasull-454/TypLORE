package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
	"github.com/Kasull-454/typlore/core/wiki"
)

// settings is the settings page's state: the preamble being written.
type settings struct {
	editing  bool
	preamble string
	dirty    bool
	msg      string
	version  string // typst --version, read once
}

func (a *app) settingsPage() *kirigo.Page {
	s := &a.prefs
	if s.version == "" {
		s.version = "non trovato"
		if out, err := exec.Command(a.r.Typst, "--version").Output(); err == nil {
			s.version = strings.TrimSpace(string(out))
		}
	}
	return &kirigo.Page{
		Title: settingsTitle,
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			pal := pc.Palette
			pre := filepath.Join(a.w.Root, wiki.PreambleName)
			a.keysDialog(c, pc)
			kirigo.FormLayout(c, pc, func(f *kirigo.Form) {
				f.Section("Wiki")
				f.Row("Cartella", func() {
					ui.Text(c, a.w.Root).TextColor(pal.ViewText).Grow(1).Shrink(1).Ellipsis("…")
					if ui.Button(c, "Apri").Clicked() {
						go exec.Command("xdg-open", a.w.Root).Run()
					}
				})
				f.Row("Pagine", func() {
					ui.Text(c, itoa(len(a.w.Pages()))).TextColor(pal.ViewText)
				})
				f.Row("Journal", func() {
					if ui.Switch(c, &a.opts.journal).Changed() {
						a.savePrefs()
						a.drawer()
						a.remenu()
					}
					note := "Un file per giorno, aperto all'avvio"
					if !a.opts.journal {
						note = "Spenti: all'avvio si apre l'ultima pagina; quelli scritti restano tra le pagine"
					}
					ui.Text(c, note).TextColor(pal.MutedText).Shrink(1)
				})
				f.Row("Versioni", func() {
					if ui.Switch(c, &a.opts.git).Changed() {
						a.savePrefs()
						if a.hist != nil {
							a.hist.Flush()
						}
						a.startHistory()
					}
					note := "Ogni salvataggio è una versione, in git (cartella .git della wiki): menu ⋯ → Cronologia"
					if !a.opts.git {
						note = "Spente: le versioni già fatte restano nella cartella .git"
					}
					ui.Text(c, note).TextColor(pal.MutedText).Shrink(1)
				})
				a.importRows(c, pc, f)
				f.Section("Tastiera")
				f.Row("Scorciatoie", func() {
					changed := len(a.opts.keys)
					label := "Quelle di TypLORE"
					if changed > 0 {
						label = itoa(changed) + " cambiate"
					}
					ui.Text(c, label).TextColor(pal.ViewText).Grow(1)
					if ui.Button(c, "Modifica…").Clicked() {
						a.keysOpen = true
					}
				})
				f.Section("Typst")
				f.Row("Programma", func() {
					ui.Text(c, a.r.Typst+" · "+s.version).TextColor(pal.ViewText)
				})
				f.Row("Immagini fatte", func() {
					ui.Text(c, a.r.Cache).TextColor(pal.MutedText).Grow(1).Shrink(1).Ellipsis("…")
					if ui.Button(c, "Svuota").Clicked() {
						os.RemoveAll(a.r.Cache)
						a.mu.Lock()
						a.shown = map[string]*shown{}
						a.mu.Unlock()
						s.msg = "Le pagine verranno impaginate di nuovo."
					}
				})
				f.Section("Aspetto")
				f.Row("Preambolo", func() {
					ui.Text(c, wiki.PreambleName).TextColor(pal.ViewText).Grow(1)
					label := "Modifica"
					if s.editing {
						label = "Chiudi"
					}
					if ui.Button(c, label).Clicked() {
						if !s.editing {
							b, _ := os.ReadFile(pre)
							s.preamble, s.dirty = string(b), false
						}
						s.editing = !s.editing
					}
				})
				a.infoRows(c, pc, f, s.version)
			})
			a.importResult(c, pc)
			if s.msg != "" {
				kirigo.InlineMessage(c, pc, kirigo.Information, s.msg)
			}
			if !s.editing {
				ui.Text(c, "Il preambolo dà l'aspetto a tutte le pagine: caratteri, colori, tabelle, e le funzioni [[…]], #tag, #prop, #embed.").
					TextColor(pal.MutedText)
				return
			}
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "typlore.typ").TextColor(pal.MutedText).Grow(1)
				if ui.Button(c, "Ripristina l'originale").Clicked() {
					s.preamble, s.dirty = string(wiki.Preamble), true
				}
				if ui.Button(c, "Salva").Clicked() && s.dirty {
					if err := os.WriteFile(pre, []byte(s.preamble), 0o644); err != nil {
						s.msg = err.Error()
					} else {
						s.dirty, s.msg = false, "Preambolo salvato: le pagine si impaginano di nuovo quando le apri."
						a.mu.Lock()
						a.shown = map[string]*shown{}
						a.mu.Unlock()
					}
				}
			})
			if ui.TextArea(c.Key("preamble"), &s.preamble).Font("monospace").MinHeight(360).Changed() {
				s.dirty = true
			}
		},
	}
}
