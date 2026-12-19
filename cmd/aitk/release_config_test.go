package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// The release workflow passes CHANGELOG.md's section to GoReleaser with --release-notes.
// GoReleaser skips its whole changelog pipe, including that file, when changelog.disable is
// true (or a template rendering to "true"), which published every v2 release before this fix
// with empty release notes.
func TestReleaseNotesReachGoReleaser(t *testing.T) {
	wf, err := os.ReadFile("../../.github/workflows/release.yml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(wf), "--release-notes") {
		t.Fatal("release.yml no longer passes --release-notes, so releases get an empty body")
	}
	b, err := os.ReadFile("../../.goreleaser.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Changelog struct {
			Disable any `yaml:"disable"`
		} `yaml:"changelog"`
	}
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	// GoReleaser renders the value as a template and compares it with "true", case-insensitively.
	d := strings.ToLower(strings.TrimSpace(fmt.Sprint(cfg.Changelog.Disable)))
	if d == "true" || strings.Contains(d, "{{") {
		t.Fatalf(".goreleaser.yaml sets changelog.disable to %q, so GoReleaser can ignore --release-notes and publish an empty release body", d)
	}
}

// notesScript is the release workflow's step that extracts the CHANGELOG section.
func notesScript(t *testing.T) string {
	b, err := os.ReadFile("../../.github/workflows/release.yml")
	if err != nil {
		t.Fatal(err)
	}
	var wf struct {
		Jobs map[string]struct {
			Steps []struct {
				Name string `yaml:"name"`
				Run  string `yaml:"run"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(b, &wf); err != nil {
		t.Fatal(err)
	}
	for _, j := range wf.Jobs {
		for _, s := range j.Steps {
			if s.Name == "Release notes from CHANGELOG.md" {
				return s.Run
			}
		}
	}
	t.Fatal("release.yml has no 'Release notes from CHANGELOG.md' step")
	return ""
}

func TestReleaseNotesStepExtractsExactlyTheTaggedSection(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the release workflow runs on Linux; bash on Windows may be WSL's")
	}
	sh, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not available")
	}
	script := notesScript(t)
	cases := []struct {
		name, changelog, want string
		ok                    bool
	}{
		{"section", "## [Unreleased]\n\n## [2.13.1] - x\n\nFixed it.\n\n## [2.13.0] - y\n\nOld.\n", "Fixed it.", true},
		// The dots in the version are literal: a look-alike heading is not the tagged section.
		{"look-alike heading", "## [2.1301] - z\n\nWrong.\n\n## [2.13.1] - x\n\nRight.\n", "Right.", true},
		{"missing section", "## [2.13.0] - y\n\nOld.\n", "", false},
		// A heading with an empty body must not publish a blank release.
		{"blank section", "## [2.13.1] - x\n\n\n## [2.13.0] - y\n\nOld.\n", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "CHANGELOG.md"), []byte(c.changelog), 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(sh, "-e", "-c", script)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GITHUB_REF_NAME=v2.13.1", "RUNNER_TEMP="+dir)
			out, err := cmd.CombinedOutput()
			if (err == nil) != c.ok {
				t.Fatalf("step exit: %v (want success=%v)\n%s", err, c.ok, out)
			}
			if !c.ok {
				return
			}
			notes, _ := os.ReadFile(filepath.Join(dir, "notes.md"))
			if got := strings.TrimSpace(string(notes)); got != c.want {
				t.Fatalf("notes = %q, want %q", got, c.want)
			}
		})
	}
}
