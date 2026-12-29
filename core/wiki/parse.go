package wiki

import (
	"regexp"
	"strings"
)

var (
	linkRe = regexp.MustCompile(`\[\[([^\[\]]+)\]\]`)
	// #wikilink("Pagina"): a link whose name has characters Typst reads
	wikilinkRe = regexp.MustCompile(`#wikilink\(\s*"((?:[^"\\]|\\.)+)"`)
	tagRe      = regexp.MustCompile(`#tag\(\s*"((?:[^"\\]|\\.)+)"\s*\)`)
	propRe     = regexp.MustCompile(`#prop\(`)
	// what Typst does not show as text: block comments, raw blocks, raw
	// spans, line comments (a "//" at the line's start or after a space,
	// so that https://... stays).
	blockCommentRe = regexp.MustCompile(`(?s)/\*.*?\*/`)
	rawBlockRe     = regexp.MustCompile("(?s)```.*?```")
	rawSpanRe      = regexp.MustCompile("`[^`\n]*`")
	lineCommentRe  = regexp.MustCompile(`(?m)(^|\s)//.*$`)
)

// Strip is src without comments and raw text, where [[...]] and #tag are
// not links or tags.
func Strip(src string) string {
	src = blockCommentRe.ReplaceAllString(src, "")
	src = rawBlockRe.ReplaceAllString(src, "")
	src = rawSpanRe.ReplaceAllString(src, "")
	return lineCommentRe.ReplaceAllString(src, "$1")
}

// Parse is what a page's text says about other pages: its [[links]]
// ("[[Pagina|testo]]" and "[[Pagina > Sezione]]" link Pagina), its #tag("...")s, and the named
// arguments of its #prop(...)s.
func Parse(src string) (links, tags []string, props map[string]string) {
	src = Strip(src)
	seen := map[string]bool{}
	for _, m := range linkRe.FindAllStringSubmatch(src, -1) {
		name, _, _ := strings.Cut(m[1], "|")
		name, _, _ = strings.Cut(name, ">") // [[Pagina > Sezione]] links Pagina; [[> Sezione]] this page
		if name = strings.TrimSpace(name); name != "" && !seen[key(name)] {
			seen[key(name)] = true
			links = append(links, name)
		}
	}
	for _, m := range wikilinkRe.FindAllStringSubmatch(src, -1) {
		name, _, _ := strings.Cut(unquote(`"`+m[1]+`"`), ">")
		if name = strings.TrimSpace(name); name != "" && !seen[key(name)] {
			seen[key(name)] = true
			links = append(links, name)
		}
	}
	seen = map[string]bool{}
	for _, m := range tagRe.FindAllStringSubmatch(src, -1) {
		name := unquote(`"` + m[1] + `"`)
		if !seen[key(name)] {
			seen[key(name)] = true
			tags = append(tags, name)
		}
	}
	for _, loc := range propRe.FindAllStringIndex(src, -1) {
		args, ok := balanced(src[loc[1]:])
		if !ok {
			continue
		}
		for _, a := range splitTop(args) {
			k, v, ok := strings.Cut(a, ":")
			k = strings.TrimSpace(k)
			if !ok || !isIdent(k) {
				continue
			}
			if props == nil {
				props = map[string]string{}
			}
			props[k] = value(strings.TrimSpace(v))
		}
	}
	return links, tags, props
}

// balanced is s up to the ")" closing an already open "(", strings and
// nested brackets skipped.
func balanced(s string) (string, bool) {
	depth := 1
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			i = endOfString(s, i)
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
			if depth == 0 {
				return s[:i], true
			}
		}
	}
	return "", false
}

func endOfString(s string, i int) int {
	for i++; i < len(s); i++ {
		if s[i] == '\\' {
			i++
		} else if s[i] == '"' {
			return i
		}
	}
	return len(s)
}

// splitTop splits s at the commas outside brackets and strings.
func splitTop(s string) []string {
	var out []string
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			i = endOfString(s, i)
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	if strings.TrimSpace(s[start:]) != "" {
		out = append(out, s[start:])
	}
	return out
}

// value is a #prop value as shown: a string unquoted, an array's items
// joined by ", ", anything else as written.
func value(v string) string {
	if strings.HasPrefix(v, "(") && strings.HasSuffix(v, ")") {
		items := splitTop(v[1 : len(v)-1])
		for i, it := range items {
			items[i] = value(strings.TrimSpace(it))
		}
		return strings.Join(items, ", ")
	}
	return unquote(v)
}

func unquote(v string) string {
	if len(v) < 2 || v[0] != '"' || v[len(v)-1] != '"' {
		return v
	}
	return strings.NewReplacer(`\"`, `"`, `\\`, `\`, `\n`, "\n").Replace(v[1 : len(v)-1])
}

func isIdent(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if !(r == '_' || r == '-' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r > 127 || i > 0 && r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}
