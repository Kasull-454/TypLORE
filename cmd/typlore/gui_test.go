package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/typlore/core/wiki"
)

func TestFoldSource(t *testing.T) {
	src := "#import \"/typlore.typ\": *\n= Uno\ntesto\n== Due <due>\naltro\n```\n= non un titolo\n```\n= Tre\nfine"
	hs := headings(src)
	if len(hs) != 3 || hs[1].text != "Due" || hs[1].level != 2 || hs[2].line != 8 {
		t.Fatalf("headings %+v", hs)
	}
	out := foldSource(src, map[string]bool{"Uno": true})
	lines := strings.Split(out, "\n")
	if len(lines) != len(strings.Split(src, "\n")) {
		t.Fatal("the lines moved")
	}
	if !strings.HasPrefix(lines[1], `= Uno #ancora("§0") #text`) || lines[2] != "// testo" || lines[4] != "// altro" {
		t.Errorf("folded:\n%s", out)
	}
	if lines[3] != `// == Due <due>` || !strings.HasPrefix(lines[8], `= Tre #ancora("§2")`) {
		t.Errorf("anchors:\n%s", out)
	}
}

func TestMentionAndTemplate(t *testing.T) {
	src := wiki.ImportLine + "\nAnna e [[Anna]] e #tag(\"Anna\") // Anna\nCon anna al molo; Annalisa no.\n"
	at, m := mentionAt(src, "Anna")
	if at < 0 || m != "Anna" || src[at-1] != '\n' && src[at-1] != ' ' {
		t.Errorf("mention at %d %q", at, m)
	}
	if at, _ := mentionAt("[[Anna]] e annalisa", "Anna"); at != -1 {
		t.Errorf("mention in a link or a longer word at %d", at)
	}
	tpl := wiki.ImportLine + "\n#prop(template: \"scena\")\n= Scena\n- luogo:\n"
	if got := templateText(tpl); got != "= Scena\n- luogo:\n" {
		t.Errorf("template %q", got)
	}
}

func TestTabsAndTasks(t *testing.T) {
	root := t.TempDir()
	w, _ := wiki.Open(root)
	a1, _ := w.Ensure("Anna")
	w.Save(a1, wiki.ImportLine+"\n= Chi è\n#task(\"TODO\") scrivere [[Luca]]\n#task(\"DONE\") fatto\nCon Luca al molo.\n")
	luca, _ := w.Ensure("Luca")
	a := newApp(w)
	a.opts = loadPrefs(filepath.Join(root, "typlorerc"))
	a.hist = nil
	a.open(a1, true)
	a.openWith(luca, ui.Ctrl) // a new tab
	if len(a.tabs.Tabs) != 2 || a.tabs.Active != 1 || a.tabs.Tabs[1].Title != "Luca" {
		t.Fatalf("tabs %+v", a.tabs.Tabs)
	}
	a.tabs.Select(0)
	if a.pg == nil || a.pg.Name != "Anna" {
		t.Errorf("tab 0 shows %v", a.pg)
	}
	a.openWith(luca, ui.Shift) // beside
	if a.k.Pages.Depth() != 2 {
		t.Errorf("side: %d pages", a.k.Pages.Depth())
	}
	// the settings are kiriGO's window, with its Aspetto: no tab of theirs
	if s := a.k.Settings; s == nil || s.NoAppearance || !s.NoSidebarEntry {
		t.Fatalf("settings: %+v", s)
	}
	var keys []string
	for _, sec := range a.k.Settings.Sections {
		keys = append(keys, sec.Key)
	}
	if strings.Join(keys, ",") != "general,typst,pages" {
		t.Errorf("sections %v", keys)
	}

	ts := tasksOf(a1, mustSource(t, a1))
	if len(ts) != 2 || ts[0].state != "TODO" || ts[0].text != "scrivere Luca" {
		t.Fatalf("tasks %+v", ts)
	}
	if err := a.setTask(ts[0], "DONE"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(mustSource(t, a1), `#task("DONE") scrivere`) {
		t.Error("task not done")
	}
	res := a.search("molo")
	if len(res) != 1 || res[0].page.Name != "Anna" || !strings.Contains(res[0].snippet, "molo") {
		t.Errorf("search %+v", res)
	}
	if un := a.unlinkedTo(luca); len(un) != 0 {
		t.Errorf("Anna links Luca already: %+v", un)
	}
	w.Ensure("Molo")
	if un := a.unlinkedTo(w.Page("Molo")); len(un) != 1 || un[0].match != "molo" {
		t.Fatalf("unlinked Molo %+v", un)
	} else if err := a.link(un[0]); err != nil || !strings.Contains(mustSource(t, a1), "al [[molo]].") {
		t.Errorf("link: %v\n%s", err, mustSource(t, a1))
	}
}

func mustSource(t *testing.T, p *wiki.Page) string {
	s, err := p.Source()
	if err != nil {
		t.Fatal(err)
	}
	return s
}
