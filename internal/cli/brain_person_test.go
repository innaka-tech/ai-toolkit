package cli

import (
	"os"
	"path/filepath"
	"runtime"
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
	if r := aitk(t, dir, "brain", "promote", id, "--dry-run"); r.code != 0 || data(r)["dry_run"] != true {
		t.Fatalf("a dry run says so: %s", r.stdout)
	}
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
	if data(r)["written"] != true || data(r)["dry_run"] != nil {
		t.Fatalf("a real promote says it wrote: %s", r.stdout)
	}
	if r := aitk(t, dir, "brain", "promote", id); data(r)["written"] != nil {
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
	if s := states(t, dir); s[id] != "edited" {
		t.Fatalf("the list says the copy is edited: %v", s)
	}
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
	if s := states(t, dir); s["decision/adr-0001"] != "outdated" {
		t.Fatalf("the list says the copy is behind: %v", s)
	}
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
	write(t, v, "Empty.md", "#  \n")
	write(t, v, "Copy.md", "---\naitk_schema: brain/v1\n---\n\n# Copied\n")
	outside := filepath.Join(t.TempDir(), "o.md")
	os.WriteFile(outside, []byte("# outside\n"), 0o644)
	mustOK(t, aitk(t, dir, "brain", "connect", v))

	r := aitk(t, dir, "brain", "import", "Run books/Locks.md")
	mustOK(t, r)
	want := "Postgres locks: Take the lock aitk:k date=2020-01-01 pin before the DDL. - second line"
	if data(r)["text"] != want || data(r)["written"] != false || read(t, dir, inbox) != before {
		t.Fatalf("a preview shows the entry and writes nothing: %s", r.stdout)
	}
	r = aitk(t, dir, "brain", "import", "Run books/Locks.md", "--text", "it's", "--yes")
	expect(t, r, 3, "E_BRAIN_AGENT")
	if fix := r.env["error"].(map[string]any)["fix"].(string); !strings.HasSuffix(fix, `aitk brain import 'Run books/Locks.md' --text 'it'\''s' --yes`) {
		t.Fatalf("the fix is the command to run: %s", fix)
	}
	asPerson(t)
	for _, bad := range []string{"none.md", "../x.md", outside, "aitk/Projects/x/a.md", "plain.txt", "Run books", "Long.md", "Copy.md", "Empty.md"} {
		expect(t, aitk(t, dir, "brain", "import", bad, "--yes"), 2, "E_BRAIN_NOTE")
	}
	expect(t, aitk(t, dir, "brain", "import", "Secret.md", "--yes"), 3, "E_SECRET")
	token := "ghp_" + strings.Repeat("A1b2", 9)
	for name, body := range map[string]string{
		"Env.md":     "# Staging\n\nDB_PASSWORD=Zk3qP9vLx7Rt2WmB\n",
		"Compose.md": "# Staging\n\n- DB_PASSWORD: Zk3qP9vLx7Rt2WmB\n",
		"Allow.md":   "# Staging\n\nexample aitk:allow-secret\n" + token + "\n",
	} {
		write(t, v, name, body)
		expect(t, aitk(t, dir, "brain", "import", name), 3, "E_SECRET") // not even in a preview
		expect(t, aitk(t, dir, "brain", "import", name, "--yes"), 3, "E_SECRET")
	}
	expect(t, aitk(t, dir, "brain", "import", "Copy.md", "--text", "Set\nDB_PASSWORD=Zk3qP9vLx7Rt2WmB", "--yes"), 2, "E_BRAIN_NOTE")
	expect(t, aitk(t, dir, "brain", "import", "Long.md", "--text", "Set\nDB_PASSWORD=Zk3qP9vLx7Rt2WmB", "--yes"), 3, "E_SECRET")
	write(t, v, token+".md", "# Fine\n\ntext\n")
	expect(t, aitk(t, dir, "brain", "import", token+".md", "--yes"), 3, "E_SECRET")
	if runtime.GOOS != "windows" {
		if err := os.Symlink(outside, filepath.Join(v, "link.md")); err != nil {
			t.Fatal(err)
		}
		expect(t, aitk(t, dir, "brain", "import", "link.md", "--yes"), 2, "E_BRAIN_NOTE")
	}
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

// states maps the ids of aitk brain promote's list to the state of their copies.
func states(t *testing.T, dir string) map[string]string {
	t.Helper()
	r := aitk(t, dir, "brain", "promote")
	mustOK(t, r)
	out := map[string]string{}
	for _, x := range r.env["data"].([]any) {
		n := x.(map[string]any)
		out[n["id"].(string)], _ = n["state"].(string)
	}
	return out
}

func TestBrainPromoteReportsOrphansAndKeepsPersonsFiles(t *testing.T) {
	v := vault(t)
	dir := brainRepo(t, true, "")
	lesson := func(text string) string {
		write(t, dir, "docs/ai/knowledge/ops.md", "# ops\n\n- "+text+" <!-- aitk:k date=2026-12-01 -->\n")
		for id := range states(t, dir) {
			if strings.HasPrefix(id, "lesson/") && states(t, dir)[id] == "" {
				return id
			}
		}
		t.Fatal("no lesson")
		return ""
	}
	mustOK(t, aitk(t, dir, "brain", "connect", v))
	asPerson(t)
	old := lesson("Wait 5 seconds between retries")
	mustOK(t, aitk(t, dir, "brain", "promote", old))
	fixed := lesson("Wait 50 seconds between retries")
	r := aitk(t, dir, "brain", "promote", fixed)
	mustOK(t, r)
	if !strings.Contains(warnings(r), "nothing in this repository matches aitk/Global/Lessons/wait-5-seconds") {
		t.Fatalf("the wrong old copy is named: %s", r.stdout)
	}
	if s := states(t, dir); s[old] != "orphan" || s[fixed] != "promoted" {
		t.Fatalf("the list shows both: %v", s)
	}

	// A renamed project keeps its one copy.
	copyPath := data(r)["path"].(string)
	write(t, dir, "aitk.toml", strings.Replace(read(t, dir, "aitk.toml"), "[project]\nname = ", "[project]\nname = \"renamed\"\n# was ", 1))
	if s := states(t, dir); s[fixed] != "outdated" {
		t.Fatalf("a rename does not lose the copy: %v", s)
	}
	r = aitk(t, dir, "brain", "promote", copyPath) // the path the list shows works too
	mustOK(t, r)
	if data(r)["path"] != copyPath || !strings.Contains(warnings(r), "this replaces the copy promoted from") {
		t.Fatalf("one copy, replaced and said: %s", r.stdout)
	}

	// A person's own files below aitk/Global stay.
	adr := func(title string) {
		write(t, dir, "docs/adr/0001-x.md", "---\nstatus: accepted\ndate: 2026-12-01\n---\n\n# ADR-0001: "+title+"\n\nBecause.\n")
	}
	adr("Use queues")
	r = aitk(t, dir, "brain", "promote", "decision/adr-0001")
	mustOK(t, r)
	first := data(r)["path"].(string)
	write(t, v, "aitk/Global/Mine/keep.md", read(t, v, first))
	adr("Use durable queues")
	r = aitk(t, dir, "brain", "promote", "decision/adr-0001")
	mustOK(t, r)
	read(t, v, first)
	read(t, v, "aitk/Global/Mine/keep.md")
	if !strings.Contains(warnings(r), "Mine/keep.md") {
		t.Fatalf("copies that stay are named: %s", r.stdout)
	}
	target := data(r)["path"].(string)
	write(t, v, target, "# my own file\n")
	expect(t, aitk(t, dir, "brain", "promote", "decision/adr-0001"), 3, "E_BRAIN_EDITED")
	if read(t, v, target) != "# my own file\n" {
		t.Fatal("a person's file is never overwritten")
	}
}

func TestBrainPromoteRefusesLinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links need rights on Windows")
	}
	v := vault(t)
	dir := brainRepo(t, true, "")
	write(t, dir, "docs/adr/0001-x.md", "---\nstatus: accepted\ndate: 2026-12-01\n---\n\n# ADR-0001: Use queues\n\nBecause.\n")
	mustOK(t, aitk(t, dir, "brain", "connect", v))
	asPerson(t)
	out := t.TempDir()
	os.MkdirAll(filepath.Join(v, "aitk", "Global"), 0o755)
	if err := os.Symlink(out, filepath.Join(v, "aitk", "Global", "Decisions")); err != nil {
		t.Fatal(err)
	}
	if r := aitk(t, dir, "brain", "promote", "decision/adr-0001"); r.code == 0 {
		t.Fatalf("a linked folder is refused: %s", r.stdout)
	}
	os.RemoveAll(filepath.Join(v, "aitk"))
	os.MkdirAll(filepath.Join(v, "aitk"), 0o755)
	if err := os.Symlink(out, filepath.Join(v, "aitk", "Global")); err != nil {
		t.Fatal(err)
	}
	if r := aitk(t, dir, "brain", "promote", "decision/adr-0001"); r.code == 0 {
		t.Fatalf("a linked aitk/Global is refused: %s", r.stdout)
	}
	if r := aitk(t, dir, "brain", "promote"); r.code == 0 {
		t.Fatalf("listing says so too: %s", r.stdout)
	}
	if e, _ := os.ReadDir(out); len(e) != 0 {
		t.Fatal("nothing is written through a link")
	}
}
