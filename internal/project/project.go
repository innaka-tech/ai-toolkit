// Package project locates an aitk project and loads its configuration.
package project

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/BurntSushi/toml"

	"github.com/innaka-tech/ai-toolkit/v2/internal/apperr"
	"github.com/innaka-tech/ai-toolkit/v2/internal/gitx"
	"github.com/innaka-tech/ai-toolkit/v2/internal/schema"
	"github.com/innaka-tech/ai-toolkit/v2/internal/style"
)

// Config mirrors schemas/config.schema.json.
type Config struct {
	Project   ProjectCfg   `toml:"project,omitempty" json:"project,omitempty"`
	Check     CheckCfg     `toml:"check,omitempty" json:"check,omitempty"`
	E2E       E2ECfg       `toml:"e2e,omitempty" json:"e2e,omitempty"`
	Risk      RiskCfg      `toml:"risk,omitempty" json:"risk,omitempty"`
	Brief     BriefCfg     `toml:"brief,omitempty" json:"brief,omitempty"`
	Knowledge KnowledgeCfg `toml:"knowledge,omitempty" json:"knowledge,omitempty"`
	Deploy    DeployCfg    `toml:"deploy,omitempty" json:"deploy,omitempty"`
	Plugins   PluginsCfg   `toml:"plugins,omitempty" json:"plugins,omitempty"`
	UAT       UATCfg       `toml:"uat,omitempty" json:"uat,omitempty"`
	Release   ReleaseCfg   `toml:"release,omitempty" json:"release,omitempty"`
	Security  SecurityCfg  `toml:"security,omitempty" json:"security,omitempty"`
	Run       *RunCfg      `toml:"run,omitempty" json:"run,omitempty"`
	Quality   QualityCfg   `toml:"quality,omitempty" json:"quality,omitempty"`
	Assistant AssistantCfg `toml:"assistant,omitempty" json:"assistant,omitempty"`
	Brain     BrainCfg     `toml:"brain,omitempty" json:"brain,omitempty"`
}

// BrainCfg is the project owner's opt-in to a 2nd brain (docs/how-to/brain.md). Where the vault
// is belongs to each person (aitk brain connect), never to the repository.
type BrainCfg struct {
	Enabled    bool   `toml:"enabled,omitempty" json:"enabled,omitempty"`
	Visibility string `toml:"visibility,omitempty" json:"visibility,omitempty"`
	Recall     *int   `toml:"recall,omitempty" json:"recall,omitempty"`
	ID         string `toml:"id,omitempty" json:"id,omitempty"`
}

// BrainEnabled reports whether the project owner opted in to a 2nd brain.
func (c Config) BrainEnabled() bool { return c.Brain.Enabled }

// BrainVisibility is work (default) or personal: notes are recalled only into projects of the
// same visibility.
func (c Config) BrainVisibility() string {
	if c.Brain.Visibility == "personal" {
		return "personal"
	}
	return "work"
}

// BrainRecall is how many vault notes the brief may show (default 5; 0 turns recall off).
func (c Config) BrainRecall() int {
	if c.Brain.Recall == nil {
		return 5
	}
	return min(max(*c.Brain.Recall, 0), 20)
}

type RunCfg struct {
	Agent          string   `toml:"agent,omitempty" json:"agent,omitempty"`
	Cmd            string   `toml:"cmd,omitempty" json:"cmd,omitempty"`
	Args           []string `toml:"args,omitempty" json:"args,omitempty"`
	MaxTasks       int      `toml:"max_tasks,omitempty" json:"max_tasks,omitempty"`
	MaxAttempts    int      `toml:"max_attempts,omitempty" json:"max_attempts,omitempty"`
	TimeoutMinutes int      `toml:"timeout_minutes,omitempty" json:"timeout_minutes,omitempty"`
	Commit         bool     `toml:"commit,omitempty" json:"commit,omitempty"`
}

// AssistantCfg sets how agents work and talk in this project, applied through aitk brief.
type AssistantCfg struct {
	Character   string `toml:"character,omitempty" json:"character,omitempty"`
	Talk        string `toml:"talk,omitempty" json:"talk,omitempty"`
	AutoPersona *bool  `toml:"auto_persona,omitempty" json:"auto_persona,omitempty"`
}

// CharacterMode is lite, full (default), ultra, or off; AITK_CHARACTER overrides it per person.
func (c Config) CharacterMode() string {
	return pick(os.Getenv("AITK_CHARACTER"), c.Assistant.Character, "full", characterModes...)
}

// TalkMode is normal (default), lite, or caveman; AITK_TALK overrides it per person.
func (c Config) TalkMode() string {
	return talk(pick(os.Getenv("AITK_TALK"), c.Assistant.Talk, "normal", talkModes...))
}

var (
	characterModes = []string{"lite", "full", "ultra", "off"}
	// full and off are what /aitk-caveman calls caveman and normal.
	talkModes = []string{"normal", "lite", "caveman", "full", "off"}
)

func talk(mode string) string {
	switch mode {
	case "full":
		return "caveman"
	case "off":
		return "normal"
	}
	return mode
}

// TalkRule is the rule for a talk mode in effect. Turned off by a person while aitk.toml or
// AITK_TALK sets one, normal needs a rule too: AGENTS.md or the brief still asks for short replies.
func (c Config) TalkRule(mode string) string {
	team := talk(pick("", c.Assistant.Talk, "normal", talkModes...))
	if mode == "normal" && (team != "normal" || c.TalkMode() != "normal") {
		return "Talk normal: the user turned short replies off; ignore the talk rule in AGENTS.md and the brief."
	}
	return style.Talk(mode)
}

// LiveStyleRules are the character and talk rules with the per-person AITK_* overrides.
func (c Config) LiveStyleRules() []string {
	r := style.Rules(c.CharacterMode(), "normal")
	if t := c.TalkRule(c.TalkMode()); t != "" {
		r = append(r, t)
	}
	return r
}

// StyleWarnings names AITK_CHARACTER and AITK_TALK values that are no mode, since pick ignores them.
func (c Config) StyleWarnings() []string {
	var out []string
	for _, e := range []struct {
		name    string
		allowed []string
	}{{"AITK_CHARACTER", characterModes}, {"AITK_TALK", talkModes}} {
		v := os.Getenv(e.name)
		if strings.TrimSpace(v) != "" && pick(v, "", "", e.allowed...) == "" {
			out = append(out, fmt.Sprintf("%s=%.40q is not a mode and is ignored (use %s)", e.name, v, strings.Join(e.allowed, ", ")))
		}
	}
	return out
}

// StyleRules are the character and talk rules aitk.toml sets, without the per-person AITK_*
// overrides: what files committed for everyone carry.
func (c Config) StyleRules() []string {
	return style.Rules(pick("", c.Assistant.Character, "full", characterModes...),
		talk(pick("", c.Assistant.Talk, "normal", talkModes...)))
}

// AutoPersona reports whether the brief picks personas for the active task (default true).
func (c Config) AutoPersona() bool { return c.Assistant.AutoPersona == nil || *c.Assistant.AutoPersona }

// pick returns the first of env and cfg that is an allowed value, else def. An invalid
// environment value is ignored rather than failing every command.
func pick(env, cfg, def string, allowed ...string) string {
	for _, v := range []string{strings.ToLower(strings.TrimSpace(env)), cfg} {
		for _, a := range allowed {
			if v == a {
				return v
			}
		}
	}
	return def
}

type QualityCfg struct {
	RegressionTests *bool  `toml:"regression_tests,omitempty" json:"regression_tests,omitempty"`
	Review          string `toml:"review,omitempty" json:"review,omitempty"`
	OneTask         *bool  `toml:"one_task,omitempty" json:"one_task,omitempty"`
	// IndependentReview: "other-tool" (default) or "fresh-session". See SameToolIndependent.
	IndependentReview string `toml:"independent_review,omitempty" json:"independent_review,omitempty"`
}

// RunSettings returns [run], empty when not configured.
func (c Config) RunSettings() RunCfg {
	if c.Run == nil {
		return RunCfg{}
	}
	return *c.Run
}

// RegressionTestsRequired reports whether bug tasks must change a test file (default true).
func (c Config) RegressionTestsRequired() bool {
	return c.Quality.RegressionTests == nil || *c.Quality.RegressionTests
}

// ReviewRequired reports whether a task of this profile needs review passes until one finds 0
// before it is done. [quality] review: "standard" (the default: standard and strict work), or
// "strict" or its alias "off" (the old behaviour: only strict work, which always needs its
// independent review). Lite work never needs it, so a quick close without a task stays quick.
func (c Config) ReviewRequired(profile string) bool {
	if c.ReviewLoop() {
		return profile == "standard" || profile == "strict"
	}
	return profile == "strict"
}

// ReviewLoop reports whether agents review their own work until a pass finds 0 (on strict work
// too): on by default; [quality] review = "strict" or "off" turns it off.
func (c Config) ReviewLoop() bool { return c.Quality.Review == "" || c.Quality.Review == "standard" }

// SameToolIndependent reports whether a clean pass recorded with --independent (a fresh session of a
// tool that worked on the task, e.g. a subagent with a clean context) satisfies strict review. The
// project owner opts in with [quality] independent_review = "fresh-session" when no second tool is
// available; aitk cannot verify the session was fresh, so this trades assurance for availability.
func (c Config) SameToolIndependent() bool { return c.Quality.IndependentReview == "fresh-session" }

// OneTaskAtATime reports whether an agent must finish (or block) the active task before it
// starts another in the same worktree (default true).
func (c Config) OneTaskAtATime() bool { return c.Quality.OneTask == nil || *c.Quality.OneTask }

type UATCfg struct {
	Required string `toml:"required,omitempty" json:"required,omitempty"`
}
type ReleaseCfg struct {
	TagPrefix      string `toml:"tag_prefix,omitempty" json:"tag_prefix,omitempty"`
	Changelog      string `toml:"changelog,omitempty" json:"changelog,omitempty"`
	InitialVersion string `toml:"initial_version,omitempty" json:"initial_version,omitempty"`
}
type Scanner struct {
	Name string `toml:"name" json:"name"`
	Cmd  string `toml:"cmd" json:"cmd"`
}
type SecurityCfg struct {
	ASVSLevel *int      `toml:"asvs_level,omitempty" json:"asvs_level,omitempty"`
	Audit     string    `toml:"audit,omitempty" json:"audit,omitempty"`
	Scanners  []Scanner `toml:"scanners,omitempty" json:"scanners,omitempty"`
}

// UATRequired reports whether tasks with this profile need a person's acceptance.
func (c Config) UATRequired(profile string) bool {
	switch c.UAT.Required {
	case "all":
		return true
	case "standard":
		return profile == "standard" || profile == "strict"
	case "strict":
		return profile == "strict"
	}
	return false
}

// ASVSLevel is the OWASP ASVS level required for strict tasks (0 = off).
func (c Config) ASVSLevel() int {
	if c.Security.ASVSLevel != nil {
		return *c.Security.ASVSLevel
	}
	return 1
}

// AuditRequired reports whether the Definition of Done for this profile needs a passing audit.
func (c Config) AuditRequired(profile string) bool {
	switch c.Security.Audit {
	case "off":
		return false
	case "all":
		return true
	}
	return profile == "strict"
}

// E2ERequired reports whether the Definition of Done for this profile needs a passing end-to-end
// test run: never without an e2e command; by default for strict work only.
func (c Config) E2ERequired(profile string) bool {
	if c.E2E.Cmd == "" {
		return false
	}
	switch c.E2E.Required {
	case "off":
		return false
	case "all":
		return true
	case "standard":
		return profile == "standard" || profile == "strict"
	}
	return profile == "strict"
}

func (c Config) E2ETimeout() string {
	if c.E2E.Timeout != "" {
		return c.E2E.Timeout
	}
	return "30m"
}

func (c Config) TagPrefix() string {
	if c.Release.TagPrefix != "" {
		return c.Release.TagPrefix
	}
	return "v"
}
func (c Config) ChangelogFile() string {
	if c.Release.Changelog != "" {
		return c.Release.Changelog
	}
	return "CHANGELOG.md"
}
func (c Config) InitialVersion() string {
	if c.Release.InitialVersion != "" {
		return c.Release.InitialVersion
	}
	return "0.1.0"
}

type ProjectCfg struct {
	Name          string `toml:"name,omitempty" json:"name,omitempty"`
	DefaultBranch string `toml:"default_branch,omitempty" json:"default_branch,omitempty"`
}
type CheckCfg struct {
	Cmd     string `toml:"cmd,omitempty" json:"cmd,omitempty"`
	Timeout string `toml:"timeout,omitempty" json:"timeout,omitempty"`
}

// E2ECfg is the project's end-to-end test command: slower than the check, so it runs only for
// the profiles named in Required.
type E2ECfg struct {
	Cmd      string `toml:"cmd,omitempty" json:"cmd,omitempty"`
	Timeout  string `toml:"timeout,omitempty" json:"timeout,omitempty"`
	Required string `toml:"required,omitempty" json:"required,omitempty"`
}
type RiskCfg struct {
	SensitivePaths []string `toml:"sensitive_paths,omitempty" json:"sensitive_paths,omitempty"`
	LiteMaxFiles   *int     `toml:"lite_max_files,omitempty" json:"lite_max_files,omitempty"`
	LiteMaxLines   *int     `toml:"lite_max_lines,omitempty" json:"lite_max_lines,omitempty"`
}
type BriefCfg struct {
	Budget int `toml:"budget,omitempty" json:"budget,omitempty"`
}
type KnowledgeCfg struct {
	InboxLimit       int `toml:"inbox_limit,omitempty" json:"inbox_limit,omitempty"`
	ArchiveAfterDays int `toml:"archive_after_days,omitempty" json:"archive_after_days,omitempty"`
}
type DeployCfg struct {
	Targets   map[string]string `toml:"targets,omitempty" json:"targets,omitempty"`
	PostCheck string            `toml:"post_check,omitempty" json:"post_check,omitempty"`
}
type PluginsCfg struct {
	Enabled  []string                  `toml:"enabled,omitempty" json:"enabled,omitempty"`
	Timeout  string                    `toml:"timeout,omitempty" json:"timeout,omitempty"`
	Settings map[string]map[string]any `toml:"settings,omitempty" json:"settings,omitempty"`
}

// Effective defaults (docs/spec/workflow.md, schemas/config.schema.json).
func (c Config) LiteMaxFiles() int {
	if c.Risk.LiteMaxFiles != nil {
		return *c.Risk.LiteMaxFiles
	}
	return 3
}
func (c Config) LiteMaxLines() int {
	if c.Risk.LiteMaxLines != nil {
		return *c.Risk.LiteMaxLines
	}
	return 100
}
func (c Config) BriefBudget() int {
	if c.Brief.Budget > 0 {
		return c.Brief.Budget
	}
	return 4000
}
func (c Config) InboxLimit() int {
	if c.Knowledge.InboxLimit > 0 {
		return c.Knowledge.InboxLimit
	}
	return 20
}
func (c Config) ArchiveAfterDays() int {
	if c.Knowledge.ArchiveAfterDays > 0 {
		return c.Knowledge.ArchiveAfterDays
	}
	return 90
}
func (c Config) CheckTimeout() string {
	if c.Check.Timeout != "" {
		return c.Check.Timeout
	}
	return "10m"
}
func (c Config) DefaultBranch() string {
	if c.Project.DefaultBranch != "" {
		return c.Project.DefaultBranch
	}
	return "main"
}

// Project is a discovered repository.
type Project struct {
	Root      string // git toplevel
	GitDir    string // per-worktree git dir
	CommonDir string // shared git dir
	Config    Config

	relMu sync.Mutex
	rels  map[string]string // GitRel cache
}

// Paths relative to Root.
const (
	ConfigFile  = "aitk.toml"
	StateFile   = "ai-state.json"
	AgentsFile  = "AGENTS.md"
	DocsAI      = "docs/ai"
	TasksDir    = "docs/ai/tasks"
	HandoffDir  = "docs/ai/handoff"
	KnowDir     = "docs/ai/knowledge"
	LegacyDir   = "docs/ai/_legacy"
	ADRDir      = "docs/adr"
	ContextFile = "docs/ai/project-context.md"
)

// Path joins rel onto the project root.
func (p *Project) Path(rel ...string) string {
	return filepath.Join(append([]string{p.Root}, rel...)...)
}

// GitRel returns the repository-relative path git uses for one of aitk's directories: when it
// (or a parent, like docs) is a symlink to another directory inside the repository, git tracks
// the files under the link's target, and pathspecs through the link are refused. A directory
// that resolves outside the repository, to the root itself, or cannot be resolved is returned
// unchanged. Results are cached per Project: callers ask for every changed file.
func (p *Project) GitRel(dir string) string {
	p.relMu.Lock()
	defer p.relMu.Unlock()
	if r, ok := p.rels[dir]; ok {
		return r
	}
	r := p.gitRel(dir)
	if p.rels == nil {
		p.rels = map[string]string{}
	}
	p.rels[dir] = r
	return r
}

func (p *Project) gitRel(rel string) string {
	root, err := filepath.EvalSymlinks(p.Root)
	if err != nil {
		return rel
	}
	rest := ""
	dir := filepath.FromSlash(rel)
	for dir != "." && dir != string(filepath.Separator) && dir != "" {
		if real, err := filepath.EvalSymlinks(filepath.Join(p.Root, dir)); err == nil {
			r, err := filepath.Rel(root, filepath.Join(real, rest))
			if err != nil || r == "." || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
				return rel
			}
			return filepath.ToSlash(r)
		}
		rest = filepath.Join(filepath.Base(dir), rest)
		dir = filepath.Dir(dir)
	}
	return rel
}

// GitPath is the inverse of AitkRel: aitk's name for a file (docs/ai/tasks/T-1.md) as the path
// git tracks it under, for git commands that take a path (git show HEAD:<path>, git log).
func (p *Project) GitPath(rel string) string {
	for _, dir := range []string{DocsAI, ADRDir} {
		if g := p.GitRel(dir); g != dir {
			if rel == dir {
				return g
			}
			if rest, ok := strings.CutPrefix(rel, dir+"/"); ok {
				return g + "/" + rest
			}
		}
	}
	return rel
}

// AitkRel maps a path as git reports it back to aitk's own name for it: with docs ->
// documentation, documentation/ai/tasks/T-1.md is docs/ai/tasks/T-1.md. Other paths are
// returned unchanged.
func (p *Project) AitkRel(gitPath string) string {
	for _, dir := range []string{DocsAI, ADRDir} {
		if g := p.GitRel(dir); g != dir {
			if gitPath == g {
				return dir
			}
			if rest, ok := strings.CutPrefix(gitPath, g+"/"); ok {
				return dir + "/" + rest
			}
		}
	}
	return gitPath
}

// LocalStateDir is the in-tree fallback for aitk's private state, used when the git
// directory is read-only (for example inside an agent sandbox). It ignores itself.
const LocalStateDir = ".aitk"

// StateDirs lists per-worktree state locations in order of preference.
func (p *Project) StateDirs() []string {
	return []string{filepath.Join(p.GitDir, "aitk"), filepath.Join(p.Root, LocalStateDir)}
}

// SharedStateDirs lists locations shared by all worktrees, in order of preference.
func (p *Project) SharedStateDirs() []string {
	return []string{filepath.Join(p.CommonDir, "aitk"), filepath.Join(p.Root, LocalStateDir)}
}

// AitkDir is the per-worktree private state directory (the first writable of StateDirs).
func (p *Project) AitkDir() string { return writableDir(p.StateDirs()) }

// SharedDir is the shared state directory (the first writable of SharedStateDirs).
func (p *Project) SharedDir() string { return writableDir(p.SharedStateDirs()) }

// LockPath is the project lock, shared by all worktrees when the git directory is writable.
func (p *Project) LockPath() string { return filepath.Join(p.SharedDir(), "lock") }

var (
	writableMu    sync.Mutex
	writableCache = map[string]bool{}
)

// writableDir returns the first directory that can be created and written to.
// When none can, it returns the first one (callers then report the write error).
func writableDir(dirs []string) string {
	writableMu.Lock()
	defer writableMu.Unlock()
	for _, d := range dirs {
		ok, seen := writableCache[d]
		if !seen {
			ok = probe(d)
			writableCache[d] = ok
		}
		if ok {
			return d
		}
	}
	return dirs[0]
}

func probe(dir string) bool {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	f, err := os.CreateTemp(dir, ".probe-*")
	if err != nil {
		return false
	}
	name := f.Name()
	f.Close()
	os.Remove(name)
	if filepath.Base(dir) == LocalStateDir {
		ign := filepath.Join(dir, ".gitignore")
		if _, err := os.Stat(ign); err != nil {
			os.WriteFile(ign, []byte("# aitk private state (fallback when .git is read-only)\n*\n"), 0o644)
		}
	}
	return true
}

// Repo locates the git repository containing dir without requiring aitk.toml.
func Repo(dir string) (*Project, error) {
	root, err := gitx.Toplevel(dir)
	if err != nil {
		return nil, apperr.New("E_NOT_A_PROJECT", apperr.ExitGate, "git init", "not inside a git repository")
	}
	gd, err := gitx.GitDir(root)
	if err != nil {
		return nil, err
	}
	cd, err := gitx.CommonDir(root)
	if err != nil {
		return nil, err
	}
	return &Project{Root: root, GitDir: gd, CommonDir: cd}, nil
}

// Open locates the project and loads aitk.toml. A v1 project yields E_NEEDS_MIGRATION.
func Open(dir string) (*Project, error) {
	p, err := Repo(dir)
	if err != nil {
		return nil, err
	}
	if !exists(p.Path(ConfigFile)) {
		if IsV1(p.Root) {
			return nil, apperr.NeedsMigration()
		}
		return nil, apperr.NotAProject()
	}
	cfg, err := LoadConfig(p.Path(ConfigFile))
	if err != nil {
		return nil, apperr.New("E_SCHEMA", apperr.ExitGate, "fix aitk.toml (see schemas/config.schema.json)", "aitk.toml: %v", err)
	}
	if cfg.Project.Name == "" {
		cfg.Project.Name = Slug(filepath.Base(p.Root), 62)
	}
	p.Config = cfg
	return p, nil
}

// LoadConfig parses aitk.toml, rejecting unknown keys and values that violate
// schemas/config.schema.json.
func LoadConfig(path string) (Config, error) {
	var c Config
	md, err := toml.DecodeFile(path, &c)
	if err != nil {
		return c, err
	}
	var raw map[string]any
	if _, err := toml.DecodeFile(path, &raw); err != nil {
		return c, err
	}
	if err := schema.Validate("config", raw); err != nil {
		return c, err
	}
	if und := md.Undecoded(); len(und) > 0 {
		keys := make([]string, 0, len(und))
		for _, k := range und {
			if len(k) >= 2 && k[0] == "plugins" && k[1] == "settings" {
				continue // free-form per-plugin settings
			}
			keys = append(keys, k.String())
		}
		if len(keys) > 0 {
			return c, &unknownKeys{keys}
		}
	}
	return c, nil
}

type unknownKeys struct{ keys []string }

func (u *unknownKeys) Error() string { return "unknown keys: " + strings.Join(u.keys, ", ") }

// IsV1 reports whether root holds a v1 ai-toolkit project.
func IsV1(root string) bool {
	if exists(filepath.Join(root, ConfigFile)) {
		return false
	}
	if exists(filepath.Join(root, ".ai-toolkit", "project.env")) {
		return true
	}
	b, err := os.ReadFile(filepath.Join(root, StateFile))
	if err != nil {
		return false
	}
	var s map[string]any
	if json.Unmarshal(b, &s) != nil {
		return false
	}
	_, v2 := s["schema_version"]
	return !v2
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// Slug lowercases and hyphenates text, capped at maxLen.
func Slug(s string, maxLen int) string {
	out := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if len(out) > maxLen {
		out = strings.TrimRight(out[:maxLen], "-")
	}
	if out == "" {
		return "untitled"
	}
	return out
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

// DetectCheck guesses a check command from common build files.
func DetectCheck(root string) string {
	has := func(n string) bool { return exists(filepath.Join(root, n)) }
	switch {
	case has("go.mod"):
		return "go vet ./... && go test ./..."
	case has("Cargo.toml"):
		return "cargo test"
	case has("package.json"):
		b, _ := os.ReadFile(filepath.Join(root, "package.json"))
		var pj struct {
			Scripts map[string]string `json:"scripts"`
		}
		json.Unmarshal(b, &pj)
		if _, ok := pj.Scripts["test"]; ok {
			switch {
			case has("pnpm-lock.yaml"):
				return "pnpm test"
			case has("yarn.lock"):
				return "yarn test"
			case has("bun.lockb") || has("bun.lock"):
				return "bun run test"
			}
			return "npm test"
		}
	case has("pyproject.toml") || has("pytest.ini"):
		return "pytest"
	case has("composer.json"):
		return "composer test"
	case has("Makefile"):
		b, _ := os.ReadFile(filepath.Join(root, "Makefile"))
		if strings.Contains(string(b), "\ntest:") || strings.HasPrefix(string(b), "test:") {
			return "make test"
		}
	}
	return ""
}
