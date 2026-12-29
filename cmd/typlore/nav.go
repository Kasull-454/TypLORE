package main

// place is where the window is: a wiki page, or a page of the app (all,
// tags, graph, settings).
type place struct {
	page    string
	section string
}

// maxBack is how far back the window remembers.
const maxBack = 100

// visit notes that the window is at pl now, as a browser does: what was
// ahead is forgotten.
func (a *app) visit(pl place) {
	if a.navigating || pl == a.here {
		return
	}
	if a.here != (place{}) {
		a.back = append(a.back, a.here)
		if len(a.back) > maxBack {
			a.back = a.back[len(a.back)-maxBack:]
		}
	}
	a.fwd = nil
	a.here = pl
}

// goBack goes where the window was before, goForward where it went after
// that, as a browser's buttons (Alt+← and Alt+→).
func (a *app) goBack() {
	for len(a.back) > 0 {
		pl := a.back[len(a.back)-1]
		a.back = a.back[:len(a.back)-1]
		if a.goPlace(pl) {
			a.fwd = append(a.fwd, a.here)
			a.here = pl
			return
		}
	}
}

func (a *app) goForward() {
	for len(a.fwd) > 0 {
		pl := a.fwd[len(a.fwd)-1]
		a.fwd = a.fwd[:len(a.fwd)-1]
		if a.goPlace(pl) {
			a.back = append(a.back, a.here)
			a.here = pl
			return
		}
	}
}

// goPlace shows pl without noting it; false where it is no more (a page
// deleted meanwhile).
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
	case "settings":
		a.show("settings", a.settingsPage())
	default:
		return false
	}
	return true
}
