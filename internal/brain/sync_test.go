package brain

import (
	"os"
	"path/filepath"
	"strings"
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

// A note an older aitk wrote for a file whose name has a secret is archived without its name.
func TestArchiveHidesASecretSourceName(t *testing.T) {
	root := t.TempDir()
	at := filepath.Join(root, "Rules", "standard-db-password-zk3qp9vlx7rt2wmb.md")
	os.MkdirAll(filepath.Dir(at), 0o755)
	os.WriteFile(at, []byte("---\nstatus: active\n---\n\nx\n"), 0o644)
	res := &SyncResult{}
	if err := archive(root, existingNote{path: at, clean: true, source: "docs/ai/standards/DB_PASSWORD=Zk3qP9vLx7Rt2WmB.md"}, false, res); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(res.Archived, ""); !strings.HasPrefix(got, "Rules/(name withheld") {
		t.Fatalf("archived: %q", got)
	}
	if got := shownPath("Rules/a.md", "docs/a.md"); got != "Rules/a.md" {
		t.Fatalf("an ordinary name stays: %q", got)
	}
}

func TestWithheldAsNamesACleanFolder(t *testing.T) {
	n := &note{front: front{Project: "api", ID: "api/rule/standard-x", Type: Rule, Source: "docs/DB_PASSWORD=Zk3qP9vLx7Rt2WmB/deep/x.md"}}
	if id, why := withheldAs(n); strings.Contains(id+why, "Zk3q") || !strings.Contains(why, "in docs (") || !strings.HasPrefix(id, "api/rule/withheld-") {
		t.Fatalf("%q %q", id, why)
	}
}
