package importer

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// inline is a line of Logseq Markdown as Typst markup: what Markdown
// marks becomes Typst's (bold, italics, links, tags, images…), and the
// rest is text, with the characters Typst reads as markup escaped.
type inline struct {
	c    *converter
	out  strings.Builder
	code bool // the last thing written was code (#f(...)): a "[", "(" or "." after it would continue it
}

var (
	urlRe      = regexp.MustCompile(`^https?://[^\s<>()\[\]{}"']+`)
	imageRe    = regexp.MustCompile(`^!\[([^\]]*)\]\(([^)\s]+)(?:\s+"[^"]*")?\)(\{[^}]*\})?`)
	mdLinkRe   = regexp.MustCompile(`^\[([^\]]*)\]\(([^)\s]+)\)`)
	pageLinkRe = regexp.MustCompile(`^\[([^\]]*)\]\(\[\[([^\]]+)\]\]\)`)
	tagWordRe  = regexp.MustCompile(`^#([\p{L}\p{N}_/.\-]+[\p{L}\p{N}_/\-])|^#([\p{L}\p{N}_])`)
	blockRefRe = regexp.MustCompile(`^\(\(([0-9a-f-]{36})\)\)`)
	macroRe    = regexp.MustCompile(`^\{\{([^{}]*)\}\}`)
	embedRe    = regexp.MustCompile(`^embed\s+\[\[([^\]]+)\]\]\s*$`)
	sizeRe     = regexp.MustCompile(`:width\s+(\d+)`)
)

// specials are the characters Typst reads as markup in text.
const specials = `\#$*_@<>` + "`" + `~[]`

func (c *converter) inline(s string) string {
	in := &inline{c: c}
	in.run(s)
	return in.out.String()
}

func (in *inline) text(s string) {
	for _, r := range s {
		in.char(r)
	}
}

func (in *inline) char(r rune) {
	// a lone ] is an error for Typst, and [ after code would be its argument:
	// the brackets of the text are escaped as the other specials
	if strings.ContainsRune(specials, r) || in.code && (r == '(' || r == '.') {
		in.out.WriteByte('\\')
	}
	in.out.WriteRune(r)
	in.code = false
}

func (in *inline) raw(s string) { in.out.WriteString(s); in.code = false }

func (in *inline) call(s string) { in.out.WriteString(s); in.code = true }

// wordBefore tells whether the text written so far ends in a letter or
// digit, where Typst's * and _ would not start strong or emphasis.
func (in *inline) wordBefore() bool {
	s := in.out.String()
	r, _ := utf8.DecodeLastRuneInString(s)
	return s != "" && (unicode.IsLetter(r) || unicode.IsDigit(r))
}

func (in *inline) run(s string) {
	for i := 0; i < len(s); {
		rest := s[i:]
		switch {
		case strings.HasPrefix(rest, "`"):
			if j := strings.Index(rest[1:], "`"); j >= 0 {
				in.raw(rest[:j+2]) // Typst's raw is Markdown's
				i += j + 2
				continue
			}
		case strings.HasPrefix(rest, "!["):
			if m := imageRe.FindStringSubmatch(rest); m != nil {
				in.image(m[2], m[3])
				i += len(m[0])
				continue
			}
		case strings.HasPrefix(rest, "[["):
			if end := closing(rest); end > 0 {
				in.pageLink(rest[2:end], "")
				i += end + 2
				continue
			}
		case strings.HasPrefix(rest, "[") && pageLinkRe.MatchString(rest):
			m := pageLinkRe.FindStringSubmatch(rest)
			in.pageLink(m[2], m[1])
			i += len(m[0])
			continue
		case strings.HasPrefix(rest, "[") && mdLinkRe.MatchString(rest):
			m := mdLinkRe.FindStringSubmatch(rest)
			in.link(m[2], m[1])
			i += len(m[0])
			continue
		case strings.HasPrefix(rest, "#[["):
			if end := closing(rest[1:]); end > 0 {
				in.tag(rest[3 : end+1])
				i += end + 3
				continue
			}
		case strings.HasPrefix(rest, "#") && !in.wordBefore():
			if m := tagWordRe.FindStringSubmatch(rest); m != nil {
				in.tag(m[1] + m[2])
				i += len(m[0])
				continue
			}
		case strings.HasPrefix(rest, "(("):
			if m := blockRefRe.FindStringSubmatch(rest); m != nil {
				in.c.warn("riferimenti a blocchi ((…)), lasciati come testo")
				in.raw("`" + m[0] + "`")
				i += len(m[0])
				continue
			}
		case strings.HasPrefix(rest, "{{"):
			if m := macroRe.FindStringSubmatch(rest); m != nil {
				in.macro(strings.TrimSpace(m[1]), m[0])
				i += len(m[0])
				continue
			}
		case strings.HasPrefix(rest, "http://") || strings.HasPrefix(rest, "https://"):
			if u := urlRe.FindString(rest); u != "" {
				u = strings.TrimRight(u, ".,;:!?")
				in.call(`#link("` + quote(u) + `")`)
				i += len(u)
				continue
			}
		case strings.HasPrefix(rest, "$$"):
			if j := strings.Index(rest[2:], "$$"); j >= 0 {
				in.c.warn("formule LaTeX, lasciate come testo grezzo")
				in.raw("`" + rest[:j+4] + "`")
				i += j + 4
				continue
			}
		case strings.HasPrefix(rest, "$"):
			if j := strings.Index(rest[1:], "$"); j > 0 && !strings.ContainsAny(rest[1:j+1], " \t") || j > 0 && looksMath(rest[1:j+1]) {
				in.c.warn("formule LaTeX, lasciate come testo grezzo")
				in.raw("`" + rest[:j+2] + "`")
				i += j + 2
				continue
			}
		}
		if n, ok := in.span(rest); ok {
			i += n
			continue
		}
		if strings.HasPrefix(rest, "//") || strings.HasPrefix(rest, "/*") {
			in.raw(`\/`) // a comment, for Typst
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(rest)
		in.char(r)
		i += size
	}
}

// spans are Markdown's marks around text, and Typst's for them: as markup
// where it can be (between words), else as a function.
var spans = []struct {
	open, close string
	typst       [2]string // markup
	fn          string    // function, where markup would not work
}{
	{"**", "**", [2]string{"*", "*"}, "#strong"},
	{"__", "__", [2]string{"*", "*"}, "#strong"},
	{"~~", "~~", [2]string{"", ""}, "#strike"},
	{"==", "==", [2]string{"", ""}, "#highlight"},
	{"^^", "^^", [2]string{"", ""}, "#highlight"},
	{"*", "*", [2]string{"_", "_"}, "#emph"},
	{"_", "_", [2]string{"_", "_"}, "#emph"},
}

func (in *inline) span(rest string) (int, bool) {
	for _, sp := range spans {
		if !strings.HasPrefix(rest, sp.open) {
			continue
		}
		body := rest[len(sp.open):]
		j := strings.Index(body, sp.close)
		if j <= 0 || strings.HasPrefix(body, " ") || strings.HasSuffix(body[:j], " ") {
			continue
		}
		if len(sp.open) == 1 && in.wordBefore() {
			continue // snake_case, 2*3*4
		}
		inner := in.c.inline(body[:j])
		after := rest[len(sp.open)+j+len(sp.close):]
		r, _ := utf8.DecodeRuneInString(after)
		wordAfter := after != "" && (unicode.IsLetter(r) || unicode.IsDigit(r))
		if sp.typst[0] != "" && !in.wordBefore() && !wordAfter {
			in.raw(sp.typst[0] + inner + sp.typst[1])
		} else {
			in.call(sp.fn + "[" + inner + "]")
		}
		return len(sp.open) + j + len(sp.close), true
	}
	return 0, false
}

// pageLink is [[name]] (or [label]([[name]])): the same in Typst, or the
// preamble's #wikilink where the name has characters Typst would read.
func (in *inline) pageLink(name, label string) {
	name = strings.TrimSpace(name)
	if strings.ContainsAny(name, specials+"|>\n") || strings.ContainsAny(label, specials+"|\n") || strings.Contains(name, "//") {
		call := `#wikilink("` + quote(name) + `"`
		if label != "" {
			call += `, label: [` + in.c.inline(label) + `]`
		}
		in.call(call + ")")
		return
	}
	if label != "" && label != name {
		in.raw("[[" + name + "|" + label + "]]")
	} else {
		in.raw("[[" + name + "]]")
	}
}

func (in *inline) tag(name string) {
	in.call(`#tag("` + quote(strings.TrimSpace(name)) + `")`)
}

func (in *inline) link(url, label string) {
	if strings.HasPrefix(url, "../assets/") || strings.HasPrefix(url, "assets/") {
		in.c.asset(url)
		url = "/assets/" + assetName(url)
		in.call(`#link("` + quote(fileURL(in.c, url)) + `")[` + in.c.inline(label) + `]`)
		return
	}
	in.call(`#link("` + quote(url) + `")[` + in.c.inline(label) + `]`)
}

// image is ![…](path){:width …}: a wiki image (copied in its assets) as
// #image, an image on the web as a link to it (typst does not download).
func (in *inline) image(path, attrs string) {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		in.c.warn("immagini dal web, diventate collegamenti")
		in.call(`#link("` + quote(path) + `")[immagine]`)
		return
	}
	name := assetName(path)
	if in.c.opts.Asset != nil && !in.c.opts.Asset(name) {
		in.c.warn("immagini il cui file manca, lasciate come nome")
		in.raw("`" + name + "`")
		return
	}
	in.c.asset(path)
	width := "100%"
	if m := sizeRe.FindStringSubmatch(attrs); m != nil {
		width = m[1] + "pt"
	}
	if !isImage(name) {
		in.call(`#link("` + quote(fileURL(in.c, "/assets/"+name)) + `")[` + escapeText(name) + `]`)
		return
	}
	in.call(`#image("/assets/` + quote(name) + `", width: ` + width + `)`)
}

func (in *inline) macro(body, whole string) {
	if m := embedRe.FindStringSubmatch(body); m != nil {
		name := strings.TrimSpace(m[1])
		if in.c.opts.Page != nil && !in.c.opts.Page(name) {
			in.c.warn("embed di pagine che non ci sono, diventati collegamenti")
			in.pageLink(name, "")
			return
		}
		in.call(`#embed("` + quote(name) + `")`)
		return
	}
	if strings.HasPrefix(body, "cloze ") {
		in.call("#highlight[" + in.c.inline(strings.TrimPrefix(body, "cloze ")) + "]")
		return
	}
	in.c.warn("macro {{…}} (query, renderer, video…), lasciate come testo grezzo")
	in.raw("`" + whole + "`")
}

// closing is the index of the "]]" closing the "[[" at s's start, nested
// ones skipped; 0 where there is none.
func closing(s string) int {
	depth := 0
	for i := 0; i+1 < len(s); i++ {
		switch {
		case s[i] == '[' && s[i+1] == '[':
			depth++
			i++
		case s[i] == ']' && s[i+1] == ']':
			depth--
			if depth == 0 {
				return i
			}
			i++
		case s[i] == '\n':
			return 0
		}
	}
	return 0
}

func looksMath(s string) bool { return strings.ContainsAny(s, `\^_{}`) }

// quote is s for a Typst string literal.
func quote(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
}

// escapeText is s as Typst text, every special escaped.
func escapeText(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune(specials, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isImage(name string) bool {
	switch strings.ToLower(name[strings.LastIndex(name, ".")+1:]) {
	case "png", "jpg", "jpeg", "gif", "svg", "webp":
		return true
	}
	return false
}

// fileURL is a file of the wiki as a link typst can write: a file:// URL.
func fileURL(c *converter, path string) string {
	if c.root == "" {
		return path
	}
	return "file://" + c.root + path
}
