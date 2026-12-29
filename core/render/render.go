// Package render makes SVG of Typst text with the typst program: a page of
// the wiki under its preamble, at the wiki's root, in the colors the app
// passes. The result is kept in a cache by content, so a page that did not
// change is not compiled again.
package render

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Wrap is what comes before every page: the preamble and its rules.
const Wrap = "#import \"/typlore.typ\": *\n#show: typlore\n"

// Renderer compiles at Root with the program Typst.
type Renderer struct {
	// Typst is the typst program: $TYPLORE_TYPST, else "typst" in $PATH.
	Typst string
	Root  string
	// Cache is the folder of the SVG made; "" is the user's cache folder.
	Cache string
	// Timeout stops a compilation that takes too long; 0 is 20 s.
	Timeout time.Duration
}

// New is a renderer of the wiki at root.
func New(root string) *Renderer {
	r := &Renderer{Typst: os.Getenv("TYPLORE_TYPST"), Root: root}
	if r.Typst == "" {
		r.Typst = findTypst()
	}
	if dir, err := os.UserCacheDir(); err == nil {
		r.Cache = filepath.Join(dir, "typlore", "svg")
	} else {
		r.Cache = filepath.Join(os.TempDir(), "typlore-svg")
	}
	return r
}

// findTypst is typst in $PATH, else where brew, cargo and pip put it: the
// menu of the desktop starts apps with the session's PATH, which may lack
// what the shell's profile adds.
func findTypst() string {
	if p, err := exec.LookPath("typst"); err == nil {
		return p
	}
	home, _ := os.UserHomeDir()
	for _, p := range []string{
		"/home/linuxbrew/.linuxbrew/bin/typst",
		filepath.Join(home, ".linuxbrew", "bin", "typst"),
		filepath.Join(home, ".cargo", "bin", "typst"),
		filepath.Join(home, ".local", "bin", "typst"),
		"/usr/local/bin/typst",
	} {
		if info, err := os.Stat(p); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return p
		}
	}
	return "typst"
}

// ErrNoTypst is the error where the typst program is missing.
var ErrNoTypst = errors.New("il programma typst non c'è: installalo (es. `cargo install typst-cli`) o indica dov'è con TYPLORE_TYPST")

// Available tells whether the typst program can be run.
func (r *Renderer) Available() bool {
	_, err := exec.LookPath(r.Typst)
	return err == nil
}

// Error is typst's complaint about a page, its lines fit to show.
type Error struct{ Message string }

func (e *Error) Error() string { return e.Message }

// Render is the SVG of src, a page's text, with inputs (sys.inputs in
// Typst: title, colors) and a single page as tall as its content.
func (r *Renderer) Render(ctx context.Context, src string, inputs map[string]string) ([]byte, error) {
	if !r.Available() {
		return nil, ErrNoTypst
	}
	full := Wrap + src
	keys := make([]string, 0, len(inputs))
	for k := range inputs {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	h := sha256.New()
	pre, _ := os.ReadFile(filepath.Join(r.Root, "typlore.typ"))
	h.Write(pre)
	h.Write([]byte{0})
	h.Write([]byte(full))
	args := []string{"compile", "--root", r.Root, "--format", "svg"}
	for _, k := range keys {
		fmt.Fprintf(h, "\x00%s=%s", k, inputs[k])
		args = append(args, "--input", k+"="+inputs[k])
	}
	// a page that #embeds others changes with them: a cheap way to see
	// it is to put every page's time in the key when the page embeds.
	if strings.Contains(src, "#embed(") || strings.Contains(src, "#include") {
		fmt.Fprintf(h, "\x00%d", r.newest())
	}
	sum := hex.EncodeToString(h.Sum(nil))
	out := filepath.Join(r.Cache, sum[:2], sum+".svg")
	if b, err := os.ReadFile(out); err == nil {
		return b, nil
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return nil, err
	}

	timeout := r.Timeout
	if timeout == 0 {
		timeout = 20 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	// a file of its own: two pages of the same text (a version and the
	// page now) are laid out at once
	part, err := os.CreateTemp(filepath.Dir(out), sum[:8]+"-*.part.svg")
	if err != nil {
		return nil, err
	}
	tmp := part.Name()
	part.Close()
	// the page goes in by stdin, so it is compiled as written in the
	// editor, before it is saved
	cmd := exec.CommandContext(ctx, r.Typst, append(args, "-", tmp)...)
	cmd.Dir = r.Root
	cmd.Stdin = strings.NewReader(full)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		os.Remove(tmp)
		if ctx.Err() != nil {
			return nil, fmt.Errorf("typst: troppo lento (%v)", timeout)
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, &Error{Message: shiftLines(msg, strings.Count(Wrap, "\n"))}
	}
	if err := os.Rename(tmp, out); err != nil {
		os.Remove(tmp)
		if b, rerr := os.ReadFile(out); rerr == nil {
			return b, nil // the other one made it
		}
		return nil, err
	}
	return os.ReadFile(out)
}

// newest is the time of the newest file under pages/ and journals/.
func (r *Renderer) newest() int64 {
	var t int64
	for _, d := range []string{"pages", "journals"} {
		entries, _ := os.ReadDir(filepath.Join(r.Root, d))
		for _, e := range entries {
			if info, err := e.Info(); err == nil && info.ModTime().UnixNano() > t {
				t = info.ModTime().UnixNano()
			}
		}
	}
	return t
}

// shiftLines takes the lines of Wrap out of the line numbers of typst's
// messages about the page (stdin is "<stdin>:L:C"), so that they are the
// lines of the file.
func shiftLines(msg string, n int) string {
	var b strings.Builder
	for len(msg) > 0 {
		i := strings.Index(msg, "<stdin>:")
		if i < 0 {
			b.WriteString(msg)
			break
		}
		b.WriteString(msg[:i])
		rest := msg[i+len("<stdin>:"):]
		j := 0
		for j < len(rest) && rest[j] >= '0' && rest[j] <= '9' {
			j++
		}
		line := 0
		fmt.Sscan(rest[:j], &line)
		if j == 0 || line <= n {
			b.WriteString("<stdin>:")
			msg = rest
			continue
		}
		fmt.Fprintf(&b, "riga %d:", line-n)
		msg = rest[j+min(1, len(rest)-j):]
	}
	return b.String()
}
