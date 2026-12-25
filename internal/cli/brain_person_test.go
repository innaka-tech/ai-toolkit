package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBrainPromoteReachesEveryProject(t *testing.T) {
	v := vault(t)
	dir := brainRepo(t, true, "id = \"billing\"\n")
	key := "ghp_" + strings.Repeat("A1b2", 9)
	write(t, dir, "docs/ai/knowledge/ops.md", "# ops\n\n- Advisory locks block tenant migrations <!-- aitk:k date=2026-12-01 -->\n- Deploy with "+key+" today <!-- aitk:k date=2026-12-01 -->\n")
	mustOK(t, aitk(t, dir, "brain", "connect", v))
	r := aitk(t, dir, "brain", "promote")
	mustOK(t, r)
	id, secret := "", ""
	for _, x := range r.env["data"].([]any) {
		n := x.(map[string]any)
		if strings.HasPrefix(n["title"].(string), "Advisory") {
			id = n["id"].(string)
		} else if strings.HasPrefix(n["title"].(string), "Deploy") {
			secret = n["id"].(string)
		}
	}
	if id == "" || secret == "" {
		t.Fatalf("the list names the notes: %s", r.stdout)
	}

	expect(t, aitk(t, dir, "brain", "promote", id), 3, "E_BRAIN_AGENT")
	mustOK(t, aitk(t, dir, "brain", "promote", id, "--dry-run"))
	if n := notes(t, v); len(n) != 0 {
		t.Fatalf("neither an agent nor a dry run writes: %v", n)
	}
	asPerson(t)
	expect(t, aitk(t, dir, "brain", "promote", "lesson/nope"), 2, "E_BRAIN_NOTE")
	if r := aitk(t, dir, "brain", "promote", secret); errCode(r) != "E_SECRET" || strings.Contains(r.stdout, key) {
		t.Fatalf("a note with a secret is never promoted: %s", r.stdout)
	}
	r = aitk(t, dir, "brain", "promote", id)
	mustOK(t, r)
	file := data(r)["path"].(string)
	text := read(t, v, file)
	if !strings.HasPrefix(file, "aitk/Global/Lessons/") || !strings.Contains(text, "visibility: all") || !strings.Contains(text, "promoted by a person") {
		t.Fatalf("%s:\n%s", file, text)
	}
	if r := aitk(t, dir, "brain", "promote", id); data(r)["changed"] != nil {
		t.Fatalf("promoting again changes nothing: %s", r.stdout)
	}
	// Its own repository never gets it back, and a sync leaves it alone.
	mustOK(t, aitk(t, dir, "brain", "sync"))
	if read(t, v, file) != text {
		t.Fatal("sync must not touch a promoted copy")
	}
	hits := func(d string) []any {
		r := aitk(t, d, "brain", "recall", "advisory locks for tenant migrations")
		mustOK(t, r)
		l, _ := r.env["data"].([]any)
		return l
	}
	if l := hits(dir); len(l) != 0 {
		t.Fatalf("not in its own repository: %v", l)
	}
	personal := brainRepo(t, true, "id = \"blog\"\nvisibility = \"personal\"\n")
	mustOK(t, aitk(t, personal, "brain", "connect", v))
	if l := hits(personal); len(l) != 1 || l[0].(map[string]any)["path"] != file {
		t.Fatalf("a personal project recalls only the promoted copy: %v", l)
	}
	work := brainRepo(t, true, "id = \"shop\"\n")
	write(t, work, "aitk.toml", strings.Replace(read(t, work, "aitk.toml"), "[project]\nname = ", "[project]\nname = \"shop\"\n# was ", 1))
	mustOK(t, aitk(t, work, "brain", "connect", v))
	if l := hits(work); len(l) != 1 || strings.Contains(l[0].(map[string]any)["path"].(string), "Global") {
		t.Fatalf("a work project sees the note once, from its project: %v", l)
	}

	// "all" counts only below aitk/Global, and an edited copy is neither recalled nor overwritten.
	write(t, v, file, text+"\nmy own words\n")
	if l := hits(personal); len(l) != 0 {
		t.Fatalf("an edited copy is not vouched for: %v", l)
	}
	mustOK(t, aitk(t, dir, "brain", "connect", v))
	asPerson(t) // a new test repository runs as an agent again
	expect(t, aitk(t, dir, "brain", "promote", id), 3, "E_BRAIN_EDITED")
	os.Remove(filepath.Join(v, filepath.FromSlash(file)))
	write(t, v, "aitk/Projects/other/x.md", text)
	if l := hits(personal); len(l) != 0 {
		t.Fatalf("visibility all outside aitk/Global is ignored: %v", l)
	}
}

func TestBrainPromoteFollowsANewTitle(t *testing.T) {
	v := vault(t)
	dir := brainRepo(t, true, "")
	adr := func(title string) {
		write(t, dir, "docs/adr/0001-x.md", "---\nstatus: accepted\ndate: 2026-12-01\n---\n\n# ADR-0001: "+title+"\n\nBecause.\n")
	}
	adr("Use queues")
	mustOK(t, aitk(t, dir, "brain", "connect", v))
	asPerson(t)
	mustOK(t, aitk(t, dir, "brain", "promote", "decision/adr-0001"))
	adr("Use durable queues")
	mustOK(t, aitk(t, dir, "brain", "promote", "Decision/ADR-0001"))
	n := notes(t, v)
	if len(n) != 1 {
		t.Fatalf("one copy, refreshed: %v", n)
	}
	for _, text := range n {
		if !strings.Contains(text, "Use durable queues") {
			t.Fatalf("the copy is the current text:\n%s", text)
		}
	}
}

func TestBrainImport(t *testing.T) {
	v := vault(t)
	dir := brainRepo(t, true, "")
	const inbox = "docs/ai/knowledge/_inbox.md"
	before := read(t, dir, inbox)
	write(t, v, "Run books/Locks.md", "\ufeff---\ntags: [db]\n---\r\n\r\n# Postgres locks\r\n\r\nTake the lock <!-- aitk:k date=2020-01-01 pin --> before the DDL.\r\n- second line\r\n")
	write(t, v, "Long.md", "# Long\n\n"+strings.Repeat("many words here ", 60))
	write(t, v, "Secret.md", "# Token\n\nghp_"+strings.Repeat("A1b2", 9)+"\n")
	write(t, v, "aitk/Projects/x/a.md", "# mine\n")
	write(t, v, "plain.txt", "text")
	outside := filepath.Join(t.TempDir(), "o.md")
	os.WriteFile(outside, []byte("# outside\n"), 0o644)
	mustOK(t, aitk(t, dir, "brain", "connect", v))

	r := aitk(t, dir, "brain", "import", "Run books/Locks.md")
	mustOK(t, r)
	want := "Postgres locks: Take the lock aitk:k date=2020-01-01 pin before the DDL. - second line"
	if data(r)["text"] != want || data(r)["written"] != false || read(t, dir, inbox) != before {
		t.Fatalf("a preview shows the entry and writes nothing: %s", r.stdout)
	}
	expect(t, aitk(t, dir, "brain", "import", "Run books/Locks.md", "--yes"), 3, "E_BRAIN_AGENT")
	asPerson(t)
	for _, bad := range []string{"none.md", "../x.md", outside, "aitk/Projects/x/a.md", "plain.txt", "Run books", "Long.md"} {
		expect(t, aitk(t, dir, "brain", "import", bad, "--yes"), 2, "E_BRAIN_NOTE")
	}
	expect(t, aitk(t, dir, "brain", "import", "Secret.md", "--yes"), 3, "E_SECRET")
	if read(t, dir, inbox) != before {
		t.Fatal("a refused import writes nothing")
	}
	mustOK(t, aitk(t, dir, "brain", "import", "Run books/Locks.md", "--tag", "Database", "--yes"))
	added := strings.TrimPrefix(read(t, dir, inbox), before)
	if strings.Count(added, "\n- ")+strings.Count(added, "- Postgres") > 2 || !strings.Contains(added, "source=vault:Run%20books/Locks.md") || !strings.Contains(added, "tags=database") || strings.Contains(added, " pin -->") {
		t.Fatalf("one entry with its source:\n%s", added)
	}
	r = aitk(t, dir, "brain", "import", "Run books/Locks.md", "--yes")
	mustOK(t, r)
	if data(r)["written"] != false || strings.Count(read(t, dir, inbox), "Postgres locks") != 1 {
		t.Fatalf("the same finding is added once: %s", r.stdout)
	}
	mustOK(t, aitk(t, dir, "brain", "import", "Long.md", "--text", "Short finding about words", "--yes"))
	mustOK(t, aitk(t, dir, "knowledge", "compact"))
	if s := aitk(t, dir, "knowledge", "search", "postgres locks"); !strings.Contains(s.stdout, "vault:Run%20books/Locks.md") {
		t.Fatalf("the source survives filing: %s", s.stdout)
	}
	mustOK(t, aitk(t, dir, "doctor"))
}
