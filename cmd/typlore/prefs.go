package main

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// prefs are the app's own settings, in ~/.config/typlore/typlorerc (a
// KConfig file, as KDE's): whether there are journals, and the shortcuts
// the user changed.
//
//	[General]
//	Journal=false
//	Git=true
//
//	[Scorciatoie]
//	journal=CmdOrCtrl+Shift+J
type prefs struct {
	file    string
	journal bool
	git     bool              // the pages' versions in git
	keys    map[string]string // by command id: the user's accelerator, "" for none
}

// command is something the menu does, with a shortcut the user can change.
type command struct {
	id, label, def string
}

// commands are the menu's commands with a shortcut, in the menu's order.
var commands = []command{
	{"journal", "Journal di oggi", "CmdOrCtrl+J"},
	{"all", "Tutte le pagine", "CmdOrCtrl+P"},
	{"graph", "Vista grafo", "CmdOrCtrl+G"},
	{"save", "Salva", "CmdOrCtrl+S"},
	{"settings", "Impostazioni e info", "CmdOrCtrl+,"},
	{"edit", "Modifica la pagina", "CmdOrCtrl+E"},
	{"toolbar", "Barra di formattazione", "CmdOrCtrl+Shift+F"},
	{"sidebar", "Riduci la barra laterale", "CmdOrCtrl+B"},
	{"back", "Indietro", "Alt+Left"},
	{"forward", "Avanti", "Alt+Right"},
	{"favorite", "Aggiungi o togli dai preferiti", "CmdOrCtrl+D"},
	{"search", "Cerca", "CmdOrCtrl+K"},
	{"tasks", "Attività", "CmdOrCtrl+Shift+A"},
	{"newtab", "Nuova scheda", "CmdOrCtrl+T"},
	{"closetab", "Chiudi la scheda", "CmdOrCtrl+W"},
	{"nexttab", "Scheda seguente", "CmdOrCtrl+Tab"},
	{"prevtab", "Scheda precedente", "CmdOrCtrl+Shift+Tab"},
}

func defaultKey(id string) string {
	for _, c := range commands {
		if c.id == id {
			return c.def
		}
	}
	return ""
}

func prefsFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "typlore", "typlorerc")
}

func loadPrefs(file string) prefs {
	p := prefs{file: file, journal: true, git: true, keys: map[string]string{}}
	f, err := os.Open(file)
	if err != nil {
		return p
	}
	defer f.Close()
	group := ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || line[0] == '#' || line[0] == ';' {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			group = line[1 : len(line)-1]
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		switch group {
		case "General":
			if k == "Journal" {
				p.journal = v != "false"
			}
			if k == "Git" {
				p.git = v != "false"
			}
		case "Scorciatoie":
			if defaultKey(k) != "" {
				p.keys[k] = v
			}
		}
	}
	return p
}

func (p *prefs) save() error {
	var b strings.Builder
	b.WriteString("[General]\n")
	if p.journal {
		b.WriteString("Journal=true\n")
	} else {
		b.WriteString("Journal=false\n")
	}
	if p.git {
		b.WriteString("Git=true\n")
	} else {
		b.WriteString("Git=false\n")
	}
	ids := make([]string, 0, len(p.keys))
	for id := range p.keys {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	if len(ids) > 0 {
		b.WriteString("\n[Scorciatoie]\n")
		for _, id := range ids {
			b.WriteString(id + "=" + p.keys[id] + "\n")
		}
	}
	if err := os.MkdirAll(filepath.Dir(p.file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p.file, []byte(b.String()), 0o644)
}

// key is command id's accelerator: the user's, else the default.
func (p *prefs) key(id string) string {
	if k, ok := p.keys[id]; ok {
		return k
	}
	return defaultKey(id)
}

// setKey gives command id the accelerator k, "" for none; the default
// is kept out of the file.
func (p *prefs) setKey(id, k string) {
	if k == defaultKey(id) {
		delete(p.keys, id)
	} else {
		p.keys[id] = k
	}
}

// clash is the other command with accelerator k, "" if none.
func (p *prefs) clash(id, k string) string {
	if k == "" {
		return ""
	}
	for _, c := range commands {
		if c.id != id && strings.EqualFold(p.key(c.id), k) {
			return c.label
		}
	}
	return ""
}

// shown is an accelerator as the user reads it: "Ctrl+Maiusc+F".
func shownKey(k string) string {
	if k == "" {
		return "Nessuna"
	}
	r := strings.NewReplacer("CmdOrCtrl", "Ctrl", "Shift", "Maiusc", "Super", "Meta")
	return r.Replace(k)
}
