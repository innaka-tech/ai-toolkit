package plugin

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")) // a BOM, as jsonedit (sync) accepts it
	return err == nil && json.Unmarshal(b, v) == nil
}

// setting reads enabledPlugins[ID] from a settings file: its value and whether it is set.
func setting(path string) (on, set bool) {
	var s struct {
		EnabledPlugins map[string]any `json:"enabledPlugins"`
	}
	if !readJSON(path, &s) {
		return false, false
	}
	on, set = s.EnabledPlugins[ID].(bool)
	return on, set
}

func enabledIn(path string) bool {
	on, _ := setting(path)
	return on
}

// EnabledForProject reports whether the project's committed settings enable the plugin, so
// every teammate gets aitk from it and the project needs no Claude Code files of its own.
func EnabledForProject(root string) bool {
	return enabledIn(filepath.Join(root, ".claude", "settings.json"))
}

// ProjectDecides reports whether the project's committed settings set the plugin either way:
// the team's choice, which advice to change it must not override.
func ProjectDecides(root string) bool {
	_, set := setting(filepath.Join(root, ".claude", "settings.json"))
	return set
}

// EnabledForUser reports whether the user's own settings enable the plugin.
func EnabledForUser(home string) bool { return enabledIn(userSettings(home)) }

// EnabledHere reports whether the plugin is on for this user in this project, as Claude Code
// resolves it: the local settings, then the project's, then the user's; the first that sets it wins, false included.
func EnabledHere(root, home string) bool {
	for _, f := range []string{filepath.Join(root, ".claude", "settings.local.json"), filepath.Join(root, ".claude", "settings.json"), userSettings(home)} {
		if on, set := setting(f); set {
			return on
		}
	}
	return false
}

// ProjectRunsBrief reports whether the project's own Claude Code settings already run
// `aitk brief` at session start (written by aitk adapters sync), so the plugin's hook yields.
// It counts a hook as sync does: a SessionStart command that starts with "aitk brief".
func ProjectRunsBrief(root string) bool { return projectRuns(root, "SessionStart", "aitk brief") }

// ProjectRunsTalk is ProjectRunsBrief for the per-prompt reminder, `aitk talk`.
func ProjectRunsTalk(root string) bool { return projectRuns(root, "UserPromptSubmit", "aitk talk") }

func projectRuns(root, event, command string) bool {
	for _, f := range []string{"settings.json", "settings.local.json"} {
		var s struct {
			Hooks map[string]json.RawMessage `json:"hooks"`
		}
		if !readJSON(filepath.Join(root, ".claude", f), &s) {
			continue
		}
		var groups []struct {
			Hooks []struct {
				Command string `json:"command"`
			} `json:"hooks"`
		}
		json.Unmarshal(s.Hooks[event], &groups)
		for _, g := range groups {
			for _, h := range g.Hooks {
				if strings.HasPrefix(h.Command, command) {
					return true
				}
			}
		}
	}
	return false
}

func declinedIn(path string) bool {
	var s struct {
		Disabled []string `json:"disabledMcpjsonServers"`
	}
	return readJSON(path, &s) && slices.Contains(s.Disabled, "aitk")
}

// HasOwnMCP reports whether Claude Code already starts an aitk server for this project without
// the plugin: the project's .mcp.json (in roots[0], the checkout), or the user's config at user
// scope or at local scope under any of roots (a worktree's entries sit under the main checkout).
func HasOwnMCP(home string, roots ...string) bool {
	var proj struct {
		MCPServers map[string]any `json:"mcpServers"`
	}
	var user struct {
		MCPServers map[string]any `json:"mcpServers"`
		Projects   map[string]struct {
			MCPServers map[string]any `json:"mcpServers"`
			Disabled   []string       `json:"disabledMcpjsonServers"`
			Off        []string       `json:"disabledMcpServers"` // switched off in /mcp
		} `json:"projects"`
	}
	haveUser := readJSON(userConfig(home), &user)
	for _, r := range roots { // a server switched off in /mcp for this project never starts
		if slices.Contains(user.Projects[filepath.ToSlash(r)].Off, "aitk") || slices.Contains(user.Projects[r].Off, "aitk") {
			return false
		}
	}
	if len(roots) > 0 && readJSON(filepath.Join(roots[0], ".mcp.json"), &proj) && proj.MCPServers["aitk"] != nil {
		// A .mcp.json server the user declined never starts. disabledMcpjsonServers is merged
		// from every settings file, and older versions kept it under the project in ~/.claude.json.
		declined := declinedIn(filepath.Join(roots[0], ".claude", "settings.local.json")) ||
			declinedIn(filepath.Join(roots[0], ".claude", "settings.json")) || declinedIn(userSettings(home))
		for _, r := range roots { // a worktree's choices sit under the main checkout, like its servers
			declined = declined || slices.Contains(user.Projects[filepath.ToSlash(r)].Disabled, "aitk") || slices.Contains(user.Projects[r].Disabled, "aitk")
		}
		if !declined {
			return true
		}
	}
	if !haveUser {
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
