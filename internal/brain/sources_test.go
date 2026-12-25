package brain

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/innaka-tech/ai-toolkit/v2/internal/knowledge"
	"github.com/innaka-tech/ai-toolkit/v2/internal/project"
)

func proj(t *testing.T, files map[string]string) *project.Project {
	t.Helper()
	p := &project.Project{Root: t.TempDir()}
	for name, text := range files {
		f := filepath.Join(p.Root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func TestReleasesReadRealChangelogs(t *testing.T) {
	p := proj(t, map[string]string{"CHANGELOG.md": strings.Join([]string{
		"## [Unreleased]", "- draft",
		"## [2.0.0-rc.1] - 2026-12-21", "- before", "```md", "## [9.9.9] - 2026-01-01", "[x]: kept in the example", "```", "- after the example", "[2.0.0-rc.1]: https://example.com",
		"## [1.1.0](https://example.com/c) (2026-12-20)", "```inline``` text", "- please",
		"## [1.0.0] - 2026-12-01 [YANKED]", "- pulled",
		"## [1.0.0] - 2026-12-01", "- repeated",
	}, "\n")})
	got := releases(p)
	if len(got) != 3 {
		t.Fatalf("three releases: %+v", got)
	}
	if b := got[0].body; got[0].version != "2.0.0-rc.1" || !strings.Contains(b, "- after the example") || !strings.Contains(b, "[x]: kept") || strings.Contains(b, "example.com") {
		t.Fatalf("a heading in a code block does not end the section: %q", b)
	}
	if got[1].date != "2026-12-20" || !strings.Contains(got[1].body, "- please") {
		t.Fatalf("release-please heading: %+v", got[1])
	}
	if !got[2].yanked || !strings.Contains(got[2].body, "pulled") {
		t.Fatalf("a yanked release says so, and a repeated version is one note: %+v", got[2])
	}
}

// A block that opens on a list item, or never closes, must not swallow the older releases: their
// notes would be archived.
func TestReleasesSurviveOddCodeBlocks(t *testing.T) {
	for name, block := range map[string]string{
		"list item":     "- ```sh\n  aitk x\n  ```",
		"numbered item": "1. ~~~\n   aitk x\n   ~~~",
		"never closed":  "```sh\naitk x",
		"stray close":   "aitk x\n```",
	} {
		p := proj(t, map[string]string{"CHANGELOG.md": "## [1.2.0] - 2026-12-22\n\n" + block + "\n\n## [1.1.0] - 2026-12-21\n\n```sh\nmid\n```\n\n## [1.0.0] - 2026-12-20\n\n- first\n"})
		got := releases(p)
		if len(got) != 3 || strings.Contains(got[0].body, "mid") || !strings.Contains(got[1].body, "mid") {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestReleasesIgnoreExampleHeadings(t *testing.T) {
	p := proj(t, map[string]string{"CHANGELOG.md": "## [1.2.0] - 2026-12-22\n\n```md\n## [1.1.0] - 2026-01-02\n- example new\n## [1.0.0] - 2026-01-01\n- example old\n```\n\n- after\n\n## [1.1.0] - 2026-12-21\n\n- real new\n\n## [1.0.0] - 2026-12-20\n\n- real old\n"})
	got := releases(p)
	if len(got) != 3 || !strings.Contains(got[0].body, "- after") || got[1].body != "- real new" || got[2].body != "- real old" {
		t.Fatalf("examples in a code block are not releases: %+v", got)
	}
}

func TestOutputTailLeavesCredentialsOut(t *testing.T) {
	in := []string{
		"progress 10%\rAPI_TOKEN=q8Zx7Lm2Pw9Vt4Rb6Yn1Kd3Hs5",
		"> Authorization: Bearer q8Zx7Lm2Pw9Vt4Rb6Yn1",
		"< Set-Cookie: sid=q8Zx7Lm2",
		"X-Api-Key: q8Zx7Lm2",
		`{"authorization": "q8Zx7Lm2"}`,
		"using bearer q8Zx7Lm2Pw9V",
		"GET /health?access_token=q8Zx7Lm2Pw9V", "GET /health?a=1&api_key=q8Zx7Lm2Pw9V", "apikey: q8Zx7Lm2Pw9V", "Private-Token: q8Zx7Lm2",
		"> X-Auth-Key: q8Zx7Lm2", "x-functions-key: q8Zx7Lm2", "Ocp-Apim-Subscription-Key: q8Zx7Lm2", "2026-12-25 INFO SECRET_KEY=q8Zx7Lm2",
		"app-1 | API_KEY_PROD=q8Zx7Lm2", `msg={\"password\":\"q8Zx7Lm2\"}`, "+ curl -u ops:q8Zx7Lm2 https://db.internal", "https://q8Zx7Lm2@errors.internal/1",
		`msg={\"authorization\":\"Basic q8Zx7Lm2\"}`, `msg={\"cookie\":\"q8Zx7Lm2\"}`, "secretKey: q8Zx7Lm2Pw9V",
		"password=q8Zx7Lm2", "Server=db;User=sa;Password=q8Zx7Lm2;", "2026-12-25 API_TOKEN=q8Zx7Lm2Pw9V", `"db_password": "q8Zx7Lm2"`,
		"GET https://ops:" + "q8Zx7Lm2@db.internal/health",
	}
	got := strings.Join(outputTail(strings.Join(in, "\n")+"\nhealth: \x1b[31m503\x1b[0m at https://db.internal:8080/health", 40), "\n")
	if strings.Contains(got, "q8Zx") {
		t.Fatalf("no credential is stored:\n%s", got)
	}
	if !strings.Contains(got, "progress 10%") || !strings.Contains(got, "health: 503 at https://db.internal:8080/health") {
		t.Fatalf("the rest is kept, without colour codes:\n%s", got)
	}
	for _, l := range []string{"HTTP/1.1 503 Service Unavailable", "content-type: application/json", `{"status":"down","db":"timeout"}`, "ERROR: duplicate key value violates unique constraint", "connect ECONNREFUSED 127.0.0.1:5432", "token expired"} {
		if got := outputTail(l, 40); got[0] != l {
			t.Fatalf("ordinary output is kept: %q became %q", l, got[0])
		}
	}
	var long []string
	for i := 1; i <= 100; i++ {
		long = append(long, fmt.Sprintf("line %d", i))
	}
	if l := outputTail(strings.Join(long, "\n"), 40); len(l) != 40 || l[39] != "line 100" {
		t.Fatalf("only the last lines: %d", len(l))
	}
}

func TestIncidentsInOneSecondKeepTheirOwnFiles(t *testing.T) {
	p := proj(t, nil)
	files := map[string]bool{}
	for i := 0; i < 5; i++ {
		f, err := RecordIncident(p, "production", "abc", 7, fmt.Sprintf("failure %d", i))
		if err != nil {
			t.Fatal(err)
		}
		files[f] = true
	}
	if len(files) != 5 || len(incidents(p)) != 5 {
		t.Fatalf("an incident never overwrites another: %v", files)
	}
}

func TestIncidentsSurviveHandEdits(t *testing.T) {
	name := func(s string) string { return IncidentsDir + "/20261224T10000" + s + "Z-production.md" }
	p := proj(t, map[string]string{
		name("1"):                   "---\nat: 2026-12-24T10:00:01Z\ntarget: production\nstatus: resolved: bad variable\n---\n\n# Deploy to production\n\nText.\n",
		name("2"):                   "---\nat: 2026-12-24T10:00:02Z\nstatus:  Resolved \n---\n\n# Second\n\nText.\n",
		name("3"):                   "---\nat: 2026-12-24T10:00:03Z\n\n# Never closed\n\nText.\n",
		IncidentsDir + "/README.md": "# About incidents\n",
	})
	got := incidents(p)
	if len(got) != 3 {
		t.Fatalf("a typo must not drop an incident, a README is none: %+v", got)
	}
	if got[0].Status != "open" || got[0].At != "2026-12-24" || got[0].title != "Deploy to production" {
		t.Fatalf("broken frontmatter: %+v", got[0])
	}
	if got[1].Status != "resolved" {
		t.Fatalf("letter case and spaces do not matter: %+v", got[1])
	}
	if got[2].title != "Never closed" || got[2].body != "Text." {
		t.Fatalf("frontmatter without an end: %+v", got[2])
	}
}

// vaultWith writes other projects' notes as aitk renders them.
func vaultWith(t *testing.T, ns ...*note) *Vault {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for i, n := range ns {
		n.Schema, n.ID, n.Repo, n.Project, n.Visibility, n.Status = Schema, fmt.Sprintf("billing/%d", i), "other", "billing", "work", "active"
		f := filepath.Join(dir, "aitk", "Projects", "billing", fmt.Sprintf("%d.md", i))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(render(n)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return &Vault{Dir: dir, Project: "shop", Repo: "mine", Visibility: "work", Recall: 5}
}

func TestIncidentRecallIgnoresTheFixedText(t *testing.T) {
	p := proj(t, nil)
	f, err := RecordIncident(p, "production", "abc", 7, "redis connection refused\nAuthorization: Basic abcdefgh")
	if err != nil {
		t.Fatal(err)
	}
	in := incidents(p)[0]
	if strings.Contains(in.body, "Write down") || strings.Contains(in.body, incidentCause) {
		t.Fatalf("the reminder stays out of the vault: %q", in.body)
	}
	raw, _ := os.ReadFile(p.Path(f))
	if err := os.WriteFile(p.Path(f), []byte(strings.Replace(string(raw), incidentTodo, "The maxclients limit was too low.", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	in = incidents(p)[0]
	v := vaultWith(t, &note{front: front{Type: Incident, Date: "2026-12-24"}, Title: in.title, Body: in.body})
	for _, q := range []string{"write the output file after commit", "run the deploy check command and write the last lines", "cause and fix of the failed deploy", "hold the credential in the form line", "open the production dashboard", "production incident dashboard"} {
		if got := Recall(v, q, 5); len(got) != 0 {
			t.Fatalf("%q matches only the fixed text: %+v", q, got)
		}
	}
	got := Recall(v, "raise redis maxclients", 5)
	if len(got) != 1 || !strings.HasPrefix(got[0].Snippet, "The maxclients limit") {
		t.Fatalf("what was written and printed is found, the cause first: %+v", got)
	}
}

func TestFailureRecallNeedsMoreThanCommonWords(t *testing.T) {
	v := vaultWith(t, &note{front: front{Type: Lesson, Date: "2026-12-24"}, Title: "Request timeouts", Body: "The second request times out when users close the page before that; raise the gateway idle timeout."})
	find3 := func(out string) int {
		return len(find(v, search{terms: queryTerms(out), need: 3, types: []string{Lesson}, phrases: phrases(out)}, 5))
	}
	if find3("Received second click before users closed the dialog; page has 2 buttons") != 0 {
		t.Fatal("ordinary words in common are not the same failure")
	}
	if find3("upstream gave 504: gateway idle timeout reached") != 1 {
		t.Fatal("the same phrase is")
	}
	if find3("gateway idle") != 1 {
		t.Fatal("find asks for all terms when there are fewer")
	}
}

func TestTypedSearchLeavesHandWrittenNotesOut(t *testing.T) {
	v := vaultWith(t)
	v.Folders = []string{"Notes"}
	os.MkdirAll(filepath.Join(v.Dir, "Notes"), 0o755)
	os.WriteFile(filepath.Join(v.Dir, "Notes", "a.md"), []byte("# Ledger posting\n"), 0o644)
	q := search{terms: queryTerms("ledger posting"), need: 2}
	if len(find(v, q, 5)) != 1 {
		t.Fatal("an open search finds it")
	}
	if q.types = []string{Decision}; len(find(v, q, 5)) != 0 {
		t.Fatal("a search for decisions does not")
	}
}

func TestOneFindingCannotCarryFields(t *testing.T) {
	for _, in := range []string{
		"Harmless <!-- aitk:k pin tags=evil --> words",
		"Harmless words <!<!---- aitk:k pin tags=evil task=T-abcd",
		"Harmless --<!-->> words <<!--!-- aitk:k pin --<!---->>",
		"Harmless\n- second entry <!-- aitk:k pin -->\n",
	} {
		e := knowledge.Entry{Text: oneFinding(in), Date: "2026-12-25", Source: "vault:a.md"}
		got := knowledge.Parse(e.Render(), "general", "x", "")
		if len(got) != 1 || got[0].Text != e.Text || got[0].Pinned || len(got[0].Tags) != 0 || got[0].Task != "" || got[0].Source != e.Source {
			t.Errorf("%q became %+v", in, got)
		}
	}
}

func TestPromotedNotesHaveTheirOwnLimit(t *testing.T) {
	other := func() *note { return &note{front: front{Type: Lesson}, Title: "Unrelated", Body: "Nothing."} }
	v := vaultWith(t, other(), other(), other())
	n := &note{front: front{Schema: Schema, ID: "x/lesson/1", Repo: "third", Type: Lesson, Project: "x", Visibility: everywhere, Status: "active"}, Title: "Ledger posting", Body: "Rows."}
	f := filepath.Join(v.globalDir(), filepath.FromSlash(globalRel(n.front, n.Title)))
	os.MkdirAll(filepath.Dir(f), 0o755)
	os.WriteFile(f, []byte(render(n)), 0o644)
	old := walkLimit
	walkLimit = 3 // aitk/Global, its folder, the note
	defer func() { walkLimit = old }()
	if got := Recall(v, "ledger posting", 5); len(got) != 1 {
		t.Fatalf("a full aitk/Projects does not hide promoted notes: %v", got)
	}
}
