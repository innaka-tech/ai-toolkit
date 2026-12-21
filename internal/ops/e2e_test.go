package ops

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/innaka-tech/ai-toolkit/v2/internal/profile"
	"github.com/innaka-tech/ai-toolkit/v2/internal/project"
	"github.com/innaka-tech/ai-toolkit/v2/internal/task"
)

// The end-to-end gate holds only while the recorded run covers the code as it is.
func TestDoDNeedsAFreshEndToEndRun(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.email", "t@example.com"}, {"config", "user.name", "t"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	t.Setenv("AITK_TOOL", "claude-code")
	if _, err := Init(dir, "x", "true", false); err != nil {
		t.Fatal(err)
	}
	p, err := project.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	p.Config.E2E = project.E2ECfg{Cmd: "true", Required: "all"}
	tree := profile.FingerprintAt(p, "")
	tk := &task.Task{Meta: task.Meta{ID: "T-e2e1", Profile: "lite"}}
	gate := func(e *task.Check) error {
		tk.Evidence = &task.Evidence{Check: &task.Check{Cmd: "true", Tree: tree}, E2E: e}
		_, err := dod(p, tk, "lite", CloseInput{})
		return err
	}
	for name, c := range map[string]struct {
		e    *task.Check
		want string
	}{
		"none":   {nil, "needs a passing end-to-end"},
		"failed": {&task.Check{ExitCode: 1, Tree: tree}, "failed (exit 1)"},
		"stale":  {&task.Check{Tree: "an older tree"}, "files changed after the last passing end-to-end run"},
	} {
		if err := gate(c.e); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
	if err := gate(&task.Check{Tree: tree}); err != nil {
		t.Errorf("a fresh passing run must satisfy the gate: %v", err)
	}
	p.Config.E2E.Required = "strict"
	if err := gate(nil); err != nil {
		t.Errorf("lite work needs no end-to-end run by default: %v", err)
	}
}
