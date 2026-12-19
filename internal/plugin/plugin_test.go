package plugin

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// lf undoes a Windows checkout's CRLF (core.autocrlf), which also reaches the embedded sources.
func lf(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }

// The committed plugin must match what the embedded commands and skill produce.
func TestCommittedPluginIsCurrent(t *testing.T) {
	root := filepath.Join("..", "..")
	for rel, want := range Files() {
		got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil || !bytes.Equal(lf(got), lf(want)) {
			t.Errorf("%s is stale; run: go run ./internal/plugin/gen", rel)
		}
	}
	if s := Stale(root); len(s) > 0 {
		t.Errorf("files no longer generated: %v; run: go run ./internal/plugin/gen", s)
	}
}

func TestCommandsAreNamespacedAndMentionsRewritten(t *testing.T) {
	f := Files()
	fix, ok := f[Dir+"/commands/fix.md"]
	if !ok {
		t.Fatal("aitk-fix must become commands/fix.md (/aitk:fix)")
	}
	if _, ok := f[Dir+"/commands/aitk-fix.md"]; ok {
		t.Fatal("no doubled prefix")
	}
	_ = fix
	for rel, b := range f {
		if mention.MatchString(string(b)) {
			t.Errorf("%s still mentions an unprefixed command name", rel)
		}
	}
	if !strings.Contains(string(f[Dir+"/skills/aitk/SKILL.md"]), "/aitk:plan") {
		t.Error("skill mentions must use the plugin names")
	}
	if got := rewrite("see /aitk-nope and docs/aitk-fix.md and (/aitk-fix)", map[string]bool{"aitk-fix": true}); got != "see /aitk-nope and docs/aitk-fix.md and (/aitk:fix)" {
		t.Fatalf("rewrite: %q", got)
	}
}

func TestWriteRemovesStaleCommands(t *testing.T) {
	root := t.TempDir()
	old := filepath.Join(root, Dir, "commands", "gone.md")
	os.MkdirAll(filepath.Dir(old), 0o755)
	os.WriteFile(old, []byte("x"), 0o644)
	if err := Write(root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("stale command must be removed")
	}
	if len(Stale(root)) != 0 {
		t.Fatal("nothing stale after Write")
	}
}

// Review: Claude Code prefixes a plugin's server tools; the skill names both forms.
func TestPluginSkillNamesThePluginTools(t *testing.T) {
	skill := string(Files()[Dir+"/skills/aitk/SKILL.md"])
	if !strings.Contains(skill, "mcp__plugin_aitk_aitk__*") || !strings.Contains(skill, "mcp__aitk__*") {
		t.Fatalf("both tool prefixes: %s", skill)
	}
}
