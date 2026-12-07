package ops

import (
	"testing"

	"github.com/innaka-tech/ai-toolkit/v2/internal/task"
)

// An agent inside aitk run cannot mark its own pass independent by editing the task file.
func TestOwnPassesDropIndependent(t *testing.T) {
	base := &task.Review{Passes: []task.Pass{{N: 1, By: "codex", Findings: 2}}}
	attempt := &task.Review{Passes: []task.Pass{base.Passes[0], {N: 2, By: "codex", Findings: 0, Independent: true}}}
	out := ownPasses(base, attempt, "claude-code")
	if len(out.Passes) != 2 || out.Passes[1].Independent || out.Passes[1].By != "claude-code" {
		t.Fatalf("the agent's pass must be attributed to it and never independent: %+v", out.Passes)
	}
}
