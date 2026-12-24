// Package brain keeps a person's Markdown vault (their "2nd brain") filled with what the project
// verified, and recalls notes from it into the brief (docs/adr/0011, docs/how-to/brain.md).
//
// The repository is the source of truth: a sync renders the verified items again and writes only
// what changed, below <vault>/aitk/Projects/<project>/. Nothing is read back into the repository.
package brain

import (
	"errors"
	"io/fs"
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
	Repo       string // the repository's identity: [brain] id, else its first commit
	Alias      string // with [brain] id: the first commit, so notes written before the id are taken over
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
	repo, alias, err := identity(p)
	if err != nil {
		return nil, err
	}
	v := &Vault{Dir: dir, Repo: repo, Alias: alias, Visibility: p.Config.BrainVisibility(), Recall: p.Config.BrainRecall(), Folders: pc.RecallFolders}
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

// identity names the repository the same way in every clone and worktree, whatever its remotes:
// [brain] id when the owner set one (repositories that share history, a shallow clone), else its
// first commit (the oldest root, if several). With an id, the first commit is the alias that lets
// the project take over the notes it wrote before. A shallow clone has no first commit to read:
// its boundary would look like one and change with every fetch.
func identity(p *project.Project) (repo, alias string, err error) {
	shallow := false
	if out, err := gitx.Run(p.Root, "rev-parse", "--is-shallow-repository"); err == nil && strings.TrimSpace(out) == "true" {
		shallow = true
	}
	root := ""
	if !shallow {
		root = firstCommit(p.Root)
	}
	if id := strings.TrimSpace(p.Config.Brain.ID); id != "" {
		return id, root, nil
	}
	if shallow {
		return "", "", apperr.New("E_BRAIN_SHALLOW", apperr.ExitGate, "git fetch --unshallow, or set [brain] id = \"<name>\" in aitk.toml",
			"this is a shallow clone: its first commit, which identifies the project in the vault, is not here")
	}
	return root, "", nil
}

func firstCommit(dir string) string {
	out, err := gitx.Run(dir, "rev-list", "--max-parents=0", "HEAD")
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

// ours reports whether a note's aitk_repo is this repository's.
func (v *Vault) ours(repo string) bool { return repo == v.Repo || (v.Alias != "" && repo == v.Alias) }

// folderFor keeps the project's name as its folder, unless aitk notes of another repository with
// the same name are already there: then the name gets this repository's identity as a suffix.
func folderFor(v *Vault, name string) string {
	if v.Repo == "" || !otherRepoIn(filepath.Join(v.Dir, "aitk", "Projects", name), v) {
		return name
	}
	suffix := v.Repo
	if len(suffix) > 6 {
		suffix = suffix[:6]
	}
	return name + "-" + project.Slug(suffix, 12)
}

// otherRepoIn reports whether a folder holds an aitk note written from another repository.
func otherRepoIn(dir string, v *Vault) bool {
	found, seen := false, 0
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || found {
			return filepath.SkipAll
		}
		if seen++; seen > maxFiles {
			return filepath.SkipAll
		}
		if d.IsDir() || !d.Type().IsRegular() || !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		if f, ok := parseFront(normalize(string(b))); ok && f.Schema == Schema && f.Repo != "" && !v.ours(f.Repo) {
			found = true
		}
		return nil
	})
	return found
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
