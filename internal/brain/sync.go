package brain

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/innaka-tech/ai-toolkit/v2/internal/adr"
	"github.com/innaka-tech/ai-toolkit/v2/internal/conv"
	"github.com/innaka-tech/ai-toolkit/v2/internal/doc"
	"github.com/innaka-tech/ai-toolkit/v2/internal/fsx"
	"github.com/innaka-tech/ai-toolkit/v2/internal/gitx"
	"github.com/innaka-tech/ai-toolkit/v2/internal/handoff"
	"github.com/innaka-tech/ai-toolkit/v2/internal/knowledge"
	"github.com/innaka-tech/ai-toolkit/v2/internal/project"
	"github.com/innaka-tech/ai-toolkit/v2/internal/secrets"
	"github.com/innaka-tech/ai-toolkit/v2/internal/standards"
	"github.com/innaka-tech/ai-toolkit/v2/internal/task"
	"github.com/innaka-tech/ai-toolkit/v2/internal/textx"
)

// Note types.
const (
	Lesson   = "lesson"
	Decision = "decision"
	Rule     = "rule"
	Sessions = "sessions"
	Blocker  = "blocker"
	Release  = "release"
	Goal     = "goal"
	Incident = "incident"
	Index    = "index"
)

// front is a note's frontmatter, in the order it is written.
type front struct {
	Schema     string   `yaml:"aitk_schema"`
	ID         string   `yaml:"aitk_id"`
	Repo       string   `yaml:"aitk_repo,omitempty"`
	Hash       string   `yaml:"aitk_hash"`
	Type       string   `yaml:"type"`
	Project    string   `yaml:"project"`
	Visibility string   `yaml:"visibility"`
	Status     string   `yaml:"status"`
	State      string   `yaml:"state,omitempty"`
	Date       string   `yaml:"date,omitempty"`
	Task       string   `yaml:"task,omitempty"`
	Source     string   `yaml:"source,omitempty"`
	Tags       []string `yaml:"tags,omitempty"`
}

// note is one rendered item.
type note struct {
	front
	Title string
	Body  string
	Rel   string // path below the project folder, slash-separated
	Raw   string // source text that is not shown as is (raw tags), scanned for secrets too

	name     string // the id as its source writes it, where it is not a file's name
	promoted bool   // a copy below aitk/Global
}

// SyncResult reports what a sync did.
type SyncResult struct {
	Dir       string   `json:"dir"`
	Written   []string `json:"written"`
	Unchanged int      `json:"unchanged"`
	Archived  []string `json:"archived"`
	Moved     []string `json:"moved,omitempty"`
	Conflicts []string `json:"conflicts"`
	Withheld  []string `json:"withheld"`
	Elsewhere []string `json:"elsewhere,omitempty"` // other folders with this repository's notes
	Kept      int      `json:"kept,omitempty"`      // notes not archived because this is not the default branch
	DryRun    bool     `json:"dry_run,omitempty"`
}

// Notes summarises the result for a close.
func (r *SyncResult) Notes() []string {
	var out []string
	if n := len(r.Written) + len(r.Archived); n > 0 {
		out = append(out, fmt.Sprintf("2nd brain: %d notes written, %d archived in %s", len(r.Written), len(r.Archived), r.Dir))
	}
	if len(r.Conflicts) > 0 {
		out = append(out, fmt.Sprintf("2nd brain: %d notes edited by hand are no longer updated (aitk brain status)", len(r.Conflicts)))
	}
	if len(r.Withheld) > 0 {
		out = append(out, fmt.Sprintf("2nd brain: %d notes withheld for secret-like text (aitk brain sync shows which)", len(r.Withheld)))
	}
	return out
}

// Sync renders every verified item and writes what changed below v.ProjectDir().
func Sync(p *project.Project, v *Vault, dry bool) (*SyncResult, error) {
	res := &SyncResult{Dir: v.ProjectDir(), Written: []string{}, Archived: []string{}, Conflicts: []string{}, Withheld: []string{}, DryRun: dry}
	notes, err := collect(p, v)
	if err != nil {
		return nil, err
	}
	// Withhold anything with secret-like text before it can leave the repository.
	var keep []*note
	for _, n := range notes {
		if rule := secretIn(n); rule != "" {
			id, why := withheldAs(n)
			res.Withheld = append(res.Withheld, id+" ("+rule+"): "+why)
			continue
		}
		keep = append(keep, n)
	}
	keep = append(keep, indexNote(v, keep))
	root := v.ProjectDir()
	if err := noLinks(v, root); err != nil {
		return nil, err
	}
	existing, err := scan(v, root)
	if err != nil {
		return nil, err
	}
	want := map[string]bool{}
	for _, n := range keep {
		want[n.ID] = true
	}
	for _, n := range keep {
		text := render(n)
		path := filepath.Join(root, filepath.FromSlash(n.Rel))
		if !within(path, root) {
			return nil, fmt.Errorf("refusing to write %s: it leads outside %s", n.Rel, root)
		}
		if err := noLinks(v, filepath.Dir(path)); err != nil {
			return nil, err
		}
		cur, err := os.ReadFile(path)
		switch {
		case err == nil && normalize(string(cur)) == text:
			res.Unchanged++
			continue
		case err == nil && !clean(v, string(cur), n.ID):
			// An unchanged note of this repository with another id (its id changed, its file name
			// did not) is replaced; it is rebuilt from the repository if still wanted. Anything
			// else is a person's file or edit: leave it.
			f, ok := parseFront(normalize(string(cur)))
			if !ok || f.Schema != Schema || !clean(v, string(cur), f.ID) {
				res.Conflicts = append(res.Conflicts, n.Rel)
				continue
			}
			existing.drop(f.ID, path)
		case err != nil && !os.IsNotExist(err):
			return nil, err
		}
		// The same note at another path (its title changed): move it if nobody edited it. Several
		// copies mean a person copied it: leave them all alone.
		var moveFrom string
		if olds := existing.byID[n.ID]; len(olds) == 1 && !samePath(olds[0].path, path) {
			if !olds[0].clean {
				res.Conflicts = append(res.Conflicts, olds[0].shown(root))
				continue
			}
			moveFrom = olds[0].path
		}
		if !dry {
			if err := fsx.WriteFile(path, []byte(text), 0o644); err != nil {
				return nil, err
			}
			if moveFrom != "" { // only once the note is safe at its new path
				if err := os.Remove(moveFrom); err != nil && !os.IsNotExist(err) {
					return nil, existing.byID[n.ID][0].failed(root, err)
				}
			}
		}
		if moveFrom != "" {
			res.Moved = append(res.Moved, existing.byID[n.ID][0].shown(root)+" → "+n.Rel)
		}
		res.Written = append(res.Written, n.Rel)
	}
	// Archive what aitk wrote before whose source is gone; never touch an edited note. Only the
	// default branch decides what is gone: another branch (a task worktree) may just not have it.
	onDefault := gitx.Branch(p.Root) == p.Config.DefaultBranch()
	for id, olds := range existing.byID {
		if want[id] {
			continue
		}
		if !onDefault {
			for _, o := range olds {
				if o.status != "archived" {
					res.Kept++
				}
			}
			continue
		}
		for _, old := range olds {
			if err := archive(root, old, dry, res); err != nil {
				return nil, err
			}
		}
	}
	// This repository's notes in another folder (the project was renamed): reported, never
	// changed, since repositories that share history look the same without [brain] id.
	res.Elsewhere = elsewhere(v, root)
	sort.Strings(res.Archived)
	sort.Strings(res.Conflicts)
	return res, nil
}

// elsewhere lists the other project folders that hold unchanged notes of this repository.
func elsewhere(v *Vault, root string) []string {
	projects := filepath.Dir(root)
	entries, err := os.ReadDir(projects)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		dir := filepath.Join(projects, e.Name())
		if !e.IsDir() || samePath(dir, root) || strings.HasPrefix(e.Name(), ".") {
			continue
		}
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
			if b, err := readCapped(path); err == nil {
				if f, ok := parseFront(normalize(string(b))); ok && f.Schema == Schema && v.ours(f.Repo) && clean(v, string(b), f.ID) {
					found = true
				}
			}
			return nil
		})
		if found {
			out = append(out, "aitk/Projects/"+e.Name())
		}
	}
	return out
}

// archive marks a note whose source is gone as archived, unless a person edited it.
func archive(root string, old existingNote, dry bool, res *SyncResult) error {
	if old.status == "archived" {
		return nil
	}
	if !old.clean {
		res.Conflicts = append(res.Conflicts, old.shown(root))
		return nil
	}
	b, err := os.ReadFile(old.path)
	if err != nil {
		return nil
	}
	text := rehash(inFront(normalize(string(b)), func(f string) string { return statusRe.ReplaceAllString(f, "${1}archived") }))
	if !dry {
		if err := fsx.WriteFile(old.path, []byte(text), 0o644); err != nil {
			return old.failed(root, err)
		}
	}
	res.Archived = append(res.Archived, old.shown(root))
	return nil
}

// samePath compares paths the way the file system does (case-insensitive on macOS and Windows).
func samePath(a, b string) bool {
	if runtime.GOOS == "darwin" || runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func rel(root, path string) string {
	r, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(r)
}

// insideVault refuses to write where a link would lead out of the vault.
func insideVault(v *Vault, dir string) error {
	// Resolve the deepest part that exists: the rest is created below it.
	probe := dir
	for {
		if _, err := os.Lstat(probe); err == nil {
			break
		}
		parent := filepath.Dir(probe)
		if parent == probe {
			break
		}
		probe = parent
	}
	resolved, err := filepath.EvalSymlinks(probe)
	if err != nil || !within(resolved, v.Dir) {
		return fmt.Errorf("refusing to write %s: it leads outside the vault %s", dir, v.Dir)
	}
	return nil
}

// noLinks keeps every write inside aitk's own folders: the folder must be inside the vault, and
// no part of it below <vault>/aitk may be a link (a link would send notes elsewhere, where the
// scan never sees them again to move or archive them).
func noLinks(v *Vault, dir string) error {
	if err := insideVault(v, dir); err != nil {
		return err
	}
	base := filepath.Join(v.Dir, "aitk")
	rel, err := filepath.Rel(base, dir)
	if err != nil || strings.HasPrefix(rel, "..") {
		return fmt.Errorf("refusing to write %s: it is not below %s", dir, base)
	}
	cur := base
	parts := []string{"."}
	if rel != "." {
		parts = append(parts, strings.Split(rel, string(filepath.Separator))...)
	}
	for _, part := range parts {
		cur = filepath.Join(cur, part)
		info, err := os.Lstat(cur)
		if os.IsNotExist(err) {
			return nil // created below as a real folder
		}
		if err != nil {
			return err
		}
		if info.Mode()&fs.ModeSymlink != 0 || !info.IsDir() {
			return fmt.Errorf("refusing to write through %s: it is a link or not a folder; make it a plain folder", cur)
		}
	}
	return nil
}

// ---------- the verified items ----------

func collect(p *project.Project, v *Vault) ([]*note, error) {
	var out []*note
	base := func(typ, id string) front {
		return front{Schema: Schema, ID: v.Project + "/" + id, Repo: v.Repo, Type: typ, Project: v.Project, Visibility: v.Visibility, Status: "active"}
	}
	// Lessons: filed knowledge, and knowledge recorded at close that still waits in the inbox
	// (close writes its task and no source). Entries a person added or typed by hand stay out
	// until compact files them.
	lessons := map[string]*note{}
	for _, e := range knowledge.LoadAll(p) {
		inInbox := strings.HasSuffix(e.File, "/_inbox.md")
		if inInbox && (e.Source != "" || e.Task == "") {
			continue
		}
		sum := sha256.Sum256([]byte(knowledge.Normalize(e.Text)))
		id := hex.EncodeToString(sum[:])[:10]
		title := titleOf(e.Text)
		n := &note{front: base(Lesson, "lesson/"+id), Title: title, Body: strings.TrimSpace(e.Text)}
		n.Date, n.Task, n.Source = e.Date, e.Task, e.File
		n.Tags = tags(v.Project, Lesson, append([]string{e.Topic}, e.Tags...)...)
		n.Raw = strings.Join(e.Tags, " ")
		n.Rel = "Lessons/" + slugOr(title, "lesson") + "-" + id[:6] + ".md"
		// The same finding twice (two topics, or filed and recorded again at close): one note, from
		// the filed entry (the first topic file by name), with every tag.
		if prev, ok := lessons[id]; ok {
			n.Tags = tags(v.Project, Lesson, append(prev.Tags, n.Tags...)...)
			n.Raw = strings.TrimSpace(prev.Raw + " " + n.Raw)
			if inInbox || (!strings.HasSuffix(prev.Source, "/_inbox.md") && prev.Source < n.Source) {
				prev.Tags, prev.Raw = n.Tags, n.Raw
				continue
			}
			*prev = *n
			continue
		}
		lessons[id] = n
		out = append(out, n)
	}
	// Decisions: ADRs that were decided (accepted, rejected, deprecated, superseded).
	for _, r := range adr.List(p) {
		state := strings.ToLower(strings.Fields(r.Status + " -")[0])
		if !decided(state) {
			continue
		}
		b, err := os.ReadFile(p.Path(r.File))
		if err != nil {
			continue
		}
		_, body, _ := doc.Split(string(b))
		id := fmt.Sprintf("adr-%04d", r.Number)
		n := &note{front: base(Decision, "decision/"+id), Title: fmt.Sprintf("ADR-%04d: %s", r.Number, r.Title), Body: dropHeading(body)}
		n.State, n.Date, n.Source = state, r.Date, r.File
		n.Tags = tags(v.Project, Decision, state)
		n.Rel = "Decisions/" + id + "-" + slugOr(r.Title, "decision") + ".md"
		out = append(out, n)
	}
	// Rules: the project's conventions and its own standards.
	if lines, unfilled, exists := conv.Lines(p, 1000); exists && !unfilled && len(lines) > 0 {
		n := &note{front: base(Rule, "rule/conventions"), Title: "Conventions", Body: strings.Join(lines, "\n")}
		n.Source, n.Tags, n.Rel = conv.File, tags(v.Project, Rule, "conventions"), "Rules/conventions.md"
		out = append(out, n)
	}
	if files, err := os.ReadDir(p.Path(standards.ProjectDir)); err == nil {
		for _, f := range files {
			if f.IsDir() || !strings.HasSuffix(f.Name(), ".md") {
				continue
			}
			topic := strings.TrimSuffix(f.Name(), ".md")
			if project.Slug(topic, 60) == "" {
				continue // no usable name: it would collide with another such file
			}
			src := standards.ProjectDir + "/" + f.Name()
			b, err := os.ReadFile(p.Path(src))
			if err != nil || strings.TrimSpace(string(b)) == "" {
				continue
			}
			text := normalize(string(b))
			_, body, ok := doc.Split(text)
			if !ok {
				body = text
			}
			n := &note{front: base(Rule, "rule/standard-"+project.Slug(topic, 60)), Title: "Standard: " + topic, Body: dropHeading(body)}
			n.Source, n.Tags, n.Rel = src, tags(v.Project, Rule, "standard"), "Rules/standard-"+slugOr(topic, "standard")+".md"
			out = append(out, n)
		}
	}
	// Sessions: finished work, one note per month, oldest first.
	hs := handoff.List(p)
	months := map[string][]*handoff.Handoff{}
	for _, h := range hs {
		if h.Outcome == "done" && h.Task != "" && dayRe.MatchString(h.At) {
			months[h.At[:7]] = append(months[h.At[:7]], h)
		}
	}
	for m, list := range months {
		sort.SliceStable(list, func(i, j int) bool { return list[i].At < list[j].At })
		var b strings.Builder
		var raw []string // on lines of their own for the secret scan
		for _, h := range list {
			head, summary, lines := splitHandoff(h.Body)
			raw = append(raw, lines)
			fmt.Fprintf(&b, "- %s · %s · %s", h.At[:10], h.Task, head)
			if summary != "" {
				b.WriteString(": " + summary)
			}
			b.WriteString("\n")
		}
		n := &note{front: base(Sessions, "sessions/"+m), Title: "Sessions " + m, Body: strings.TrimSpace(b.String())}
		n.Date, n.Tags, n.Rel = list[len(list)-1].At[:10], tags(v.Project, Sessions), "Sessions/"+m+".md"
		n.Raw = strings.Join(raw, "\n")
		out = append(out, n)
	}
	// Blockers: tasks that are blocked now, with the latest handoff that explains why.
	tasks, _ := task.List(p)
	for _, t := range tasks {
		if t.Status != task.Blocked || !idRe.MatchString(t.ID) {
			continue // ids come from committed files: only a valid one may name a note
		}
		why, raw := "", ""
		for _, h := range hs { // newest first
			if strings.EqualFold(h.Task, t.ID) {
				_, why, raw = splitHandoff(h.Body)
				break
			}
		}
		if why == "" {
			why = "Blocked; see " + t.File + "."
		}
		n := &note{front: base(Blocker, "blocker/"+strings.ToLower(t.ID)), Title: "Blocked: " + t.Title, Body: why, Raw: raw}
		n.State, n.Task, n.Source, n.name = "open", t.ID, t.File, t.ID
		if len(t.Updated) >= 10 {
			n.Date = t.Updated[:10]
		}
		n.Tags = tags(v.Project, Blocker)
		n.Rel = "Blockers/" + safeName(strings.ToLower(t.ID)) + ".md"
		out = append(out, n)
	}
	// Goals, with their tasks.
	gs, err := goals(p)
	if err != nil {
		return nil, err
	}
	for _, g := range gs {
		if !goalRe.MatchString(g.ID) {
			continue // ids come from a committed file: only a valid one may name a note
		}
		id := strings.ToLower(g.ID)
		n := &note{front: base(Goal, "goal/"+id), Title: "Goal " + g.ID + ": " + g.Title, Body: goalBody(g, tasks)}
		n.State, n.Source, n.Tags = clip(g.Status, 40), project.StateFile, tags(v.Project, Goal, g.Status)
		n.Rel, n.name = "Goals/"+slugOr(id, "goal")+".md", g.ID
		for _, t := range tasks {
			if strings.EqualFold(t.Goal, g.ID) && t.Status != task.Cancelled {
				n.Raw += t.Title + "\n"
			}
		}
		out = append(out, n)
	}
	// Releases: the dated sections of the changelog.
	for _, r := range releases(p) {
		n := &note{front: base(Release, "release/"+strings.ToLower(r.version)), Title: "Release " + r.version, Body: r.body}
		if r.yanked {
			n.Title += " (yanked)"
		}
		n.Date, n.Source, n.Tags = r.date, p.Config.ChangelogFile(), tags(v.Project, Release)
		n.Rel, n.name = "Releases/"+slugOr(r.version, "release")+".md", r.version
		out = append(out, n)
	}
	// Incidents: post-deploy checks that failed.
	for _, in := range incidents(p) {
		stem := strings.TrimSuffix(filepath.Base(in.file), ".md")
		n := &note{front: base(Incident, "incident/"+strings.ToLower(stem)), Title: in.title, Body: in.body}
		n.State, n.Date, n.Source, n.Tags = in.Status, in.At[:10], in.file, tags(v.Project, Incident, in.Status, in.Target)
		n.Raw = in.Target + " " + in.Commit
		n.Rel = "Incidents/" + safeName(slugOr(stem, "incident")) + ".md"
		out = append(out, n)
	}
	for _, n := range out {
		n.Title = clip(n.Title, 300) // one line: a title must not add headings to its note or the index
	}
	// Two sources with one id (two ADRs numbered alike on parallel branches, standards whose names
	// slug alike) each get an id of their own, from their source file, whatever their order.
	ids := map[string]int{}
	for _, n := range out {
		ids[n.ID]++
	}
	for _, n := range out {
		if ids[n.ID] > 1 {
			sum := sha256.Sum256([]byte(n.Source))
			n.ID += "-" + hex.EncodeToString(sum[:])[:6]
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Rel < out[j].Rel })
	// Two items that shorten to the same file name each keep their own note.
	seenRel := map[string]bool{}
	for _, n := range out {
		key := strings.ToLower(n.Rel)
		if seenRel[key] {
			sum := sha256.Sum256([]byte(n.ID))
			n.Rel = strings.TrimSuffix(n.Rel, ".md") + "-" + hex.EncodeToString(sum[:])[:6] + ".md"
		}
		seenRel[strings.ToLower(n.Rel)] = true
	}
	return out, nil
}

func decided(state string) bool {
	switch state {
	case "accepted", "rejected", "deprecated", "superseded":
		return true
	}
	return false
}

var headingRe = regexp.MustCompile(`^#{1,6}\s+`)

// Values from repository files that become paths must have these shapes (schemas/task.schema.json).
var (
	idRe  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]{0,31}$`)
	dayRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}`)
)

func dropHeading(body string) string {
	body = strings.TrimSpace(body)
	if first, rest, ok := strings.Cut(body, "\n"); ok && headingRe.MatchString(first) {
		return strings.TrimSpace(rest)
	} else if headingRe.MatchString(body) && !ok {
		return ""
	}
	return body
}

// splitHandoff returns a handoff body's heading and its first paragraph.
func splitHandoff(body string) (head, summary, raw string) {
	body = strings.TrimSpace(body)
	first, rest, _ := strings.Cut(body, "\n")
	head = strings.TrimSpace(headingRe.ReplaceAllString(first, ""))
	para, _, _ := strings.Cut(strings.TrimSpace(rest), "\n\n")
	summary = textx.Truncate(strings.Join(strings.Fields(para), " "), 300)
	raw = head // and the lines the summary shows, unjoined for the secret scan
	seen := 0
	for _, l := range strings.Split(para, "\n") {
		if seen >= 300 {
			break
		}
		raw += "\n" + l
		if words := strings.Fields(l); len(words) > 0 {
			seen += len([]rune(strings.Join(words, " "))) + 1
		}
	}
	return head, summary, raw
}

// titleOf takes a lesson's first clause and shortens it on a word boundary.
func titleOf(text string) string {
	line := strings.TrimSpace(textx.FirstLine(text))
	for _, sep := range []string{". ", "; ", ": "} {
		if i := strings.Index(line, sep); i > 20 {
			line = line[:i]
		}
	}
	line = strings.TrimRight(line, ".;: ")
	if r := []rune(line); len(r) > 80 {
		cut := string(r[:80])
		if i := strings.LastIndex(cut, " "); i > 40 {
			cut = cut[:i]
		}
		line = strings.TrimRight(cut, ",;:( ") + "…"
	}
	return line
}

func slugOr(s, def string) string {
	if v := project.Slug(s, 50); v != "" {
		return v
	}
	return def
}

func tags(proj, typ string, extra ...string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range append([]string{"aitk", proj, typ}, extra...) {
		if strings.TrimSpace(t) == "" {
			continue
		}
		if t = project.Slug(t, 40); !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out
}

// pathLines are the lines to scan for a path: the whole, and each part without .md,
// with and without its number (0001-). A rule for KEY=value looks at the start of a line, and takes "value.md" for code (a.b).
func pathLines(path string) []string {
	out := []string{path}
	for _, s := range strings.Split(path, "/") {
		if n := len(s) - len(".md"); n > 0 && strings.EqualFold(s[n:], ".md") {
			s = s[:n]
		}
		out = append(out, s, strings.TrimLeft(s, "0123456789-_. "))
	}
	return secrets.Lines(strings.Join(out, "\n")) // a name can hold a line break
}

// pathSecret returns the first secret rule a path trips, or "".
func pathSecret(path string) string {
	for i, l := range pathLines(path) {
		if f := secrets.ScanLine("path", i+1, l); len(f) > 0 {
			return f[0].Rule
		}
	}
	return ""
}

// namedAfterSource are the kinds whose id and file name come from the name of their source file.
func namedAfterSource(typ string) bool { return typ == Rule || typ == Incident }

// withheldAs names a withheld note in messages: its id, unless that holds the secret, and what to
// change. Some notes are built from more than their source file, so the advice names those too.
func withheldAs(n *note) (id, why string) {
	id = n.ID
	inPath := pathSecret(n.Source) != ""
	if inPath && namedAfterSource(n.Type) || pathSecret(n.name) != "" {
		sum := sha256.Sum256([]byte(n.Source + "\n" + n.ID))
		id = n.Project + "/" + n.Type + "/withheld-" + hex.EncodeToString(sum[:3])
	}
	if inPath {
		dir := path.Dir(n.Source)
		for pathSecret(dir) != "" {
			dir = path.Dir(dir)
		}
		return id, "rename a file in " + dir + " (or a folder below it): its name has the secret"
	}
	from := n.Source
	switch n.Type {
	case Sessions:
		from = "a handoff of " + strings.TrimPrefix(n.Title, "Sessions ") + " in " + project.DocsAI + "/handoff"
	case Blocker:
		from += " or the task's last handoff"
	case Goal:
		from += " or the title of one of the goal's tasks"
	case Lesson:
		from += " or another knowledge file with the same finding"
	}
	return id, "remove the secret from " + from
}

// titleSecret reports whether a title has a secret, also behind aitk's prefix ("ADR-0001: KEY=value":
// rules look at the start of a line).
func titleSecret(title string) bool {
	_, bare, _ := strings.Cut(title, ": ")
	return pathSecret(title) != "" || linesSecret(title+"\n"+bare) != ""
}

func linesSecret(text string) string {
	for i, l := range secrets.Lines(text) {
		if f := secrets.ScanLine("text", i+1, l); len(f) > 0 {
			return f[0].Rule
		}
	}
	return ""
}

// joinedSecret looks for a secret of one to three words anywhere in a text whose lines were joined:
// some rules need the value to end the line.
func joinedSecret(text string) bool {
	words := strings.Fields(text)
	for i := range words {
		for n := 1; n <= 3 && i+n <= len(words); n++ {
			if linesSecret(strings.Join(words[i:i+n], " ")) != "" {
				return true
			}
		}
	}
	return false
}

// nameHidden reports whether the file name of a note in the vault may hold a secret. Older versions
// wrote such notes: a rule or incident is named after its source, a lesson or decision after its title.
func nameHidden(f front, text string) bool {
	switch f.Type {
	case Rule, Incident:
		return pathSecret(f.Source) != ""
	case Lesson, Decision:
		_, body, _ := doc.Split(text)
		title, _ := titleAndBody(body, "")
		return titleSecret(title) || linesSecret(body) != ""
	}
	return false
}

var (
	adrNameRe = regexp.MustCompile(`^adr-\d{4,}`)
	hashEndRe = regexp.MustCompile(`-[0-9a-f]{6}\.md$`)
)

// hiddenPath is a note's path for a message without the part of its name that can hold a secret.
// An ADR's number stays, and the hash that ends the name of a lesson and of a promoted copy.
func hiddenPath(at, typ string) string {
	base, promoted := path.Base(at), strings.HasPrefix(at, "aitk/Global/")
	if promoted && typ == Decision {
		return at // named after its number only
	}
	s := path.Dir(at) + "/" + adrNameRe.FindString(base) + "(name withheld: it has a secret)"
	if promoted || typ == Lesson {
		s += hashEndRe.FindString(base)
	}
	return s
}

// secretIn returns the first secret rule a note's text trips, or "".
func secretIn(n *note) string {
	_, bare, _ := strings.Cut(n.Title, ": ") // see titleSecret
	all := strings.Join([]string{n.Title, bare, n.Body, n.Task, strings.Join(pathLines(n.Source), "\n"), n.State, n.Date, strings.Join(n.Tags, " "), n.Raw}, "\n")
	for i, l := range secrets.Lines(all) {
		if f := secrets.ScanLine(n.Rel, i+1, l); len(f) > 0 {
			return f[0].Rule
		}
	}
	return ""
}

func indexNote(v *Vault, notes []*note) *note {
	sections := []struct{ typ, title string }{
		{Decision, "Decisions"}, {Rule, "Rules"}, {Lesson, "Lessons"}, {Goal, "Goals"}, {Blocker, "Blocked"}, {Incident, "Incidents"}, {Release, "Releases"}, {Sessions, "Sessions"},
	}
	var b strings.Builder
	b.WriteString("What aitk verified in this project. Each note links back to its source in the repository.\n")
	for _, s := range sections {
		var lines []string
		list := append([]*note{}, notes...)
		if s.typ == Release || s.typ == Incident { // newest first
			sort.SliceStable(list, func(i, j int) bool { return list[i].Date > list[j].Date })
		}
		for _, n := range list {
			if n.Type == s.typ {
				lines = append(lines, fmt.Sprintf("- [[%s|%s]]", link(v, n.Rel), strings.NewReplacer("|", "/", "[", "(", "]", ")").Replace(n.Title)))
			}
		}
		if len(lines) == 0 {
			continue
		}
		if s.typ == Sessions {
			sort.Sort(sort.Reverse(sort.StringSlice(lines)))
		}
		fmt.Fprintf(&b, "\n## %s\n\n%s\n", s.title, strings.Join(lines, "\n"))
	}
	n := &note{front: front{Schema: Schema, ID: v.Project + "/index", Repo: v.Repo, Type: Index, Project: v.Project, Visibility: v.Visibility, Status: "active", Tags: tags(v.Project, Index)}, Title: v.Project, Body: strings.TrimSpace(b.String())}
	n.Rel = v.Project + ".md"
	return n
}

// link is a wikilink target from the vault root, so it never resolves to another note.
func link(v *Vault, rel string) string {
	return "aitk/Projects/" + v.Project + "/" + strings.TrimSuffix(rel, ".md")
}

// ---------- files ----------

var hashRe = regexp.MustCompile(`(?m)^aitk_hash: .*$`)
var statusRe = regexp.MustCompile(`(?m)^(status: ).*$`)

func render(n *note) string {
	n.Hash = ""
	return rehash(normalize(renderWith(n)))
}

func renderWith(n *note) string {
	var fm strings.Builder
	enc := yaml.NewEncoder(&fm)
	enc.SetIndent(2)
	enc.Encode(n.front)
	enc.Close()
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString(fm.String())
	b.WriteString("---\n\n# " + n.Title + "\n")
	if n.Body != "" {
		b.WriteString("\n" + n.Body + "\n")
	}
	if n.promoted {
		fmt.Fprintf(&b, "\n---\n\nFrom [[aitk/Projects/%s/%s|%s]], promoted by a person. This is a copy: promote it again after a change, delete this file to take it back.\n", n.Project, n.Project, n.Project)
	} else if n.Type != Index {
		fmt.Fprintf(&b, "\n---\n\nFrom [[aitk/Projects/%s/%s|%s]], kept by aitk from the repository. Editing this note stops aitk from updating it.\n", n.Project, n.Project, n.Project)
	}
	return b.String()
}

// rehash sets aitk_hash to the hash of the note with an empty aitk_hash.
func rehash(text string) string {
	blank := inFront(text, func(f string) string { return hashRe.ReplaceAllString(f, `aitk_hash: ""`) })
	sum := sha256.Sum256([]byte(blank))
	return inFront(blank, func(f string) string {
		return hashRe.ReplaceAllString(f, "aitk_hash: "+hex.EncodeToString(sum[:])[:16])
	})
}

// inFront applies change to the frontmatter only: a note's text is never rewritten, even when
// it contains lines that look like frontmatter.
func inFront(text string, change func(string) string) string {
	if !strings.HasPrefix(text, "---\n") {
		return text
	}
	end := strings.Index(text[4:], "\n---\n")
	if end < 0 {
		return text
	}
	end += 4
	return text[:4] + change(text[4:end]) + text[end:]
}

func normalize(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

// clean reports whether a file is a note aitk wrote for id and nobody changed since.
func clean(v *Vault, text, id string) bool {
	text = normalize(text)
	f, ok := parseFront(text)
	if !ok || f.Schema != Schema || f.ID != id || !v.ours(f.Repo) || f.Hash == "" {
		return false
	}
	return rehash(text) == text
}

func parseFront(text string) (front, bool) {
	var f front
	fm, _, ok := doc.Split(text)
	if !ok || yaml.Unmarshal([]byte(fm), &f) != nil {
		return f, false
	}
	return f, true
}

type existingNote struct {
	path   string
	status string
	typ    string
	hidden bool // its name may hold a secret
	clean  bool
}

// shown is the note's path for a message. See hiddenPath.
func (e existingNote) shown(root string) string {
	if e.hidden {
		return hiddenPath(rel(root, e.path), e.typ)
	}
	return rel(root, e.path)
}

// failed is a file error about the note, without a name that shown hides.
func (e existingNote) failed(root string, err error) error {
	if !e.hidden {
		return err
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	} else {
		err = errors.New("the file cannot be changed")
	}
	return fmt.Errorf("%s: %w", e.shown(root), err)
}

type existingSet struct{ byID map[string][]existingNote }

// drop forgets a note that is being replaced, so it is not archived after it was rewritten.
func (e existingSet) drop(id, path string) {
	olds := e.byID[id][:0:0]
	for _, o := range e.byID[id] {
		if !samePath(o.path, path) {
			olds = append(olds, o)
		}
	}
	e.byID[id] = olds
}

// scan finds the notes aitk wrote for this project. Files without aitk's frontmatter are a
// person's own and are never touched.
func scan(v *Vault, root string) (existingSet, error) {
	set := existingSet{byID: map[string][]existingNote{}}
	prefix := v.Project + "/"
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return filepath.SkipAll
			}
			return err
		}
		if d.IsDir() {
			if path != root && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		f, ok := parseFront(normalize(string(b)))
		if !ok || f.Schema != Schema || !strings.HasPrefix(f.ID, prefix) || !v.ours(f.Repo) {
			return nil // a person's file, or a note of another repository: never ours to change
		}
		set.byID[f.ID] = append(set.byID[f.ID], existingNote{path: path, status: f.Status, typ: f.Type, hidden: nameHidden(f, normalize(string(b))), clean: clean(v, string(b), f.ID)})
		return nil
	})
	return set, err
}
