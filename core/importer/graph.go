package importer

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/Kasull-454/typlore/core/wiki"
)

// Report is what an import did.
type Report struct {
	Pages, Journals, Assets int
	// Skipped are the pages the wiki has already, left as they are.
	Skipped []string
	// Renamed are the pages of the graph with the name of another but for
	// its case ("Anna" and "anna"), one page for Logseq: the second is
	// imported as "Nome (2)", so that nothing is lost.
	Renamed []string
	// Failed are the files that could not be read or written, with why.
	Failed []string
	// Warnings are, for each kind of thing kept as it was, how many pages
	// have it.
	Warnings map[string]int
	// Favorites are the graph's favorite pages (:favorites of its
	// logseq/config.edn) that the import has.
	Favorites []string
}

var favoritesRe = regexp.MustCompile(`(?s):favorites\s*\[(.*?)\]`)
var ednStringRe = regexp.MustCompile(`"((?:[^"\\]|\\.)*)"`)

// favorites is the :favorites of the graph's config.edn.
func favorites(src string) []string {
	b, err := os.ReadFile(filepath.Join(src, "logseq", "config.edn"))
	if err != nil {
		return nil
	}
	m := favoritesRe.FindSubmatch(b)
	if m == nil {
		return nil
	}
	var out []string
	for _, s := range ednStringRe.FindAllSubmatch(m[1], -1) {
		out = append(out, strings.ReplaceAll(string(s[1]), `\"`, `"`))
	}
	return out
}

// Progress is called with how many of the graph's files are done.
type Progress func(done, total int)

// IsGraph tells whether dir looks like a Logseq graph: pages/ or
// journals/ of Markdown, or logseq/config.edn.
func IsGraph(dir string) bool {
	for _, p := range []string{"logseq/config.edn", "pages", "journals"} {
		if _, err := os.Stat(filepath.Join(dir, p)); err == nil {
			return true
		}
	}
	return false
}

// pageName is the page name of a Logseq file name (without .md): its
// namespaces as Logseq writes them ("a___b", "a%2Fb", the old "a.b" is
// left), URL escapes undone.
func pageName(base string) string {
	name := strings.ReplaceAll(base, "___", "/")
	if u, err := url.PathUnescape(name); err == nil {
		name = u
	}
	return name
}

// Graph imports the Logseq graph at src into w: its pages and journals
// (Markdown) as Typst, and the assets they show in the wiki's assets/.
// A page the wiki has already is skipped.
func Graph(src string, w *wiki.Wiki, opts Options, progress Progress) (Report, error) {
	rep := Report{Warnings: map[string]int{}}
	if !IsGraph(src) {
		return rep, fmt.Errorf("%s non sembra un grafo di Logseq: non ha pages/, journals/ né logseq/config.edn", src)
	}
	type file struct {
		path    string
		journal bool
		date    time.Time
		name    string
	}
	var files []file
	for _, d := range []string{"pages", "journals"} {
		entries, err := os.ReadDir(filepath.Join(src, d))
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".md") || strings.Contains(e.Name(), ".sync-conflict-") {
				continue
			}
			f := file{path: filepath.Join(src, d, e.Name()), journal: d == "journals"}
			base := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
			if f.journal {
				t, err := time.ParseInLocation("2006_01_02", base, time.Local)
				if err != nil {
					rep.Failed = append(rep.Failed, e.Name()+": il nome non è una data AAAA_MM_GG")
					continue
				}
				f.date = t
			} else {
				f.name = pageName(base)
			}
			files = append(files, f)
		}
	}

	// the names the pages will have, for embeds; the assets there are
	type conv struct {
		f    file
		page Page
	}
	names := map[string]bool{}
	for _, f := range files {
		if !f.journal {
			names[strings.ToLower(f.name)] = true
		}
	}
	found := findAssets(append([]string{filepath.Join(src, "assets")}, opts.AssetDirs...))
	opts.Page = func(n string) bool { return names[strings.ToLower(n)] }
	opts.Asset = func(n string) bool { return found[n] != "" }
	if opts.Root == "" {
		opts.Root = w.Root
	}
	var convs []conv
	for i, f := range files {
		if progress != nil {
			progress(i, len(files)*2)
		}
		b, err := os.ReadFile(f.path)
		if err != nil {
			rep.Failed = append(rep.Failed, filepath.Base(f.path)+": "+err.Error())
			continue
		}
		p := Convert(string(b), opts)
		if !f.journal && p.Title != "" {
			// title:: is the page's name where Logseq could not write it as a file name
			names[strings.ToLower(p.Title)] = true
			f.name = p.Title
		}
		convs = append(convs, conv{f, p})
	}

	copied := map[string]bool{}
	made := map[string]bool{} // the pages this import wrote, by lower-case name
	for i, cv := range convs {
		if progress != nil {
			progress(len(files)+i, len(files)*2)
		}
		var dst string
		if cv.f.journal {
			dst = filepath.Join(w.Root, "journals", cv.f.date.Format(wiki.JournalLayout)+".typ")
		} else {
			dst = filepath.Join(w.Root, "pages", wiki.FileOfName(cv.f.name)+".typ")
		}
		label := cv.f.name
		if cv.f.journal {
			label = wiki.JournalName(cv.f.date)
		}
		_, onDisk := os.Stat(dst)
		if w.Page(label) != nil || (onDisk == nil && !made[strings.ToLower(label)]) {
			rep.Skipped = append(rep.Skipped, label) // the wiki's own
			continue
		}
		if made[strings.ToLower(label)] {
			if cv.f.journal {
				rep.Skipped = append(rep.Skipped, label)
				continue
			}
			for n := 2; ; n++ {
				name := fmt.Sprintf("%s (%d)", cv.f.name, n)
				if !made[strings.ToLower(name)] && w.Page(name) == nil {
					rep.Renamed = append(rep.Renamed, label+" → "+name)
					label, dst = name, filepath.Join(w.Root, "pages", wiki.FileOfName(name)+".typ")
					break
				}
			}
		}
		made[strings.ToLower(label)] = true
		if err := os.WriteFile(dst, []byte(cv.page.Typst), 0o644); err != nil {
			rep.Failed = append(rep.Failed, label+": "+err.Error())
			continue
		}
		if cv.f.journal {
			rep.Journals++
		} else {
			rep.Pages++
		}
		for _, warn := range cv.page.Warnings {
			rep.Warnings[warn]++
		}
		for _, a := range cv.page.Assets {
			name := assetName(a)
			if copied[name] {
				continue
			}
			copied[name] = true
			switch err := copyAsset(found[name], filepath.Join(w.Root, wiki.AssetsDir, name)); {
			case err == nil:
				rep.Assets++
			case errors.Is(err, fs.ErrExist):
			default:
				rep.Failed = append(rep.Failed, name+": "+err.Error())
			}
		}
	}
	if progress != nil {
		progress(len(files)*2, len(files)*2)
	}
	for _, f := range favorites(src) {
		if names[strings.ToLower(f)] {
			rep.Favorites = append(rep.Favorites, f)
		}
	}
	sort.Strings(rep.Skipped)
	sort.Strings(rep.Failed)
	sort.Strings(rep.Renamed)
	return rep, w.Rescan()
}

// findAssets is where each file of dirs is, by name, the first dir's
// first: the graph's assets/, then the folders the user gave.
func findAssets(dirs []string) map[string]string {
	found := map[string]string{}
	for _, d := range dirs {
		filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if e.IsDir() && strings.HasPrefix(e.Name(), ".") && p != d {
				return filepath.SkipDir
			}
			if !e.IsDir() && found[e.Name()] == "" {
				found[e.Name()] = p
			}
			return nil
		})
	}
	return found
}

// copyAsset copies src to dst, not over a file there (fs.ErrExist).
func copyAsset(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
