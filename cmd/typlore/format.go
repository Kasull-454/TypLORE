package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
)

// A tool of the formatting bar: what it writes in Typst around the
// selection (wrap) or at the start of its lines (prefix), or where the
// caret is (insert, with the caret at "‸").
type tool struct {
	label, icon string
	short       string // shown where the icon theme has no icon
	wrap        [2]string
	prefix      string
	insert      string
	pick        bool // asks for an image first (pickImage)
	menu        bool // opens the templates' menu
}

var tools = [][]tool{
	{
		{label: "Grassetto", icon: "format-text-bold", short: "G", wrap: [2]string{"*", "*"}},
		{label: "Corsivo", icon: "format-text-italic", short: "C", wrap: [2]string{"_", "_"}},
		{label: "Sottolineato", icon: "format-text-underline", short: "S", wrap: [2]string{"#underline[", "]"}},
		{label: "Barrato", icon: "format-text-strikethrough", short: "B", wrap: [2]string{"#strike[", "]"}},
		{label: "Codice", icon: "format-text-code", short: "</>", wrap: [2]string{"`", "`"}},
	},
	{
		{label: "Titolo", short: "=", prefix: "= "},
		{label: "Sottotitolo", short: "==", prefix: "== "},
		{label: "Elenco", icon: "format-list-unordered", short: "•", prefix: "- "},
		{label: "Elenco numerato", icon: "format-list-ordered", short: "1.", prefix: "+ "},
	},
	{
		{label: "Collegamento a una pagina", icon: "insert-link", short: "[[ ]]", wrap: [2]string{"[[", "]]"}},
		{label: "Collegamento a una sezione", short: "[[>]]", wrap: [2]string{"[[> ", "]]"}},
		{label: "Collegamento web", icon: "globe", short: "www", insert: `#link("‸")[testo]`},
		{label: "Tag", icon: "tag", short: "#", wrap: [2]string{`#tag("`, `")`}},
		{label: "Includi una pagina", short: "⊂", wrap: [2]string{`#embed("`, `")`}},
		{label: "Proprietà", short: "prop", insert: `#prop(‸chiave: "valore")`},
	},
	{
		{label: "Formula", short: "∑", wrap: [2]string{"$", "$"}},
		{label: "Tabella", icon: "insert-table", short: "▦", insert: "#table(\n  columns: 3,\n  [‸A], [B], [C],\n  [1], [2], [3],\n)"},
		{label: "Immagine", icon: "insert-image", short: "img", pick: true},
		{label: "Inserisci un modello", icon: "document-new-from-template", short: "Modello", menu: true},
	},
}

// apply is src with t applied to the runes [start, end), and the new
// selection: the text that was selected, still selected inside the
// markup, or the caret where the markup wants the text.
func (t tool) apply(src string, start, end int) (string, int, int) {
	r := []rune(src)
	start, end = clamp(start, len(r)), clamp(end, len(r))
	if start > end {
		start, end = end, start
	}
	switch {
	case t.insert != "":
		ins := []rune(strings.Replace(t.insert, "‸", "", 1))
		at := len([]rune(t.insert[:strings.Index(t.insert, "‸")]))
		out := string(r[:start]) + string(ins) + string(r[end:])
		return out, start + at, start + at
	case t.prefix != "":
		// every line of the selection gets the prefix in place of the
		// heading or list marker it has; all of them having it already,
		// it comes off (the button toggles)
		ls := start
		for ls > 0 && r[ls-1] != '\n' {
			ls--
		}
		lines := strings.Split(string(r[ls:end]), "\n")
		all := true
		for _, l := range lines {
			all = all && strings.HasPrefix(strings.TrimLeft(l, " \t"), t.prefix)
		}
		first := 0
		for i, l := range lines {
			rest := strings.TrimLeft(l, " \t")
			indent := l[:len(l)-len(rest)]
			old := markerRe.FindString(rest)
			repl := t.prefix
			if all {
				repl = ""
			}
			lines[i] = indent + repl + rest[len(old):]
			if i == 0 {
				first = len([]rune(repl)) - len([]rune(old))
			}
		}
		out := string(r[:ls]) + strings.Join(lines, "\n") + string(r[end:])
		delta := len([]rune(out)) - len(r)
		return out, max(start+first, ls), max(end+delta, ls)
	default:
		open, close := []rune(t.wrap[0]), []rune(t.wrap[1])
		out := string(r[:start]) + string(open) + string(r[start:end]) + string(close) + string(r[end:])
		return out, start + len(open), end + len(open)
	}
}

// markerRe is a heading or list marker at a line's start, after its
// indentation: "= ", "== ", "- ", "+ ".
var markerRe = regexp.MustCompile(`^(=+|-|\+) +`)

func clamp(i, n int) int { return min(max(i, 0), n) }

// formatBar is the bar over the page: its tools in groups, each writing
// its Typst in the draft.
func (a *app) formatBar(c *ui.Context, pc *kirigo.PageContext) {
	pal := pc.Palette
	ui.Row(c.Key("format-bar")).Gap(4).Wrap().AlignItems(ui.Center).Padding(4).Radius(8).
		Background(pal.Window.Alpha(0.6)).BorderWidth(1).BorderColor(pal.Separator).KeepFocus().
		Children(func() {
			for g, group := range tools {
				if g > 0 {
					ui.Column(c.Key(fmt.Sprint("sep", g))).Width(1).Height(20).Background(pal.Separator).Margin(0, 4)
				}
				for i, t := range group {
					b := ui.ButtonBase(c.Key(fmt.Sprint("tool", g, "-", i))).Height(30).MinWidth(30).Padding(0, 6).Radius(6).Center().
						Label(t.label).Tooltip(t.label).Cursor(ui.CursorPointer).TextColor(pal.Text)
					if b.Hovered() {
						b.Background(pal.Hover.Alpha(0.35))
					}
					b.Children(func() {
						if svg := kirigo.Icon(t.icon, 16); svg != nil {
							ui.Icon(c, svg).Size(16, 16)
						} else {
							ui.Text(c, t.short).FontSize(13).Bold()
						}
					})
					if t.menu {
						b.PopoverMenuButton(a.templateMenu)
						continue
					}
					if b.Clicked() {
						if t.pick {
							a.pickImage()
						} else {
							a.useTool(t)
						}
					}
				}
			}
		})
}

// useTool applies t to the draft's selection, opening the editor first
// (with the caret at the end) where it is closed.
func (a *app) useTool(t tool) {
	if !a.editing {
		a.toggleEditing()
		n := len([]rune(a.draft))
		a.sel = [2]int{n, n}
	}
	a.draft, a.sel[0], a.sel[1] = t.apply(a.draft, a.sel[0], a.sel[1])
	a.setSel = true
	a.dirty = true
	a.later()
	a.invalidate()
}
