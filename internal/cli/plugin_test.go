package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pluginBrief(t *testing.T, dir string) res {
	t.Helper()
	t.Setenv("AITK_PLUGIN", "1")
	defer os.Unsetenv("AITK_PLUGIN")
	return aitk(t, dir, "brief")
}

// The plugin's session hook runs in every project: silent outside aitk projects and where the
// project's own hook already runs the brief.
func TestBriefPluginModeIsQuietWhereItDoesNotApply(t *testing.T) {
	plain := repo(t)
	if r := pluginBrief(t, plain); r.code != 0 || r.env["data"] != nil {
		t.Fatalf("outside an aitk project: exit 0, nothing: %d %q %q", r.code, r.stdout, r.stderr)
	}
	if r := aitk(t, plain, "brief"); r.code == 0 {
		t.Fatal("outside the plugin a non-project still fails")
	}
	dir := repo(t)
	mustOK(t, aitk(t, dir, "init", "--no-adapters"))
	if r := pluginBrief(t, dir); r.code != 0 || r.env["data"] == nil {
		t.Fatalf("an aitk project without its own hook gets the brief: %d %q", r.code, r.stdout)
	}
	write(t, dir, ".claude/settings.json", `{"hooks":{"SessionStart":[{"hooks":[{"type":"command","command":"aitk brief --budget 2000"}]}]}}`)
	if r := pluginBrief(t, dir); r.code != 0 || r.env["data"] != nil {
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
	v1 := repo(t)
	write(t, v1, ".ai-toolkit/project.env", "PROJECT=x\n")
	if !pluginMCPYields(v1) {
		t.Fatal("review: a v1 repo has no aitk.toml either; the hook is silent there, so is the server")
	}
	if r := pluginBrief(t, v1); r.code != 0 || r.env["data"] != nil {
		t.Fatalf("v1 repo: plugin brief silent: %d %q", r.code, r.stdout)
	}
	dir := repo(t)
	mustOK(t, aitk(t, dir, "init", "--no-adapters"))
	root, _ := filepath.EvalSymlinks(dir)
	if pluginMCPYields(root) {
		t.Fatal("an aitk project with no aitk server of its own gets the plugin's")
	}
	write(t, home, ".claude.json", `{"projects":{"`+filepath.ToSlash(root)+`":{"mcpServers":{"aitk":{}}}}}`)
	if !pluginMCPYields(root) {
		t.Fatal("local-scope registration: yield")
	}
	write(t, home, ".claude.json", `{"mcpServers":{"aitk":{}}}`)
	if !pluginMCPYields(root) {
		t.Fatal("user-scope registration: yield")
	}
	write(t, home, ".claude.json", `{"mcpServers":{"aitk":{}},"projects":{"`+filepath.ToSlash(root)+`":{"disabledMcpServers":["aitk"]}}}`)
	if pluginMCPYields(root) {
		t.Fatal("review: switched off in /mcp for this project: the plugin serves")
	}
	os.Remove(filepath.Join(home, ".claude.json"))
	write(t, root, ".mcp.json", `{"mcpServers":{"aitk":{"command":"aitk","args":["mcp"]}}}`)
	if !pluginMCPYields(root) {
		t.Fatal("project .mcp.json: yield")
	}
	// Review: a .mcp.json server the user declined never starts; the plugin's must serve.
	write(t, root, ".claude/settings.local.json", `{"disabledMcpjsonServers":["aitk"]}`)
	if pluginMCPYields(root) {
		t.Fatal("declined in settings.local.json: the plugin serves")
	}
	os.Remove(filepath.Join(root, ".claude/settings.local.json"))
	write(t, home, ".claude.json", `{"projects":{"`+filepath.ToSlash(root)+`":{"disabledMcpjsonServers":["aitk"]}}}`)
	if pluginMCPYields(root) {
		t.Fatal("declined in ~/.claude.json: the plugin serves")
	}
	os.Remove(filepath.Join(home, ".claude.json"))
	write(t, home, ".claude/settings.json", `{"disabledMcpjsonServers":["aitk"]}`)
	if pluginMCPYields(root) {
		t.Fatal("review: declined in the user's settings: the plugin serves")
	}
	os.Remove(filepath.Join(home, ".claude/settings.json"))
	write(t, root, ".claude/settings.json", `{"disabledMcpjsonServers":["aitk"]}`)
	if pluginMCPYields(root) {
		t.Fatal("review: declined in the project's settings: the plugin serves")
	}
	os.Remove(filepath.Join(root, ".claude/settings.json"))
}

// Review: in a worktree, Claude keys local-scope servers by the main checkout.
func TestPluginMCPYieldsInAWorktree(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	dir := repo(t)
	mustOK(t, aitk(t, dir, "init", "--no-adapters"))
	run(t, dir, "git", "add", ".")
	run(t, dir, "git", "commit", "-qm", "aitk")
	wt := filepath.Join(t.TempDir(), "wt")
	run(t, dir, "git", "worktree", "add", "-q", wt)
	main, _ := filepath.EvalSymlinks(dir)
	wtReal, _ := filepath.EvalSymlinks(wt)
	if pluginMCPYields(wtReal) {
		t.Fatal("nothing registered yet")
	}
	write(t, home, ".claude.json", `{"projects":{"`+filepath.ToSlash(main)+`":{"mcpServers":{"aitk":{}}}}}`)
	if !pluginMCPYields(wtReal) {
		t.Fatal("a local-scope registration of the main checkout covers its worktrees")
	}
	// Review: a decline stored under the main checkout covers the worktree too.
	write(t, wtReal, ".mcp.json", `{"mcpServers":{"aitk":{"command":"aitk","args":["mcp"]}}}`)
	write(t, home, ".claude.json", `{"projects":{"`+filepath.ToSlash(main)+`":{"disabledMcpjsonServers":["aitk"]}}}`)
	if pluginMCPYields(wtReal) {
		t.Fatal("declined under the main checkout: the plugin serves in the worktree")
	}
}

// Review: the plugin's server clears AITK_PLUGIN, so its brief tool is never the quiet one.
func TestPluginServerClearsTheMarker(t *testing.T) {
	dir := repo(t)
	mustOK(t, aitk(t, dir, "init", "--no-adapters"))
	t.Setenv("AITK_PLUGIN", "1")
	mcpServerFor(dir, nil)
	if os.Getenv("AITK_PLUGIN") != "" {
		t.Fatal("AITK_PLUGIN must be cleared before the tools run")
	}
}

// Review: sync's notes (a team command shadowing a built-in) were computed but never shown.
func TestSyncShowsNotes(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	dir := repo(t)
	mustOK(t, aitk(t, dir, "init", "--no-adapters"))
	write(t, dir, ".claude/settings.json", `{"enabledPlugins":{"aitk@innaka-tech":true}}`)
	write(t, dir, "docs/ai/commands/aitk-next.md", "---\ndescription: Our next\n---\nDo it.\n")
	r := aitk(t, dir, "adapters", "sync", "--tool", "claude-code")
	mustOK(t, r)
	data, _ := r.env["data"].(map[string]any)
	notes, _ := data["notes"].([]any)
	if len(notes) != 1 || !strings.Contains(notes[0].(string), "/aitk:next") {
		t.Fatalf("one note about the shadowed built-in: %v", data)
	}
}
