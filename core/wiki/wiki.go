// Package wiki is TypLORE's wiki on disk: a folder with pages/ and
// journals/ of Typst files, as the old Logseq's (files, no database), and
// the index of what the pages say about each other: links, tags, properties
// and backlinks.
package wiki

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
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

// oldPreambles are the sha256 of the preambles earlier versions of TypLORE
// wrote: a wiki's copy that is still one of them was never changed by its
// user, and Open puts this version's in its place. A new version of
// typlore.typ adds the sha256 of the one it replaces here.
var oldPreambles = map[string]bool{
	"f7db9975938f783d1aa780eaea5cbc6e466317149205d5ab8600d88a0f494fd7": true, // 0.1.0
	"ed7396f00ef3126e4ac582bc5c6478e492bd6044e6b0cfc197e5ec54322adfaa": true, // collegamenti alle sezioni
}

func sha(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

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
	old, err := os.ReadFile(pre)
	switch {
	case errors.Is(err, fs.ErrNotExist), err == nil && oldPreambles[sha(old)]:
		// none yet, or one TypLORE wrote and the user never changed:
		// this version's, which the pages of this version need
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

// TrashDir is where Delete puts a page where the system's trash cannot
// take it, inside the wiki.
const TrashDir = ".typlore/cestino"

// Delete takes page p out of the wiki: trash moves its file to the
// system's trash (nil, or where it fails: to TrashDir, with the time in
// its name), so that it can come back.
func (w *Wiki) Delete(p *Page, trash func(path string) error) error {
	moved := trash != nil && trash(p.Path) == nil
	if !moved {
		dir := filepath.Join(w.Root, TrashDir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		base := strings.TrimSuffix(filepath.Base(p.Path), ".typ")
		to := filepath.Join(dir, base+"."+time.Now().Format("2006-01-02_15-04-05")+".typ")
		if err := os.Rename(p.Path, to); err != nil {
			return err
		}
	}
	w.mu.Lock()
	delete(w.pages, key(p.Name))
	w.mu.Unlock()
	return nil
}

// AssetsDir is the wiki's folder of images and other files the pages show.
const AssetsDir = "assets"

// AddAsset copies the file at src into the wiki's assets, under its own
// name or, where that is taken by another file, with a number, and
// returns its path as a page writes it: "/assets/foto.png".
func (w *Wiki) AddAsset(src string) (string, error) {
	data, err := os.ReadFile(src)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(w.Root, AssetsDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := strings.ReplaceAll(filepath.Base(src), " ", "_")
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 1; ; i++ {
		to := filepath.Join(dir, name)
		old, err := os.ReadFile(to)
		if errors.Is(err, fs.ErrNotExist) {
			if err := os.WriteFile(to, data, 0o644); err != nil {
				return "", err
			}
			break
		}
		if err == nil && string(old) == string(data) {
			break // the same file, added again
		}
		name = fmt.Sprintf("%s-%d%s", stem, i+1, ext)
	}
	return "/" + AssetsDir + "/" + name, nil
}

// Rename gives page p the name to: its file moves, and every link to it
// in the wiki ([[…]], #wikilink, #embed, #tag) says the new name. It
// returns the files it changed, the page's own old and new path among
// them, for a commit.
func (w *Wiki) Rename(p *Page, to string) ([]string, error) {
	to = strings.TrimSpace(to)
	switch {
	case p.Journal:
		return nil, errors.New("un journal non si rinomina: il suo nome è la sua data")
	case to == "":
		return nil, errors.New("il nome nuovo è vuoto")
	case strings.EqualFold(to, p.Name) && to == p.Name:
		return nil, nil
	}
	if q := w.Page(to); q != nil && q != p {
		return nil, fmt.Errorf("c'è già una pagina «%s»", q.Name)
	}
	old := p.Name
	oldPath := p.Path
	newPath := filepath.Join(w.Root, "pages", FileOfName(to)+".typ")
	changed := []string{}
	for _, q := range w.Pages() {
		src, err := q.Source()
		if err != nil {
			return changed, err
		}
		out := RenameLinks(src, old, to)
		if out == src {
			continue
		}
		path := q.Path
		if q == p {
			path = newPath
		}
		if err := os.WriteFile(q.Path, []byte(out), 0o644); err != nil {
			return changed, err
		}
		if path == q.Path {
			changed = append(changed, q.Path)
		}
	}
	if err := os.Rename(oldPath, newPath); err != nil {
		return changed, err
	}
	changed = append(changed, oldPath, newPath)
	return changed, w.Rescan()
}

// RenameLinks is src with its links to the page old saying to: [[old]],
// [[old|testo]], [[old > Sezione]], #wikilink("old"…), #embed("old"),
// #tag("old"), the names matched as the wiki does (lower case).
func RenameLinks(src, old, to string) string {
	q := regexp.QuoteMeta(old)
	quoted := strings.ReplaceAll(strings.ReplaceAll(to, `\`, `\\`), `"`, `\"`)
	src = regexp.MustCompile(`(?i)\[\[\s*`+q+`\s*(\||>|\]\])`).ReplaceAllStringFunc(src, func(m string) string {
		end := m[len(m)-1:]
		if strings.HasSuffix(m, "]]") {
			end = "]]"
		}
		sep := ""
		if end == ">" {
			sep = " "
		}
		return "[[" + to + sep + end
	})
	for _, fn := range []string{"wikilink", "embed", "tag"} {
		re := regexp.MustCompile(`(?i)#` + fn + `\(\s*"` + regexp.QuoteMeta(strings.ReplaceAll(old, `"`, `\"`)) + `"`)
		src = re.ReplaceAllLiteralString(src, `#`+fn+`("`+quoted+`"`)
	}
	return src
}
