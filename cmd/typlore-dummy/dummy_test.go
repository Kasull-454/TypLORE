package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTabs(t *testing.T) {
	d := newDummy()
	if len(d.tabs.Tabs) != 2 || d.cur().name != "Scena 1" {
		t.Fatalf("tabs %+v, at %q", d.tabs.Tabs, d.cur().name)
	}
	d.follow("Luca", ui.Ctrl) // Ctrl+click: a new tab
	if len(d.tabs.Tabs) != 3 || d.cur().name != "Luca" || d.tabs.Active != 2 {
		t.Errorf("ctrl+click: %+v", d.tabs.Tabs)
	}
	d.follow("Il faro", 0) // a click: in this tab, with Indietro
	d.back()
	if d.cur().name != "Luca" || d.tabs.Tabs[2].Title != "Luca" {
		t.Errorf("back: %q", d.cur().name)
	}
	d.tabs.Close(1) // Anna
	if len(d.tabs.Tabs) != 2 || d.tabs.Active != 1 || d.cur().name != "Luca" {
		t.Errorf("close: active %d %+v", d.tabs.Active, d.tabs.Tabs)
	}
	d.tabs.Next()
	if d.cur().name != "Scena 1" {
		t.Errorf("next: %q", d.cur().name)
	}
	d.follow("Anna", ui.Shift) // beside
	if d.side != "Anna" {
		t.Errorf("shift+click: side %q", d.side)
	}
	d.openSettings()
	if d.cur().name != settingsName || d.tabs.Tabs[d.tabs.Active].Icon != "configure" {
		t.Errorf("settings tab: %q", d.cur().name)
	}
	n := len(d.tabs.Tabs)
	d.openSettings() // the same tab again, not a new one
	if len(d.tabs.Tabs) != n {
		t.Error("a second settings tab")
	}
	d.tabs.Move(0, 1) // dragged: the pages follow
	if d.open[1].name != d.tabs.Tabs[1].Title {
		t.Errorf("moved: %q vs %q", d.open[1].name, d.tabs.Tabs[1].Title)
	}
	for len(d.tabs.Tabs) > 1 {
		d.tabs.Close(0)
	}
	d.tabs.Close(0) // the last tab stays
	if len(d.tabs.Tabs) != 1 {
		t.Errorf("last tab closed: %+v", d.tabs.Tabs)
	}
}

// TestSnapshot writes the dummy's window to $SNAP_OUT.
func TestSnapshot(t *testing.T) {
	out := os.Getenv("SNAP_OUT")
	if out == "" {
		t.Skip("SNAP_OUT non dato")
	}
	d := newDummy()
	d.k.Menu = d.menu()
	d.follow("Luca", ui.Ctrl)
	d.tabs.Select(0)
	d.marked = 5
	d.refresh()
	for _, name := range []string{"dummy", "dummy-search"} {
		w := 1400
		if name == "dummy-search" {
			d.query = "faro"
			d.guide = false
			d.side = "Anna"
			d.refresh()
		}
		tt := ui.NewTester(d.k.View, w, 860)
		tt.Frame()
		tt.Frame()
		f, err := os.Create(filepath.Join(out, "typlore-"+name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		png.Encode(f, tt.Image())
		f.Close()
	}
}
