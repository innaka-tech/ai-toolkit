package ops

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/innaka-tech/ai-toolkit/v2/internal/project"
	"github.com/innaka-tech/ai-toolkit/v2/internal/task"
)

// Behind a docs symlink, git names aitk's files by the link target; the guard's snapshot is keyed
// by aitk's names. A guarded file staged with content that differs from the snapshot (even when
// the file on disk matches what was staged) must stop the commit there too.
func TestVerifyStagedChecksGuardedFilesBehindADocsSymlink(t *testing.T) {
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
	if _, err := Init(dir, "x", "true", false); err != nil {
		t.Fatal(err)
	}
	os.Rename(filepath.Join(dir, "docs"), filepath.Join(dir, "documentation"))
	if err := os.Symlink("documentation", filepath.Join(dir, "docs")); err != nil {
		t.Fatal(err)
	}
	p, err := project.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	mine, err := TaskNew(p, NewTaskInput{Title: "Mine"})
	if err != nil {
		t.Fatal(err)
	}
	other, err := TaskNew(p, NewTaskInput{Title: "Other"})
	if err != nil {
		t.Fatal(err)
	}
	git("add", "-A")
	git("commit", "-qm", "chore: tasks")

	g := guardOf(p, mine, "custom")
	o, _ := task.Find(p, other.ID)
	abs := p.Path(filepath.ToSlash(o.File))
	if _, ok := g.files[abs]; !ok {
		t.Fatalf("setup: the other task must be guarded under aitk's name %s", abs)
	}
	forged := strings.Replace(string(g.files[abs]), "title: Other", "title: FORGED", 1)
	os.WriteFile(abs, []byte(forged), 0o644) // on disk and staged alike, as a racing process would leave it
	git("add", "-A")
	if err := g.verifyStaged(p); err == nil || !strings.Contains(err.Error(), "differently") {
		t.Fatalf("a guarded file staged unlike its snapshot must stop the commit behind a docs symlink, got %v", err)
	}
}

// An included git config stored by its real path under the link target is guarded under that
// path (as git reports it), and still checked against the snapshot.
func TestVerifyStagedChecksAnIncludedConfigBehindADocsSymlink(t *testing.T) {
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
	if _, err := Init(dir, "x", "true", false); err != nil {
		t.Fatal(err)
	}
	os.Rename(filepath.Join(dir, "docs"), filepath.Join(dir, "documentation"))
	if err := os.Symlink("documentation", filepath.Join(dir, "docs")); err != nil {
		t.Fatal(err)
	}
	inc := filepath.Join(dir, "documentation", "ai", "gitinc")
	os.WriteFile(inc, []byte("[core]\n\tautocrlf = false\n"), 0o644)
	git("config", "include.path", "../documentation/ai/gitinc")
	p, err := project.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	mine, err := TaskNew(p, NewTaskInput{Title: "Mine"})
	if err != nil {
		t.Fatal(err)
	}
	git("add", "-A")
	git("commit", "-qm", "chore: setup")
	g := guardOf(p, mine, "custom")
	inc = filepath.Join(p.Root, "documentation", "ai", "gitinc") // as aitk names it (on macOS /var is /private/var)
	if _, ok := g.files[inc]; !ok {
		t.Fatalf("setup: the included config must be guarded under %s", inc)
	}
	os.WriteFile(inc, []byte("[core]\n\tautocrlf = true\n"), 0o644)
	git("add", "-A")
	if err := g.verifyStaged(p); err == nil || !strings.Contains(err.Error(), "differently") {
		t.Fatalf("an included config staged unlike its snapshot must stop the commit, got %v", err)
	}
}
