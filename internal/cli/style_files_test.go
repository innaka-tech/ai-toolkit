package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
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
	if !regexp.MustCompile(`drifted: [^]]*AGENTS\.md`).MatchString(fmt.Sprint(r.env)) {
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
	if r := aitk(t, dir, "brief"); !strings.Contains(fmt.Sprint(data(r)["rules"]), "aitk doctor --fix") ||
		strings.Contains(fmt.Sprint(data(r)["rules"]), "adapters sync") {
		t.Fatal("brief must send --no-adapters projects to doctor --fix, which writes no new tool files")
	}
	os.MkdirAll(filepath.Join(dir, ".claude"), 0o755) // a detected but declined tool
	aitk(t, dir, "doctor", "--fix")
	if _, err := os.Stat(filepath.Join(dir, ".mcp.json")); err == nil {
		t.Fatal("doctor --fix must not install a declined tool's files")
	}
	if !strings.Contains(read(t, dir, "AGENTS.md"), style.Begin) {
		t.Fatalf("doctor --fix must write the block:\n%s", read(t, dir, "AGENTS.md"))
	}
	if staleRule(t, dir) {
		t.Fatal("not stale after doctor --fix")
	}
}

// Review: init must take the rules from an existing aitk.toml, not the defaults.
func TestReinitKeepsTheTeamsStyle(t *testing.T) {
	dir := repo(t)
	os.MkdirAll(filepath.Join(dir, ".clinerules"), 0o755)
	initRepo(t, dir)
	write(t, dir, "aitk.toml", read(t, dir, "aitk.toml")+"\n[assistant]\ntalk = \"caveman\"\n")
	mustOK(t, aitk(t, dir, "adapters", "sync"))
	mustOK(t, aitk(t, dir, "init"))
	for _, rel := range []string{"AGENTS.md", ".clinerules/aitk.md"} {
		if !strings.Contains(read(t, dir, rel), "Talk caveman:") {
			t.Fatalf("re-init dropped the team's talk from %s:\n%s", rel, read(t, dir, rel))
		}
	}
	if staleRule(t, dir) {
		t.Fatal("not stale after re-init")
	}
}

// Review: broken style markers are reported by brief and doctor, not skipped silently.
func TestBrokenStyleMarkersAreReported(t *testing.T) {
	dir := repo(t)
	initRepo(t, dir)
	write(t, dir, "AGENTS.md", read(t, dir, "AGENTS.md")+"\n"+style.Begin+"\n")
	r := aitk(t, dir, "brief")
	if !strings.Contains(fmt.Sprint(data(r)["rules"]), "style block") {
		t.Fatalf("brief must name the broken style block: %v", data(r)["rules"])
	}
	if d := aitk(t, dir, "doctor"); !strings.Contains(fmt.Sprint(d.env), "style block") {
		t.Fatalf("doctor must report the broken style block: %v", d.env)
	}
}

// Review: an invalid aitk.toml must not make init write the defaults over the team's rules.
func TestInitWithAnInvalidConfigLeavesTheStyleAlone(t *testing.T) {
	dir := repo(t)
	os.MkdirAll(filepath.Join(dir, ".clinerules"), 0o755)
	initRepo(t, dir)
	write(t, dir, "aitk.toml", read(t, dir, "aitk.toml")+"\n[assistant]\ntalk = \"caveman\"\n")
	mustOK(t, aitk(t, dir, "adapters", "sync"))
	write(t, dir, "aitk.toml", read(t, dir, "aitk.toml")+"\nbogus_key = 1\n")
	r := aitk(t, dir, "init")
	for _, rel := range []string{"AGENTS.md", ".clinerules/aitk.md"} {
		if !strings.Contains(read(t, dir, rel), "Talk caveman:") {
			t.Fatalf("init with an invalid aitk.toml rewrote %s:\n%s", rel, read(t, dir, rel))
		}
	}
	if !strings.Contains(fmt.Sprint(r.env["warnings"]), "aitk.toml") {
		t.Fatalf("init must warn that the style rules were not written: %v", r.env)
	}
}

// Review: doctor reports a stale tool rule file it cannot write, not only AGENTS.md.
func TestDoctorReportsAToolFileItCannotWrite(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permissions differ on Windows")
	}
	dir := repo(t)
	os.MkdirAll(filepath.Join(dir, ".clinerules"), 0o755)
	initRepo(t, dir)
	write(t, dir, "aitk.toml", read(t, dir, "aitk.toml")+"\n[assistant]\ntalk = \"caveman\"\n")
	p := filepath.Join(dir, ".clinerules", "aitk.md")
	os.Chmod(p, 0o444)
	t.Cleanup(func() { os.Chmod(p, 0o644) })
	if d := aitk(t, dir, "doctor"); !strings.Contains(fmt.Sprint(d.env), ".clinerules/aitk.md") {
		t.Fatalf("doctor must name the stale file it cannot write: %v", d.env)
	}
}

// Review: a read-only rule file that is already current is not a doctor warning.
func TestDoctorIgnoresAReadOnlyCurrentToolFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permissions differ on Windows")
	}
	dir := repo(t)
	os.MkdirAll(filepath.Join(dir, ".clinerules"), 0o755)
	initRepo(t, dir)
	p := filepath.Join(dir, ".clinerules", "aitk.md")
	os.Chmod(p, 0o444)
	t.Cleanup(func() { os.Chmod(p, 0o644) })
	if d := aitk(t, dir, "doctor"); strings.Contains(fmt.Sprint(d.env), "cannot update") {
		t.Fatalf("nothing to update, nothing to report: %v", d.env)
	}
}
