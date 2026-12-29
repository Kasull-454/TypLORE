// Command typlore is TypLORE: a wiki as the old Logseq's, pages and
// journals as files on disk, written in Typst and shown as Typst makes
// them, in a kiriGO window.
//
//	typlore [cartella]   // se no $TYPLORE_DIR, se no ~/Documenti/TypLORE
package main

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
	"github.com/Kasull-454/typlore/core/history"
	"github.com/Kasull-454/typlore/core/render"
	"github.com/Kasull-454/typlore/core/wiki"
)

//go:embed icons/typlore.svg
var logoSVG []byte

// appIcon is the window's icon, the menu's typlore icon.
//
//go:embed icons/typlore-256.png
var appIcon []byte

// graphIcon is the graph view's icon: the icon themes have none for it.
//
//go:embed icons/graph.svg
var graphSVG []byte

var graphIcon = ui.MustParseSVG(graphSVG)

// pic is an image of a page, decoded, and its box in the SVG's viewBox.
type pic struct {
	src        ui.ImageSource
	x, y, w, h float64
}

// shown is a page's picture: the SVG typst made of src, or its error.
type shown struct {
	src   string
	svg   *ui.SVG
	links []render.Link // where the SVG's links are, in its viewBox
	pics  []pic         // its images, which MyGO's SVG does not draw
	vw    float64       // the viewBox's width
	err   error
	busy  bool
}

type app struct {
	k  kirigo.App
	w  *wiki.Wiki
	r  *render.Renderer
	pg *wiki.Page // the page being read or written

	editing  bool
	draft    string
	dirty    bool
	debounce *time.Timer
	lastEdit time.Time
	sel      [2]int // the editor's selection, in runes
	setSel   bool   // sel goes to the editor in the next frame

	toolbar bool       // the formatting bar is shown
	comp    completion // the names that complete what is typed

	scrollTo string                  // the section of a.pg to show, once its picture has it
	deleting *wiki.Page              // the page whose deletion waits for a yes
	trash    func(path string) error // the system's trash: mygo.Shell.TrashItem
	hist     *history.Repo           // the pages' versions; nil where off
	imp      importState             // an import from Logseq
	notice   string                  // a message over the page, as an error deleting

	mu    sync.Mutex
	shown map[string]*shown // by page path
	look  string            // the colors the SVGs were made in

	kpages     map[string]*kirigo.Page // the pages' pages in the row, by path
	section    string
	goTo       string
	recent     recent
	favs       nameList // the sidebar's Preferiti
	here       place    // where the window is, for Indietro and Avanti
	back, fwd  []place
	navigating bool
	graph      graph
	prefs      settings // the settings page
	opts       prefs    // the app's settings, in typlorerc
	keysOpen   bool     // the shortcuts' dialog is open
	capturing  string   // the command whose shortcut is being pressed
}

func main() {
	root := os.Getenv("TYPLORE_DIR")
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	if root == "" {
		home, _ := os.UserHomeDir()
		root = filepath.Join(home, "Documenti", "TypLORE")
	}
	w, err := wiki.Open(root)
	if err != nil {
		log.Fatal(err)
	}
	mygo.App.SetName("typlore") // the window's class: typlore.desktop's StartupWMClass
	a := newApp(w)
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		if a.hist != nil {
			a.hist.Flush() // the saves of the last seconds
		}
	})
	a.home()
	mygo.App.WhenReady(func() {
		a.k.Menu = a.menu()
		win := a.k.NewWindow(mygo.WindowOptions{Title: "TypLORE", Width: 1100, Height: 760})
		if err := win.SetIcon(appIcon); err != nil {
			log.Print(err)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func newApp(w *wiki.Wiki) *app {
	a := &app{w: w, r: render.New(w.Root), shown: map[string]*shown{}, kpages: map[string]*kirigo.Page{}, trash: mygo.Shell.TrashItem}
	a.recent.load(w.Root)
	a.favs.loadFile(w.Root, "preferiti", 0, false)
	a.opts = loadPrefs(prefsFile())
	a.startHistory()
	a.k.Title = "TypLORE"
	a.k.AppID = "typlore"
	// the app's menu (≡) at the top left of the pages, beside the sidebar,
	// as in the other kiriGO apps: not among the window's buttons
	a.k.MenuAtStart = true
	a.k.Sidebar = kirigo.Sidebar{
		Logo:        ui.MustParseSVG(logoSVG),
		Collapsible: true,
		ToggleAt:    kirigo.ToggleLogo,
		Footer:      a.sidebarFooter,
	}
	return a
}

func (a *app) invalidate() {
	if a.k.Window != nil {
		a.k.Window.Invalidate()
	}
}

// ---- navigation -----------------------------------------------------------

func (a *app) openJournal(d time.Time) {
	p, err := a.w.Journal(d)
	if err != nil {
		log.Print(err)
		return
	}
	a.section = "journal"
	a.open(p, true)
}

// open shows page p, alone in the row when root, else after the page
// that led to it.
func (a *app) open(p *wiki.Page, root bool) {
	a.leaveEditing()
	a.pg = p
	a.recent.add(p.Name)
	a.visit(place{page: p.Name})
	if root {
		a.kpages = map[string]*kirigo.Page{}
	}
	page := a.page(p)
	if root || a.k.Pages.Depth() == 0 {
		a.k.Pages.ReplaceAll(page)
	} else {
		a.k.Pages.PushAfter(a.k.Pages.Top(), page)
	}
	a.drawer()
	a.sync()
}

func (a *app) openName(name string) {
	p, err := a.w.Ensure(name)
	if err != nil {
		log.Print(err)
		return
	}
	a.open(p, false)
}

// show puts a page that is not a wiki page alone in the row.
func (a *app) show(section string, p *kirigo.Page) {
	a.leaveEditing()
	a.section = section
	a.visit(place{section: section})
	a.kpages = map[string]*kirigo.Page{}
	a.k.Pages.ReplaceAll(p)
	a.drawer()
}

func (a *app) drawer() {
	entries := []struct {
		text, icon, key string
		do              func()
		svg             *ui.SVG
	}{
		{"Journal di oggi", "view-calendar-day", "journal", func() { a.openJournal(time.Now()) }, nil},
		{"Tutte le pagine", "view-list-text", "all", func() { a.show("all", a.allPages()) }, nil},
		{"Tag", "tag", "tags", func() { a.show("tags", a.tagsPage()) }, nil},
		{"Vista grafo", "", "graph", func() { a.show("graph", a.graphPage()) }, graphIcon},
	}
	d := a.k.Drawer[:0]
	for _, e := range entries {
		if e.key == "journal" && !a.opts.journal {
			continue
		}
		d = append(d, kirigo.Action{Text: e.text, Icon: e.icon, SVG: e.svg, Checked: a.section == e.key, Do: e.do})
	}
	if names := a.favs.names(); len(names) > 0 {
		d = append(d, kirigo.Action{Text: "Preferiti", Heading: true, Key: "favs-heading"})
		for _, name := range names {
			current := a.pg != nil && a.section != "settings" && a.section != "graph" && a.section != "all" && a.section != "tags" && a.pg.Name == name
			d = append(d, kirigo.Action{
				Text: name, Icon: "starred", Key: "fav-" + name, Checked: current,
				Do: func() {
					if p := a.w.Page(name); p != nil {
						a.section = "fav"
						a.open(p, true)
					}
				},
				Menu: func(m *ui.Menu) {
					if m.Item("Togli dai preferiti").Chosen() {
						a.favs.remove(name)
						a.drawer()
					}
				},
			})
		}
	}
	if names := a.recent.names(); len(names) > 0 {
		d = append(d, kirigo.Action{Text: "Recenti", Heading: true, Key: "recent-heading"})
		for _, name := range names {
			current := a.pg != nil && a.section != "settings" && a.section != "graph" && a.pg.Name == name
			d = append(d, kirigo.Action{
				Text: name, Icon: "document-open-recent", Key: "recent-" + name, Checked: current,
				Do: func() {
					if p := a.w.Page(name); p != nil {
						a.section = "recent"
						a.open(p, true)
					}
				},
				Menu: func(m *ui.Menu) {
					if m.Item("Togli dai recenti").Chosen() {
						a.recent.remove(name)
						a.drawer()
					}
				},
			})
		}
	}
	a.k.Drawer = d
	a.invalidate()
}

// sidebarFooter is the settings' button at the sidebar's bottom.
func (a *app) sidebarFooter(c *ui.Context, collapsed bool) {
	pal := a.k.Palette()
	b := ui.ButtonBase(c.Key("settings-button")).Height(34).Radius(6).Padding(0, 8).Gap(8).AlignItems(ui.Center).
		Label("Impostazioni").Tooltip("Impostazioni").Cursor(ui.CursorPointer).TextColor(pal.Text)
	if collapsed {
		b.Width(34).Padding(0).Justify(ui.Center)
	}
	if a.section == "settings" {
		b.Background(pal.Accent.Alpha(0.25))
	} else if b.Hovered() {
		b.Background(pal.Hover.Alpha(0.35))
	}
	b.Children(func() {
		if svg := kirigo.Icon("configure", 16); svg != nil {
			ui.Icon(c, svg).Size(16, 16)
		}
		if !collapsed {
			ui.Text(c, "Impostazioni")
		}
	})
	if b.Clicked() {
		a.show("settings", a.settingsPage())
	}
}

func (a *app) menu() *mygo.Menu {
	click := func(f func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { f() }
	}
	// key is the command's shortcut; none while one is being recorded,
	// so that the keys pressed reach the dialog
	key := func(id string) string {
		if a.capturing != "" {
			return ""
		}
		return a.opts.key(id)
	}
	item := func(id string, do func()) *mygo.MenuItem {
		label := ""
		for _, c := range commands {
			if c.id == id {
				label = c.label
			}
		}
		if id == "settings" {
			label += "…"
		}
		return &mygo.MenuItem{Label: label, Accelerator: key(id), Click: click(do)}
	}
	file := []*mygo.MenuItem{}
	if a.opts.journal {
		file = append(file, item("journal", func() { a.openJournal(time.Now()) }))
	}
	file = append(file,
		item("all", func() { a.show("all", a.allPages()) }),
		item("graph", func() { a.show("graph", a.graphPage()) }),
		mygo.Separator(),
		item("save", a.save),
		mygo.Separator(),
		item("settings", func() { a.show("settings", a.settingsPage()) }),
		&mygo.MenuItem{Role: mygo.RoleQuit},
	)
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: "File", Submenu: file},
		{Label: "Modifica", Submenu: []*mygo.MenuItem{
			item("edit", a.toggleEditing),
			item("toolbar", a.toggleToolbar),
			item("favorite", func() { a.toggleFavorite(a.pg) }),
		}},
		{Label: "Vai", Submenu: []*mygo.MenuItem{
			item("back", a.goBack),
			item("forward", a.goForward),
		}},
		{Label: "Visualizza", Submenu: []*mygo.MenuItem{
			item("sidebar", func() { a.k.Sidebar.Toggle(); a.invalidate() }),
			{Role: mygo.RoleToggleFullScreen},
		}},
	})
}

// remenu puts the menu again, after a change of the journals or the
// shortcuts.
func (a *app) remenu() {
	if a.k.Window != nil {
		a.k.SetMenu(a.menu())
	} else {
		a.k.Menu = a.menu()
	}
	a.invalidate()
}

// home is the first page: today's journal, or with no journals the page
// opened last, else every page.
func (a *app) home() {
	if a.opts.journal {
		a.openJournal(time.Now())
		return
	}
	for _, name := range a.recent.names() {
		if p := a.w.Page(name); p != nil {
			a.section = "recent"
			a.open(p, true)
			return
		}
	}
	a.show("all", a.allPages())
}

func hex(c ui.Color) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }
