// Package plugin builds aitk's Claude Code plugin and the marketplace that lists it, from the
// same embedded commands and skill that `aitk setup` installs, so there is one source.
// `go run ./internal/plugin/gen` writes the files; a test fails when the committed ones are stale.
package plugin

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/innaka-tech/ai-toolkit/v2/internal/slash"
	"github.com/innaka-tech/ai-toolkit/v2/skills"
)

const (
	// Name of the plugin: its commands run as /aitk:<name>.
	Name = "aitk"
	// Marketplace is the name of the marketplace this repository serves.
	Marketplace = "innaka-tech"
	// ID is how settings name the plugin (enabledPlugins).
	ID = Name + "@" + Marketplace
	// Dir is the plugin's directory in this repository.
	Dir = "plugins/aitk"

	repo = "https://github.com/innaka-tech/ai-toolkit"
)

// Env marks a run started by the plugin (AITK_PLUGIN=1): brief and mcp then yield where aitk
// does not apply or already runs. An environment variable, not a flag, so an older aitk binary
// ignores it instead of failing every session with an unknown flag.
const Env = "AITK_PLUGIN"

// Hook runs aitk brief at session start, only in a repository with aitk.toml at its git root
// (the shell decides, so an older binary never runs outside aitk projects). The plugin cannot
// install aitk itself, so a missing binary only gets a hint.
const Hook = `d="${CLAUDE_PROJECT_DIR:-.}"; r=$(git -C "$d" rev-parse --show-toplevel 2>/dev/null || echo "$d"); ` +
	`if [ -f "$r/aitk.toml" ]; then if command -v aitk >/dev/null 2>&1; then ` + Env + `=1 aitk -C "$d" brief; ` +
	`else echo "This repository uses aitk, but aitk is not on PATH. Install it: ` + repo + `#instalasi"; fi; fi`

// TalkHook repeats the active talk mode with every prompt. It ends with exit 0: exit 2, which an
// older aitk gives for a command it does not know, would block the user's prompt.
const TalkHook = `d="${CLAUDE_PROJECT_DIR:-.}"; r=$(git -C "$d" rev-parse --show-toplevel 2>/dev/null || echo "$d"); ` +
	`if [ -f "$r/aitk.toml" ] && command -v aitk >/dev/null 2>&1; then ` + Env + `=1 aitk -C "$d" talk --hook 2>/dev/null; fi; exit 0`

// Active reports whether this process was started by the plugin.
func Active() bool { return os.Getenv(Env) == "1" }

// CommandName is a built-in command's name inside the plugin: the plugin already namespaces it,
// so /aitk-lean becomes /aitk:lean.
func CommandName(builtin string) string { return strings.TrimPrefix(builtin, "aitk-") }

var mention = regexp.MustCompile("(^|[\\s`(\"'])/aitk-([a-z0-9-]+)")

// pluginTools names the tools as Claude Code prefixes a plugin's server (mcp__plugin_<plugin>_<server>__),
// keeping the plain prefix for an aitk server set up without the plugin and not declined (the plugin's server then yields).
func pluginTools(s string) string {
	return strings.ReplaceAll(s, "the `mcp__aitk__*` tools", "the `mcp__plugin_aitk_aitk__*` tools, or `mcp__aitk__*` when a server set up without the plugin serves them; use whichever the session lists")
}

// rewrite turns mentions of built-in commands (/aitk-fix) into the plugin's names (/aitk:fix).
func rewrite(s string, builtin map[string]bool) string {
	return mention.ReplaceAllStringFunc(s, func(m string) string {
		sub := mention.FindStringSubmatch(m)
		if !builtin["aitk-"+sub[2]] {
			return m
		}
		return sub[1] + "/" + Name + ":" + CommandName("aitk-"+sub[2])
	})
}

func jsonFile(v any) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false) // the hook command has > and &
	enc.SetIndent("", "  ")
	enc.Encode(v)
	return b.Bytes()
}

// Files returns every file of the marketplace and plugin, by path from the repository root.
func Files() map[string][]byte {
	cmds := slash.Builtins()
	builtin := map[string]bool{}
	for _, c := range cmds {
		builtin[c.Name] = true
	}
	desc := "Keeps an AI-assisted project's tasks, handoffs, and knowledge in git and refuses \"done\" until a machine verified it. Needs the aitk binary on PATH."
	out := map[string][]byte{
		".claude-plugin/marketplace.json": jsonFile(map[string]any{
			"name":        Marketplace,
			"description": "aitk: the continuity and quality layer for AI coding agents",
			"owner":       map[string]any{"name": "innaka-tech"},
			"plugins":     []any{map[string]any{"name": Name, "source": "./" + Dir, "description": desc}},
		}),
		Dir + "/.claude-plugin/plugin.json": jsonFile(map[string]any{
			"name": Name, "description": desc, "author": map[string]any{"name": "innaka-tech"},
			"homepage": repo, "repository": repo, "license": "Apache-2.0",
			"keywords": []string{"workflow", "tasks", "quality", "sdlc", "mcp"},
		}),
		Dir + "/hooks/hooks.json": jsonFile(map[string]any{"hooks": map[string]any{
			"SessionStart": []any{map[string]any{"matcher": "startup|resume|compact",
				"hooks": []any{map[string]any{"type": "command", "command": Hook}}}},
			"UserPromptSubmit": []any{map[string]any{
				"hooks": []any{map[string]any{"type": "command", "command": TalkHook}}}},
		}}),
		Dir + "/.mcp.json": jsonFile(map[string]any{"mcpServers": map[string]any{
			"aitk": map[string]any{"command": "aitk", "args": []string{"mcp"}, "env": map[string]string{Env: "1"}},
		}}),
		Dir + "/skills/aitk/SKILL.md": []byte(pluginTools(rewrite(string(skills.AitkSkill), builtin))),
	}
	sort.Slice(cmds, func(i, j int) bool { return cmds[i].Name < cmds[j].Name })
	for _, c := range cmds {
		c.Body = rewrite(c.Body, builtin)
		c.Description = rewrite(c.Description, builtin)
		note := "Generated from commands/" + c.Name + ".md by `go run ./internal/plugin/gen`; do not edit"
		out[Dir+"/commands/"+CommandName(c.Name)+".md"] = slash.Markdown(c, note)
	}
	return out
}

// Write puts the files under root and removes generated files that are no longer produced (a
// renamed or deleted command).
func Write(root string) error {
	files := Files()
	for rel, b := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			return err
		}
	}
	for _, rel := range Stale(root) {
		if err := os.Remove(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			return err
		}
	}
	return nil
}

// Stale lists files under the plugin directory that Files no longer produces.
func Stale(root string) []string {
	files := Files()
	var out []string
	filepath.WalkDir(filepath.Join(root, Dir), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		if rel = filepath.ToSlash(rel); files[rel] == nil {
			out = append(out, rel)
		}
		return nil
	})
	return out
}
