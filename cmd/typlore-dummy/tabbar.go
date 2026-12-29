package main

// The tab bar, written to move to libchiyuki's kirigo as it is: it only
// needs a Context, the Palette and the Units. In kirigo it would go under
// the header of the main view (App.Tabs), here it is built at the top of a
// Bare page, which is the same place.

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
)

// Tab is a tab of a TabBar.
type Tab struct {
	Title string
	Icon  string // a freedesktop icon name; "" none
	// Key tells tabs apart where titles repeat; "" is the title.
	Key string
	// Pinned tabs have no close button and stay first.
	Pinned bool
}

// TabBar is the open pages as tabs: one is Active, the others wait. It
// does not hold the pages: the app keeps what each tab shows, by index.
type TabBar struct {
	Tabs   []Tab
	Active int
	// OnNew is the "+" button (and the app's Ctrl+T); OnClose the tab's ✕
	// (and Ctrl+W). nil leaves the button out.
	OnNew   func()
	OnClose func(i int)
	// OnSelect is told the tab chosen; the bar has set Active already.
	OnSelect func(i int)
	// MaxWidth is a tab's widest, in DIPs: 0 is 220.
	MaxWidth float32
}

func (t *TabBar) key(i int) string {
	if t.Tabs[i].Key != "" {
		return t.Tabs[i].Key
	}
	return fmt.Sprint(t.Tabs[i].Title, "#", i)
}

// Select chooses tab i.
func (t *TabBar) Select(i int) {
	if i < 0 || i >= len(t.Tabs) {
		return
	}
	t.Active = i
	if t.OnSelect != nil {
		t.OnSelect(i)
	}
}

// Next and Prev choose the tab after and before the active one, round:
// Ctrl+Tab and Ctrl+Shift+Tab.
func (t *TabBar) Next() { t.Select((t.Active + 1) % max(len(t.Tabs), 1)) }
func (t *TabBar) Prev() { t.Select((t.Active + len(t.Tabs) - 1) % max(len(t.Tabs), 1)) }

// Close closes tab i, the next one chosen where it was the active one.
func (t *TabBar) Close(i int) {
	if i < 0 || i >= len(t.Tabs) || t.Tabs[i].Pinned || len(t.Tabs) == 1 {
		return
	}
	if t.OnClose != nil {
		t.OnClose(i)
	}
	t.Tabs = append(t.Tabs[:i], t.Tabs[i+1:]...)
	switch {
	case t.Active > i:
		t.Active--
	case t.Active == i && t.Active >= len(t.Tabs):
		t.Active = len(t.Tabs) - 1
	}
	t.Select(t.Active)
}

// View draws the bar under the header, as one bar with it: the header's
// color, a line under the tabs, the active tab in the color of the page
// under it (the view's).
func (t *TabBar) View(c *ui.Context, p kirigo.Palette) {
	if len(t.Tabs) == 0 {
		return
	}
	maxW := t.MaxWidth
	if maxW == 0 {
		maxW = 220
	}
	active := t.Active
	// one bar with the header: its color, and 1 DIP up over the header's
	// line, so that the line is under the tabs alone. The page under the
	// header has the header's color too (Page.Background), so that the
	// two are one surface; in kirigo the tabs would be drawn with the
	// header's own color.
	ui.Row(c.Key("kirigo-tabbar")).Height(37).Shrink(0).Margin(-1, 0, 0, 0).Padding(0, 8).Gap(2).AlignItems(ui.End).
		Background(p.Header).BorderWidth(0, 0, 1, 0).BorderColor(p.Separator).Children(func() {
		tabs := ui.TabsBase(c, &active, len(t.Tabs))
		tabs.List.Gap(2).Shrink(1).MinWidth(0).AlignItems(ui.End).Children(func() {
			for i, tab := range t.Tabs {
				on := i == t.Active
				e := tabs.Tab(i).Height(30).MaxWidth(maxW).Shrink(1).MinWidth(64).Padding(0, 6, 0, 10).
					Gap(6).AlignItems(ui.Center).Radius(7, 7, 0, 0).Cursor(ui.CursorPointer).Tooltip(tab.Title)
				switch {
				case on:
					e.Background(p.View).BorderWidth(1, 1, 0, 1).BorderColor(p.Separator)
				case e.Hovered():
					e.Background(p.Hover.Alpha(0.3))
				}
				e.Children(func() {
					if svg := kirigo.Icon(tab.Icon, 16); svg != nil {
						ui.Icon(c, svg).Size(16, 16).Shrink(0)
					}
					col := p.HeaderText
					if !on {
						col = col.Alpha(0.7)
					}
					ui.Text(c, tab.Title).TextColor(col).SingleLine().Ellipsis("…").Grow(1).Shrink(1).MinWidth(0)
					if t.OnClose != nil && !tab.Pinned && len(t.Tabs) > 1 {
						x := ui.ButtonBase(c.Key("close-"+t.key(i))).Size(20, 20).Radius(4).Center().
							Label("Chiudi la scheda").Tooltip("Chiudi (Ctrl+W)").Shrink(0)
						if x.Hovered() {
							x.Background(p.Hover.Alpha(0.5))
						}
						x.Children(func() {
							if svg := kirigo.Icon("window-close", 12); svg != nil {
								ui.Icon(c, svg).Size(12, 12)
							} else {
								ui.Text(c, "✕").FontSize(11)
							}
						})
						if x.Clicked() {
							defer t.Close(i)
						}
					}
				})
			}
		})
		if t.OnNew != nil {
			b := ui.ButtonBase(c.Key("kirigo-tab-new")).Size(28, 28).Radius(6).Center().Shrink(0).
				Label("Nuova scheda").Tooltip("Nuova scheda (Ctrl+T)").Cursor(ui.CursorPointer)
			if b.Hovered() {
				b.Background(p.Hover.Alpha(0.35))
			}
			b.Children(func() {
				if svg := kirigo.Icon("tab-new", 16); svg != nil {
					ui.Icon(c, svg).Size(16, 16)
				} else {
					ui.Text(c, "+").FontSize(16).TextColor(p.HeaderText)
				}
			})
			if b.Clicked() {
				defer t.OnNew()
			}
		}
		ui.Spacer(c)
	})
	if active != t.Active {
		t.Select(active)
	}
}
