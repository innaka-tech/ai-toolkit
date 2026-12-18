package plugin

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
)

// Claude Code's user files: CLAUDE_CONFIG_DIR moves both.
func userSettings(home string) string {
	if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
		return filepath.Join(dir, "settings.json")
	}
	return filepath.Join(home, ".claude", "settings.json")
}

func userConfig(home string) string {
	if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
		return filepath.Join(dir, ".claude.json")
	}
	return filepath.Join(home, ".claude.json")
}

func readJSON(path string, v any) bool {
	b, err := os.ReadFile(path)
	return err == nil && json.Unmarshal(b, v) == nil
}

func enabledIn(path string) bool {
	var s struct {
		EnabledPlugins map[string]any `json:"enabledPlugins"`
	}
	if !readJSON(path, &s) {
		return false
	}
	on, _ := s.EnabledPlugins[ID].(bool)
	return on
}

// EnabledForProject reports whether the project's committed settings enable the plugin, so
// every teammate gets aitk from it and the project needs no Claude Code files of its own.
func EnabledForProject(root string) bool {
	return enabledIn(filepath.Join(root, ".claude", "settings.json"))
}

// EnabledForUser reports whether the user's own settings enable the plugin.
func EnabledForUser(home string) bool { return enabledIn(userSettings(home)) }

// briefHook matches a hook command that is aitk brief, with or without flags (as
// adapters.ensureSessionHook counts it).
var briefHook = regexp.MustCompile(`"aitk brief( [^"]*)?"`)

// ProjectRunsBrief reports whether the project's own Claude Code settings already run
// `aitk brief` at session start (written by aitk adapters sync), so the plugin's hook yields.
func ProjectRunsBrief(root string) bool {
	for _, f := range []string{"settings.json", "settings.local.json"} {
		if b, err := os.ReadFile(filepath.Join(root, ".claude", f)); err == nil && briefHook.Match(b) {
			return true
		}
	}
	return false
}

// HasOwnMCP reports whether Claude Code already starts an aitk server for this project without
// the plugin: the project's .mcp.json (in roots[0], the checkout), or the user's config at user
// scope or at local scope under any of roots (a worktree's entries sit under the main checkout).
func HasOwnMCP(home string, roots ...string) bool {
	var proj struct {
		MCPServers map[string]any `json:"mcpServers"`
	}
	if len(roots) > 0 && readJSON(filepath.Join(roots[0], ".mcp.json"), &proj) && proj.MCPServers["aitk"] != nil {
		return true
	}
	var user struct {
		MCPServers map[string]any `json:"mcpServers"`
		Projects   map[string]struct {
			MCPServers map[string]any `json:"mcpServers"`
		} `json:"projects"`
	}
	if !readJSON(userConfig(home), &user) {
		return false
	}
	if user.MCPServers["aitk"] != nil {
		return true
	}
	for _, r := range roots {
		if user.Projects[filepath.ToSlash(r)].MCPServers["aitk"] != nil || user.Projects[r].MCPServers["aitk"] != nil {
			return true
		}
	}
	return false
}
