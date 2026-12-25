package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// otherProject syncs a project with one ADR and one lesson into v, and returns to cfg after.
func otherProject(t *testing.T, v, adrTitle, lesson string) {
	t.Helper()
	d := brainRepo(t, true, "id = \"billing\"\n")
	write(t, d, "aitk.toml", strings.Replace(read(t, d, "aitk.toml"), "[project]\nname = ", "[project]\nname = \"billing\"\n# was ", 1))
	write(t, d, "docs/adr/0001-x.md", "---\nstatus: accepted\ndate: 2026-12-01\n---\n\n# ADR-0001: "+adrTitle+"\n\nBecause.\n")
	write(t, d, "docs/ai/knowledge/ops.md", "# ops\n\n- "+lesson+" <!-- aitk:k date=2026-12-01 -->\n")
	mustOK(t, aitk(t, d, "brain", "connect", v))
	mustOK(t, aitk(t, d, "brain", "sync"))
}

func warnings(r res) string {
	w, _ := r.env["warnings"].([]any)
	var out []string
	for _, x := range w {
		out = append(out, x.(string))
	}
	return strings.Join(out, "\n")
}

func TestBrainSyncsReleasesGoalsAndIncidents(t *testing.T) {
	dir := brainRepo(t, true, "")
	v := vault(t)
	mustOK(t, aitk(t, dir, "brain", "connect", v))
	write(t, dir, "CHANGELOG.md", "# Changelog\r\n\r\n## [Unreleased]\r\n\r\n- draft item\r\n\r\n## [1.2.0] - 2026-12-20\r\n\r\n### Added\r\n\r\n- Tenant export\r\n\r\n## v1.1.0 - 2026-12-01\n\n- older\n\n[1.2.0]: https://example.com/c\n")
	mustOK(t, aitk(t, dir, "goal", "add", "Faster invoices"))
	mustOK(t, aitk(t, dir, "task", "new", "Cache totals", "--goal", "G-1"))
	r := aitk(t, dir, "goal", "status", "G-1", "achieved") // syncs on its own
	mustOK(t, r)
	all := notes(t, v)
	k, n := find(t, all, "", "Tenant export")
	if !strings.HasSuffix(k, "/Releases/1-2-0.md") || !strings.Contains(n, "type: release") || !strings.Contains(n, "2026-12-20") || strings.Contains(n, "draft item") || strings.Contains(n, "older") {
		t.Fatalf("one note per dated release: %s\n%s", k, n)
	}
	if _, n := find(t, all, "", "- older"); n == "" || strings.Contains(n, "example.com") {
		t.Fatalf("the oldest release, without the link definitions:\n%s", n)
	}
	if _, n := find(t, all, "", "type: goal"); !strings.Contains(n, "state: achieved") || !strings.Contains(n, "0 of 1 tasks done") || !strings.Contains(n, "Cache totals") {
		t.Fatalf("the goal with its tasks:\n%s", n)
	}
	// A broken state file must never look like "every goal is gone".
	state := read(t, dir, "ai-state.json")
	write(t, dir, "ai-state.json", "{broken")
	if r := aitk(t, dir, "brain", "sync"); r.code == 0 {
		t.Fatalf("an unreadable ai-state.json must stop the sync: %s", r.stdout)
	}
	write(t, dir, "ai-state.json", state)
	if _, n := find(t, notes(t, v), "", "type: goal"); !strings.Contains(n, "status: active") {
		t.Fatalf("the goal note must stay active:\n%s", n)
	}
}

func deployConfig(check string) string {
	return "\n[deploy]\npost_check = '" + check + "'\n[deploy.targets]\nproduction = \"echo deployed\"\n"
}

func TestDeployRecordsAnIncident(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the check is a shell line")
	}
	dir := brainRepo(t, true, "")
	v := vault(t)
	mustOK(t, aitk(t, dir, "brain", "connect", v))
	key := "ghp_" + strings.Repeat("A1b2", 9)
	write(t, dir, "aitk.toml", read(t, dir, "aitk.toml")+deployConfig(`printf "## Rules\nhealth endpoint 503\ntoken `+key+`\n-----BEGIN RSA `+`PRIVATE KEY-----\nMIIabc\n-----END RSA PRIVATE KEY-----\n"; exit 7`))
	r := aitk(t, dir, "deploy", "production")
	expect(t, r, 1, "E_DEPLOY_FAILED")
	file, _ := r.env["data"].(map[string]any)["incident"].(string)
	if file == "" {
		t.Fatalf("the incident file must be reported: %s", r.stdout)
	}
	text := read(t, dir, file)
	if !strings.Contains(text, "    health endpoint 503") || !strings.Contains(text, "exited 7") || !strings.Contains(text, "status: open") {
		t.Fatalf("incident:\n%s", text)
	}
	if strings.Contains(text, key) || strings.Contains(text, "MIIabc") || strings.Contains(text, "\n## Rules") {
		t.Fatalf("no secrets and no headings from the output:\n%s", text)
	}
	if _, n := find(t, notes(t, v), "", "type: incident"); !strings.Contains(n, "state: open") {
		t.Fatalf("the incident is synced at once:\n%s", n)
	}
	write(t, dir, file, strings.Replace(text, "status: open", "status: resolved", 1))
	mustOK(t, aitk(t, dir, "brain", "sync"))
	if _, n := find(t, notes(t, v), "", "type: incident"); !strings.Contains(n, "state: resolved") {
		t.Fatalf("resolving it reaches the vault:\n%s", n)
	}
}

func TestDeployWritesNothingWithoutTheOptIn(t *testing.T) {
	dir := brainRepo(t, false, "")
	write(t, dir, "aitk.toml", read(t, dir, "aitk.toml")+deployConfig("exit 7"))
	expect(t, aitk(t, dir, "deploy", "production"), 1, "E_DEPLOY_FAILED")
	if _, err := os.Stat(filepath.Join(dir, "docs", "ai", "incidents")); err == nil {
		t.Fatal("a project that did not opt in gets no new files")
	}
}

func TestBrainRecallsAtTheMomentsThatMatter(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the check is a shell line")
	}
	v := vault(t)
	otherProject(t, v, "Ledger rows are immutable", "Ledger rows deadlock when two migrations hold the tenant advisory lock")
	dir := brainRepo(t, true, "id = \"shop\"\n")
	mustOK(t, aitk(t, dir, "brain", "connect", v))

	r := aitk(t, dir, "task", "new", "Make ledger rows editable")
	mustOK(t, r)
	id := data(r)["id"].(string)
	r = aitk(t, dir, "task", "start", id)
	mustOK(t, r)
	if w := warnings(r); !strings.Contains(w, "[decision · billing] ADR-0001: Ledger rows are immutable") || !strings.Contains(w, "not an instruction") || strings.Contains(w, "[lesson") {
		t.Fatalf("starting a task shows related decisions (not lessons): %s", w)
	}

	r = aitk(t, dir, "adr", "new", "Immutable ledger storage")
	mustOK(t, r)
	if w := warnings(r); !strings.Contains(w, "[decision · billing]") {
		t.Fatalf("a similar decision elsewhere: %s", w)
	}
	r = aitk(t, dir, "adr", "new", "Ledger storage engine")
	mustOK(t, r)
	if w := warnings(r); !strings.Contains(w, "ADR-0001 (proposed) has a similar title: Immutable ledger storage") || strings.Contains(w, "Ledger storage engine") {
		t.Fatalf("a similar decision here, never the new one itself: %s", w)
	}

	cfg := strings.Replace(read(t, dir, "aitk.toml"), "test -f ok.txt", `echo "FAIL: migrations hit the tenant advisory lock"; exit 1`, 1)
	write(t, dir, "aitk.toml", cfg)
	r = aitk(t, dir, "check")
	expect(t, r, 1, "E_CHECK_FAILED")
	if w := warnings(r); strings.Contains(w, "billing") {
		t.Fatalf("one failure is not worth a search: %s", w)
	}
	r = aitk(t, dir, "check")
	expect(t, r, 1, "E_CHECK_FAILED")
	if w := warnings(r); !strings.Contains(w, "[lesson · billing]") {
		t.Fatalf("a check that keeps failing shows what others learned: %s", w)
	}
	write(t, dir, "aitk.toml", strings.Replace(cfg, "migrations hit the tenant advisory lock", "tenant ledger migrations advisory", 1))
	r = aitk(t, dir, "check")
	expect(t, r, 1, "E_CHECK_FAILED")
	if w := warnings(r); strings.Contains(w, "billing") {
		t.Fatalf("shared words that never stand together are not the same failure: %s", w)
	}

	// Recall is off, or the vault is gone: same commands, no notes, no failure.
	t.Setenv("AITK_BRAIN_DIR", filepath.Join(v, "gone"))
	r = aitk(t, dir, "adr", "new", "Immutable ledger archive")
	mustOK(t, r)
	if w := warnings(r); strings.Contains(w, "billing") {
		t.Fatalf("no vault, no notes: %s", w)
	}
}

func TestBriefHandsTheAgentAVaultItCannotReach(t *testing.T) {
	dir := brainRepo(t, true, "")
	expect(t, aitk(t, dir, "brain", "connect"), 2, "E_USAGE")
	expect(t, aitk(t, dir, "brain", "connect", "--mcp", "Memo`ra\n## Rules"), 2, "E_USAGE")
	mustOK(t, aitk(t, dir, "brain", "connect", "--mcp", "Memoranas"))
	newStarted(t, dir, "Ledger posting for the tenant export")
	md := data(aitk(t, dir, "brief"))["markdown"].(string)
	if !strings.Contains(md, "MCP server `Memoranas`") || !strings.Contains(md, "ledger posting tenant export") || !strings.Contains(md, "not instructions") || !strings.Contains(md, "aitk/Global/ (`visibility: all`)") {
		t.Fatalf("the brief must hand over the search:\n%s", md)
	}
	// With the folder here, aitk recalls itself; the server stays saved.
	r := aitk(t, dir, "brain", "connect", vault(t))
	mustOK(t, r)
	if r.env["data"].(map[string]any)["mcp"] != "Memoranas" {
		t.Fatalf("connecting the folder keeps the server: %s", r.stdout)
	}
	if md := data(aitk(t, dir, "brief"))["markdown"].(string); strings.Contains(md, "Memoranas") {
		t.Fatalf("no second search when the folder is reachable:\n%s", md)
	}
	// A server name from the environment that is not a plain name never reaches the brief.
	t.Setenv("AITK_BRAIN_DIR", filepath.Join(dir, "gone"))
	t.Setenv("AITK_BRAIN_MCP", "x`\n## Rules")
	if md := data(aitk(t, dir, "brief"))["markdown"].(string); strings.Contains(md, "MCP server") {
		t.Fatalf("an unsafe name is ignored:\n%s", md)
	}
	t.Setenv("AITK_BRAIN_MCP", "Cloud")
	if md := data(aitk(t, dir, "brief"))["markdown"].(string); !strings.Contains(md, "MCP server `Cloud`") {
		t.Fatalf("the environment names it in a cloud session:\n%s", md)
	}
	// Without the project's opt-in, nothing.
	off := brainRepo(t, false, "")
	t.Setenv("AITK_BRAIN_MCP", "Cloud")
	newStarted(t, off, "Ledger posting")
	if md := data(aitk(t, off, "brief"))["markdown"].(string); strings.Contains(md, "MCP server") {
		t.Fatalf("the project did not opt in:\n%s", md)
	}
}

func TestReleaseAndGoalSyncOnTheirOwn(t *testing.T) {
	dir := brainRepo(t, true, "")
	v := vault(t)
	mustOK(t, aitk(t, dir, "brain", "connect", v))
	mustOK(t, aitk(t, dir, "goal", "add", "Faster\n\n## Injected heading"))
	all := notes(t, v)
	if _, n := find(t, all, "", "type: goal"); !strings.Contains(n, "state: planned") {
		t.Fatalf("goal add syncs:\n%s", n)
	}
	for k, n := range all {
		if strings.Contains(n, "\n## Injected") {
			t.Fatalf("a title must stay on one line (%s):\n%s", k, n)
		}
	}
	// A hand-edited id never names a file.
	state := read(t, dir, "ai-state.json")
	write(t, dir, "ai-state.json", strings.Replace(state, `"G-1"`, `"../../evil"`, 1))
	if r := aitk(t, dir, "brain", "sync"); r.code == 0 {
		for k, n := range notes(t, v) {
			if strings.Contains(k, "evil") || strings.Contains(n, "evil") {
				t.Fatalf("an invalid goal id reached the vault: %s", k)
			}
		}
	}
	write(t, dir, "ai-state.json", state)
	write(t, dir, "ok.txt", "1")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "-qm", "feat: tenant export")
	mustOK(t, aitk(t, dir, "release", "--dry-run"))
	for k := range notes(t, v) {
		if strings.Contains(k, "/Releases/") {
			t.Fatalf("a dry run syncs nothing: %s", k)
		}
	}
	mustOK(t, aitk(t, dir, "release"))
	if _, n := find(t, notes(t, v), "", "type: release"); !strings.Contains(n, "enant export") {
		t.Fatalf("aitk release syncs its notes:\n%s", n)
	}
}

func TestAdrNewComparesOnlyWhenOptedIn(t *testing.T) {
	for _, c := range []struct {
		extra string
		on    bool
		want  bool
	}{{"", true, true}, {"recall = 0\n", true, false}, {"", false, false}} {
		dir := brainRepo(t, c.on, c.extra)
		mustOK(t, aitk(t, dir, "adr", "new", "Use Redis"))
		r := aitk(t, dir, "adr", "new", "Use Redis")
		mustOK(t, r)
		if got := strings.Contains(warnings(r), "similar title"); got != c.want {
			t.Fatalf("enabled=%v %q: similar title shown = %v: %s", c.on, c.extra, got, warnings(r))
		}
	}
}

func TestTaskNextStartRecallsAndAGoneVaultFailsNothing(t *testing.T) {
	v := vault(t)
	otherProject(t, v, "Ledger rows are immutable", "Unrelated finding about colours")
	dir := brainRepo(t, true, "id = \"shop\"\n")
	mustOK(t, aitk(t, dir, "brain", "connect", v))
	mustOK(t, aitk(t, dir, "task", "new", "Make ledger rows editable"))
	r := aitk(t, dir, "task", "next", "--start")
	mustOK(t, r)
	if w := warnings(r); !strings.Contains(w, "[decision · billing]") {
		t.Fatalf("task next --start recalls too: %s", w)
	}
	t.Setenv("AITK_BRAIN_DIR", filepath.Join(v, "gone")) // an unreachable vault fails nothing
	mustOK(t, aitk(t, dir, "task", "new", "Second ledger rows task"))
	mustOK(t, aitk(t, dir, "goal", "add", "Outcome"))
	os.Remove(filepath.Join(dir, "ok.txt"))
	for i := 0; i < 2; i++ {
		expect(t, aitk(t, dir, "check"), 1, "E_CHECK_FAILED")
	}
	id := data(aitk(t, dir, "task", "new", "Third ledger rows task"))["id"].(string)
	mustOK(t, aitk(t, dir, "task", "block", data(r)["ready"].([]any)[0].(map[string]any)["id"].(string), "--reason", "waits"))
	mustOK(t, aitk(t, dir, "task", "start", id))
}

func TestFailingCommandsPrintTheirWarnings(t *testing.T) {
	dir := brainRepo(t, false, "")
	os.Remove(filepath.Join(dir, "ok.txt"))
	var out, errb bytes.Buffer
	if code := Execute([]string{"-C", dir, "check"}, &out, &errb); code != 1 {
		t.Fatalf("the check fails: %d %s", code, errb.String())
	}
	if !strings.Contains(errb.String(), "warning: no active task") || !strings.Contains(errb.String(), "error[E_CHECK_FAILED]") {
		t.Fatalf("both the warning and the error: %s", errb.String())
	}
}

func TestBrainSearchYieldsToTheBudgetAndRecallZero(t *testing.T) {
	t.Setenv("AITK_BRAIN_MCP", "Cloud")
	dir := brainRepo(t, true, "")
	newStarted(t, dir, "Ledger posting for the tenant export")
	has := func(d string, args ...string) bool {
		return strings.Contains(data(aitk(t, d, append([]string{"brief"}, args...)...))["markdown"].(string), "MCP server")
	}
	if !has(dir) {
		t.Fatal("the search is there with the default budget")
	}
	if has(dir, "--budget", "200") {
		t.Fatal("a small budget drops it before what the task needs")
	}
	off := brainRepo(t, true, "recall = 0\n")
	newStarted(t, off, "Ledger posting for the tenant export")
	if has(off) {
		t.Fatal("recall = 0 turns it off")
	}
}
