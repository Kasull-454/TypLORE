package main

import (
	"os"
	"path/filepath"
	"strings"
)

// maxRecent is how many pages the sidebar's Recenti lists.
const maxRecent = 8

// recent is the pages opened last, newest first, kept in the wiki's
// .typlore/recenti (one name a line), as Logseq keeps them with the graph.
type recent struct {
	file string
	list []string
}

func (r *recent) load(root string) {
	r.file = filepath.Join(root, ".typlore", "recenti")
	b, err := os.ReadFile(r.file)
	if err != nil {
		return
	}
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" && len(r.list) < maxRecent {
			r.list = append(r.list, l)
		}
	}
}

func (r *recent) names() []string { return r.list }

func (r *recent) add(name string) {
	r.drop(name)
	r.list = append([]string{name}, r.list...)
	if len(r.list) > maxRecent {
		r.list = r.list[:maxRecent]
	}
	r.save()
}

func (r *recent) remove(name string) {
	r.drop(name)
	r.save()
}

func (r *recent) drop(name string) {
	k := strings.ToLower(name)
	out := r.list[:0]
	for _, n := range r.list {
		if strings.ToLower(n) != k {
			out = append(out, n)
		}
	}
	r.list = out
}

func (r *recent) save() {
	if r.file == "" {
		return
	}
	if os.MkdirAll(filepath.Dir(r.file), 0o755) == nil {
		os.WriteFile(r.file, []byte(strings.Join(r.list, "\n")+"\n"), 0o644)
	}
}
