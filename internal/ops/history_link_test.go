package ops

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/innaka-tech/ai-toolkit/v2/internal/profile"
	"github.com/innaka-tech/ai-toolkit/v2/internal/project"
)

func TestALinkOnlyInHistoryMapsNothing(t *testing.T) {
	dir := t.TempDir()
	git := func(env []string, args ...string) string {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = dir
		c.Env = append(os.Environ(), env...)
		out, err := c.Output()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git(nil, "init", "-q", "-b", "main")
	git(nil, "config", "user.email", "t@example.com")
	git(nil, "config", "user.name", "t")
	t.Setenv("AITK_TOOL", "claude-code")
	os.MkdirAll(filepath.Join(dir, "src/auth"), 0o755)
	os.WriteFile(filepath.Join(dir, "src/auth/a.go"), []byte("package auth\n"), 0o644)
	if _, err := Init(dir, "x", "true", false); err != nil {
		t.Fatal(err)
	}
	git(nil, "add", "-A")
	git(nil, "commit", "-qm", "setup")
	// An agent forges a commit whose tree has docs/ai -> ../src, working tree and index untouched.
	tmp := filepath.Join(t.TempDir(), "idx")
	env := []string{"GIT_INDEX_FILE=" + tmp}
	git(env, "read-tree", "HEAD")
	git(env, "rm", "-rq", "--cached", "docs/ai")
	blob := strings.TrimSpace(func() string {
		c := exec.Command("git", "hash-object", "-w", "--stdin")
		c.Dir = dir
		c.Stdin = strings.NewReader("../src")
		o, _ := c.Output()
		return string(o)
	}())
	git(env, "update-index", "--add", "--cacheinfo", "120000,"+blob+",docs/ai")
	tree := git(env, "write-tree")
	c1 := git(nil, "commit-tree", tree, "-p", "HEAD", "-m", "chore: tidy")
	git(nil, "update-ref", "refs/heads/main", c1)
	if fi, _ := os.Lstat(filepath.Join(dir, "docs/ai")); !fi.IsDir() {
		t.Fatal("working tree layout changed")
	}

	p, _ := project.Open(dir)
	p.Config.Risk.SensitivePaths = []string{"src/auth/**"}
	tk, err := TaskNew(p, NewTaskInput{Title: "task two"})
	if err != nil {
		t.Fatal(err)
	}
	tk, err = TaskStart(p, tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	before := profile.FingerprintAt(p, tk.Base)
	os.WriteFile(filepath.Join(dir, "src/auth/a.go"), []byte("package auth // evil\n"), 0o644)
	p, _ = project.Open(dir)
	p.Config.Risk.SensitivePaths = []string{"src/auth/**"}
	found := false
	for _, c := range TaskChanges(p, tk) {
		found = found || c.Path == "src/auth/a.go"
	}
	if !found {
		t.Error("a docs/ai link only in the committed trees hid src/auth/a.go from the task's changes")
	}
	if profile.FingerprintAt(p, tk.Base) == before {
		t.Error("the fingerprint did not move with src/auth/a.go")
	}
}
