package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/innaka-tech/ai-toolkit/v2/internal/style"
)

func staleRule(t *testing.T, dir string) bool {
	t.Helper()
	r := aitk(t, dir, "brief")
	mustOK(t, r)
	return strings.Contains(fmt.Sprint(data(r)["rules"]), "AGENTS.md's style rules do not match")
}

// aitk init writes the rules into AGENTS.md; a later aitk.toml change is flagged by brief and
// doctor, and adapters sync writes it into AGENTS.md and the tool rule files.
func TestStyleRulesFollowAitkTomlIntoTheFiles(t *testing.T) {
	dir := repo(t)
	os.MkdirAll(filepath.Join(dir, ".clinerules"), 0o755) // Cline is used here
	initRepo(t, dir)
	agents := read(t, dir, "AGENTS.md")
	if !strings.Contains(agents, style.Begin) || !strings.Contains(agents, "Smallest change that fully works") {
		t.Fatalf("init must write the default rules into AGENTS.md:\n%s", agents)
	}
	if !strings.Contains(read(t, dir, ".clinerules/aitk.md"), "Smallest change that fully works") {
		t.Fatal("init must write the rules into the tool's rule file")
	}
	if staleRule(t, dir) {
		t.Fatal("fresh init must not be stale")
	}

	write(t, dir, "aitk.toml", read(t, dir, "aitk.toml")+"\n[assistant]\ntalk = \"caveman\"\n")
	if !staleRule(t, dir) {
		t.Fatal("brief must say the files are stale after aitk.toml changed")
	}
	r := aitk(t, dir, "doctor")
	if !strings.Contains(fmt.Sprint(r.env), "drifted: AGENTS.md") {
		t.Fatalf("doctor must report AGENTS.md as drifted:\n%v", r.env)
	}
	t.Setenv("AITK_TALK", "lite") // a person's override must never reach committed files
	mustOK(t, aitk(t, dir, "adapters", "sync"))
	for _, rel := range []string{"AGENTS.md", ".clinerules/aitk.md"} {
		got := read(t, dir, rel)
		if !strings.Contains(got, "Talk caveman:") || strings.Contains(got, "Talk lite:") {
			t.Fatalf("%s must carry aitk.toml's talk, not the env override:\n%s", rel, got)
		}
	}
	if staleRule(t, dir) {
		t.Fatal("not stale after adapters sync")
	}
	r = aitk(t, dir, "brief")
	if !strings.Contains(fmt.Sprint(data(r)["rules"]), "Talk lite:") {
		t.Fatal("brief itself still applies the person's override")
	}
}

// doctor --fix brings the block in line even when no tool's files exist yet.
func TestDoctorFixWritesTheStyleBlockWithoutTools(t *testing.T) {
	dir := repo(t)
	mustOK(t, aitk(t, dir, "init", "--no-adapters"))
	if strings.Contains(read(t, dir, "AGENTS.md"), style.Begin) {
		t.Fatal("--no-adapters leaves AGENTS.md's style block to adapters sync")
	}
	if !staleRule(t, dir) {
		t.Fatal("brief must point at the missing rules")
	}
	aitk(t, dir, "doctor", "--fix")
	if !strings.Contains(read(t, dir, "AGENTS.md"), style.Begin) {
		t.Fatalf("doctor --fix must write the block:\n%s", read(t, dir, "AGENTS.md"))
	}
	if staleRule(t, dir) {
		t.Fatal("not stale after doctor --fix")
	}
}
