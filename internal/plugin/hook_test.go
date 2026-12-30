package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func runHook(t *testing.T, project, path string) string { return runShell(t, Hook, project, path) }

func runShell(t *testing.T, hook, project, path string) string {
	t.Helper()
	cmd := exec.Command("/bin/sh", "-c", hook)
	cmd.Env = []string{"PATH=" + path, "CLAUDE_PROJECT_DIR=" + project}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the hook must never fail a session: %v %s", err, out)
	}
	return string(out)
}

func TestHookWithoutAndWithTheBinary(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell")
	}
	sh, _ := exec.LookPath("sh")
	bin := t.TempDir()
	os.Symlink(sh, filepath.Join(bin, "sh"))
	plain, proj := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(proj, "aitk.toml"), nil, 0o644)
	if out := runHook(t, plain, bin); out != "" {
		t.Fatalf("no aitk, not an aitk repo: silent: %q", out)
	}
	if out := runHook(t, proj, bin); !strings.Contains(out, "not on PATH") {
		t.Fatalf("no aitk in an aitk repo: install hint: %q", out)
	}
	fake := "#!/bin/sh\necho \"called $AITK_PLUGIN $*\"\n"
	os.WriteFile(filepath.Join(bin, "aitk"), []byte(fake), 0o755)
	if out := runHook(t, proj, bin); strings.TrimSpace(out) != "called 1 -C "+proj+" brief" {
		t.Fatalf("with aitk: run the brief in the project, marked as the plugin: %q", out)
	}
	// Review: an older binary knows no plugin mode, so the shell alone keeps it out of
	// repositories without aitk.toml.
	if out := runHook(t, plain, bin); out != "" {
		t.Fatalf("aitk on PATH, not an aitk repo: never run it: %q", out)
	}
}

// Review: the hook looks for aitk.toml at the git root, so a session opened in a subfolder
// still gets the brief, and a nested folder with no git root of its own is judged by itself.
func TestHookUsesTheGitRoot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell")
	}
	sh, _ := exec.LookPath("sh")
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git")
	}
	bin := t.TempDir()
	os.Symlink(sh, filepath.Join(bin, "sh"))
	os.Symlink(git, filepath.Join(bin, "git"))
	os.WriteFile(filepath.Join(bin, "aitk"), []byte("#!/bin/sh\necho \"called $*\"\n"), 0o755)
	repo := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", repo).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	os.WriteFile(filepath.Join(repo, "aitk.toml"), nil, 0o644)
	sub := filepath.Join(repo, "web", "src")
	os.MkdirAll(sub, 0o755)
	if out := runHook(t, sub, bin); strings.TrimSpace(out) != "called -C "+sub+" brief" {
		t.Fatalf("a subfolder of an aitk repo gets the brief: %q", out)
	}
	other := t.TempDir()
	exec.Command("git", "init", "-q", other).Run()
	os.MkdirAll(filepath.Join(other, "x"), 0o755)
	os.WriteFile(filepath.Join(other, "x", "aitk.toml"), nil, 0o644)
	if out := runHook(t, filepath.Join(other, "x"), bin); out != "" {
		t.Fatalf("aitk.toml below the git root is not an aitk repo: %q", out)
	}
}

// Review: count a project hook as sync does: any command that starts with "aitk brief".
func TestProjectRunsBriefMatchesSync(t *testing.T) {
	for cmd, want := range map[string]bool{"aitk brief": true, "aitk brief --budget 2000": true, "aitk brief;true": true, "aitk briefly": true, "aitk status": false, "echo aitk brief": false} {
		root := t.TempDir()
		os.MkdirAll(filepath.Join(root, ".claude"), 0o755)
		os.WriteFile(filepath.Join(root, ".claude", "settings.json"), []byte(`{"hooks":{"SessionStart":[{"hooks":[{"type":"command","command":"`+cmd+`"}]}]}}`), 0o644)
		if got := ProjectRunsBrief(root); got != want {
			t.Errorf("%q: %v, want %v", cmd, got, want)
		}
	}
}

// Review: a settings file saved with a BOM (some Windows editors) reads as sync reads it.
func TestSettingsWithABOM(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ".claude"), 0o755)
	os.WriteFile(filepath.Join(root, ".claude", "settings.json"), []byte("\xef\xbb\xbf"+`{"enabledPlugins":{"aitk@innaka-tech":true},"hooks":{"SessionStart":[{"hooks":[{"command":"aitk brief"}]}]}}`), 0o644)
	if !ProjectRunsBrief(root) || !EnabledForProject(root) {
		t.Fatal("a BOM must not hide the hook or the plugin setting")
	}
}

// Exit 2 would block the user's prompt, and an older aitk exits 2 on a command it does not know.
func TestTalkHookNeverBlocksAPrompt(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell")
	}
	bin, plain, proj := t.TempDir(), t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(proj, "aitk.toml"), nil, 0o644)
	if out := runShell(t, TalkHook, proj, bin); out != "" {
		t.Fatalf("no aitk: silent (the session hook gave the hint): %q", out)
	}
	fake := filepath.Join(bin, "aitk")
	os.WriteFile(fake, []byte("#!/bin/sh\necho 'error[E_USAGE]' >&2\nexit 2\n"), 0o755)
	if out := runShell(t, TalkHook, proj, bin); out != "" {
		t.Fatalf("an older aitk: silent: %q", out)
	}
	os.WriteFile(fake, []byte("#!/bin/sh\necho \"called $AITK_PLUGIN $*\"\n"), 0o755)
	if out := runShell(t, TalkHook, proj, bin); strings.TrimSpace(out) != "called 1 -C "+proj+" talk --hook" {
		t.Fatalf("with aitk: %q", out)
	}
	if out := runShell(t, TalkHook, plain, bin); out != "" {
		t.Fatalf("not an aitk repo: never run it: %q", out)
	}
}
