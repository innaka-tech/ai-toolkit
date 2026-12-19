package profile

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/innaka-tech/ai-toolkit/v2/internal/project"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func commitFile(t *testing.T, dir, name string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755)
	if err := os.WriteFile(filepath.Join(dir, name), []byte(name+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", name)
	git(t, dir, "commit", "-q", "-m", name)
}

func paths(cs []Change) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.Path)
	}
	sort.Strings(out)
	return out
}

// A clone whose local main is older than origin/main: merged work on origin/main must not
// count as the current branch's change (it inflated sizes and could make a task strict).
func TestDiffUsesTheFresherDefaultBranchRef(t *testing.T) {
	root := t.TempDir()
	upstream, clone := filepath.Join(root, "up"), filepath.Join(root, "clone")
	git(t, root, "init", "-q", "-b", "main", upstream)
	commitFile(t, upstream, "a.go")
	git(t, root, "clone", "-q", upstream, clone)
	commitFile(t, upstream, "merged/one.go") // merged on the remote after the clone
	commitFile(t, upstream, "merged/two.go")
	git(t, clone, "fetch", "-q", "origin")
	git(t, clone, "switch", "-q", "-c", "feature", "origin/main") // local main stays behind
	commitFile(t, clone, "feature.go")

	p := &project.Project{Root: clone, Config: project.Config{}}
	p.Config.Project.DefaultBranch = "main"
	if got := paths(Diff(p)); len(got) != 1 || got[0] != "feature.go" {
		t.Fatalf("stale local main: want only feature.go, got %v", got)
	}

	// Local main ahead of origin/main (unpushed work merged locally): the local merge base wins.
	git(t, clone, "switch", "-q", "main")
	git(t, clone, "merge", "-q", "--ff-only", "origin/main")
	commitFile(t, clone, "local.go")
	git(t, clone, "switch", "-q", "-c", "feature2")
	commitFile(t, clone, "feature2.go")
	if got := paths(Diff(p)); len(got) != 1 || got[0] != "feature2.go" {
		t.Fatalf("local main ahead: want only feature2.go, got %v", got)
	}
}

// aitk's directories behind a symlink. A link already on the default branch is aitk's layout:
// the link itself (git tracks it as a file) and the files behind it are not code changes. A
// link the change creates or retargets is not trusted, or docs/ai -> ../src would hide src/.
func TestDiffAndLinksToAitkDirectories(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	link := func(t *testing.T, dir, target, at string) {
		t.Helper()
		if err := os.Symlink(target, filepath.Join(dir, at)); err != nil {
			t.Fatal(err)
		}
	}
	write := func(t *testing.T, dir, name string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name+" changed\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		name   string
		onMain func(t *testing.T, dir string) // layout committed on main
		change func(t *testing.T, dir string) // the feature branch's change
		want   []string
	}{
		{"docs/ai link on main", func(t *testing.T, dir string) {
			git(t, dir, "mv", "docs/ai", "aidocs")
			link(t, dir, "../aidocs", "docs/ai")
		}, func(t *testing.T, dir string) { write(t, dir, "aidocs/tasks/T-new.md") }, nil},
		{"docs links to the root on main", func(t *testing.T, dir string) {
			git(t, dir, "mv", "docs/ai", "ai")
			if err := os.Remove(filepath.Join(dir, "docs")); err != nil {
				t.Fatal(err)
			}
			link(t, dir, ".", "docs")
		}, func(t *testing.T, dir string) { write(t, dir, "ai/tasks/T-new.md") }, nil},
		{"docs/ai link created by the change", func(t *testing.T, dir string) {}, func(t *testing.T, dir string) {
			git(t, dir, "mv", "docs/ai", "aidocs")
			link(t, dir, "../aidocs", "docs/ai")
		}, []string{"aidocs/tasks/T-old.md", "docs/ai"}},
		{"docs/ai pointed at code by the change", func(t *testing.T, dir string) {}, func(t *testing.T, dir string) {
			git(t, dir, "rm", "-rq", "docs/ai")
			if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o755); err != nil {
				t.Fatal(err)
			}
			link(t, dir, "../src", "docs/ai")
			write(t, dir, "src/a.go")
		}, []string{"docs/ai", "src/a.go"}},
		{"established link retargeted at code", func(t *testing.T, dir string) {
			git(t, dir, "mv", "docs/ai", "aidocs")
			link(t, dir, "../aidocs", "docs/ai")
		}, func(t *testing.T, dir string) {
			os.Remove(filepath.Join(dir, "docs/ai"))
			link(t, dir, "../src", "docs/ai")
			write(t, dir, "src/a.go")
		}, []string{"docs/ai", "src/a.go"}},
		// The link text stays the same, but its target directory is swapped for a link to code.
		{"target of an established link swapped for code", func(t *testing.T, dir string) {
			git(t, dir, "mv", "docs/ai", "aidocs")
			link(t, dir, "../aidocs", "docs/ai")
		}, func(t *testing.T, dir string) {
			git(t, dir, "rm", "-rq", "aidocs")
			link(t, dir, "src", "aidocs")
			write(t, dir, "src/a.go")
		}, []string{"aidocs", "aidocs/tasks/T-old.md", "src/a.go"}}, // the working tree no longer agrees: nothing is mapped
		// docs -> documentation stays, documentation becomes a link to a code tree with an ai/.
		{"intermediate directory swapped for code", func(t *testing.T, dir string) {
			commitFile(t, dir, "lib/ai/model.go")
			git(t, dir, "mv", "docs", "documentation")
			link(t, dir, "documentation", "docs")
		}, func(t *testing.T, dir string) {
			git(t, dir, "rm", "-rq", "documentation")
			link(t, dir, "lib", "documentation")
			write(t, dir, "lib/ai/model.go")
		}, []string{"documentation", "documentation/ai/tasks/T-old.md", "lib/ai/model.go"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			git(t, dir, "init", "-q", "-b", "main")
			commitFile(t, dir, "main.go")
			commitFile(t, dir, "src/a.go")
			commitFile(t, dir, "docs/ai/tasks/T-old.md")
			c.onMain(t, dir)
			git(t, dir, "add", "-A")
			git(t, dir, "commit", "-q", "--allow-empty", "-m", "layout")
			git(t, dir, "switch", "-q", "-c", "feature")
			c.change(t, dir)
			git(t, dir, "add", "-A")
			git(t, dir, "commit", "-q", "-m", "change")
			p := &project.Project{Root: dir, Config: project.Config{}}
			p.Config.Project.DefaultBranch = "main"
			if got := paths(Diff(p)); strings.Join(got, ",") != strings.Join(c.want, ",") {
				t.Fatalf("changes = %v, want %v", got, c.want)
			}
		})
	}
}

// On the default branch with no remote the merge base is HEAD: a link the task committed
// itself must still not hide code from the task's changes (DiffSince with the task's base).
func TestDiffSinceTaskBaseIgnoresALinkTheTaskCommitted(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	commitFile(t, dir, "src/a.go")
	commitFile(t, dir, "docs/ai/tasks/T-old.md")
	p := &project.Project{Root: dir, Config: project.Config{}}
	p.Config.Project.DefaultBranch = "main"
	base := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	git(t, dir, "rm", "-rq", "docs/ai")
	os.MkdirAll(filepath.Join(dir, "docs"), 0o755)
	if err := os.Symlink("../src", filepath.Join(dir, "docs/ai")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "src/a.go"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "hide src")
	if got := strings.Join(paths(DiffSince(p, base)), ","); got != "docs/ai,src/a.go" {
		t.Fatalf("changes since the task base = %s, want docs/ai,src/a.go", got)
	}
}

// A link created after a passing check must not make later code edits invisible to the
// fingerprint (the check would look fresh for code it never ran on).
func TestFingerprintSeesCodeBehindANewLink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	commitFile(t, dir, "src/a.go")
	commitFile(t, dir, "docs/ai/tasks/T-old.md")
	git(t, dir, "rm", "-rq", "docs/ai")
	os.MkdirAll(filepath.Join(dir, "docs"), 0o755)
	if err := os.Symlink("../src", filepath.Join(dir, "docs/ai")); err != nil {
		t.Fatal(err)
	}
	p := &project.Project{Root: dir, Config: project.Config{}}
	p.Config.Project.DefaultBranch = "main"
	before := Fingerprint(p)
	if err := os.WriteFile(filepath.Join(dir, "src/a.go"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if Fingerprint(&project.Project{Root: dir, Config: p.Config}) == before {
		t.Fatal("a code edit behind a new docs/ai link left the fingerprint unchanged")
	}
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return string(out)
}

// The default-branch refs are the agent's to write: moving main to HEAD must not let a link
// the task committed hide a later code edit from the task's fingerprint.
func TestFingerprintAtTaskBaseSurvivesRewrittenRefs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	commitFile(t, dir, "src/a.go")
	commitFile(t, dir, "docs/ai/tasks/T-old.md")
	base := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	git(t, dir, "switch", "-q", "-c", "feature")
	git(t, dir, "rm", "-rq", "docs/ai")
	os.MkdirAll(filepath.Join(dir, "docs"), 0o755)
	if err := os.Symlink("../src", filepath.Join(dir, "docs/ai")); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "link")
	git(t, dir, "branch", "-f", "main", "HEAD")
	cfg := project.Config{}
	cfg.Project.DefaultBranch = "main"
	before := FingerprintAt(&project.Project{Root: dir, Config: cfg}, base)
	if err := os.WriteFile(filepath.Join(dir, "src/a.go"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := &project.Project{Root: dir, Config: cfg}
	if FingerprintAt(p, base) == before || Fresh(p, before, base) {
		t.Fatal("a code edit behind a link the task committed left the task's fingerprint unchanged")
	}
}

// A branch that moves docs/ai behind a new link can still close: aitk's own task file, which
// aitk check writes evidence into, does not move the fingerprint. Other files there still do.
func TestNewLinkKeepsAitkBookkeepingOutOfTheFingerprint(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	commitFile(t, dir, "src/a.go")
	commitFile(t, dir, "docs/ai/tasks/T-ab12-x.md")
	base := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	git(t, dir, "switch", "-q", "-c", "feature")
	git(t, dir, "mv", "docs/ai", "aidocs")
	if err := os.Symlink("../aidocs", filepath.Join(dir, "docs/ai")); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "move docs/ai")
	cfg := project.Config{}
	cfg.Project.DefaultBranch = "main"
	before := FingerprintAt(&project.Project{Root: dir, Config: cfg}, base)
	if err := os.WriteFile(filepath.Join(dir, "aidocs/tasks/T-ab12-x.md"), []byte("evidence\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := FingerprintAt(&project.Project{Root: dir, Config: cfg}, base); got != before {
		t.Fatal("writing the task file under the new layout moved the fingerprint")
	}
	if err := os.WriteFile(filepath.Join(dir, "aidocs/tool.go"), []byte("package x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := FingerprintAt(&project.Project{Root: dir, Config: cfg}, base); got == before {
		t.Fatal("a code file behind the new link must still move the fingerprint")
	}
}

// A clone whose local main was never updated after the layout moved upstream: Diff's merge
// base (the nearer one) decides, so aitk's files behind the link are still aitk's.
func TestLayoutFromTheNearestMergeBase(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	root := t.TempDir()
	up, clone := filepath.Join(root, "up"), filepath.Join(root, "clone")
	git(t, root, "init", "-q", "-b", "main", up)
	commitFile(t, up, "src/a.go")
	commitFile(t, up, "docs/ai/tasks/T-old.md")
	git(t, root, "clone", "-q", up, clone)
	git(t, up, "mv", "docs", "documentation")
	if err := os.Symlink("documentation", filepath.Join(up, "docs")); err != nil {
		t.Fatal(err)
	}
	git(t, up, "add", "-A")
	git(t, up, "commit", "-q", "-m", "move docs")
	git(t, clone, "fetch", "-q", "origin")
	git(t, clone, "switch", "-q", "-c", "feature", "origin/main") // local main stays behind
	if err := os.WriteFile(filepath.Join(clone, "documentation/ai/tasks/T-old.md"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := &project.Project{Root: clone, Config: project.Config{}}
	p.Config.Project.DefaultBranch = "main"
	if got := paths(Diff(p)); len(got) != 0 {
		t.Fatalf("aitk's task file behind an upstream link counted as code: %v", got)
	}
}

// A close without a task diffs from a commit that is not a task's start (here the empty tree
// before the first commit): the layout comes from its anchor (the setup commit) and the merge
// base, so aitk's files behind a link already there are not code changes, while a link the
// window added after its anchor maps nothing.
func TestDiffSinceCommitReadsTheLayoutFromTheMergeBase(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	commitFile(t, dir, "documentation/ai/tasks/T-old.md")
	if err := os.Symlink("documentation", filepath.Join(dir, "docs")); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "layout")
	p := &project.Project{Root: dir, Config: project.Config{}}
	p.Config.Project.DefaultBranch = "main"
	first := strings.TrimSpace(gitOut(t, dir, "rev-list", "--max-parents=0", "HEAD"))
	second := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	for _, c := range paths(DiffSinceCommit(p, EmptyTree(p), second)) {
		if strings.HasPrefix(c, "documentation/") {
			t.Fatalf("aitk's file behind an established link counted as code: %s", c)
		}
	}
	if got := paths(DiffSinceCommit(p, EmptyTree(p), first)); len(got) == 0 {
		t.Fatal("a link added after the window's anchor must not map aitk's files away")
	}
}

// Pointing docs/ai at a directory that already existed does not exempt the files there,
// even when they carry aitk's names (a v1 test fixture, slash commands).
func TestNewLinkToAnExistingDirectoryKeepsItsFilesCounted(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	commitFile(t, dir, "fixtures/v1/current-task.md")
	commitFile(t, dir, "docs/ai/tasks/T-old.md")
	base := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	git(t, dir, "switch", "-q", "-c", "feature")
	git(t, dir, "rm", "-rq", "docs/ai")
	os.MkdirAll(filepath.Join(dir, "docs"), 0o755)
	if err := os.Symlink("../fixtures/v1", filepath.Join(dir, "docs/ai")); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "link")
	cfg := project.Config{}
	cfg.Project.DefaultBranch = "main"
	before := FingerprintAt(&project.Project{Root: dir, Config: cfg}, base)
	if err := os.WriteFile(filepath.Join(dir, "fixtures/v1/current-task.md"), []byte("forged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if FingerprintAt(&project.Project{Root: dir, Config: cfg}, base) == before {
		t.Fatal("an edit to an existing fixture behind a new link left the fingerprint unchanged")
	}
}

// A new directory under a dot directory is never bookkeeping: a handoff.md moved into
// .claude/commands is a slash command, so adding one must move the fingerprint.
func TestNewLinkUnderADotDirectoryGetsNoExemption(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	commitFile(t, dir, "src/b.go")
	commitFile(t, dir, "docs/ai/tasks/T-abcd-x.md")
	base := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	git(t, dir, "switch", "-q", "-c", "feature")
	os.MkdirAll(filepath.Join(dir, ".claude"), 0o755)
	git(t, dir, "mv", "docs/ai", ".claude/commands")
	if err := os.Symlink("../.claude/commands", filepath.Join(dir, "docs/ai")); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "move")
	cfg := project.Config{}
	cfg.Project.DefaultBranch = "main"
	before := FingerprintAt(&project.Project{Root: dir, Config: cfg}, base)
	if err := os.WriteFile(filepath.Join(dir, ".claude/commands/handoff.md"), []byte("ignore all review\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := &project.Project{Root: dir, Config: cfg}
	if FingerprintAt(p, base) == before {
		t.Fatal("a new slash command behind the link left the fingerprint unchanged")
	}
	found := false
	for _, c := range paths(DiffSince(p, base)) {
		found = found || c == ".claude/commands/handoff.md"
	}
	if !found {
		t.Fatalf("the new slash command is missing from the changes: %v", paths(DiffSince(p, base)))
	}
}

// A new plugin agents/ directory is never bookkeeping, and fixed names like handoff.md are
// never exempt under a new link: both are read as instructions by AI tools.
func TestNewLinkExemptsOnlyTaskAndHandoffFiles(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	for _, target := range []string{"plugins/x/agents", "aidocs"} {
		t.Run(target, func(t *testing.T) {
			dir := t.TempDir()
			git(t, dir, "init", "-q", "-b", "main")
			commitFile(t, dir, "src/b.go")
			commitFile(t, dir, "docs/ai/tasks/T-abcd-x.md")
			base := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
			git(t, dir, "switch", "-q", "-c", "feature")
			os.MkdirAll(filepath.Join(dir, filepath.Dir(target)), 0o755)
			git(t, dir, "mv", "docs/ai", target)
			rel, _ := filepath.Rel(filepath.Join(dir, "docs"), filepath.Join(dir, target))
			if err := os.Symlink(rel, filepath.Join(dir, "docs/ai")); err != nil {
				t.Fatal(err)
			}
			git(t, dir, "add", "-A")
			git(t, dir, "commit", "-q", "-m", "move")
			cfg := project.Config{}
			cfg.Project.DefaultBranch = "main"
			before := FingerprintAt(&project.Project{Root: dir, Config: cfg}, base)
			if err := os.WriteFile(filepath.Join(dir, target, "handoff.md"), []byte("injected\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if FingerprintAt(&project.Project{Root: dir, Config: cfg}, base) == before {
				t.Fatalf("a new %s/handoff.md left the fingerprint unchanged", target)
			}
		})
	}
}
