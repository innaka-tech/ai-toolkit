// Package brain keeps a person's Markdown vault (their "2nd brain") filled with what the project
// verified, and recalls notes from it into the brief (docs/adr/0011, docs/how-to/brain.md).
//
// The repository is the source of truth: a sync renders the verified items again and writes only
// what changed, below <vault>/aitk/Projects/<project>/. Only a person shares a note with every
// project or takes a vault note into the repository (docs/adr/0012, person.go).
package brain

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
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
	MCP           string   `toml:"mcp,omitempty" json:"mcp,omitempty"` // the MCP server that serves the vault, for the agent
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
// CI, containers and tests), AITK_BRAIN_MCP the server name. A missing file is not an error: the vault is simply not connected.
func LoadPersonal() (Personal, error) {
	var pc Personal
	env := strings.TrimSpace(os.Getenv("AITK_BRAIN_DIR"))
	if env == "" {
		var err error
		if pc, err = LoadSaved(); err != nil {
			return pc, err
		}
	}
	if env != "" {
		pc.Dir = env
	}
	pc.Dir = expandHome(strings.TrimSpace(pc.Dir))
	if s := strings.TrimSpace(os.Getenv("AITK_BRAIN_MCP")); s != "" {
		pc.MCP = s
	}
	if !ValidMCP(pc.MCP) {
		pc.MCP = "" // it goes into the brief: only a plain server name may
	}
	return pc, nil
}

var mcpRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)

// ValidMCP reports whether s is a plain MCP server name.
func ValidMCP(s string) bool { return mcpRe.MatchString(s) }

// LoadSaved reads the settings file alone, whatever the environment says.
func LoadSaved() (Personal, error) {
	var pc Personal
	if path := ConfigPath(); path != "" {
		if _, err := toml.DecodeFile(path, &pc); err != nil && !errors.Is(err, os.ErrNotExist) {
			return Personal{}, apperr.New("E_BRAIN_CONFIG", apperr.ExitGate, "fix or delete "+path+", or run aitk brain connect <vault folder>", "cannot read %s: %v", path, err)
		}
	}
	return pc, nil
}

// SavePersonal writes the per-person settings.
func SavePersonal(pc Personal) (string, error) {
	path := ConfigPath()
	if path == "" {
		return "", apperr.New("E_BRAIN_CONFIG", apperr.ExitGate, "set XDG_CONFIG_HOME or HOME", "cannot find a config directory")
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
	repo, err := identity(p)
	if err != nil {
		return nil, err
	}
	v := &Vault{Dir: dir, Repo: repo, Visibility: p.Config.BrainVisibility(), Recall: p.Config.BrainRecall(), Folders: pc.RecallFolders}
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
	for _, wt := range worktrees(root) {
		r, err := filepath.EvalSymlinks(wt)
		if errors.Is(err, os.ErrNotExist) {
			continue // a worktree git still lists but whose folder is gone
		}
		if err != nil {
			r = wt
		}
		if own := filepath.Join(resolved, "aitk"); within(r, own) {
			return "", apperr.New("E_BRAIN_DIR", apperr.ExitGate, "move it out of "+own+" (a linked worktree: git worktree move)", "a working tree of this repository is inside the vault's aitk folder, which aitk writes to: %s", r)
		}
		if within(resolved, r) {
			return "", apperr.New("E_BRAIN_DIR", apperr.ExitGate, fix, "the vault folder %s is inside the repository; aitk would change the tree it verifies", dir)
		}
	}
	return resolved, nil
}

// worktrees lists the repository's working trees: this one and every other (the main checkout,
// and aitk's task worktrees), so no vault sits inside any of them.
func worktrees(root string) []string {
	if root == "" {
		return nil
	}
	out := []string{root}
	if list, err := gitx.Run(root, "worktree", "list", "--porcelain"); err == nil {
		for _, l := range strings.Split(list, "\n") {
			if wt, ok := strings.CutPrefix(strings.TrimSpace(l), "worktree "); ok && wt != "" {
				out = append(out, filepath.FromSlash(wt))
			}
		}
	}
	return out
}

// Validate checks a folder before it is connected.
func Validate(dir, root string) (string, error) { return usableDir(expandHome(dir), root) }

// SameFolder reports whether two spellings (~, links, a trailing slash, letter case where the
// file system ignores it) name the same existing folder.
func SameFolder(a, b string) bool {
	ia, errA := os.Stat(expandHome(strings.TrimSpace(a)))
	ib, errB := os.Stat(expandHome(strings.TrimSpace(b)))
	return errA == nil && errB == nil && os.SameFile(ia, ib)
}

// within reports whether path is base or below it.
func within(path, base string) bool {
	if runtime.GOOS == "darwin" || runtime.GOOS == "windows" { // case-insensitive file systems by default
		path, base = strings.ToLower(path), strings.ToLower(base)
	}
	rel, err := filepath.Rel(base, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// identity names the repository the same way in every clone and worktree, whatever its remotes:
// [brain] id when the owner set one, else the root commit of the main line (first parents only,
// so merging another history never changes it). Nothing is guessed beyond that: notes written
// under another identity are never taken over. A shallow clone has no root commit to read (its
// boundary would look like one and change with every fetch); a repository without commits has
// none yet.
func identity(p *project.Project) (string, error) {
	if id := strings.TrimSpace(p.Config.Brain.ID); id != "" {
		return id, nil
	}
	if out, err := gitx.Run(p.Root, "rev-parse", "--is-shallow-repository"); err == nil && strings.TrimSpace(out) == "true" {
		return "", apperr.New("E_BRAIN_SHALLOW", apperr.ExitGate, "git fetch --unshallow, or set [brain] id = \"<name>\" in aitk.toml",
			"this is a shallow clone: its first commit, which identifies the project in the vault, is not here")
	}
	out, err := gitx.Run(p.Root, "rev-list", "--max-parents=0", "--first-parent", "HEAD")
	roots := strings.Fields(out)
	if err != nil || len(roots) == 0 {
		return "", apperr.New("E_BRAIN_NO_COMMIT", apperr.ExitGate, "commit first, or set [brain] id = \"<name>\" in aitk.toml",
			"this repository has no commit yet to identify it in the vault")
	}
	root := roots[len(roots)-1]
	if len(root) > 12 {
		root = root[:12]
	}
	return root, nil
}

// ours reports whether a note's aitk_repo is this repository's.
func (v *Vault) ours(repo string) bool { return repo != "" && repo == v.Repo }

// folderFor keeps the project's name as its folder, unless aitk notes of another repository with
// the same name are already there: then the name gets this repository's identity as a suffix. A
// folder that already holds this repository's notes is kept, so a project never moves when
// another one's folder goes away.
func folderFor(v *Vault, name string) string {
	if v.Repo == "" {
		return name
	}
	id := project.Slug(v.Repo, 40)
	sum := sha256.Sum256([]byte(v.Repo))
	candidates := []string{name, name + "-" + id, name + "-" + id + "-" + hex.EncodeToString(sum[:])[:6]}
	free := ""
	for _, c := range candidates {
		ours, other := whoIn(filepath.Join(v.Dir, "aitk", "Projects", c), v)
		if ours && !other {
			return c
		}
		if !other && free == "" {
			free = c
		}
	}
	if free == "" {
		return candidates[len(candidates)-1]
	}
	return free
}

// whoIn reports whether a folder holds aitk notes of this repository and of another one.
func whoIn(dir string, v *Vault) (ours, other bool) {
	seen := 0
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || other {
			return filepath.SkipAll
		}
		if seen++; seen > maxFiles {
			return filepath.SkipAll
		}
		if d.IsDir() || !d.Type().IsRegular() || !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		b, err := readCapped(path)
		if err != nil {
			return nil
		}
		if f, ok := parseFront(normalize(string(b))); ok && f.Schema == Schema && f.Repo != "" {
			if v.ours(f.Repo) {
				ours = true
			} else {
				other = true
			}
		}
		return nil
	})
	return ours, other
}

func projectFolder(p *project.Project) string {
	name := p.Config.Project.Name
	if name == "" {
		name = filepath.Base(p.Root)
	}
	if s := project.Slug(name, 60); s != "" {
		return safeName(s)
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

// safeName keeps a file or folder name usable on Windows, which reserves device names.
func safeName(s string) string {
	base, _, _ := strings.Cut(strings.ToLower(s), ".")
	switch base {
	case "con", "prn", "aux", "nul", "com1", "com2", "com3", "com4", "com5", "com6", "com7", "com8", "com9",
		"lpt1", "lpt2", "lpt3", "lpt4", "lpt5", "lpt6", "lpt7", "lpt8", "lpt9":
		return s + "_"
	}
	return s
}

// readCapped reads a file only if it is no larger than a note can reasonably be.
func readCapped(path string) ([]byte, error) {
	if fi, err := os.Stat(path); err != nil || fi.Size() > maxFileSize {
		return nil, fs.ErrInvalid
	}
	return os.ReadFile(path)
}
