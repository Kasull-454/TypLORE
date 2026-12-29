// Command typlore-dummy is a proof of concept of TypLORE's window with
// what it still lacks of Logseq, each piece where it would go, numbered,
// and a guide that says what each number is: to decide how the GUI takes
// them. The pages are made up and drawn with MyGO's text, not typst.
//
// The tabs under the header are the one piece that works for real: they
// are kirigo's (App.Tabs, libchiyuki v0.5.6).
//
//	go run ./cmd/typlore-dummy
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/Kasull-454/libchiyuki/kirigo"
)

// a made-up page: its sections (a heading and its paragraphs and links).
type section struct {
	title string
	level int
	lines []string // "[[Name]]" in a line is a link
	tasks []string // "TODO …", "DONE …"
}

type page struct {
	name     string
	sections []section
	backs    []string // pages that link here
	unlinked []string // pages that name it without [[ ]]
}

var pages = map[string]*page{
	"Scena 1": {
		name: "Scena 1",
		sections: []section{
			{title: "Il molo", level: 1, lines: []string{"Di notte [[Anna]] aspetta [[Luca]] sotto il faro.", "La nebbia copre tutto."},
				tasks: []string{"TODO riscrivere l'arrivo", "DONE scegliere il luogo"}},
			{title: "Dialogo", level: 2, lines: []string{"ANNA: Sei in ritardo.", "LUCA: Il traghetto. Come sempre."}},
			{title: "Note", level: 1, lines: []string{"Vedi [[Il faro]] per i dettagli del luogo."}},
		},
		backs:    []string{"Anna", "Indice"},
		unlinked: []string{"Diario di lavorazione"},
	},
	"Anna": {
		name:     "Anna",
		sections: []section{{title: "Chi è", level: 1, lines: []string{"Ex poliziotta, sorella di [[Luca]].", "Compare in [[Scena 1]]."}}},
		backs:    []string{"Scena 1", "Luca"},
	},
	"Luca": {
		name:     "Luca",
		sections: []section{{title: "Chi è", level: 1, lines: []string{"Fratello di [[Anna]]. Vive vicino a [[Il faro]]."}}},
		backs:    []string{"Anna", "Scena 1"},
	},
	"Il faro": {
		name:     "Il faro",
		sections: []section{{title: "Il luogo", level: 1, lines: []string{"Un faro spento sulla punta del molo."}}},
		backs:    []string{"Luca", "Scena 1"},
	},
	"Indice": {
		name:     "Indice",
		sections: []section{{title: "Personaggi", level: 1, lines: []string{"[[Anna]], [[Luca]]"}}, {title: "Scene", level: 1, lines: []string{"[[Scena 1]]"}}},
	},
}

// a mark is a numbered piece of what TypLORE lacks.
type mark struct {
	n           int
	title, what string
	where       string
}

var marks = []mark{
	{1, "Indietro e avanti", "Come un browser: tornano alle pagine viste prima (Alt+← e Alt+→ già funzionano in TypLORE).", "Nell'intestazione della pagina, prima del titolo"},
	{2, "Ricerca", "Pagine e testo, ignorando gli accenti, mentre scrivi; Invio apre, Ctrl+Invio in una scheda nuova (Ctrl+K).", "Al centro dell'intestazione"},
	{3, "Preferito", "La stella mette o toglie la pagina dai Preferiti della barra laterale (in TypLORE c'è già, da menu e Ctrl+D).", "Nell'intestazione, a destra"},
	{4, "Schede", "Più pagine aperte insieme. Ctrl+clic su un collegamento la apre in una scheda nuova; Ctrl+T, Ctrl+W, Ctrl+Tab.", "Sotto l'intestazione della vista principale"},
	{5, "Sezioni comprimibili", "La freccia accanto a un titolo comprime la sua sezione fino al titolo dopo, senza elenchi; «Comprimi tutto» nel menu ⋯.", "Accanto a ogni titolo della pagina"},
	{6, "Attività", "Tutte le TODO e DOING della wiki, per pagina; un clic sulla casella le fa DONE.", "Nella barra laterale, e nella pagina"},
	{7, "Riferimenti non collegati", "Le pagine che nominano questa senza [[ ]]: «Collega» mette le parentesi.", "Sotto i Riferimenti"},
	{8, "Rinomina", "Un nuovo nome per la pagina, e tutti i collegamenti a lei aggiornati.", "Nel menu ⋯ della pagina, o doppio clic sul titolo"},
	{9, "Pannello laterale", "Maiusc+clic su un collegamento apre la pagina accanto, senza lasciare questa (la riga di pagine di kiriGO).", "A destra della pagina"},
	{10, "Modelli", "Pagine con la proprietà #prop(modello: …): «Inserisci un modello» ne copia il testo dov'è il cursore.", "Nella barra di formattazione"},
}

type tabPage struct {
	name   string
	folded map[string]bool
	back   []string
	fwd    []string
}

type dummy struct {
	k      kirigo.App
	tabs   kirigo.TabBar
	open   []*tabPage
	query  string
	guide  bool
	favs   map[string]bool
	side   string // the page in the side panel
	tasks  map[string]bool
	marked int // the mark the guide points at, 0 none
}

// appID names the dummy: its group in chiyukiappsrc.
const appID = "typlore-dummy"

func main() {
	kde.SetAppID(appID) // before the first window: born with [App][typlore-dummy]
	d := newDummy()
	mygo.App.WhenReady(func() {
		d.k.Menu = d.menu()
		d.k.NewWindow(mygo.WindowOptions{Title: "TypLORE — prova", Width: 1240, Height: 800})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func newDummy() *dummy {
	d := &dummy{guide: true, favs: map[string]bool{"Indice": true}, tasks: map[string]bool{"DONE scegliere il luogo": true}}
	d.k.Title = "TypLORE"
	d.k.AppID = appID
	d.k.MenuAtStart = true
	d.k.Sidebar = kirigo.Sidebar{Collapsible: true, ToggleAt: kirigo.ToggleLogo, Logo: ui.MustParseSVG([]byte(logo)), Footer: d.footer}
	d.k.HeaderCenter = d.search
	d.tabs.OnNew = func() { d.newTab("Indice") }
	d.tabs.OnClose = func(i int) { d.open = append(d.open[:i], d.open[i+1:]...) }
	d.tabs.OnSelect = func(int) { d.refresh() }
	d.tabs.OnMove = func(from, to int) { // the tabs dragged: the pages follow
		t := d.open[from]
		d.open = append(d.open[:from], d.open[from+1:]...)
		d.open = append(d.open[:to], append([]*tabPage{t}, d.open[to:]...)...)
	}
	d.k.Tabs = &d.tabs // kiriGO draws them under the main view's header
	d.newTab("Scena 1")
	d.newTab("Anna")
	d.tabs.Select(0)
	return d
}

func (d *dummy) newTab(name string) {
	d.open = append(d.open, &tabPage{name: name, folded: map[string]bool{}})
	d.tabs.Tabs = append(d.tabs.Tabs, kirigo.Tab{Title: name, Icon: "text-x-generic", Key: fmt.Sprint("tab-", len(d.open), name)})
	d.tabs.Select(len(d.tabs.Tabs) - 1)
}

func (d *dummy) cur() *tabPage { return d.open[d.tabs.Active] }

// goPage shows name in the active tab, noting where it was for ①.
func (d *dummy) goPage(name string) {
	t := d.cur()
	if name == t.name {
		return
	}
	t.back, t.fwd = append(t.back, t.name), nil
	t.name = name
	d.refresh()
}

// follow is a click on a link: here, in a new tab (Ctrl), beside (Shift).
func (d *dummy) follow(name string, mods ui.Modifiers) {
	switch {
	case mods&ui.Ctrl != 0:
		d.newTab(name)
	case mods&ui.Shift != 0:
		d.side = name
		d.refresh()
	default:
		d.goPage(name)
	}
}

func (d *dummy) refresh() {
	t := d.cur()
	d.tabs.Tabs[d.tabs.Active].Title = t.name
	pages := []*kirigo.Page{d.mainPage()}
	d.k.Pages.ReplaceAll(pages[0])
	if d.side != "" {
		d.k.Pages.Push(d.sidePage(d.side))
	}
	d.drawer()
	if d.k.Window != nil {
		d.k.Window.Invalidate()
	}
}

func (d *dummy) drawer() {
	dr := []kirigo.Action{
		{Text: "Tutte le pagine", Icon: "view-list-text", Do: func() { d.goPage("Indice") }},
		{Text: "Attività ⑥", Icon: "view-task", Do: func() { d.marked = 6; d.refresh() }},
		{Text: "Tag", Icon: "tag"},
		{Text: "Vista grafo", Icon: "distribute-graph"},
		{Text: "Preferiti", Heading: true, Key: "fav-h"},
	}
	for _, n := range []string{"Indice", "Scena 1", "Anna", "Luca", "Il faro"} {
		if d.favs[n] {
			dr = append(dr, kirigo.Action{Text: n, Icon: "starred", Key: "fav-" + n, Checked: d.cur().name == n, Do: func() { d.goPage(n) }})
		}
	}
	d.k.Drawer = dr
}

func (d *dummy) menu() *mygo.Menu {
	click := func(f func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { f(); d.refresh() }
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: "File", Submenu: []*mygo.MenuItem{
			{Label: "Nuova scheda", Accelerator: "CmdOrCtrl+T", Click: click(func() { d.newTab("Indice") })},
			{Label: "Chiudi la scheda", Accelerator: "CmdOrCtrl+W", Click: click(func() { d.tabs.Close(d.tabs.Active) })},
			{Label: "Scheda seguente", Accelerator: "CmdOrCtrl+Tab", Click: click(d.tabs.Next)},
			{Label: "Scheda precedente", Accelerator: "CmdOrCtrl+Shift+Tab", Click: click(d.tabs.Prev)},
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		}},
		{Label: "Vai", Submenu: []*mygo.MenuItem{
			{Label: "Indietro", Accelerator: "Alt+Left", Click: click(d.back)},
			{Label: "Avanti", Accelerator: "Alt+Right", Click: click(d.forward)},
		}},
		{Label: "Aiuto", Submenu: []*mygo.MenuItem{
			{Label: "Guida ai numeri", Accelerator: "F1", Click: click(func() { d.guide = !d.guide })},
			{Label: settingsName + "…", Accelerator: "CmdOrCtrl+,", Click: click(d.openSettings)},
		}},
	})
}

func (d *dummy) back() {
	t := d.cur()
	if len(t.back) == 0 {
		return
	}
	t.fwd = append(t.fwd, t.name)
	t.name, t.back = t.back[len(t.back)-1], t.back[:len(t.back)-1]
	d.refresh()
}

func (d *dummy) forward() {
	t := d.cur()
	if len(t.fwd) == 0 {
		return
	}
	t.back = append(t.back, t.name)
	t.name, t.fwd = t.fwd[len(t.fwd)-1], t.fwd[:len(t.fwd)-1]
	d.refresh()
}

// badge is a mark's number, in the accent, where its piece is; a click
// shows it in the guide.
func (d *dummy) badge(c *ui.Context, pal kirigo.Palette, n int) {
	b := ui.ButtonBase(c.Key(fmt.Sprint("badge-", n))).Size(20, 20).Radius(10).Center().Shrink(0).
		Background(pal.Accent).Cursor(ui.CursorPointer).Label(marks[n-1].title).Tooltip(marks[n-1].title)
	if d.marked == n {
		b.BorderWidth(2).BorderColor(pal.Text)
	}
	b.Children(func() { ui.Text(c, fmt.Sprint(n)).FontSize(11).Bold().TextColor(pal.AccentText) })
	if b.Clicked() {
		d.marked, d.guide = n, true
		d.refresh()
	}
}

// search is ②, at the header's middle.
func (d *dummy) search(c *ui.Context) {
	pal := d.k.Palette()
	ui.Row(c).Gap(6).AlignItems(ui.Center).Grow(1).Children(func() {
		d.badge(c, pal, 2)
		ui.TextInput(c.Key("search"), &d.query).Placeholder("Cerca pagine e testo (Ctrl+K)").Grow(1)
	})
}

func (d *dummy) footer(c *ui.Context, collapsed bool) {
	guide, settings := "Guida ai numeri", settingsName
	if collapsed {
		guide, settings = "?", "⚙"
	}
	if ui.Button(c.Key("guide"), guide).Tooltip("Guida ai numeri (F1)").Clicked() {
		d.guide = !d.guide
		d.refresh()
	}
	if ui.Button(c.Key("settings"), settings).Tooltip(settingsName).Clicked() {
		d.openSettings()
	}
}

// settingsName is the tab of the settings and the app's information.
const settingsName = "Impostazioni e info"

// openSettings shows the settings in their tab, opened where there is none.
func (d *dummy) openSettings() {
	for i, t := range d.open {
		if t.name == settingsName {
			d.tabs.Select(i)
			return
		}
	}
	d.newTab(settingsName)
	d.tabs.Tabs[len(d.tabs.Tabs)-1].Icon = "configure"
}

// settingsContent is a made-up settings page with the app's information
// at its end, as TypLORE's would be.
func (d *dummy) settingsContent(c *ui.Context, pc *kirigo.PageContext) {
	pal := pc.Palette
	text := func(s string) { ui.Text(c, s).TextColor(pal.ViewText) }
	kirigo.FormLayout(c, pc, func(f *kirigo.Form) {
		f.Section("Wiki")
		f.Row("Cartella", func() { text("~/Documenti/TypLORE"); ui.Spacer(c); ui.Button(c, "Apri") })
		f.Row("Journal", func() { on := false; ui.Switch(c, &on) })
		f.Row("Versioni", func() { on := true; ui.Switch(c, &on) })
		f.Section("Importa")
		f.Row("Grafo di Logseq", func() { ui.Button(c, "Scegli…") })
		f.Section("Tastiera")
		f.Row("Scorciatoie", func() { ui.Button(c, "Modifica…") })
		f.Section("Informazioni")
		f.Row("TypLORE", func() { text("0.2.0 · una wiki come la vecchia Logseq, scritta in Typst") })
		f.Row("Typst", func() { text("0.15.1") })
		f.Row("Fatta con", func() { text("libchiyuki (kiriGO), MyGO, go-git") })
		f.Row("Licenza", func() { text("MIT") })
		f.Row("Sorgenti", func() { ui.Button(c, "Apri su GitHub") })
	})
}

// mainPage is the main view: the page of the active tab (kiriGO draws the
// tabs ④ under its header).
func (d *dummy) mainPage() *kirigo.Page {
	t := d.cur()
	p := pages[t.name]
	star := "non-starred"
	if d.favs[t.name] {
		star = "starred"
	}
	return &kirigo.Page{
		Title: t.name,
		Key:   "main",
		Bare:  true,
		Leading: []kirigo.Action{
			{Text: "Indietro (Alt+←) ①", Icon: "go-previous", Do: d.back},
			{Text: "Avanti (Alt+→) ①", Icon: "go-next", Do: d.forward},
		},
		Actions: []kirigo.Action{
			{Text: "Preferito ③", Icon: star, Checked: d.favs[t.name], Do: func() { d.favs[t.name] = !d.favs[t.name]; d.refresh() }},
			{Text: "Modifica", Icon: "document-edit"},
			{Text: "Altro", Icon: "overflow-menu", Menu: func(m *ui.Menu) {
				m.Item("Comprimi tutto ⑤")
				m.Item("Rinomina… ⑧")
				m.Item("Cronologia…")
				m.Item("Elimina la pagina…")
			}},
		},
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			pal := pc.Palette
			ui.Row(c.Key("body")).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Background(pal.View).Children(func() {
				ui.Scroll(c.Key("page-scroll")).Grow(1).Padding(24, 32).Gap(14).Children(func() {
					d.results(c, pc)
					ui.Row(c.Key("header-marks")).Gap(6).AlignItems(ui.Center).Children(func() {
						ui.Text(c, "↑ nell'intestazione:").FontSize(12).TextColor(pal.MutedText)
						d.badge(c, pal, 1)
						ui.Text(c, "← → prima del titolo").FontSize(12).TextColor(pal.MutedText)
						d.badge(c, pal, 3)
						ui.Text(c, "la stella a destra").FontSize(12).TextColor(pal.MutedText)
						d.badge(c, pal, 4)
						ui.Text(c, "le schede, sotto l'intestazione").FontSize(12).TextColor(pal.MutedText)
					})
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Text(c, t.name).FontSize(24).Bold().TextColor(pal.ViewText)
						d.badge(c, pal, 8)
					})
					if t.name == settingsName {
						d.settingsContent(c, pc)
						return
					}
					if p == nil {
						ui.Text(c, "Pagina nuova, ancora vuota.").TextColor(pal.MutedText)
						return
					}
					d.content(c, pc, t, p)
				})
				if d.guide {
					d.guidePanel(c, pc)
				}
			})
		},
	}
}

// results are ②'s, over the page while there is a query.
func (d *dummy) results(c *ui.Context, pc *kirigo.PageContext) {
	q := strings.ToLower(strings.TrimSpace(d.query))
	if q == "" {
		return
	}
	pal := pc.Palette
	kirigo.Card(c.Key("results"), pc, func() {
		ui.Text(c, "Risultati per «"+d.query+"» — Invio apre, Ctrl+Invio in una scheda nuova").FontSize(12).TextColor(pal.MutedText)
		found := 0
		for _, name := range []string{"Indice", "Scena 1", "Anna", "Luca", "Il faro"} {
			p := pages[name]
			hit := strings.Contains(strings.ToLower(name), q)
			snippet := ""
			for _, s := range p.sections {
				for _, l := range s.lines {
					if strings.Contains(strings.ToLower(l), q) {
						hit, snippet = true, l
					}
				}
			}
			if !hit {
				continue
			}
			found++
			b := ui.ButtonBase(c.Key("res-" + name)).Column().Padding(6).Radius(6).Cursor(ui.CursorPointer)
			if b.Hovered() {
				b.Background(pal.Hover.Alpha(0.3))
			}
			b.Children(func() {
				ui.Text(c, name).Bold().TextColor(pal.ViewText)
				if snippet != "" {
					ui.Text(c, strings.ReplaceAll(strings.ReplaceAll(snippet, "[[", ""), "]]", "")).FontSize(12).TextColor(pal.MutedText)
				}
			})
			if b.Clicked() {
				d.query = ""
				d.follow(name, b.ClickModifiers())
			}
		}
		if found == 0 {
			ui.Text(c, "Nessuna pagina. Invio la crea.").TextColor(pal.MutedText)
		}
	})
}

// content draws a made-up page: sections ⑤, tasks ⑥, references, ⑦.
func (d *dummy) content(c *ui.Context, pc *kirigo.PageContext, t *tabPage, p *page) {
	pal := pc.Palette
	skipBelow := 0 // the level of the folded section being skipped
	for i, s := range p.sections {
		if skipBelow > 0 && s.level > skipBelow {
			continue
		}
		skipBelow = 0
		folded := t.folded[s.title]
		ui.Row(c.Key(fmt.Sprint("sec-", i))).Gap(6).AlignItems(ui.Center).Children(func() {
			arrow := "▾"
			if folded {
				arrow = "▸"
			}
			b := ui.ButtonBase(c.Key("fold")).Size(22, 22).Radius(4).Center().Cursor(ui.CursorPointer).
				Label("Comprimi la sezione").Tooltip("Comprimi o espandi la sezione")
			if b.Hovered() {
				b.Background(pal.Hover.Alpha(0.35))
			}
			b.Children(func() { ui.Text(c, arrow).FontSize(15).TextColor(pal.MutedText) })
			if b.Clicked() {
				t.folded[s.title] = !folded
			}
			size := float32(19)
			if s.level > 1 {
				size = 16
			}
			ui.Text(c, s.title).FontSize(size).Bold().TextColor(pal.ViewText)
			if i == 0 {
				d.badge(c, pal, 5)
			}
		})
		if folded {
			ui.Text(c.Key(fmt.Sprint("folded-", i)), "…").TextColor(pal.MutedText).Padding(0, 0, 0, 28)
			skipBelow = s.level
			continue
		}
		ui.Column(c.Key(fmt.Sprint("body-", i))).Gap(6).Padding(0, 0, 0, 28).Children(func() {
			for j, l := range s.lines {
				d.line(c.Key(fmt.Sprint("l-", j)), pal, l)
			}
			for j, task := range s.tasks {
				done := d.tasks[task] || strings.HasPrefix(task, "DONE")
				ui.Row(c.Key(fmt.Sprint("t-", j))).Gap(8).AlignItems(ui.Center).Children(func() {
					if ui.Checkbox(c, &done, "").Changed() {
						d.tasks[task] = done
					}
					label := strings.TrimPrefix(strings.TrimPrefix(task, "TODO "), "DONE ")
					state := "TODO"
					if done {
						state = "DONE"
					}
					ui.Text(c, state).FontSize(11).Bold().TextColor(pal.Accent)
					txt := ui.Text(c, label).TextColor(pal.ViewText)
					if done {
						txt.TextColor(pal.MutedText)
					}
					if j == 0 {
						d.badge(c, pal, 6)
					}
				})
			}
		})
	}
	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "Modelli").FontSize(12).TextColor(pal.MutedText)
		ui.Button(c, "Inserisci un modello…")
		d.badge(c, pal, 10)
	})
	kirigo.Heading(c, pc, fmt.Sprintf("Riferimenti (%d)", len(p.backs)), 4)
	for _, b := range p.backs {
		card := kirigo.Card(c.Key("back-"+b), pc, func() { ui.Text(c, b).TextColor(pal.ViewText) }).Cursor(ui.CursorPointer)
		if card.Clicked() {
			d.follow(b, card.ClickModifiers())
		}
	}
	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		kirigo.Heading(c, pc, fmt.Sprintf("Riferimenti non collegati (%d)", len(p.unlinked)), 4)
		d.badge(c, pal, 7)
	})
	for _, u := range p.unlinked {
		kirigo.Card(c.Key("unl-"+u), pc, func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).Children(func() {
					ui.Text(c, u).TextColor(pal.ViewText)
					ui.Text(c, "«…come in Scena 1, il molo è…»").FontSize(12).TextColor(pal.MutedText)
				})
				ui.Button(c, "Collega")
			})
		})
	}
	if len(p.unlinked) == 0 {
		ui.Text(c, "Nessuna pagina nomina questa senza collegarla.").TextColor(pal.MutedText)
	}
}

// line draws a line of text with its [[links]] as buttons: a click
// follows, Ctrl in a new tab ④, Shift beside ⑨.
func (d *dummy) line(c *ui.Context, pal kirigo.Palette, l string) {
	ui.Row(c).Wrap().Gap(4).AlignItems(ui.Center).Children(func() {
		k := 0
		for l != "" {
			i := strings.Index(l, "[[")
			j := strings.Index(l, "]]")
			if i < 0 || j < i {
				ui.Text(c.Key(fmt.Sprint("t", k)), strings.TrimSpace(l)).TextColor(pal.ViewText).Shrink(1)
				break
			}
			if i > 0 {
				ui.Text(c.Key(fmt.Sprint("t", k)), strings.TrimSpace(l[:i])).TextColor(pal.ViewText).NoWrap()
			}
			name := l[i+2 : j]
			b := ui.ButtonBase(c.Key(fmt.Sprint("a", k))).Cursor(ui.CursorPointer).Label(name).
				Tooltip("Clic: apri · Ctrl+clic: in una scheda nuova · Maiusc+clic: accanto")
			b.Children(func() { ui.Text(c, name).TextColor(pal.Link) })
			if b.Clicked() {
				d.follow(name, b.ClickModifiers())
			}
			l = l[j+2:]
			k++
		}
	})
}

// sidePage is ⑨: a page beside the main one.
func (d *dummy) sidePage(name string) *kirigo.Page {
	return &kirigo.Page{
		Title: name,
		Key:   "side",
		Actions: []kirigo.Action{
			{Text: "Apri in una scheda", Icon: "tab-new", Do: func() { d.side = ""; d.newTab(name) }},
			{Text: "Chiudi", Icon: "window-close", Do: func() { d.side = ""; d.refresh() }},
		},
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			pal := pc.Palette
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Pannello laterale").FontSize(12).TextColor(pal.MutedText)
				d.badge(c, pal, 9)
			})
			if p := pages[name]; p != nil {
				for i, s := range p.sections {
					ui.Text(c.Key(fmt.Sprint("s", i)), s.title).Bold().TextColor(pal.ViewText)
					for j, l := range s.lines {
						d.line(c.Key(fmt.Sprint("s", i, "l", j)), pal, l)
					}
				}
			}
		},
	}
}

// guidePanel is the guide, at the right of the main view: what each
// number is and where it goes.
func (d *dummy) guidePanel(c *ui.Context, pc *kirigo.PageContext) {
	pal := pc.Palette
	ui.Scroll(c.Key("guide")).Width(400).Shrink(0).Padding(16).Gap(10).Background(pal.Window).
		BorderWidth(0, 0, 0, 1).BorderColor(pal.Separator).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Guida ai numeri").FontSize(16).Bold().TextColor(pal.Text).Grow(1)
			if ui.Button(c, "Chiudi").Clicked() {
				d.guide = false
				d.refresh()
			}
		})
		ui.Text(c, "Quello che manca a TypLORE, al posto dove andrebbe. Fai clic su un numero, nella finestra o qui.").
			TextColor(pal.MutedText).FontSize(13)
		for _, m := range marks {
			card := kirigo.Card(c.Key(fmt.Sprint("m", m.n)), pc, func() {
				ui.Row(c).Gap(10).Children(func() {
					d.badge(c.Key("g"), pal, m.n)
					ui.Column(c).Gap(2).Grow(1).Shrink(1).MinWidth(0).Children(func() {
						ui.Text(c, m.title).Bold().TextColor(pal.ViewText)
						ui.Text(c, m.what).TextColor(pal.ViewText).FontSize(13)
						ui.Text(c, "Dove: "+m.where).TextColor(pal.MutedText).FontSize(12)
					})
				})
			})
			if d.marked == m.n {
				card.Border(2, pal.Accent)
			}
		}
	})
}

const logo = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M2.5 3.5a1 1 0 0 1 1-1h12a1 1 0 0 1 1 1v1.5a1 1 0 0 1-1 1h-4.25v14.5a1 1 0 0 1-1 1H8.75a1 1 0 0 1-1-1V6H3.5a1 1 0 0 1-1-1z"/><circle fill="currentColor" cx="15" cy="11.5" r="1.75"/><rect fill="currentColor" x="18" y="10.5" width="4" height="2" rx="1"/><circle fill="currentColor" cx="15" cy="17.5" r="1.75"/><rect fill="currentColor" x="18" y="16.5" width="4" height="2" rx="1"/></svg>`
