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
	for _, rel := range []string{".mcp.json", ".claude/skills/aitk/SKILL.md"} {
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

// Review: turning the plugin on removes the skill aitk wrote before, not the team's commands.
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
	if _, err := os.Stat(filepath.Dir(skill)); !os.IsNotExist(err) {
		t.Fatal("review: no empty .claude/skills/aitk/ left behind")
	}
	if get(t, filepath.Join(e.Root, ".claude/commands/mine.md")) != "my own command\n" {
		t.Fatal("hand-written commands stay")
	}
}

// Review: doctor must still see Claude Code in a plugin project, before any sync wrote a file.
func TestPluginProjectCountsAsConfigured(t *testing.T) {
	e := env(t, "claude")
	put(t, filepath.Join(e.Root, ".claude/settings.json"), enabled)
	found := false
	for _, n := range Configured(e) {
		found = found || n == "claude-code"
	}
	if !found {
		t.Fatalf("claude-code must count as set up: %v", Configured(e))
	}
}

// Review: a team command named like a built-in no longer replaces the plugin's; say so.
func TestPluginWarnsWhenATeamCommandShadowsABuiltin(t *testing.T) {
	e := env(t, "claude")
	put(t, filepath.Join(e.Root, ".claude/settings.json"), enabled)
	put(t, filepath.Join(e.Root, "docs/ai/commands/aitk-next.md"), "---\ndescription: Our next\n---\nDo it.\n")
	put(t, filepath.Join(e.Root, "docs/ai/commands/deploy-check.md"), "---\ndescription: Check a deploy\n---\nCheck it.\n")
	put(t, filepath.Join(e.Root, "docs/ai/commands/aitk-ours.md"), "---\ndescription: Not a built-in\n---\nOurs.\n")
	if _, err := Plan(e, []string{"claude-code"}, false); err != nil {
		t.Fatal(err)
	}
	warns := Notes()
	if len(warns) != 1 || !strings.Contains(warns[0], "aitk-next") || !strings.Contains(warns[0], "/aitk:next") {
		t.Fatalf("one warning about aitk-next: %q", warns)
	}
}

// Review: the plugin on for the user only. The project's files are the team's, so they stay,
// but sync says the skill is doubled and a team command shadows a built-in.
func TestUserOnlyPluginWarnsInTheProject(t *testing.T) {
	e := env(t, "claude")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	put(t, filepath.Join(e.Home, ".claude/settings.json"), enabled)
	put(t, filepath.Join(e.Root, "docs/ai/commands/aitk-next.md"), "---\ndescription: Our next\n---\nDo it.\n")
	cs, err := Plan(e, []string{"claude-code"}, false)
	if err != nil {
		t.Fatal(err)
	}
	skill := false
	for _, c := range cs {
		skill = skill || c.Rel == ".claude/skills/aitk/SKILL.md"
	}
	if !skill {
		t.Fatal("teammates without the plugin still need the project skill")
	}
	warns := strings.Join(Notes(), "\n")
	if !strings.Contains(warns, "enabledPlugins") || !strings.Contains(warns, "/aitk:next") {
		t.Fatalf("warn about the doubled skill and the shadowed built-in: %q", warns)
	}
	put(t, filepath.Join(e.Home, ".claude/settings.json"), `{}`)
	if _, err := Plan(e, []string{"claude-code"}, false); err != nil {
		t.Fatal(err)
	}
	if n := Notes(); len(n) != 0 {
		t.Fatalf("no plugin, no warning: %q", n)
	}
}

// Review: the project's false turns the plugin off for everyone there (no note asking to turn it
// on); a local-scope enable (.claude/settings.local.json) is "on for you" and gets the note.
func TestUserOnlyNoteFollowsTheEffectiveSetting(t *testing.T) {
	e := env(t, "claude")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	put(t, filepath.Join(e.Home, ".claude/settings.json"), enabled)
	put(t, filepath.Join(e.Root, ".claude/settings.json"), `{"enabledPlugins":{"aitk@innaka-tech":false}}`)
	if _, err := Plan(e, []string{"claude-code"}, false); err != nil {
		t.Fatal(err)
	}
	if n := Notes(); len(n) != 0 {
		t.Fatalf("the project turned it off: no note: %q", n)
	}
	put(t, filepath.Join(e.Root, ".claude/settings.local.json"), enabled)
	if _, err := Plan(e, []string{"claude-code"}, false); err != nil {
		t.Fatal(err)
	}
	if n := Notes(); len(n) != 0 {
		t.Fatalf("on locally, but the team said false: do not ask to turn it on: %q", n)
	}
	os.Remove(filepath.Join(e.Root, ".claude/settings.local.json"))
	put(t, filepath.Join(e.Home, ".claude/settings.json"), `{}`)
	put(t, filepath.Join(e.Root, ".claude/settings.json"), `{}`)
	put(t, filepath.Join(e.Root, ".claude/settings.local.json"), enabled)
	if _, err := Plan(e, []string{"claude-code"}, false); err != nil {
		t.Fatal(err)
	}
	if n := strings.Join(Notes(), "\n"); !strings.Contains(n, "enabledPlugins") {
		t.Fatalf("on locally for this user: note: %q", n)
	}
}

// Review: a linked skill folder (dotfiles) is not removed, even once SKILL.md is gone.
func TestRemovingASkillKeepsALinkedFolder(t *testing.T) {
	e := env(t, "claude")
	target := filepath.Join(t.TempDir(), "aitk")
	put(t, filepath.Join(target, "SKILL.md"), "aitk skill\n")
	put(t, filepath.Join(target, "notes.md"), "mine\n")
	link := filepath.Join(e.Root, ".claude/skills/aitk")
	os.MkdirAll(filepath.Dir(link), 0o755)
	if err := os.Symlink(target, link); err != nil {
		t.Skip("no symlinks")
	}
	c := Change{Path: filepath.Join(link, "SKILL.md"), Rel: ".claude/skills/aitk/SKILL.md", before: []byte("aitk skill\n"), Delete: true}
	if err := Apply([]Change{c}, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(link); err != nil {
		t.Fatal("the link to the user's folder stays")
	}
}
