// Package wiki is TypLORE's wiki on disk: a folder with pages/ and
// journals/ of Typst files, as the old Logseq's (files, no database), and
// the index of what the pages say about each other: links, tags, properties
// and backlinks.
package wiki

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Preamble is typlore.typ, the file every page imports. Open writes it in
// a wiki that has none; a wiki's own copy, once there, is the user's.
//
//go:embed typlore.typ
var Preamble []byte

// PreambleName is the preamble's file, at the wiki's root.
const PreambleName = "typlore.typ"

// ImportLine starts every new page, so that the preamble's functions work
// in the page alone (Typesetter, #embed) too.
const ImportLine = `#import "/typlore.typ": *`

// JournalLayout is the journals' file names, as Logseq's.
const JournalLayout = "2006_01_02"

// Page is a page of the wiki.
type Page struct {
	// Name is the page's title: the file's name, decoded, for a page; the
	// date for a journal.
	Name    string
	Path    string
	Journal bool
	Date    time.Time // journals only

	Links []string          // [[...]] in it, once each, in order
	Tags  []string          // #tag("...") in it
	Props map[string]string // #prop(...) in it, values as written
}

// Wiki is a wiki's folder and its index.
type Wiki struct {
	Root string

	mu    sync.RWMutex
	pages map[string]*Page // by key(Name)
}

// Open opens the wiki in root, making its folders and preamble where
// missing, and indexes it.
func Open(root string) (*Wiki, error) {
	for _, d := range []string{"pages", "journals"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			return nil, err
		}
	}
	pre := filepath.Join(root, PreambleName)
	if _, err := os.Stat(pre); errors.Is(err, fs.ErrNotExist) {
		if err := os.WriteFile(pre, Preamble, 0o644); err != nil {
			return nil, err
		}
	}
	w := &Wiki{Root: root}
	return w, w.Rescan()
}

// key is how names match: Logseq's [[Anna]] and [[anna]] are one page.
func key(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

// Rescan reads every page again.
func (w *Wiki) Rescan() error {
	pages := map[string]*Page{}
	for _, d := range []string{"pages", "journals"} {
		entries, err := os.ReadDir(filepath.Join(w.Root, d))
		if err != nil {
			return err
		}
		for _, e := range entries {
			if e.IsDir() || filepath.Ext(e.Name()) != ".typ" {
				continue
			}
			p, err := w.load(filepath.Join(w.Root, d, e.Name()), d == "journals")
			if err != nil {
				return err
			}
			pages[key(p.Name)] = p
		}
	}
	w.mu.Lock()
	w.pages = pages
	w.mu.Unlock()
	return nil
}

func (w *Wiki) load(path string, journal bool) (*Page, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	base := strings.TrimSuffix(filepath.Base(path), ".typ")
	p := &Page{Path: path, Journal: journal}
	if journal {
		d, err := time.ParseInLocation(JournalLayout, base, time.Local)
		if err != nil {
			return nil, fmt.Errorf("%s: il nome non è una data AAAA_MM_GG", path)
		}
		p.Date, p.Name = d, JournalName(d)
	} else {
		p.Name = NameOfFile(base)
	}
	p.Links, p.Tags, p.Props = Parse(string(src))
	return p, nil
}

// Page is the page named name, nil if there is none.
func (w *Wiki) Page(name string) *Page {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.pages[key(name)]
}

// Pages is every page, journals newest first, then the others by name.
func (w *Wiki) Pages() []*Page {
	w.mu.RLock()
	all := make([]*Page, 0, len(w.pages))
	for _, p := range w.pages {
		all = append(all, p)
	}
	w.mu.RUnlock()
	sort.Slice(all, func(i, j int) bool {
		a, b := all[i], all[j]
		if a.Journal != b.Journal {
			return a.Journal
		}
		if a.Journal {
			return a.Date.After(b.Date)
		}
		return key(a.Name) < key(b.Name)
	})
	return all
}

// Backlinks is the pages that link to name or tag it, by name.
func (w *Wiki) Backlinks(name string) []*Page {
	k := key(name)
	var out []*Page
	for _, p := range w.Pages() {
		if key(p.Name) == k {
			continue
		}
		if containsKey(p.Links, k) || containsKey(p.Tags, k) {
			out = append(out, p)
		}
	}
	return out
}

// Tags is every tag of the wiki, with how many pages have it.
func (w *Wiki) Tags() map[string]int {
	n := map[string]int{}
	for _, p := range w.Pages() {
		for _, t := range p.Tags {
			n[t]++
		}
	}
	return n
}

func containsKey(names []string, k string) bool {
	for _, n := range names {
		if key(n) == k {
			return true
		}
	}
	return false
}

// Source is the page's text.
func (p *Page) Source() (string, error) {
	b, err := os.ReadFile(p.Path)
	return string(b), err
}

// Save writes the page's text and indexes the page again.
func (w *Wiki) Save(p *Page, src string) error {
	if err := os.WriteFile(p.Path, []byte(src), 0o644); err != nil {
		return err
	}
	q, err := w.load(p.Path, p.Journal)
	if err != nil {
		return err
	}
	*p = *q
	w.mu.Lock()
	w.pages[key(p.Name)] = p
	w.mu.Unlock()
	return nil
}

// Ensure is the page named name, made empty (but for the import line)
// where it does not exist yet: following a [[link]] to a page nobody wrote
// makes it, as in Logseq.
func (w *Wiki) Ensure(name string) (*Page, error) {
	if p := w.Page(name); p != nil {
		return p, nil
	}
	path := filepath.Join(w.Root, "pages", FileOfName(name)+".typ")
	return w.create(path, false)
}

// Journal is the journal of day d, made where missing.
func (w *Wiki) Journal(d time.Time) (*Page, error) {
	if p := w.Page(JournalName(d)); p != nil {
		return p, nil
	}
	path := filepath.Join(w.Root, "journals", d.Format(JournalLayout)+".typ")
	return w.create(path, true)
}

func (w *Wiki) create(path string, journal bool) (*Page, error) {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		if err := os.WriteFile(path, []byte(ImportLine+"\n\n- \n"), 0o644); err != nil {
			return nil, err
		}
	}
	p, err := w.load(path, journal)
	if err != nil {
		return nil, err
	}
	w.mu.Lock()
	w.pages[key(p.Name)] = p
	w.mu.Unlock()
	return p, nil
}

var months = [...]string{"gen", "feb", "mar", "apr", "mag", "giu", "lug", "ago", "set", "ott", "nov", "dic"}

// JournalName is the title of day d's journal, as "27 dic 2026".
func JournalName(d time.Time) string {
	return fmt.Sprintf("%d %s %d", d.Day(), months[d.Month()-1], d.Year())
}

// fileEscapes are the characters a file's name cannot have, as the old
// Logseq wrote them.
var fileEscapes = strings.NewReplacer(
	"/", "___", `\`, "%5C", ":", "%3A", "*", "%2A", "?", "%3F",
	`"`, "%22", "<", "%3C", ">", "%3E", "|", "%7C",
)

var fileUnescapes = strings.NewReplacer(
	"___", "/", "%5C", `\`, "%3A", ":", "%2A", "*", "%3F", "?",
	"%22", `"`, "%3C", "<", "%3E", ">", "%7C", "|",
)

// FileOfName is the file name (without .typ) of the page named name; the
// preamble's page-file does the same.
func FileOfName(name string) string { return fileEscapes.Replace(strings.TrimSpace(name)) }

// NameOfFile is the page name of a file name without .typ.
func NameOfFile(base string) string { return fileUnescapes.Replace(base) }
