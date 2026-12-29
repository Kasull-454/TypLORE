package history

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHistory(t *testing.T) {
	root := t.TempDir()
	h, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(root, "pages"), 0o755)
	os.MkdirAll(filepath.Join(root, ".typlore"), 0o755)
	os.WriteFile(filepath.Join(root, ".typlore", "recenti"), []byte("x"), 0o644)
	anna := filepath.Join(root, "pages", "Anna.typ")
	os.WriteFile(anna, []byte("uno"), 0o644)
	if ok, err := h.CommitAll("Inizio"); !ok || err != nil {
		t.Fatalf("CommitAll = %v, %v", ok, err)
	}
	if ok, _ := h.Commit("niente", anna); ok {
		t.Error("committed a file that did not change")
	}
	os.WriteFile(anna, []byte("due"), 0o644)
	h.Delay = 20 * time.Millisecond
	h.Later(anna, "Modifica: Anna")
	time.Sleep(200 * time.Millisecond)
	os.Remove(anna)
	if ok, err := h.Commit("Eliminata: Anna", anna); !ok || err != nil {
		t.Fatalf("delete commit = %v, %v", ok, err)
	}
	log, err := h.Log(anna)
	if err != nil {
		t.Fatal(err)
	}
	if len(log) != 3 || !log[0].Deleted || log[1].Message != "Modifica: Anna" || log[2].Message != "Inizio" {
		t.Fatalf("log = %+v", log)
	}
	if s, _ := h.Content(anna, log[2].Hash); s != "uno" {
		t.Errorf("first version = %q", s)
	}
	if s, _ := h.Content(anna, log[1].Hash); s != "due" {
		t.Errorf("second version = %q", s)
	}
	// .typlore stays out
	if l, _ := h.Log(filepath.Join(root, ".typlore", "recenti")); len(l) != 0 {
		t.Errorf(".typlore in git: %+v", l)
	}
}
