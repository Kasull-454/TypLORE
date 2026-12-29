// Package importer brings a Logseq graph (the old one, of Markdown files)
// into a TypLORE wiki: each page as Typst, its images in the wiki's
// assets.
//
// The Markdown of a page becomes Typst as a person would write it:
//
//   - a block that is a heading ("- ## Atto") is a Typst heading ("== Atto"),
//     and what is under it its section, not a list inside a list;
//   - the blocks of a section are paragraphs, and those with blocks under
//     them lists (Options.Lists keeps every block a list item, as Logseq);
//   - bold, italics, strike, highlight, links, tags, images, tables, quotes,
//     code, tasks (TODO, DONE…) and properties become Typst's, or the
//     preamble's (#tag, #prop, #task, #embed);
//   - what Typst has no counterpart for (LaTeX, block references, queries,
//     macros) stays as raw text, and the report says so.
package importer

import (
	"net/url"
	"path"
	"regexp"
	"sort"
	"strings"
)

// Options are how a page is converted.
type Options struct {
	// Lists keeps every block a list item, as Logseq shows them; false
	// makes the blocks of a section with nothing under them paragraphs.
	Lists bool
	// Root is the wiki's folder, for file:// links to its assets that are
	// not images (a PDF).
	Root string
	// Page and Asset tell whether the graph has a page of that name and
	// an asset of that file name: an embed of a page that is not there, or
	// an image whose file is missing, would make typst fail on the whole
	// page, so they become a link and a text. nil is "yes".
	Page, Asset func(name string) bool
	// AssetDirs are more folders where Graph looks for the assets a page
	// shows, by file name, in their subfolders too: where the graph's
	// images were moved out of its assets/.
	AssetDirs []string
}

// Page is a converted page.
type Page struct {
	Typst    string
	Title    string   // the title:: property, "" where there is none
	Assets   []string // the files of the graph's assets it shows, as written ("../assets/x.png")
	Warnings []string // what stayed as it was, once each
}

type converter struct {
	opts     Options
	root     string
	assets   map[string]bool
	warnings map[string]bool
}

func (c *converter) warn(s string)  { c.warnings[s] = true }
func (c *converter) asset(p string) { c.assets[p] = true }

// block is a Logseq block: its lines (the first after "- "), its
// properties, its blocks.
type block struct {
	lines    []string
	props    [][2]string
	children []*block
}

var (
	propLineRe = regexp.MustCompile(`^([A-Za-z][\w-]*)::\s?(.*)$`)
	headingRe  = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	taskRe     = regexp.MustCompile(`^(TODO|DOING|DONE|LATER|NOW|WAITING|WAIT|CANCELED|CANCELLED|IN-PROGRESS)\s+`)
	priorityRe = regexp.MustCompile(`^\[#([ABC])\]\s*`)
	tableSepRe = regexp.MustCompile(`^\|?\s*:?-{2,}:?\s*(\|\s*:?-{2,}:?\s*)*\|?$`)
	orderedRe  = regexp.MustCompile(`^\d+[.)]\s`)
)

// hidden are the block properties Logseq keeps for itself.
var hidden = map[string]bool{
	"id": true, "collapsed": true, "heading": true, "card-last-interval": true,
	"card-repeats": true, "card-ease-factor": true, "card-next-schedule": true,
	"card-last-reviewed": true, "card-last-score": true, "logseq.order-list-type": true,
	"background-color": true, "ls-type": true, "hl-type": true, "hl-page": true,
}

// Convert is the Typst of the Logseq Markdown md.
func Convert(md string, opts Options) Page {
	c := &converter{opts: opts, root: opts.Root, assets: map[string]bool{}, warnings: map[string]bool{}}
	pageProps, blocks := parse(md)
	if len(blocks) > 0 && len(blocks[0].children) == 0 && onlyProps(blocks[0]) && len(pageProps) == 0 {
		pageProps, blocks = blocks[0].props, blocks[1:] // "- title:: …" as the first block
	}
	var b strings.Builder
	b.WriteString("#import \"/typlore.typ\": *\n")
	title := ""
	var props [][2]string
	var tags []string
	for _, p := range pageProps {
		k, v := strings.ToLower(p[0]), p[1]
		switch {
		case k == "title":
			title = v
		case k == "tags":
			tags = append(tags, splitList(v)...)
		case hidden[k] || k == "filters" || k == "public" || k == "exclude-from-graph-view":
		default:
			props = append(props, p)
		}
	}
	if len(props) > 0 || len(tags) > 0 {
		b.WriteString("\n")
		if len(props) > 0 {
			b.WriteString(c.propCall(props) + "\n")
		}
		for _, t := range tags {
			b.WriteString(`#tag("` + quote(t) + `") `)
		}
		if len(tags) > 0 {
			b.WriteString("\n")
		}
	}
	w := &writer{c: c, b: &b}
	w.blocks(blocks, 0, true)
	out := strings.TrimRight(b.String(), "\n ") + "\n"
	page := Page{Typst: out, Title: title}
	for a := range c.assets {
		page.Assets = append(page.Assets, a)
	}
	for w := range c.warnings {
		page.Warnings = append(page.Warnings, w)
	}
	sort.Strings(page.Assets)
	sort.Strings(page.Warnings)
	return page
}

func onlyProps(b *block) bool {
	if len(b.props) == 0 {
		return false
	}
	for _, l := range b.lines {
		if strings.TrimSpace(l) != "" {
			return false
		}
	}
	return true
}

func splitList(v string) []string {
	var out []string
	for _, s := range strings.Split(v, ",") {
		s = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(s), "[["), "]]"))
		s = strings.TrimPrefix(s, "#")
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// ---- parsing ----------------------------------------------------------------

// parse reads a Logseq page: the page's properties (the lines before its
// first block), and its blocks as a tree, by their indentation.
func parse(md string) (pageProps [][2]string, roots []*block) {
	md = strings.ReplaceAll(strings.ReplaceAll(md, "\r\n", "\n"), "\r", "\n")
	type open struct {
		col int
		b   *block
	}
	var stack []open
	var cur *block
	curCol := 0
	fence := false
	logbook := false
	for _, line := range strings.Split(md, "\n") {
		trimmed := strings.TrimLeft(line, " \t")
		col := columns(line[:len(line)-len(trimmed)])
		starts := !fence && (strings.HasPrefix(trimmed, "- ") || trimmed == "-")
		if starts {
			b := &block{lines: []string{strings.TrimPrefix(strings.TrimPrefix(trimmed, "-"), " ")}}
			for len(stack) > 0 && stack[len(stack)-1].col >= col {
				stack = stack[:len(stack)-1]
			}
			if len(stack) == 0 {
				roots = append(roots, b)
			} else {
				p := stack[len(stack)-1].b
				p.children = append(p.children, b)
			}
			stack = append(stack, open{col, b})
			cur, curCol = b, col
			if strings.HasPrefix(strings.TrimSpace(b.lines[0]), "```") {
				fence = true
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") {
			fence = !fence
		}
		if cur == nil { // before the first block: the page's properties
			if m := propLineRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
				pageProps = append(pageProps, [2]string{m[1], strings.TrimSpace(m[2])})
			} else if strings.TrimSpace(line) != "" {
				roots = append(roots, &block{lines: []string{strings.TrimSpace(line)}})
			}
			continue
		}
		// a line of the current block: its indentation is the block's, plus 2
		text := line
		if strip := curCol + 2; col >= strip {
			text = cut(line, strip)
		} else {
			text = trimmed
		}
		if !fence {
			switch t := strings.TrimSpace(text); {
			case t == ":LOGBOOK:":
				logbook = true
				continue
			case logbook:
				if t == ":END:" {
					logbook = false
				}
				continue
			}
			if m := propLineRe.FindStringSubmatch(strings.TrimSpace(text)); m != nil && !strings.HasPrefix(m[2], ":") {
				cur.props = append(cur.props, [2]string{m[1], strings.TrimSpace(m[2])})
				continue
			}
		}
		cur.lines = append(cur.lines, text)
	}
	// a first-line property ("- tags:: x") is a property too
	var fix func(bs []*block)
	fix = func(bs []*block) {
		for _, b := range bs {
			if len(b.lines) > 0 {
				if m := propLineRe.FindStringSubmatch(strings.TrimSpace(b.lines[0])); m != nil {
					b.props = append([][2]string{{m[1], strings.TrimSpace(m[2])}}, b.props...)
					b.lines = b.lines[1:]
				}
			}
			for len(b.lines) > 0 && strings.TrimSpace(b.lines[len(b.lines)-1]) == "" {
				b.lines = b.lines[:len(b.lines)-1]
			}
			fix(b.children)
		}
	}
	fix(roots)
	return pageProps, roots
}

// columns is the width of an indentation, a tab as 4.
func columns(ws string) int {
	n := 0
	for _, r := range ws {
		if r == '\t' {
			n += 4
		} else {
			n++
		}
	}
	return n
}

// cut takes the first n columns of indentation off line.
func cut(line string, n int) string {
	col := 0
	for i, r := range line {
		if col >= n || (r != ' ' && r != '\t') {
			return line[i:]
		}
		if r == '\t' {
			col += 4
		} else {
			col++
		}
	}
	return ""
}

// ---- writing ----------------------------------------------------------------

type writer struct {
	c      *converter
	b      *strings.Builder
	inList bool // the last thing written is an item of a top-level list
}

func (w *writer) heading(b *block) (level int, text string, ok bool) {
	if len(b.lines) == 0 {
		return 0, "", false
	}
	if m := headingRe.FindStringSubmatch(b.lines[0]); m != nil {
		return len(m[1]), m[2], true
	}
	for _, p := range b.props {
		if p[0] == "heading" && p[1] != "false" {
			l := 2
			if n := len(p[1]); n == 1 && p[1][0] >= '1' && p[1][0] <= '6' {
				l = int(p[1][0] - '0')
			}
			return l, b.lines[0], true
		}
	}
	return 0, "", false
}

// blocks writes bs: depth is their list depth (0: the section's own
// blocks), top tells the section's blocks from those inside a list.
func (w *writer) blocks(bs []*block, depth int, top bool) {
	for _, b := range bs {
		if level, text, ok := w.heading(b); ok && top {
			w.inList = false
			w.b.WriteString("\n" + strings.Repeat("=", level) + " " + w.c.inline(text) + "\n")
			w.props(b, "")
			if rest := b.lines[1:]; len(rest) > 0 {
				w.paragraph(rest)
			}
			w.blocks(b.children, 0, true)
			continue
		}
		if len(b.lines) == 0 && len(b.children) == 0 && len(b.props) == 0 {
			continue // an empty block
		}
		if top && depth == 0 && len(b.children) == 0 && !w.c.opts.Lists && !isListy(b) {
			w.inList = false
			w.b.WriteString("\n")
			w.paragraphBlock(b)
			continue
		}
		w.item(b, depth)
	}
}

// isListy tells a block that reads as an item (a task) from a paragraph.
func isListy(b *block) bool {
	return len(b.lines) > 0 && taskRe.MatchString(b.lines[0])
}

func (w *writer) paragraphBlock(b *block) {
	w.props(b, "")
	w.content(b.lines, "", true)
}

func (w *writer) paragraph(lines []string) {
	w.b.WriteString("\n")
	w.content(lines, "", true)
}

// item writes b as a list item at depth, its blocks under it.
func (w *writer) item(b *block, depth int) {
	if depth == 0 {
		if !w.inList {
			w.b.WriteString("\n") // a list starts: a blank line from what is before
		}
		w.inList = true
	}
	indent := strings.Repeat("  ", depth)
	lines := b.lines
	if len(lines) == 0 {
		lines = []string{""}
	}
	if level, text, ok := w.heading(b); ok {
		// a heading inside a list: strong, as Typst has no heading there
		_ = level
		lines = append([]string{"**" + text + "**"}, lines[1:]...)
	}
	w.b.WriteString(indent + "- ")
	w.content(lines, indent+"  ", false)
	w.props(b, indent+"  ")
	w.blocks(b.children, depth+1, false)
}

// props writes a block's properties the reader sees, as #prop.
func (w *writer) props(b *block, indent string) {
	var shown [][2]string
	for _, p := range b.props {
		if !hidden[strings.ToLower(p[0])] {
			shown = append(shown, p)
		}
	}
	if len(shown) > 0 {
		w.b.WriteString(indent + w.c.propCall(shown) + "\n")
	}
}

func (c *converter) propCall(props [][2]string) string {
	var parts []string
	for _, p := range props {
		k := strings.ToLower(p[0])
		v := strings.TrimSpace(p[1])
		var val string
		switch {
		case strings.Contains(v, "[[") || strings.Contains(v, "#"):
			val = "[" + c.inline(v) + "]"
		default:
			val = `"` + quote(v) + `"`
		}
		parts = append(parts, propKey(k)+": "+val)
	}
	return "#prop(" + strings.Join(parts, ", ") + ")"
}

// propKey is a property's name as a Typst argument: quoted where it is no
// identifier.
func propKey(k string) string {
	ok := k != ""
	for i, r := range k {
		if !(r == '_' || r == '-' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || i > 0 && r >= '0' && r <= '9') {
			ok = false
		}
	}
	if ok {
		return k
	}
	return `"` + quote(k) + `"`
}

// content writes a block's lines: text with its line breaks, and the code,
// tables and quotes among them. indent goes before every line but the
// first (written after "- "); para tells a paragraph, whose first line is
// at the line's start too.
func (w *writer) content(lines []string, indent string, para bool) {
	first := true
	put := func(s string) {
		if !first || para {
			w.b.WriteString(indent)
		}
		w.b.WriteString(s + "\n")
		first = false
	}
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		t := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(t, "```"):
			// a code block, as it is: Typst's raw is Markdown's
			if !first && !para {
				w.b.WriteString("\n")
			}
			put(t)
			for i++; i < len(lines); i++ {
				w.b.WriteString(indent + lines[i] + "\n")
				if strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
					break
				}
			}
			first = false
		case strings.HasPrefix(t, "|") && i+1 < len(lines) && tableSepRe.MatchString(strings.TrimSpace(lines[i+1])):
			j := i
			var rows []string
			for ; j < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[j]), "|"); j++ {
				rows = append(rows, strings.TrimSpace(lines[j]))
			}
			if !first {
				w.b.WriteString("\n")
			}
			for k, l := range strings.Split(w.c.table(rows), "\n") {
				if k > 0 || !first || para {
					w.b.WriteString(indent)
				}
				w.b.WriteString(l + "\n")
			}
			first = false
			i = j - 1
		case strings.HasPrefix(t, ">"):
			var q []string
			for ; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">"); i++ {
				q = append(q, w.c.inline(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[i]), ">"))))
			}
			i--
			put("#quote(block: true)[" + strings.Join(q, " \\ ") + "]")
		default:
			text := w.c.lineText(t, first && !para)
			if i+1 < len(lines) && strings.TrimSpace(lines[i+1]) != "" && !strings.HasPrefix(strings.TrimSpace(lines[i+1]), "```") {
				text += " \\" // Logseq keeps the line breaks of a block
			}
			if t == "" {
				w.b.WriteString("\n")
				continue
			}
			put(text)
		}
	}
	if first {
		w.b.WriteString("\n")
	}
}

// lineText is a line of text, its task and priority as the preamble's,
// what would start markup at a line's start escaped.
func (c *converter) lineText(t string, item bool) string {
	prefix := ""
	if m := taskRe.FindStringSubmatch(t); m != nil {
		state := m[1]
		if state == "CANCELLED" {
			state = "CANCELED"
		}
		prefix = `#task("` + state + `") `
		t = t[len(m[0]):]
	}
	if m := priorityRe.FindStringSubmatch(t); m != nil {
		prefix += `#prop(priorità: "` + m[1] + `") `
		t = t[len(m[0]):]
	}
	if m := headingRe.FindStringSubmatch(t); m != nil && !item {
		t = "**" + m[2] + "**" // a heading on a block's second line
	}
	s := c.inline(t)
	if prefix == "" {
		switch {
		case strings.HasPrefix(s, "= ") || s == "=" || strings.HasPrefix(s, "=="),
			strings.HasPrefix(s, "- ") || s == "-",
			strings.HasPrefix(s, "+ ") || s == "+",
			strings.HasPrefix(s, "/ "):
			s = `\` + s
		case orderedRe.MatchString(s):
			i := strings.IndexAny(s, ".)")
			s = s[:i] + `\` + s[i:]
		}
	}
	return prefix + s
}

// table is a Markdown table (its rows, the separator second) as #table.
func (c *converter) table(rows []string) string {
	split := func(r string) []string {
		r = strings.TrimSpace(r)
		r = strings.TrimPrefix(r, "|")
		r = strings.TrimSuffix(r, "|")
		var cells []string
		var cur strings.Builder
		for i := 0; i < len(r); i++ {
			if r[i] == '\\' && i+1 < len(r) && r[i+1] == '|' {
				cur.WriteByte('|')
				i++
				continue
			}
			if r[i] == '|' {
				cells = append(cells, strings.TrimSpace(cur.String()))
				cur.Reset()
				continue
			}
			cur.WriteByte(r[i])
		}
		return append(cells, strings.TrimSpace(cur.String()))
	}
	head := split(rows[0])
	n := len(head)
	var b strings.Builder
	b.WriteString("#table(\n  columns: " + itoa(n) + ",\n  table.header(")
	for i, h := range head {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString("[*" + c.inline(h) + "*]")
	}
	b.WriteString("),\n")
	for _, r := range rows[2:] {
		cells := split(r)
		for len(cells) < n {
			cells = append(cells, "")
		}
		b.WriteString("  ")
		for i, cell := range cells[:n] {
			if i > 0 {
				b.WriteString(" ")
			}
			b.WriteString("[" + c.inline(cell) + "],")
		}
		b.WriteString("\n")
	}
	b.WriteString(")")
	return b.String()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var d []byte
	for ; n > 0; n /= 10 {
		d = append([]byte{byte('0' + n%10)}, d...)
	}
	return string(d)
}

// assetName is the file name of an asset path as Logseq writes it.
func assetName(p string) string {
	if u, err := url.PathUnescape(p); err == nil {
		p = u
	}
	return path.Base(p)
}
