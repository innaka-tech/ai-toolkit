package plugin

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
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

// ProjectRunsBrief reports whether the project's own Claude Code settings already run
// `aitk brief` at session start (written by aitk adapters sync), so the plugin's hook yields.
func ProjectRunsBrief(root string) bool {
	for _, f := range []string{"settings.json", "settings.local.json"} {
		if b, err := os.ReadFile(filepath.Join(root, ".claude", f)); err == nil && bytes.Contains(b, []byte(`"aitk brief"`)) {
			return true
		}
	}
	return false
}

// HasOwnMCP reports whether Claude Code already starts an aitk server for this project without
// the plugin: the project's .mcp.json, or the user's config at user or local scope.
func HasOwnMCP(root, home string) bool {
	var proj struct {
		MCPServers map[string]any `json:"mcpServers"`
	}
	if readJSON(filepath.Join(root, ".mcp.json"), &proj) && proj.MCPServers["aitk"] != nil {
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
	return user.MCPServers["aitk"] != nil || user.Projects[root].MCPServers["aitk"] != nil
}
