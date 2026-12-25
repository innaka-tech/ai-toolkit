package brain

import (
	"os"
	"path/filepath"
	"testing"
)

// A note written from another repository is never "clean" for this one, so a sync cannot
// overwrite it even if two repositories ever end up in one folder.
func TestCleanNeedsTheSameRepository(t *testing.T) {
	n := &note{front: front{Schema: Schema, ID: "api/decision/adr-0001", Repo: "alpha", Type: Decision, Project: "api", Visibility: "work", Status: "active"}, Title: "ADR-0001: X", Body: "Text."}
	text := render(n)
	alpha, beta := &Vault{Repo: "alpha"}, &Vault{Repo: "beta"}
	if !clean(alpha, text, n.ID) {
		t.Fatal("a note this repository wrote, unchanged, is clean")
	}
	if clean(beta, text, n.ID) {
		t.Fatal("a note of another repository must never count as clean")
	}
	if clean(alpha, text+"edit\n", n.ID) {
		t.Fatal("an edited note is not clean")
	}
}

func TestRecallLimitCountsFolders(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir()) // as Open does; the macOS temp folder is a link
	if err != nil {
		t.Fatal(err)
	}
	v := &Vault{Dir: dir, Project: "me", Repo: "r", Visibility: "work", Folders: []string{"Notes"}}
	old := walkLimit
	walkLimit = 3
	defer func() { walkLimit = old }()
	for _, d := range []string{"a", "b", "c", "d"} {
		if err := os.MkdirAll(filepath.Join(v.Dir, "Notes", d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(v.Dir, "Notes", "z.md"), []byte("# Ledger posting\n\nLedger posting rows.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := Recall(v, "ledger posting", 5); len(got) != 0 {
		t.Fatalf("folders count toward the limit: %v", got)
	}
	walkLimit = old
	if got := Recall(v, "ledger posting", 5); len(got) != 1 {
		t.Fatalf("the note is found within the limit: %v", got)
	}
}
