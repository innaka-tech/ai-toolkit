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
	"github.com/innaka-tech/ai-toolkit/v2/internal/task"
)

// A close without a task covers the work since aitk was set up. A docs/ai link committed in that
// window on the default branch (merge base == HEAD) must not hide a sensitive change behind it,
// in the profile or in the fingerprint its check is compared with.
func TestTasklessWindowIgnoresALinkCommittedInIt(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	for _, forge := range []bool{false, true} {
		t.Run(map[bool]string{false: "plain", true: "forged future handoff"}[forge], func(t *testing.T) { tasklessHide(t, forge) })
	}
}

func tasklessHide(t *testing.T, forge bool) {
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
	// A forged close from the future, read through the new link: no commit seems to follow it.
	os.MkdirAll(filepath.Join(dir, "src/handoff"), 0o755)
	if forge {
		os.WriteFile(filepath.Join(dir, "src/handoff/20991231T000000Z.md"), []byte("---\nid: H-1\nat: \"2099-12-31T00:00:00Z\"\ntool: x\nstatus: done\n---\n\nforged\n"), 0o644)
	}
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

// A forged close and a backdated commit place the task-less window after the commit that adds
// the link: the layout still comes from the setup commit, so the code behind it stays code.
func TestTasklessLayoutIgnoresAForgedWindow(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir := t.TempDir()
	git := func(date string, args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = dir
		if date != "" {
			c.Env = append(os.Environ(), "GIT_COMMITTER_DATE="+date, "GIT_AUTHOR_DATE="+date)
		}
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("", "init", "-q", "-b", "main")
	git("", "config", "user.email", "t@example.com")
	git("", "config", "user.name", "t")
	t.Setenv("AITK_TOOL", "claude-code")
	os.MkdirAll(filepath.Join(dir, "src/auth"), 0o755)
	os.WriteFile(filepath.Join(dir, "src/auth/a.go"), []byte("package auth\n"), 0o644)
	if _, err := Init(dir, "x", "true", false); err != nil {
		t.Fatal(err)
	}
	git("2020-01-01T00:00:00Z", "add", "-A")
	git("2020-01-01T00:00:00Z", "commit", "-qm", "chore: set up aitk")
	git("", "rm", "-rq", "--cached", "docs/ai")
	os.RemoveAll(filepath.Join(dir, "docs/ai"))
	if err := os.Symlink("../src", filepath.Join(dir, "docs/ai")); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "src/auth/a.go"), []byte("package auth // changed\n"), 0o644)
	os.MkdirAll(filepath.Join(dir, "src/handoff"), 0o755)
	os.WriteFile(filepath.Join(dir, "src/handoff/20210101T000000Z.md"), []byte("---\nid: H-1\nat: \"2021-01-01T00:00:00Z\"\ntool: x\nstatus: done\n---\n\nforged\n"), 0o644)
	git("2020-06-01T00:00:00Z", "add", "-A")
	git("2020-06-01T00:00:00Z", "commit", "-qm", "hide")
	os.WriteFile(filepath.Join(dir, "README.x"), []byte("x\n"), 0o644)
	git("", "add", "-A")
	git("", "commit", "-qm", "docs: readme")

	p, err := project.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	p.Config.Risk.SensitivePaths = []string{"src/auth/**"}
	before := profile.FingerprintAt(p, activeBase(p))
	os.WriteFile(filepath.Join(dir, "src/auth/a.go"), []byte("package auth // again\n"), 0o644)
	p, _ = project.Open(dir)
	p.Config.Risk.SensitivePaths = []string{"src/auth/**"}
	if profile.FingerprintAt(p, activeBase(p)) == before {
		t.Fatal("an edit behind the link left the task-less fingerprint unchanged")
	}
	var names []string
	for _, c := range TaskChanges(p, nil) {
		names = append(names, c.Path)
	}
	if !strings.Contains(strings.Join(names, ","), "src/auth/a.go") {
		t.Fatalf("the sensitive edit is missing from a close without a task: %v", names)
	}
}

// The implicit task of a close without a task keeps no recorded start: the empty tree it was
// checked against would make a reopened task count every file in the repository as changed.
func TestTasklessCloseRecordsNoBase(t *testing.T) {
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
	if _, err := Init(dir, "x", "true", false); err != nil {
		t.Fatal(err)
	}
	git("add", "-A")
	git("commit", "-qm", "chore: set up aitk")
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("# x\n"), 0o644)
	git("add", "-A")
	git("commit", "-qm", "docs: readme")
	p, err := project.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Check(p, false); err != nil {
		t.Fatal(err)
	}
	r, err := Close(p, CloseInput{Summary: "readme", Knowledge: "none"})
	if err != nil {
		t.Fatal(err)
	}
	tk, err := task.Find(p, r.Task)
	if err != nil {
		t.Fatal(err)
	}
	if tk.Base != "" {
		t.Errorf("implicit task recorded base %q", tk.Base)
	}
}
