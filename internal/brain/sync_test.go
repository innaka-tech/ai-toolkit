package brain

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/innaka-tech/ai-toolkit/v2/internal/project"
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

const kv = "DB_PASSWORD=Zk3qP9vLx7Rt2WmB"

func holds(s string) bool { return strings.Contains(strings.ToLower(s), "zk3qp9vlx7rt2wmb") }

// oldProject is a project whose vault holds notes that an older aitk wrote from secret names and
// titles: unchanged since, so their hash is right.
func oldProject(t *testing.T) (*project.Project, *Vault) {
	t.Helper()
	dir, vault := t.TempDir(), t.TempDir()
	for _, a := range [][]string{{"init", "-q", "-b", "main", dir}, {"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "init"}} {
		if out, err := exec.Command("git", a...).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	os.WriteFile(filepath.Join(dir, "aitk.toml"), []byte("[project]\nname = \"api\"\n[brain]\nenabled = true\nid = \"api\"\n"), 0o644)
	t.Setenv("AITK_BRAIN_DIR", vault)
	p, err := project.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	v, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	put := func(typ, id, title, source, rel string) {
		n := &note{front: front{Schema: Schema, ID: v.Project + "/" + id, Repo: v.Repo, Type: typ, Project: v.Project, Visibility: v.Visibility, Status: "active", Source: source, Tags: []string{"aitk"}}, Title: title, Body: "Because.", Rel: rel}
		text, copied := promotedText(n)
		files := map[string]string{filepath.Join(v.ProjectDir(), filepath.FromSlash(rel)): render(n)}
		if typ != Incident { // never promoted
			files[filepath.Join(v.globalDir(), filepath.FromSlash(copied))] = text
		}
		for at, s := range files {
			os.MkdirAll(filepath.Dir(at), 0o755)
			os.WriteFile(at, []byte(s), 0o644)
		}
	}
	put(Decision, "decision/adr-0003", "ADR-0003: "+kv, "docs/adr/0003-x.md", "Decisions/adr-0003-db-password-zk3qp9vlx7rt2wmb.md")
	put(Lesson, "lesson/0123456789", "Config note: "+kv, "docs/ai/knowledge/ops.md", "Lessons/config-note-db-password-zk3qp9vlx7rt2wmb-012345.md")
	put(Rule, "rule/standard-db-password-zk3qp9vlx7rt2wmb", "Standard: "+kv, "docs/ai/standards/"+kv+".md", "Rules/standard-db-password-zk3qp9vlx7rt2wmb.md")
	put(Incident, "incident/2026-db-password-zk3qp9vlx7rt2wmb", "Failed: Checkout timeouts", "docs/ai/incidents/2026-"+kv+".md", "Incidents/2026-db-password-zk3qp9vlx7rt2wmb.md")
	return p, v
}

func TestOldNotesWithASecretInTheirNameAreNotPrinted(t *testing.T) {
	p, v := oldProject(t)
	list, err := Promotions(p, v)
	if err != nil || len(list) != 3 {
		t.Fatalf("three orphans: %v %v", list, err)
	}
	for _, x := range list {
		if holds(x.ID + x.Title + x.Path) {
			t.Errorf("the list prints it: %+v", x)
		}
		if x.Type == Decision && !strings.HasPrefix(x.Path, "aitk/Global/Decisions/adr-0003-") {
			t.Errorf("a harmless name stays: %+v", x)
		}
	}
	// The title is corrected: the note moves.
	os.MkdirAll(p.Path("docs/adr"), 0o755)
	os.WriteFile(p.Path("docs/adr/0003-x.md"), []byte("---\nstatus: accepted\ndate: 2026-12-01\n---\n\n# ADR-0003: Use a vault\n\nBecause.\n"), 0o644)
	r, err := Sync(p, v, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Moved) != 1 || len(r.Archived) != 3 || holds(strings.Join(append(r.Moved, r.Archived...), " ")) {
		t.Fatalf("moved %q archived %q", r.Moved, r.Archived)
	}
	if !strings.Contains(r.Moved[0], "Decisions/adr-0003(name withheld") || !strings.Contains(strings.Join(r.Archived, " "), "-012345.md") {
		t.Fatalf("the harmless part of a name stays: %q %q", r.Moved, r.Archived)
	}
}

func TestOldNotesEditedByHandAreNotPrinted(t *testing.T) {
	p, v := oldProject(t)
	filepath.WalkDir(v.ProjectDir(), func(at string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := os.ReadFile(at)
			os.WriteFile(at, append(b, "mine\n"...), 0o644)
		}
		return nil
	})
	// One title is corrected, so its note would move.
	os.MkdirAll(p.Path("docs/adr"), 0o755)
	os.WriteFile(p.Path("docs/adr/0003-x.md"), []byte("---\nstatus: accepted\ndate: 2026-12-01\n---\n\n# ADR-0003: Use a vault\n\nBecause.\n"), 0o644)
	r, err := Sync(p, v, false)
	if err != nil || len(r.Conflicts) != 4 || holds(strings.Join(r.Conflicts, " ")) {
		t.Fatalf("%v %q", err, r.Conflicts)
	}
}

// Another project never recalls such a note: its heading hides the secret behind "ADR-0003: ".
func TestOldNotesAreNotRecalled(t *testing.T) {
	_, v := oldProject(t)
	other := *v
	other.Project, other.Repo = "web", "web"
	blocked := func(id, title, why string) {
		n := &note{front: front{Schema: Schema, ID: "api/blocker/" + id, Repo: v.Repo, Type: Blocker, Project: v.Project, Visibility: v.Visibility, Status: "active"}, Title: "Blocked: " + title, Body: why}
		os.MkdirAll(filepath.Join(v.ProjectDir(), "Blockers"), 0o755)
		os.WriteFile(filepath.Join(v.ProjectDir(), "Blockers", id+".md"), []byte(render(n)), 0o644)
	}
	blocked("t-1", "Worker stuck", "Waiting for "+kv+" from ops")
	blocked("t-2", "Worker stuck", "Waiting for DB_PASSWORD: Zk3qP9vLx7Rt2WmB")
	blocked("t-4", "Worker stuck", "Waiting for DB_PWD=Zk3qP9vLx7Rt2WmB from ops team")
	blocked("t-5", kv, "Worker stuck.")
	if hits := Recall(&other, "config note standard because password checkout timeouts worker stuck", 10); len(hits) != 0 {
		t.Fatalf("recalled: %+v", hits)
	}
	blocked("t-3", "Worker stuck", "Waiting for the vendor's answer: they check the token")
	if hits := Recall(&other, "worker stuck vendor", 10); len(hits) != 1 {
		t.Fatalf("an ordinary blocker is recalled: %+v", hits)
	}
	ok := &note{front: front{Schema: Schema, ID: "api/decision/adr-0004", Repo: v.Repo, Type: Decision, Project: v.Project, Visibility: v.Visibility, Status: "active"}, Title: "ADR-0004: Password rotation", Body: "Because."}
	os.WriteFile(filepath.Join(v.ProjectDir(), "Decisions", "adr-0004-password-rotation.md"), []byte(render(ok)), 0o644)
	if hits := Recall(&other, "password rotation because", 10); len(hits) != 1 {
		t.Fatalf("an ordinary note is recalled: %+v", hits)
	}
}

// A file error names the file: here the temporary file's name is too long.
func TestArchiveErrorHidesTheName(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("name limits differ")
	}
	root := t.TempDir()
	at := filepath.Join(root, "Rules", "standard-db-password-zk3qp9vlx7rt2wmb-"+strings.Repeat("x", 205)+".md")
	os.MkdirAll(filepath.Dir(at), 0o755)
	if err := os.WriteFile(at, []byte("---\nstatus: active\n---\n\nx\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := archive(root, existingNote{path: at, typ: Rule, hidden: true, clean: true}, false, &SyncResult{})
	if err == nil || holds(err.Error()) || !strings.Contains(err.Error(), "Rules/(name withheld") {
		t.Fatalf("%v", err)
	}
}

func TestWithheldAsNamesACleanFolder(t *testing.T) {
	n := &note{front: front{Project: "api", ID: "api/rule/standard-x", Type: Rule, Source: "docs/DB_PASSWORD=Zk3qP9vLx7Rt2WmB/deep/x.md"}}
	if id, why := withheldAs(n); strings.Contains(id+why, "Zk3q") || !strings.Contains(why, "in docs (") || !strings.HasPrefix(id, "api/rule/withheld-") {
		t.Fatalf("%q %q", id, why)
	}
}

func TestWithheldAsAdvice(t *testing.T) {
	const token = "AKIAZ3QP9VLX7RT2WMBQ"
	for _, c := range []struct {
		n    note
		id   string
		says string
	}{
		{note{front: front{ID: "p/sessions/2026-11", Type: Sessions}, Title: "Sessions 2026-11"}, "p/sessions/2026-11", "a handoff of 2026-11"},
		{note{front: front{ID: "p/blocker/t-1", Type: Blocker, Source: "docs/ai/tasks/t.md"}, name: "T-1"}, "p/blocker/t-1", "the task's last handoff"},
		{note{front: front{ID: "p/goal/g-1", Type: Goal, Source: "ai-state.json"}, name: "G-1"}, "p/goal/g-1", "the goal's tasks"},
		{note{front: front{ID: "p/lesson/ab", Type: Lesson, Source: "docs/ai/knowledge/ops.md"}}, "p/lesson/ab", "another knowledge file"},
		{note{front: front{ID: "p/decision/adr-0001", Type: Decision, Source: "docs/adr/0001-DB_PASSWORD=Zk3qP9vLx7Rt2WmB.md"}}, "p/decision/adr-0001", "rename a file in docs/adr"},
		{note{front: front{Project: "p", ID: "p/release/1.0.0-" + strings.ToLower(token), Type: Release, Source: "CHANGELOG.md"}, name: "1.0.0-" + token}, "p/release/withheld-", "from CHANGELOG.md"},
	} {
		id, why := withheldAs(&c.n)
		if !strings.HasPrefix(id, c.id) || !strings.Contains(why, c.says) || strings.Contains(strings.ToUpper(id+why), token) {
			t.Errorf("%s: %q %q", c.n.ID, id, why)
		}
	}
}
