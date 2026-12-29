// Package history keeps the versions of a wiki's pages in git, the wiki's
// folder being the repository: each save makes a commit (gathered for a
// few seconds), and a page's history is the commits that touched its file.
// It is go-git, Go alone: no git program is needed, as in the Flatpak.
package history

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// Ignore is what the wiki's .gitignore leaves out: the app's own files.
const Ignore = "# TypLORE: i file dell'app, non delle pagine\n.typlore/\n.cache/\n"

// Repo is a wiki's repository.
type Repo struct {
	root string

	mu      sync.Mutex
	r       *git.Repository
	pending map[string]string // path → message, of the commit to come
	timer   *time.Timer
	// Delay is how long saves gather before their commit: 0 is 3 s.
	Delay time.Duration
	// OnError is told what went wrong in a commit made later.
	OnError func(error)
}

// Version is a page's version: a commit that changed its file.
type Version struct {
	Hash    string
	When    time.Time
	Message string
	Deleted bool // the commit took the file away
}

// Open opens the repository of the wiki at root, making it where there is
// none, with its .gitignore.
func Open(root string) (*Repo, error) {
	r, err := git.PlainOpen(root)
	if errors.Is(err, git.ErrRepositoryNotExists) {
		r, err = git.PlainInit(root, false)
	}
	if err != nil {
		return nil, err
	}
	ign := filepath.Join(root, ".gitignore")
	if _, err := os.Stat(ign); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(ign, []byte(Ignore), 0o644); err != nil {
			return nil, err
		}
	}
	return &Repo{root: root, r: r, pending: map[string]string{}}, nil
}

func (h *Repo) rel(path string) (string, error) {
	rel, err := filepath.Rel(h.root, path)
	if err != nil {
		return "", err
	}
	return filepath.ToSlash(rel), nil
}

// signature is who commits: the user's git name and email where git has
// them, else TypLORE.
func signature() *object.Signature {
	s := &object.Signature{Name: "TypLORE", Email: "typlore@localhost", When: time.Now()}
	if c, err := config.LoadConfig(config.GlobalScope); err == nil {
		if c.User.Name != "" {
			s.Name = c.User.Name
		}
		if c.User.Email != "" {
			s.Email = c.User.Email
		}
	}
	return s
}

// Commit commits the files at paths (in the wiki; a missing one as taken
// away) with message, if they changed. It reports whether it committed.
func (h *Repo) Commit(message string, paths ...string) (bool, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.commit(message, paths)
}

func (h *Repo) commit(message string, paths []string) (bool, error) {
	wt, err := h.r.Worktree()
	if err != nil {
		return false, err
	}
	for _, p := range paths {
		rel, err := h.rel(p)
		if err != nil {
			return false, err
		}
		if _, err := os.Stat(p); err == nil {
			if _, err := wt.Add(rel); err != nil {
				return false, err
			}
		} else if _, err := wt.Remove(rel); err != nil && !errors.Is(err, object.ErrFileNotFound) && !strings.Contains(err.Error(), "entry not found") {
			return false, err
		}
	}
	return h.commitStaged(wt, message)
}

func (h *Repo) commitStaged(wt *git.Worktree, message string) (bool, error) {
	st, err := wt.Status()
	if err != nil {
		return false, err
	}
	staged := false
	for _, s := range st {
		if s.Staging != git.Unmodified && s.Staging != git.Untracked {
			staged = true
			break
		}
	}
	if !staged {
		return false, nil
	}
	_, err = wt.Commit(message, &git.CommitOptions{Author: signature()})
	return err == nil, err
}

// CommitAll commits every file of the wiki (the .gitignore's left out)
// with message: the first commit, or after an import.
func (h *Repo) CommitAll(message string) (bool, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	wt, err := h.r.Worktree()
	if err != nil {
		return false, err
	}
	if err := wt.AddWithOptions(&git.AddOptions{All: true}); err != nil {
		return false, err
	}
	return h.commitStaged(wt, message)
}

// Later commits path with message after Delay, with the others saved
// meanwhile: typing and saving does not make a commit a keystroke.
func (h *Repo) Later(path, message string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.pending[path] = message
	d := h.Delay
	if d == 0 {
		d = 3 * time.Second
	}
	if h.timer != nil {
		h.timer.Stop()
	}
	h.timer = time.AfterFunc(d, func() {
		if err := h.Flush(); err != nil && h.OnError != nil {
			h.OnError(err)
		}
	})
}

// Flush makes the commit Later waits for, now: as the app quits.
func (h *Repo) Flush() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.pending) == 0 {
		return nil
	}
	paths := make([]string, 0, len(h.pending))
	var msgs []string
	for p, m := range h.pending {
		paths = append(paths, p)
		msgs = append(msgs, m)
	}
	sort.Strings(msgs)
	msg := msgs[0]
	if len(msgs) > 1 {
		msg = "Modifiche a " + itoa(len(msgs)) + " pagine\n\n" + strings.Join(msgs, "\n")
	}
	h.pending = map[string]string{}
	_, err := h.commit(msg, paths)
	return err
}

// Log is the versions of the file at path, newest first.
func (h *Repo) Log(path string) ([]Version, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	rel, err := h.rel(path)
	if err != nil {
		return nil, err
	}
	head, err := h.r.Head()
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return nil, nil // no commit yet
	}
	if err != nil {
		return nil, err
	}
	iter, err := h.r.Log(&git.LogOptions{From: head.Hash(), FileName: &rel})
	if err != nil {
		return nil, err
	}
	defer iter.Close()
	var out []Version
	err = iter.ForEach(func(c *object.Commit) error {
		v := Version{Hash: c.Hash.String(), When: c.Author.When, Message: strings.TrimSpace(c.Message)}
		if _, err := c.File(rel); err != nil {
			v.Deleted = true
		}
		out = append(out, v)
		return nil
	})
	return out, err
}

// Content is the file at path as it was in the commit hash.
func (h *Repo) Content(path, hash string) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	rel, err := h.rel(path)
	if err != nil {
		return "", err
	}
	c, err := h.r.CommitObject(plumbing.NewHash(hash))
	if err != nil {
		return "", err
	}
	f, err := c.File(rel)
	if err != nil {
		return "", err
	}
	return f.Contents()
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
