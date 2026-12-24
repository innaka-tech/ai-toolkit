// Package brain keeps a person's Markdown vault (their "2nd brain") filled with what the project
// verified, and recalls notes from it into the brief (docs/adr/0011, docs/how-to/brain.md).
//
// The repository is the source of truth: a sync renders the verified items again and writes only
// what changed, below <vault>/aitk/Projects/<project>/. Nothing is read back into the repository.
package brain

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/innaka-tech/ai-toolkit/v2/internal/apperr"
	"github.com/innaka-tech/ai-toolkit/v2/internal/fsx"
	"github.com/innaka-tech/ai-toolkit/v2/internal/project"
)

// Schema is written into every note aitk owns.
const Schema = "brain/v1"

// Personal is one person's vault settings: a file outside the repository, never committed.
type Personal struct {
	Dir           string   `toml:"dir" json:"dir"`
	RecallFolders []string `toml:"recall_folders,omitempty" json:"recall_folders,omitempty"`
}

// ConfigPath is the per-person settings file: $XDG_CONFIG_HOME/aitk/brain.toml, else
// ~/.config/aitk/brain.toml (also on macOS, where tools look there), else the OS config dir.
func ConfigPath() string {
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" {
		return filepath.Join(d, "aitk", "brain.toml")
	}
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		return filepath.Join(h, ".config", "aitk", "brain.toml")
	}
	if d, err := os.UserConfigDir(); err == nil {
		return filepath.Join(d, "aitk", "brain.toml")
	}
	return ""
}

// LoadPersonal reads the per-person settings; AITK_BRAIN_DIR overrides the vault folder (for
// CI, containers and tests). A missing file is not an error: the vault is simply not connected.
func LoadPersonal() (Personal, error) {
	var pc Personal
	if path := ConfigPath(); path != "" {
		if _, err := toml.DecodeFile(path, &pc); err != nil && !errors.Is(err, os.ErrNotExist) {
			return pc, apperr.New("E_BRAIN_CONFIG", apperr.ExitGate, "fix or delete "+path+", or run aitk brain connect <vault folder>", "cannot read %s: %v", path, err)
		}
	}
	if d := strings.TrimSpace(os.Getenv("AITK_BRAIN_DIR")); d != "" {
		pc.Dir = d
	}
	pc.Dir = expandHome(strings.TrimSpace(pc.Dir))
	return pc, nil
}

// SavePersonal writes the per-person settings.
func SavePersonal(pc Personal) (string, error) {
	path := ConfigPath()
	if path == "" {
		return "", apperr.New("E_BRAIN_CONFIG", apperr.ExitRuntime, "set XDG_CONFIG_HOME or HOME", "cannot find a config directory")
	}
	var b strings.Builder
	b.WriteString("# aitk 2nd brain: this person's vault (never committed). See docs/how-to/brain.md.\n")
	if err := toml.NewEncoder(&b).Encode(pc); err != nil {
		return "", err
	}
	return path, fsx.WriteFile(path, []byte(b.String()), 0o600)
}

func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if h, err := os.UserHomeDir(); err == nil {
			return filepath.Join(h, p[1:])
		}
	}
	return p
}

// Vault is a connected, usable vault for one project.
type Vault struct {
	Dir        string // the vault folder, symlinks resolved
	Project    string // the project's folder name below aitk/Projects/
	Visibility string
	Recall     int
	Folders    []string // vault folders whose hand-written notes may be recalled
}

// ProjectDir is the folder aitk owns for this project.
func (v *Vault) ProjectDir() string { return filepath.Join(v.Dir, "aitk", "Projects", v.Project) }

// Open returns the project's vault: E_BRAIN_OFF when the project did not opt in,
// E_BRAIN_NOT_CONNECTED when this person connected no vault, E_BRAIN_DIR when the folder is
// unusable. Callers that run automatically treat the first two as "do nothing".
func Open(p *project.Project) (*Vault, error) {
	if !p.Config.BrainEnabled() {
		return nil, apperr.New("E_BRAIN_OFF", apperr.ExitGate, "add [brain] enabled = true to aitk.toml (the project owner opts in)", "this project does not use a 2nd brain")
	}
	pc, err := LoadPersonal()
	if err != nil {
		return nil, err
	}
	if pc.Dir == "" {
		return nil, apperr.New("E_BRAIN_NOT_CONNECTED", apperr.ExitGate, "aitk brain connect <vault folder>", "no vault connected for this person")
	}
	dir, err := usableDir(pc.Dir, p.Root)
	if err != nil {
		return nil, err
	}
	return &Vault{Dir: dir, Project: projectFolder(p), Visibility: p.Config.BrainVisibility(), Recall: p.Config.BrainRecall(), Folders: pc.RecallFolders}, nil
}

// usableDir resolves the vault folder and refuses one that is missing or inside the repository:
// a sync there would change the tree aitk verifies (and loop through every check).
func usableDir(dir, root string) (string, error) {
	fix := "aitk brain connect <vault folder outside the repository>"
	if !filepath.IsAbs(dir) {
		return "", apperr.New("E_BRAIN_DIR", apperr.ExitGate, fix, "the vault folder must be an absolute path: %s", dir)
	}
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", apperr.New("E_BRAIN_DIR", apperr.ExitGate, fix, "the vault folder is not reachable: %s", dir)
	}
	if info, err := os.Stat(resolved); err != nil || !info.IsDir() {
		return "", apperr.New("E_BRAIN_DIR", apperr.ExitGate, fix, "the vault folder is not a directory: %s", dir)
	}
	if root != "" {
		r, err := filepath.EvalSymlinks(root)
		if err != nil {
			r = root
		}
		if within(resolved, r) {
			return "", apperr.New("E_BRAIN_DIR", apperr.ExitGate, fix, "the vault folder %s is inside the repository; aitk would change the tree it verifies", dir)
		}
	}
	return resolved, nil
}

// Validate checks a folder before it is connected.
func Validate(dir, root string) (string, error) { return usableDir(expandHome(dir), root) }

// within reports whether path is base or below it.
func within(path, base string) bool {
	rel, err := filepath.Rel(base, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

func projectFolder(p *project.Project) string {
	name := p.Config.Project.Name
	if name == "" {
		name = filepath.Base(p.Root)
	}
	if s := project.Slug(name, 60); s != "" {
		return s
	}
	return "project"
}

// Auto syncs after a close when the project opted in and the person connected a vault. It
// returns notes for the close's output and never an error: the 2nd brain must not fail a close.
func Auto(p *project.Project) []string {
	v, err := Open(p)
	if err != nil {
		var ae *apperr.Error
		if errors.As(err, &ae) && (ae.Code == "E_BRAIN_OFF" || ae.Code == "E_BRAIN_NOT_CONNECTED") {
			return nil
		}
		return []string{"2nd brain not synced: " + err.Error() + " (then: aitk brain sync)"}
	}
	r, err := Sync(p, v, false)
	if err != nil {
		return []string{"2nd brain not synced: " + err.Error() + " (then: aitk brain sync)"}
	}
	return r.Notes()
}
