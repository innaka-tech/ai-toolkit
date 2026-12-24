// Package brain keeps a person's Markdown vault (their "2nd brain") filled with what the project
// verified, and recalls notes from it into the brief (docs/adr/0011, docs/how-to/brain.md).
//
// The repository is the source of truth: a sync renders the verified items again and writes only
// what changed, below <vault>/aitk/Projects/<project>/. Nothing is read back into the repository.
package brain

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/innaka-tech/ai-toolkit/v2/internal/apperr"
	"github.com/innaka-tech/ai-toolkit/v2/internal/fsx"
	"github.com/innaka-tech/ai-toolkit/v2/internal/gitx"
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
	env := strings.TrimSpace(os.Getenv("AITK_BRAIN_DIR"))
	if path := ConfigPath(); path != "" && env == "" {
		if _, err := toml.DecodeFile(path, &pc); err != nil && !errors.Is(err, os.ErrNotExist) {
			return pc, apperr.New("E_BRAIN_CONFIG", apperr.ExitGate, "fix or delete "+path+", or run aitk brain connect <vault folder>", "cannot read %s: %v", path, err)
		}
	}
	if env != "" {
		pc.Dir = env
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
	Repo       string // the repository's identity: its first commit, shared by every clone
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
	v := &Vault{Dir: dir, Repo: repoID(p.Root), Visibility: p.Config.BrainVisibility(), Recall: p.Config.BrainRecall(), Folders: pc.RecallFolders}
	v.Project = folderFor(v, projectFolder(p))
	return v, nil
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
	if runtime.GOOS == "darwin" || runtime.GOOS == "windows" { // case-insensitive file systems by default
		path, base = strings.ToLower(path), strings.ToLower(base)
	}
	rel, err := filepath.Rel(base, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// repoID identifies the repository the same way in every clone and worktree, so two repositories
// with the same name never share a folder: its origin remote (normalised, so https and ssh URLs
// agree), else its first commit (the oldest root, if several). Empty before the first commit.
func repoID(root string) string {
	if url, err := gitx.Run(root, "remote", "get-url", "origin"); err == nil && strings.TrimSpace(url) != "" {
		sum := sha256.Sum256([]byte(normalizeRemote(url)))
		return hex.EncodeToString(sum[:])[:12]
	}
	out, err := gitx.Run(root, "rev-list", "--max-parents=0", "HEAD")
	if err != nil {
		return ""
	}
	roots := strings.Fields(out)
	if len(roots) == 0 {
		return ""
	}
	sort.Strings(roots)
	if len(roots[0]) > 12 {
		return roots[0][:12]
	}
	return roots[0]
}

// normalizeRemote turns https://github.com/Org/Repo.git and git@github.com:org/repo into
// github.com/org/repo.
func normalizeRemote(url string) string {
	u := strings.ToLower(strings.TrimSpace(url))
	if i := strings.Index(u, "://"); i >= 0 {
		u = u[i+3:]
	} else if host, path, ok := strings.Cut(u, ":"); ok && !strings.Contains(host, "/") {
		u = host + "/" + path // scp-like: git@host:path
	}
	if at := strings.LastIndex(strings.SplitN(u, "/", 2)[0], "@"); at >= 0 {
		u = u[at+1:]
	}
	return strings.TrimSuffix(strings.TrimRight(u, "/"), ".git")
}

// folderFor keeps the project's name as its folder, unless that folder's index belongs to another
// repository with the same name: then the name gets this repository's identity as a suffix.
func folderFor(v *Vault, name string) string {
	b, err := os.ReadFile(filepath.Join(v.Dir, "aitk", "Projects", name, name+".md"))
	if err != nil || v.Repo == "" {
		return name
	}
	if f, ok := parseFront(normalize(string(b))); ok && f.Schema == Schema && f.Repo != "" && f.Repo != v.Repo {
		return name + "-" + v.Repo[:6]
	}
	return name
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
