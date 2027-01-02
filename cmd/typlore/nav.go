package main

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
	"github.com/Kasull-454/typlore/core/wiki"
)

// place is where a tab is: a wiki page, or a page of the app (all, tags,
// graph, tasks, settings).
type place struct {
	page    string
	section string
}

// tab is what a tab of the window shows, and where it was before and
// after, as a browser's tab.
type tab struct {
	here      place
	back, fwd []place
}

// maxBack is how far back a tab remembers.
const maxBack = 100

// cur is the active tab.
func (a *app) cur() *tab {
	if len(a.tabStates) == 0 {
		a.tabStates = []*tab{{}}
		a.tabs.Tabs = []kirigo.Tab{{Title: "TypLORE", Key: a.tabKey()}}
		a.tabs.Active = 0
	}
	return a.tabStates[a.tabs.Active]
}

func (a *app) tabKey() string {
	a.tabSeq++
	return "tab-" + itoa(a.tabSeq)
}

// setupTabs gives the window its tab bar, under the main view's header.
func (a *app) setupTabs() {
	a.tabs.OnNew = func() { a.newTab(place{}) }
	a.tabs.OnClose = func(i int) {
		a.tabStates = append(a.tabStates[:i], a.tabStates[i+1:]...)
	}
	a.tabs.OnSelect = func(int) { a.goPlace(a.cur().here) }
	a.tabs.OnMove = func(from, to int) {
		t := a.tabStates[from]
		a.tabStates = append(a.tabStates[:from], a.tabStates[from+1:]...)
		a.tabStates = append(a.tabStates[:to], append([]*tab{t}, a.tabStates[to:]...)...)
	}
	a.k.Tabs = &a.tabs
}

// newTab opens a tab at pl, the home page where pl is none.
func (a *app) newTab(pl place) {
	a.cur() // the first one, if there is none yet
	a.leaveEditing()
	a.tabStates = append(a.tabStates, &tab{})
	a.tabs.Tabs = append(a.tabs.Tabs, kirigo.Tab{Title: "…", Key: a.tabKey()})
	a.tabs.Active = len(a.tabs.Tabs) - 1
	if pl == (place{}) || !a.goPlace(pl) {
		a.home()
	} else {
		a.cur().here = pl
		a.titleTab()
	}
}

// closeTab closes the active tab (Ctrl+W).
func (a *app) closeTab() {
	a.leaveEditing()
	a.tabs.Close(a.tabs.Active)
}

// titleTab puts what the active tab shows in its title and icon.
func (a *app) titleTab() {
	t := &a.tabs.Tabs[a.tabs.Active]
	pl := a.cur().here
	switch {
	case pl.page != "":
		t.Title, t.Icon = pl.page, "text-x-generic"
		if p := a.w.Page(pl.page); p != nil && p.Journal {
			t.Icon = "view-calendar-day"
		}
	default:
		t.Title, t.Icon = sectionTitles[pl.section], sectionIcons[pl.section]
	}
}

var sectionTitles = map[string]string{
	"all": "Tutte le pagine", "tags": "Tag", "graph": "Vista grafo", "tasks": "Attività", "settings": settingsTitle,
}

var sectionIcons = map[string]string{
	"all": "view-list-text", "tags": "tag", "graph": "", "tasks": "view-task", "settings": "configure",
}

// visit notes that the active tab is at pl now, as a browser does: what
// was ahead is forgotten.
func (a *app) visit(pl place) {
	t := a.cur()
	if a.navigating || pl == t.here {
		a.titleTab()
		return
	}
	if t.here != (place{}) {
		t.back = append(t.back, t.here)
		if len(t.back) > maxBack {
			t.back = t.back[len(t.back)-maxBack:]
		}
	}
	t.fwd = nil
	t.here = pl
	a.titleTab()
}

// goBack goes where the tab was before, goForward where it went after
// that, as a browser's buttons (Alt+← and Alt+→).
func (a *app) goBack() {
	t := a.cur()
	for len(t.back) > 0 {
		pl := t.back[len(t.back)-1]
		t.back = t.back[:len(t.back)-1]
		if a.goPlace(pl) {
			t.fwd = append(t.fwd, t.here)
			t.here = pl
			a.titleTab()
			return
		}
	}
}

func (a *app) goForward() {
	t := a.cur()
	for len(t.fwd) > 0 {
		pl := t.fwd[len(t.fwd)-1]
		t.fwd = t.fwd[:len(t.fwd)-1]
		if a.goPlace(pl) {
			t.back = append(t.back, t.here)
			t.here = pl
			a.titleTab()
			return
		}
	}
}

// goPlace shows pl in the active tab without noting it; false where it is
// no more (a page deleted meanwhile).
func (a *app) goPlace(pl place) bool {
	a.navigating = true
	defer func() { a.navigating = false }()
	if pl.page != "" {
		p := a.w.Page(pl.page)
		if p == nil {
			return false
		}
		a.section = "page"
		a.open(p, true)
		return true
	}
	switch pl.section {
	case "all":
		a.show("all", a.allPages())
	case "tags":
		a.show("tags", a.tagsPage())
	case "graph":
		a.show("graph", a.graphPage())
	case "tasks":
		a.show("tasks", a.tasksPage())
	case "settings": // a tab of an older TypLORE: the settings are a window now
		a.openSettings()
		return false
	default:
		return false
	}
	return true
}

// navActions are the main view's buttons before its title: Indietro and
// Avanti.
func (a *app) navActions() []kirigo.Action {
	return []kirigo.Action{
		{Text: "Indietro (Alt+←)", Icon: "go-previous", Do: a.goBack},
		{Text: "Avanti (Alt+→)", Icon: "go-next", Do: a.goForward},
	}
}

// openWith opens page p as a click with mods asks: Ctrl in a new tab,
// Shift beside (the side panel), else in this tab.
func (a *app) openWith(p *wiki.Page, mods ui.Modifiers) {
	switch {
	case mods&ui.Ctrl != 0:
		a.newTab(place{page: p.Name})
	case mods&ui.Shift != 0:
		a.openSide(p)
	default:
		a.open(p, true)
	}
}

// openNameWith is openWith of the page named name, made where missing.
func (a *app) openNameWith(name string, mods ui.Modifiers) {
	p, err := a.w.Ensure(name)
	if err != nil {
		a.notice = err.Error()
		return
	}
	a.openWith(p, mods)
}

// openSide shows p beside the main view, in the row of pages, in place of
// the side page there was.
func (a *app) openSide(p *wiki.Page) {
	for a.k.Pages.Depth() > 1 {
		a.k.Pages.Pop()
	}
	a.k.Pages.Push(a.page(p))
	a.sync()
}

// openToday is the journal's page in the active tab.
func (a *app) openToday() { a.openJournal(time.Now()) }
