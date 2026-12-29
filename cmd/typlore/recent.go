package main

import (
	"os"
	"path/filepath"
	"strings"
)

// maxRecent is how many pages the sidebar's Recenti lists.
const maxRecent = 8

// nameList is a list of page names kept in a file of the wiki's .typlore
// (one name a line), as Logseq keeps them with the graph: the pages
// opened last (Recenti, newest first, at most max) and the favorites
// (Preferiti, in the order they were added).
type nameList struct {
	file  string
	list  []string
	max   int  // 0: no limit
	front bool // a name added goes first (recent), else last (favorites)
}

// recent is the sidebar's Recenti.
type recent = nameList

func (r *nameList) load(root string) { r.loadFile(root, "recenti", maxRecent, true) }

func (r *nameList) loadFile(root, name string, max int, front bool) {
	r.file, r.max, r.front, r.list = filepath.Join(root, ".typlore", name), max, front, nil
	b, err := os.ReadFile(r.file)
	if err != nil {
		return
	}
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" && (r.max == 0 || len(r.list) < r.max) {
			r.list = append(r.list, l)
		}
	}
}

func (r *nameList) names() []string { return r.list }

func (r *nameList) has(name string) bool {
	for _, n := range r.list {
		if strings.EqualFold(n, name) {
			return true
		}
	}
	return false
}

func (r *nameList) add(name string) {
	if !r.front && r.has(name) {
		return
	}
	r.drop(name)
	if r.front {
		r.list = append([]string{name}, r.list...)
	} else {
		r.list = append(r.list, name)
	}
	if r.max > 0 && len(r.list) > r.max {
		r.list = r.list[:r.max]
	}
	r.save()
}

func (r *nameList) remove(name string) {
	r.drop(name)
	r.save()
}

func (r *nameList) drop(name string) {
	out := r.list[:0]
	for _, n := range r.list {
		if !strings.EqualFold(n, name) {
			out = append(out, n)
		}
	}
	r.list = out
}

func (r *nameList) save() {
	if r.file == "" {
		return
	}
	if os.MkdirAll(filepath.Dir(r.file), 0o755) == nil {
		os.WriteFile(r.file, []byte(strings.Join(r.list, "\n")+"\n"), 0o644)
	}
}
