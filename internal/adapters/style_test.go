package adapters

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/innaka-tech/ai-toolkit/v2/internal/style"
)

var caveman = style.Rules("full", "caveman")

// Every file a tool loads on its own carries the rules, so they apply with any tool and model.
func TestStyleRulesReachEveryAlwaysLoadedFile(t *testing.T) {
	e := env(t)
	e.Style = caveman
	put(t, filepath.Join(e.Root, "AGENTS.md"), "# Mine\n\nkeep me\n")
	put(t, filepath.Join(e.Root, ".junie/guidelines.md"), "own guideline\n")
	sync(t, e, false, "windsurf", "cline", "roo", "kiro", "cursor", "copilot", "junie")
	for _, rel := range []string{"AGENTS.md", ".windsurf/rules/aitk.md", ".clinerules/aitk.md", ".roo/rules/aitk.md",
		".kiro/steering/aitk.md", ".cursor/rules/aitk.mdc", ".github/copilot-instructions.md", ".junie/guidelines.md"} {
		got := get(t, filepath.Join(e.Root, rel))
		if !strings.Contains(got, "Talk caveman:") || !strings.Contains(got, "Smallest change that fully works") {
			t.Errorf("%s lacks the style rules:\n%s", rel, got)
		}
	}
	agents := get(t, filepath.Join(e.Root, "AGENTS.md"))
	if !strings.HasPrefix(agents, "# Mine\n\nkeep me\n") || strings.Count(agents, style.Begin) != 1 {
		t.Fatalf("AGENTS.md: own text must stay, one style block:\n%s", agents)
	}
	if !strings.Contains(get(t, filepath.Join(e.Root, ".junie/guidelines.md")), "own guideline") {
		t.Fatal("hand-written guideline lost")
	}
	if cs, err := Plan(e, []string{"windsurf", "cline", "roo", "kiro", "cursor", "copilot", "junie"}, false); err != nil || len(cs) != 0 {
		t.Fatalf("second sync must be a no-op: %v %+v", err, cs)
	}
}

// A changed aitk.toml rewrites the block in place; no rules remove it, keeping the rest.
func TestStyleBlockFollowsTheConfig(t *testing.T) {
	e := env(t)
	e.Style = caveman
	put(t, filepath.Join(e.Root, "AGENTS.md"), "# AGENTS.md\n")
	sync(t, e, false, "cline")
	e.Style = style.Rules("ultra", "lite")
	sync(t, e, false, "cline")
	for _, rel := range []string{"AGENTS.md", ".clinerules/aitk.md"} {
		got := get(t, filepath.Join(e.Root, rel))
		if strings.Contains(got, "caveman") || !strings.Contains(got, "Character ultra:") || !strings.Contains(got, "Talk lite:") {
			t.Fatalf("%s not rewritten:\n%s", rel, got)
		}
	}
	put(t, filepath.Join(e.Root, "AGENTS.md"), "top\n\n"+get(t, filepath.Join(e.Root, "AGENTS.md"))+"\nbottom\n")
	e.Style = style.Rules("off", "normal")
	if len(e.Style) != 0 || e.Style == nil {
		t.Fatalf("off+normal must be no rules but managed: %#v", e.Style)
	}
	sync(t, e, false, "cline")
	agents := get(t, filepath.Join(e.Root, "AGENTS.md"))
	if strings.Contains(agents, style.Begin) || !strings.Contains(agents, "top") || !strings.Contains(agents, "bottom") {
		t.Fatalf("block must go, own text stay:\n%s", agents)
	}
	if got := get(t, filepath.Join(e.Root, ".clinerules/aitk.md")); got != "# aitk\n\n"+Pointer {
		t.Fatalf("rule file without rules must be the bare pointer:\n%s", got)
	}
}

// Without Style (callers that do not manage the rules) AGENTS.md is never touched.
func TestNoStyleLeavesAgentsAlone(t *testing.T) {
	e := env(t)
	put(t, filepath.Join(e.Root, "AGENTS.md"), "mine\n")
	for _, c := range sync(t, e, false, "cline") {
		if c.Rel == "AGENTS.md" {
			t.Fatalf("AGENTS.md changed: %+v", c)
		}
	}
	if cs, problem := StylePending(e); cs != nil || problem != "" {
		t.Fatalf("nil Style has nothing pending: %+v %q", cs, problem)
	}
}

// A broken AGENTS.md block is reported, but does not fail a sync of another tool.
func TestBrokenStyleMarkersDoNotBlockOtherTools(t *testing.T) {
	e := env(t)
	e.Style = caveman
	put(t, filepath.Join(e.Root, "AGENTS.md"), style.Begin+"\nx\n"+style.Begin+"\n"+style.End+"\n")
	cs, err := Plan(e, []string{"cline"}, false)
	if err != nil {
		t.Fatalf("cline sync must go on: %v", err)
	}
	for _, c := range cs {
		if c.Rel == "AGENTS.md" {
			t.Fatal("must not write a file with unbalanced markers")
		}
	}
	_, skipped, _ := PlanSkipping(e, []string{"cline"}, false)
	if len(skipped) != 1 || !strings.HasPrefix(skipped[0], AgentsTool+": AGENTS.md: ") {
		t.Fatalf("the AGENTS.md problem must be reported: %q", skipped)
	}
	if _, problem := StylePending(e); problem == "" {
		t.Fatal("StylePending must report the problem")
	}
}

func TestDoctorReportsTheStyleBlock(t *testing.T) {
	e := env(t)
	e.Style = caveman
	put(t, filepath.Join(e.Root, "AGENTS.md"), "# AGENTS.md\n")
	row := func() Status {
		for _, s := range Doctor(e, false) {
			if s.Tool == AgentsTool {
				return s
			}
		}
		t.Fatal("no agents-md row")
		return Status{}
	}
	if s := row(); s.Current || len(s.Pending) != 1 {
		t.Fatalf("missing block must be pending: %+v", s)
	}
	cs, _ := StylePending(e)
	if err := Apply(cs, ""); err != nil {
		t.Fatal(err)
	}
	if s := row(); !s.Current {
		t.Fatalf("must be current after apply: %+v", s)
	}
	e.Style = nil
	for _, s := range Doctor(e, false) {
		if s.Tool == AgentsTool {
			t.Fatal("no row when the rules are not managed")
		}
	}
}

// Review: a CRLF checkout of a current block is not drift, and a rewrite keeps CRLF.
func TestStyleBlockInACRLFCheckout(t *testing.T) {
	e := env(t)
	e.Style = caveman
	put(t, filepath.Join(e.Root, "AGENTS.md"), "mine\n")
	cs, _ := StylePending(e)
	if err := Apply(cs, ""); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(e.Root, "AGENTS.md")
	put(t, p, strings.ReplaceAll(get(t, p), "\n", "\r\n"))
	if cs, problem := StylePending(e); len(cs) != 0 || problem != "" {
		t.Fatalf("CRLF copy of a current block must not be pending: %+v %q", cs, problem)
	}
	e.Style = style.Rules("full", "lite")
	cs, _ = StylePending(e)
	if err := Apply(cs, ""); err != nil {
		t.Fatal(err)
	}
	got := get(t, p)
	if strings.Count(got, "\n") != strings.Count(got, "\r\n") || !strings.Contains(got, "Talk lite:") {
		t.Fatalf("rewrite must keep CRLF throughout:\n%q", got)
	}
}

// Review: one stray CRLF line does not turn a whole LF file into CRLF.
func TestStyleBlockKeepsAMixedFilesLineEndings(t *testing.T) {
	e := env(t)
	e.Style = caveman
	p := filepath.Join(e.Root, "AGENTS.md")
	put(t, p, "a\nb\r\nc\n")
	cs, _ := StylePending(e)
	if err := Apply(cs, ""); err != nil {
		t.Fatal(err)
	}
	if got := get(t, p); !strings.HasPrefix(got, "a\nb\r\nc\n") || strings.Count(got, "\r\n") != 1 {
		t.Fatalf("only the stray line may keep CRLF:\n%q", got)
	}
}

// Review: a tool file that is a symlink to AGENTS.md must not drop the style block.
func TestStyleBlockSurvivesASymlinkedToolFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	e := env(t)
	e.Style = caveman
	put(t, filepath.Join(e.Root, "AGENTS.md"), "# mine\n")
	if err := os.Symlink("AGENTS.md", filepath.Join(e.Root, "CLAUDE.md")); err != nil {
		t.Fatal(err)
	}
	sync(t, e, false, "claude-code")
	got := get(t, filepath.Join(e.Root, "AGENTS.md"))
	if !strings.Contains(got, "@AGENTS.md") || !strings.Contains(got, style.Begin) || !strings.Contains(got, "# mine") {
		t.Fatalf("both the import and the style block must be kept:\n%s", got)
	}
	if cs, err := Plan(e, []string{"claude-code"}, false); err != nil || len(cs) != 0 {
		t.Fatalf("one sync must be enough: %v %+v", err, cs)
	}
}

// Review: adapters never create an AGENTS.md that holds only the style block (the pre-commit
// gate would reject it for lacking the protocol block).
func TestStyleNeverCreatesAgents(t *testing.T) {
	e := env(t)
	e.Style = caveman
	sync(t, e, false, "cline")
	if _, err := os.Stat(filepath.Join(e.Root, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("AGENTS.md must not be created: %v", err)
	}
	if cs, problem := StylePending(e); len(cs) != 0 || problem != "" {
		t.Fatalf("nothing pending without AGENTS.md: %+v %q", cs, problem)
	}
}

// Review: a read-only AGENTS.md that needs no change is not a problem.
func TestReadOnlyCurrentAgentsIsNotAProblem(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permissions differ on Windows")
	}
	e := env(t)
	e.Style = caveman
	p := filepath.Join(e.Root, "AGENTS.md")
	put(t, p, "# AGENTS.md\n")
	cs, _ := StylePending(e)
	if err := Apply(cs, ""); err != nil {
		t.Fatal(err)
	}
	os.Chmod(p, 0o444)
	t.Cleanup(func() { os.Chmod(p, 0o644) })
	if cs, problem := StylePending(e); len(cs) != 0 || problem != "" {
		t.Fatalf("current read-only file: nothing to report: %+v %q", cs, problem)
	}
	if _, skipped, _ := PlanSkipping(e, []string{"cline"}, false); len(skipped) != 0 {
		t.Fatalf("no skip for a file that needs no change: %q", skipped)
	}
	e.Style = style.Rules("full", "lite")
	if _, problem := StylePending(e); problem == "" {
		t.Fatal("a read-only file that needs a change is a problem")
	}
}
