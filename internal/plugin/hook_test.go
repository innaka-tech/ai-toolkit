package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func runHook(t *testing.T, project, path string) string {
	t.Helper()
	cmd := exec.Command("/bin/sh", "-c", Hook)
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
