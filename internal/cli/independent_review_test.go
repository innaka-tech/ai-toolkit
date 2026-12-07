package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// strictInReview leaves a strict task in_review after the implementer's own pass with findings.
func strictInReview(t *testing.T, mode string) (dir, id string) {
	t.Helper()
	dir = repo(t)
	initRepo(t, dir)
	cfg := strings.Replace(read(t, dir, "aitk.toml"), "sensitive_paths = []", `sensitive_paths = ["db/**"]`, 1)
	if mode != "" {
		if !strings.Contains(cfg, "[quality]\n") {
			t.Fatalf("aitk init must write a [quality] table:\n%s", cfg)
		}
		cfg = strings.Replace(cfg, "[quality]\n", "[quality]\nindependent_review = \""+mode+"\"\n", 1)
	}
	write(t, dir, "aitk.toml", cfg)
	reviewOnly(t, dir)
	id = newStarted(t, dir, "Add migration", "--ac", "migration applies")
	write(t, dir, "db/001.sql", "create table x(id int);\n")
	write(t, dir, "ok.txt", "1")
	mustOK(t, aitk(t, dir, "check"))
	mustOK(t, aitk(t, dir, "task", "update", "--ac-done", "1"))
	entries, _ := os.ReadDir(filepath.Join(dir, "docs/ai/tasks"))
	rel := "docs/ai/tasks/" + entries[len(entries)-1].Name()
	write(t, dir, rel, strings.Replace(read(t, dir, rel), "(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)",
		"Impact: new table only.\nSecurity (STRIDE): no new input surface.\nRollback: drop table x.\nValidation: migration test.", 1))
	mustOK(t, aitk(t, dir, "close", "--summary", "s", "--knowledge", "none"))
	mustOK(t, aitk(t, dir, "task", "start", id))
	mustOK(t, aitk(t, dir, "review", "pass", "--findings", "2"))
	return dir, id
}

// With independent_review = "fresh-session", a clean --independent pass by the same tool closes strict work.
func TestFreshSessionIndependentReviewClosesStrict(t *testing.T) {
	dir, id := strictInReview(t, "fresh-session")
	r := aitk(t, dir, "review", "pass", id, "--findings", "0", "--independent")
	mustOK(t, r)
	if strings.Contains(r.stdout, "independent_review") {
		t.Fatalf("an allowed --independent pass needs no warning: %v", r.stdout)
	}
	mustOK(t, aitk(t, dir, "check"))
	r = aitk(t, dir, "close", "--summary", "reviewed", "--knowledge", "none")
	mustOK(t, r)
	if data(r)["status"] != "done" {
		t.Fatalf("strict with a clean fresh-session pass should be done: %v", data(r))
	}
	body := read(t, dir, taskFile(t, dir))
	if !strings.Contains(body, "independent: true") || !strings.Contains(body, "independent session of the same tool") {
		t.Fatalf("the pass must be visibly marked as same-tool independent:\n%s", body)
	}
}

// By default (other-tool) an --independent pass by an implementer is recorded but does not satisfy strict review.
func TestIndependentFlagNeedsOptIn(t *testing.T) {
	for _, mode := range []string{"", "other-tool"} {
		dir, id := strictInReview(t, mode)
		r := aitk(t, dir, "review", "pass", id, "--findings", "0", "--independent")
		mustOK(t, r)
		if !strings.Contains(r.stdout+r.stderr, "independent_review") {
			t.Fatalf("mode %q: the pass must warn that it does not count: %s %s", mode, r.stdout, r.stderr)
		}
		if strings.Contains(read(t, dir, taskFile(t, dir)), "independent: true") {
			t.Fatalf("mode %q: without the setting the task file must not carry the field (older aitk rejects it)", mode)
		}
		mustOK(t, aitk(t, dir, "check"))
		r = aitk(t, dir, "close", "--summary", "reviewed", "--knowledge", "none")
		if data(r)["status"] == "done" {
			t.Fatalf("mode %q: a same-tool --independent pass must not close strict work: %v", mode, data(r))
		}
	}
}

// A plain clean pass by the implementer never counts, even with fresh-session enabled.
func TestFreshSessionStillNeedsTheFlag(t *testing.T) {
	dir, id := strictInReview(t, "fresh-session")
	mustOK(t, aitk(t, dir, "review", "pass", id, "--findings", "0"))
	mustOK(t, aitk(t, dir, "check"))
	if r := aitk(t, dir, "close", "--summary", "reviewed", "--knowledge", "none"); data(r)["status"] == "done" {
		t.Fatalf("the implementer's own clean pass must not count as independent: %v", data(r))
	}
}

// aitk run's agent cannot declare its own review independent.
func TestIndependentRefusedInsideRun(t *testing.T) {
	dir, id := strictInReview(t, "fresh-session")
	t.Setenv("AITK_RUN", "1")
	t.Setenv("AITK_RUN_TASK", id)
	if r := aitk(t, dir, "review", "pass", id, "--findings", "0", "--independent"); r.code == 0 {
		t.Fatalf("--independent must be refused inside aitk run: %s", r.stdout)
	}
}
