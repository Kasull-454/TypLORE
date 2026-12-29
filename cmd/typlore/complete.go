package main

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"

	"github.com/Kasull-454/libchiyuki/kirigo"
)

// maxSuggestions is how many names the completion shows.
const maxSuggestions = 8

// what is being completed where the caret is.
type completing struct {
	kind  string // "page" after [[, "tag" after #tag("; "" nothing
	start int    // the rune where the name being typed starts
	query string
}

// completionAt is what the text wants completed at caret (in runes): a
// page name after an open "[[", a tag after an open #tag(", on the same
// line, not yet closed.
func completionAt(text string, caret int) completing {
	r := []rune(text)
	if caret > len(r) {
		caret = len(r)
	}
	line := caret
	for line > 0 && r[line-1] != '\n' {
		line--
	}
	before := string(r[line:caret])
	// the opener nearest the caret wins: "[[A]] #tag(\"x" is a tag
	page, tag := strings.LastIndex(before, "[["), strings.LastIndex(before, `#tag("`)
	if page >= 0 && page > tag {
		q := before[page+2:]
		if !strings.Contains(q, "]]") && !strings.ContainsAny(q, "|>") {
			return completing{"page", caret - len([]rune(q)), q}
		}
	}
	if tag >= 0 && tag > page {
		q := before[tag+len(`#tag("`):]
		if !strings.Contains(q, `"`) {
			return completing{"tag", caret - len([]rune(q)), q}
		}
	}
	return completing{}
}

// fold is s for matching: lower case, no accents (as Logseq's search with
// :feature/enable-search-remove-accents?).
func fold(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(t, s)
	if err != nil {
		out = s
	}
	return strings.ToLower(out)
}

// suggest is the names matching query, those that start with it first,
// at most maxSuggestions.
func suggest(names []string, query string) []string {
	q := fold(strings.TrimSpace(query))
	var starts, contains []string
	for _, n := range names {
		f := fold(n)
		switch {
		case f == q && q != "":
			starts = append([]string{n}, starts...)
		case strings.HasPrefix(f, q):
			starts = append(starts, n)
		case q != "" && strings.Contains(f, q):
			contains = append(contains, n)
		}
	}
	out := append(starts, contains...)
	if len(out) > maxSuggestions {
		out = out[:maxSuggestions]
	}
	return out
}

// complete is text with the name being typed (cm) replaced by name, and
// closed ("]]", `")`) where it is not yet; and the caret after it.
func complete(text string, caret int, cm completing, name string) (string, int) {
	r := []rune(text)
	after := string(r[caret:])
	closing := "]]"
	if cm.kind == "tag" {
		closing = `")`
		name = strings.ReplaceAll(name, `"`, `\"`)
	}
	tail := after
	if strings.HasPrefix(after, closing) {
		tail = after[len(closing):]
	}
	out := string(r[:cm.start]) + name + closing + tail
	return out, cm.start + len([]rune(name)) + len([]rune(closing))
}

// candidates are the names of what cm completes.
func (a *app) candidates(cm completing) []string {
	switch cm.kind {
	case "page":
		var names []string
		for _, p := range a.w.Pages() {
			if !p.Journal {
				names = append(names, p.Name)
			}
		}
		return names
	case "tag":
		var names []string
		for t := range a.w.Tags() {
			names = append(names, t)
		}
		sort.Strings(names)
		return names
	}
	return nil
}

// completion is the editor's: the names that complete what is being
// typed, under the editor, chosen with ↑ ↓ and Enter (or Tab), or a click.
type completion struct {
	cm     completing
	list   []string
	chosen int
	off    int // the start where Esc closed it, till the caret leaves
}

// updateCompletion finds what the caret wants completed, after a frame.
func (a *app) updateCompletion() {
	cm := completionAt(a.draft, a.sel[1])
	co := &a.comp
	if cm.kind == "" || a.sel[0] != a.sel[1] || co.off == cm.start+1 {
		co.cm, co.list = completing{}, nil
		if cm.kind == "" {
			co.off = 0
		}
		return
	}
	list := suggest(a.candidates(cm), cm.query)
	if cm != co.cm {
		co.chosen = 0
	}
	co.cm, co.list = cm, list
	if co.chosen >= len(list) {
		co.chosen = 0
	}
}

// completionKey handles the keys of the completion, in the editor's
// OnTextKey: it reports whether it took the key.
func (a *app) completionKey(k ui.TextKey) bool {
	co := &a.comp
	if len(co.list) == 0 || k.Mods != 0 {
		return false
	}
	switch k.Key {
	case ui.KeyDown:
		co.chosen = (co.chosen + 1) % len(co.list)
	case ui.KeyUp:
		co.chosen = (co.chosen + len(co.list) - 1) % len(co.list)
	case ui.KeyEnter, ui.KeyTab:
		text, caret := complete(k.Text(), a.sel[1], co.cm, co.list[co.chosen])
		k.SetText(text)
		a.accepted(text, caret)
	case ui.KeyEscape:
		co.off = co.cm.start + 1
		co.list = nil
	default:
		return false
	}
	a.invalidate()
	return true
}

func (a *app) accepted(text string, caret int) {
	a.draft = text
	a.sel = [2]int{caret, caret}
	a.setSel = true
	a.comp.list, a.comp.cm = nil, completing{}
	a.dirty = true
	a.later()
}

// completionList draws the completion's names under the editor.
func (a *app) completionList(c *ui.Context, pc *kirigo.PageContext) {
	co := &a.comp
	if len(co.list) == 0 {
		return
	}
	pal := pc.Palette
	what := "Pagine"
	if co.cm.kind == "tag" {
		what = "Tag"
	}
	ui.Column(c.Key("completion")).Gap(2).Padding(6).Radius(8).Background(pal.Window).
		BorderWidth(1).BorderColor(pal.Separator).KeepFocus().Children(func() {
		ui.Text(c, what+" · ↑ ↓ per scegliere, Invio per mettere, Esc per chiudere").FontSize(11.5).TextColor(pal.MutedText).Padding(2, 6)
		for i, name := range co.list {
			b := ui.ButtonBase(c.Key(fmt.Sprint("sugg-", i))).Padding(4, 8).Radius(5).Cursor(ui.CursorPointer).Label(name)
			if i == co.chosen {
				b.Background(pal.Accent.Alpha(0.25))
			} else if b.Hovered() {
				b.Background(pal.Hover.Alpha(0.35))
			}
			b.Children(func() { ui.Text(c, name).TextColor(pal.Text) })
			if b.Clicked() {
				text, caret := complete(a.draft, a.sel[1], co.cm, name)
				a.accepted(text, caret)
				a.invalidate()
			}
		}
	})
}
