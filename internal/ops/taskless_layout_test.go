package ops

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/innaka-tech/ai-toolkit/v2/internal/profile"
	"github.com/innaka-tech/ai-toolkit/v2/internal/project"
)

// A close without a task covers the work since aitk was set up. A docs/ai link committed in that
// window on the default branch (merge base == HEAD) must not hide a sensitive change behind it,
// in the profile or in the fingerprint its check is compared with.
func TestTasklessWindowIgnoresALinkCommittedInIt(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = dir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	git("config", "user.email", "t@example.com")
	git("config", "user.name", "t")
	t.Setenv("AITK_TOOL", "claude-code")
	os.MkdirAll(filepath.Join(dir, "src/auth"), 0o755)
	os.WriteFile(filepath.Join(dir, "src/auth/a.go"), []byte("package auth\n"), 0o644)
	if _, err := Init(dir, "x", "true", false); err != nil {
		t.Fatal(err)
	}
	git("add", "-A")
	git("commit", "-qm", "chore: set up aitk")
	p, err := project.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	p.Config.Risk.SensitivePaths = []string{"src/auth/**"}
	before := profile.FingerprintAt(p, activeBase(p))

	git("rm", "-rq", "--cached", "docs/ai")
	os.RemoveAll(filepath.Join(dir, "docs/ai"))
	if err := os.Symlink("../src", filepath.Join(dir, "docs/ai")); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "src/auth/a.go"), []byte("package auth // changed\n"), 0o644)
	git("add", "-A")
	git("commit", "-qm", "hide")

	p, _ = project.Open(dir)
	p.Config.Risk.SensitivePaths = []string{"src/auth/**"}
	var names []string
	for _, c := range TaskChanges(p, nil) {
		names = append(names, c.Path)
	}
	if !strings.Contains(strings.Join(names, ","), "src/auth/a.go") {
		t.Fatalf("the sensitive change is missing from a close without a task: %v", names)
	}
	if got := profile.Compute(p, TaskChanges(p, nil)); got != "strict" {
		t.Fatalf("profile = %s, want strict", got)
	}
	if profile.FingerprintAt(p, activeBase(p)) == before {
		t.Fatal("the code edit behind the link left the task-less fingerprint unchanged")
	}
}

// After a close, with nothing committed since, a close without a task reads the layout from
// HEAD; once the next commit lands, from that commit's parent: the same commit, so a check
// before the commit and the close after it compare like with like.
func TestTasklessAnchorIsStableAcrossTheNextCommit(t *testing.T) {
	dir := t.TempDir()
	git := func(date string, args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = dir
		c.Env = append(os.Environ(), "GIT_COMMITTER_DATE="+date, "GIT_AUTHOR_DATE="+date)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("2026-01-01T00:00:00Z", "init", "-q", "-b", "main")
	git("2026-01-01T00:00:00Z", "config", "user.email", "t@example.com")
	git("2026-01-01T00:00:00Z", "config", "user.name", "t")
	t.Setenv("AITK_TOOL", "claude-code")
	if _, err := Init(dir, "x", "true", false); err != nil {
		t.Fatal(err)
	}
	git("2026-01-01T00:00:00Z", "add", "-A")
	git("2026-01-01T00:00:00Z", "commit", "-qm", "chore: set up aitk")
	os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n"), 0o644)
	git("2026-02-01T00:00:00Z", "add", "-A")
	git("2026-02-01T00:00:00Z", "commit", "-qm", "feat: a")
	h := "---\nid: H-1\ntask: \"\"\nat: \"2026-03-01T00:00:00Z\"\ntool: claude-code\nstatus: done\n---\n\nclosed\n"
	if err := os.WriteFile(filepath.Join(dir, "docs/ai/handoff/20260301T000000Z.md"), []byte(h), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := project.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(func() string { out, _ := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output(); return string(out) }())
	if _, anchor := windowStart(p); anchor != head {
		t.Fatalf("closed, nothing committed since: anchor = %s, want HEAD %s", anchor, head)
	}
	git("2026-04-01T00:00:00Z", "add", "-A")
	git("2026-04-01T00:00:00Z", "commit", "-qm", "chore: handoff")
	if _, anchor := windowStart(p); anchor != head {
		t.Fatalf("after the next commit: anchor = %s, want the old HEAD %s", anchor, head)
	}
}
