package adapters

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const enabled = `{"enabledPlugins":{"aitk@innaka-tech":true}}`

// With the plugin on for the team, the project keeps only CLAUDE.md -> AGENTS.md.
func TestProjectWithThePluginGetsNoClaudeFiles(t *testing.T) {
	e := env(t, "claude")
	put(t, filepath.Join(e.Root, ".claude/settings.json"), enabled)
	cs := sync(t, e, false, "claude-code")
	if len(cs) != 1 || cs[0].Rel != "CLAUDE.md" {
		t.Fatalf("only the CLAUDE.md import: %+v", cs)
	}
	for _, rel := range []string{".mcp.json", ".claude/skills/aitk/SKILL.md", ".claude/commands/aitk-next.md"} {
		if _, err := os.Stat(filepath.Join(e.Root, rel)); err == nil {
			t.Errorf("%s must not be written when the plugin brings it", rel)
		}
	}
	if s := get(t, filepath.Join(e.Root, ".claude/settings.json")); s != enabled {
		t.Fatalf("settings untouched (no hook added):\n%s", s)
	}
	put(t, filepath.Join(e.Root, ".claude/settings.json"), `{"enabledPlugins":{"aitk@innaka-tech":false}}`)
	if cs, _ := Plan(e, []string{"claude-code"}, false); len(cs) < 3 {
		t.Fatalf("plugin off: the project files come back: %+v", cs)
	}
}

// With the plugin on for the user, setup removes its user-level skill and commands.
func TestSetupWithThePluginRemovesUserCopies(t *testing.T) {
	e := env(t, "claude")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	r, err := Setup(e, []string{"claude-code"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := Apply(filesOnly(r.Changes), t.TempDir()); err != nil {
		t.Fatal(err)
	}
	skill := filepath.Join(e.Home, ".claude/skills/aitk/SKILL.md")
	if _, err := os.Stat(skill); err != nil {
		t.Fatal("setup without the plugin installs the skill")
	}
	put(t, filepath.Join(e.Home, ".claude/settings.json"), enabled)
	if r, err = Setup(e, []string{"claude-code"}, false); err != nil {
		t.Fatal(err)
	}
	if err := Apply(filesOnly(r.Changes), t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(skill); !os.IsNotExist(err) {
		t.Fatal("the plugin brings the skill: the user copy goes")
	}
	cmds, _ := filepath.Glob(filepath.Join(e.Home, ".claude/commands/aitk-*.md"))
	if len(cmds) != 0 {
		t.Fatalf("user commands must go: %v", cmds)
	}
	if !strings.Contains(get(t, filepath.Join(e.Home, ".claude/CLAUDE.md")), "aitk.toml") {
		t.Fatal("the user instructions block stays")
	}
}

// Review: turning the plugin on removes the skill and commands aitk wrote before.
func TestEnablingThePluginRemovesOldProjectCopies(t *testing.T) {
	e := env(t, "claude")
	sync(t, e, false, "claude-code")
	skill := filepath.Join(e.Root, ".claude/skills/aitk/SKILL.md")
	if _, err := os.Stat(skill); err != nil {
		t.Fatal("first sync writes the skill")
	}
	put(t, filepath.Join(e.Root, ".claude/commands/mine.md"), "my own command\n")
	put(t, filepath.Join(e.Root, "docs/ai/commands/deploy-check.md"), "---\ndescription: Check a deploy\n---\nCheck it.\n")
	sync(t, e, false, "claude-code")
	team := filepath.Join(e.Root, ".claude/commands/deploy-check.md")
	if _, err := os.Stat(team); err != nil {
		t.Fatal("the team's command is generated")
	}
	put(t, filepath.Join(e.Root, ".claude/settings.json"), enabled)
	sync(t, e, false, "claude-code")
	if _, err := os.Stat(team); err != nil {
		t.Fatal("review: the plugin does not carry the team's own commands; they must stay")
	}
	if _, err := os.Stat(skill); !os.IsNotExist(err) {
		t.Fatal("the plugin brings the skill: the project copy goes")
	}
	if left, _ := filepath.Glob(filepath.Join(e.Root, ".claude/commands/aitk-*.md")); len(left) != 0 {
		t.Fatalf("generated commands go: %v", left)
	}
	if get(t, filepath.Join(e.Root, ".claude/commands/mine.md")) != "my own command\n" {
		t.Fatal("hand-written commands stay")
	}
}
