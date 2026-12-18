package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The plugin's session hook runs in every project: silent outside aitk projects and where the
// project's own hook already runs the brief.
func TestBriefPluginModeIsQuietWhereItDoesNotApply(t *testing.T) {
	plain := repo(t)
	if r := aitk(t, plain, "brief", "--plugin"); r.code != 0 || r.env["data"] != nil {
		t.Fatalf("outside an aitk project: exit 0, nothing: %d %q %q", r.code, r.stdout, r.stderr)
	}
	if r := aitk(t, plain, "brief"); r.code == 0 {
		t.Fatal("without --plugin a non-project still fails")
	}
	dir := repo(t)
	mustOK(t, aitk(t, dir, "init", "--no-adapters"))
	if r := aitk(t, dir, "brief", "--plugin"); r.code != 0 || r.env["data"] == nil {
		t.Fatalf("an aitk project without its own hook gets the brief: %d %q", r.code, r.stdout)
	}
	write(t, dir, ".claude/settings.json", `{"hooks":{"SessionStart":[{"hooks":[{"type":"command","command":"aitk brief"}]}]}}`)
	if r := aitk(t, dir, "brief", "--plugin"); r.code != 0 || r.env["data"] != nil {
		t.Fatalf("the project's own hook runs the brief; the plugin yields: %q", r.stdout)
	}
}

func TestPluginMCPYields(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	if !pluginMCPYields(repo(t)) {
		t.Fatal("outside an aitk project the plugin's server offers nothing")
	}
	dir := repo(t)
	mustOK(t, aitk(t, dir, "init", "--no-adapters"))
	root, _ := filepath.EvalSymlinks(dir)
	if pluginMCPYields(root) {
		t.Fatal("an aitk project with no aitk server of its own gets the plugin's")
	}
	write(t, home, ".claude.json", `{"projects":{"`+filepath.ToSlash(root)+`":{"mcpServers":{"aitk":{}}}}}`)
	if strings.Contains(root, `\`) { // JSON keys on Windows keep backslashes escaped
		write(t, home, ".claude.json", `{"projects":{"`+strings.ReplaceAll(root, `\`, `\\`)+`":{"mcpServers":{"aitk":{}}}}}`)
	}
	if !pluginMCPYields(root) {
		t.Fatal("local-scope registration: yield")
	}
	write(t, home, ".claude.json", `{"mcpServers":{"aitk":{}}}`)
	if !pluginMCPYields(root) {
		t.Fatal("user-scope registration: yield")
	}
	os.Remove(filepath.Join(home, ".claude.json"))
	write(t, root, ".mcp.json", `{"mcpServers":{"aitk":{"command":"aitk","args":["mcp"]}}}`)
	if !pluginMCPYields(root) {
		t.Fatal("project .mcp.json: yield")
	}
}
