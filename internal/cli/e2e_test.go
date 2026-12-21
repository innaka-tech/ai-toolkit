package cli

import (
	"runtime"
	"strings"
	"testing"
)

// e2eRepo is a project whose [e2e] cmd passes when e2e-ok.txt exists, with sensitive db/ paths
// and no audit or ASVS checklist, so close reaches the end-to-end gate.
func e2eRepo(t *testing.T, extra string) string {
	t.Helper()
	dir := repo(t)
	initRepo(t, dir)
	e2e := "test -f e2e-ok.txt"
	if runtime.GOOS == "windows" {
		e2e = "if exist e2e-ok.txt (exit 0) else (exit 1)"
	}
	cfg := strings.Replace(read(t, dir, "aitk.toml"), "sensitive_paths = []", `sensitive_paths = ["db/**"]`, 1)
	write(t, dir, "aitk.toml", cfg+"\n[security]\naudit = \"off\"\nasvs_level = 0\n\n[e2e]\ncmd = '"+e2e+"'\n"+extra)
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "-qm", "chore: aitk")
	return dir
}

func TestE2EGatesStrictWorkAndRunsAfterAPassingCheck(t *testing.T) {
	dir := e2eRepo(t, "")
	newStarted(t, dir, "Add payments table", "--ac", "migration applies")
	write(t, dir, "db/001.sql", "create table payments(id int);\n")
	write(t, dir, "ok.txt", "1")
	fillRisk(t, dir)
	mustOK(t, aitk(t, dir, "task", "update", "--ac-done", "1"))
	close := func() res { return aitk(t, dir, "close", "--summary", "Added payments table", "--knowledge", "none") }

	r := aitk(t, dir, "check") // passes, then the strict task's end-to-end tests run and fail
	expect(t, r, 1, "E_E2E_FAILED")
	expect(t, close(), 3, "E_DOD_E2E")

	write(t, dir, "e2e-ok.txt", "1")
	r = aitk(t, dir, "check")
	mustOK(t, r)
	if e, ok := data(r)["e2e"].(map[string]any); !ok || e["exit_code"].(float64) != 0 {
		t.Fatalf("a passing check on strict work must run the end-to-end tests: %v", data(r))
	}
	if r := close(); strings.Contains(r.stdout+r.stderr, "E_DOD_E2E") {
		t.Fatalf("a passing end-to-end run must satisfy the gate: %s%s", r.stdout, r.stderr)
	}
}

func TestE2ESkipsLighterWork(t *testing.T) {
	dir := e2eRepo(t, "")
	newStarted(t, dir, "Fix typo")
	write(t, dir, "ok.txt", "1")
	write(t, dir, "README.md", "hello world\n")
	r := aitk(t, dir, "check")
	mustOK(t, r)
	if _, ok := data(r)["e2e"]; ok {
		t.Fatalf("lite work must not run the end-to-end tests: %v", data(r))
	}
	r = aitk(t, dir, "close", "--summary", "typo", "--knowledge", "none")
	mustOK(t, r)
	if data(r)["status"] != "done" {
		t.Fatalf("lite work closes without end-to-end tests: %v", data(r))
	}
}

func TestE2ERequiredForStandardWhenConfigured(t *testing.T) {
	dir := e2eRepo(t, "required = \"all\"\n")
	newStarted(t, dir, "Fix typo")
	write(t, dir, "ok.txt", "1")
	write(t, dir, "README.md", "hello world\n")
	expect(t, aitk(t, dir, "check"), 1, "E_E2E_FAILED")
	expect(t, aitk(t, dir, "close", "--summary", "typo", "--knowledge", "none"), 3, "E_DOD_E2E")
}

func TestE2ENotConfigured(t *testing.T) {
	dir := repo(t)
	initRepo(t, dir)
	expect(t, aitk(t, dir, "e2e"), 3, "E_E2E_NOT_CONFIGURED")
}

// A close without a task runs and keeps the end-to-end run when the gate covers lite work.
func TestE2EForACloseWithoutATask(t *testing.T) {
	dir := e2eRepo(t, "required = \"all\"\n")
	write(t, dir, "ok.txt", "1")
	write(t, dir, "e2e-ok.txt", "1")
	write(t, dir, "README.md", "hello world\n")
	r := aitk(t, dir, "check")
	mustOK(t, r)
	if _, ok := data(r)["e2e"]; !ok {
		t.Fatalf("a check without a task must run the end-to-end tests the close will need: %v", data(r))
	}
	r = aitk(t, dir, "close", "--summary", "typo", "--knowledge", "none")
	mustOK(t, r)
	if data(r)["status"] != "done" {
		t.Fatalf("the implicit task must reuse the end-to-end run: %v", data(r))
	}
}

// Failing end-to-end runs count toward "stop and ask", even when the check before them passes.
func TestE2EFailuresStopTheAgent(t *testing.T) {
	dir := e2eRepo(t, "")
	newStarted(t, dir, "Add payments table", "--ac", "migration applies")
	write(t, dir, "db/001.sql", "create table payments(id int);\n")
	write(t, dir, "ok.txt", "1")
	expect(t, aitk(t, dir, "check"), 1, "E_E2E_FAILED")
	r := aitk(t, dir, "check")
	expect(t, r, 1, "E_E2E_FAILED")
	if !strings.Contains(r.stdout+r.stderr, "stop and ask the user") {
		t.Fatalf("the second failing end-to-end run must tell the agent to stop: %s%s", r.stdout, r.stderr)
	}
}

// The pre-push hook verifies the check only: the slow end-to-end suite stays a close gate.
func TestPrePushDoesNotRunTheEndToEndTests(t *testing.T) {
	dir := e2eRepo(t, "")
	newStarted(t, dir, "Add payments table", "--ac", "migration applies")
	write(t, dir, "db/001.sql", "create table payments(id int);\n")
	write(t, dir, "ok.txt", "1")
	mustOK(t, aitk(t, dir, "hook", "pre-push"))
	if f := strings.TrimSpace(run(t, dir, "sh", "-c", "cat docs/ai/tasks/*.md")); strings.Contains(f, "e2e") {
		t.Fatalf("pre-push must not run the end-to-end tests:\n%s", f)
	}
}

// The next session's brief warns about a failing end-to-end streak, as it does for the check.
func TestBriefWarnsAboutRepeatedEndToEndFailures(t *testing.T) {
	dir := e2eRepo(t, "")
	newStarted(t, dir, "Add payments table", "--ac", "migration applies")
	write(t, dir, "db/001.sql", "create table payments(id int);\n")
	expect(t, aitk(t, dir, "e2e"), 1, "E_E2E_FAILED")
	expect(t, aitk(t, dir, "e2e"), 1, "E_E2E_FAILED")
	if md := data(aitk(t, dir, "brief"))["markdown"].(string); !strings.Contains(md, "end-to-end tests have failed 2 times in a row") {
		t.Fatalf("brief must warn about the failing end-to-end streak:\n%s", md)
	}
}
