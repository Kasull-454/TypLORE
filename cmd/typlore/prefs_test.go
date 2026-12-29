package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPrefs(t *testing.T) {
	file := filepath.Join(t.TempDir(), "typlore", "typlorerc")
	p := loadPrefs(file)
	if !p.journal || p.key("journal") != "CmdOrCtrl+J" {
		t.Fatalf("defaults: journal %v, key %q", p.journal, p.key("journal"))
	}
	p.journal = false
	p.setKey("graph", "CmdOrCtrl+Shift+G")
	p.setKey("save", "")            // none
	p.setKey("edit", "CmdOrCtrl+E") // the default: not written
	if err := p.save(); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(file)
	if strings.Contains(string(b), "edit=") || !strings.Contains(string(b), "Journal=false") {
		t.Errorf("file:\n%s", b)
	}
	q := loadPrefs(file)
	if q.journal || q.key("graph") != "CmdOrCtrl+Shift+G" || q.key("save") != "" || q.key("edit") != "CmdOrCtrl+E" {
		t.Errorf("read back: %+v", q)
	}
	q.setKey("all", "CmdOrCtrl+Shift+G")
	if got := q.clash("all", q.key("all")); got != "Vista grafo" {
		t.Errorf("clash = %q", got)
	}
}

func TestAccelerator(t *testing.T) {
	for _, c := range []struct {
		key  ui.Key
		mods ui.Modifiers
		want string
	}{
		{ui.KeyJ, ui.Ctrl, "CmdOrCtrl+J"},
		{ui.KeyF, ui.Ctrl | ui.Shift, "CmdOrCtrl+Shift+F"},
		{ui.KeyComma, ui.Ctrl, "CmdOrCtrl+,"},
		{ui.Key5, ui.Alt, "Alt+5"},
		{ui.KeyF5, 0, "F5"},
		{ui.KeyA, 0, ""},        // a letter alone types
		{ui.KeyA, ui.Shift, ""}, // and with Shift too
		{ui.KeyEscape, ui.Ctrl, ""},
	} {
		if got := accelerator(c.key, c.mods); got != c.want {
			t.Errorf("accelerator(%v, %v) = %q, want %q", c.key, c.mods, got, c.want)
		}
	}
	if got := shownKey("CmdOrCtrl+Shift+F"); got != "Ctrl+Maiusc+F" {
		t.Errorf("shownKey = %q", got)
	}
}
