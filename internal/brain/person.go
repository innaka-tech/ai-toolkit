package brain

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/innaka-tech/ai-toolkit/v2/internal/apperr"
	"github.com/innaka-tech/ai-toolkit/v2/internal/doc"
	"github.com/innaka-tech/ai-toolkit/v2/internal/fsx"
	"github.com/innaka-tech/ai-toolkit/v2/internal/gitx"
	"github.com/innaka-tech/ai-toolkit/v2/internal/knowledge"
	"github.com/innaka-tech/ai-toolkit/v2/internal/project"
	"github.com/innaka-tech/ai-toolkit/v2/internal/secrets"
)

// What only a person decides (ADR-0012): which of a project's notes every project may see, and
// which hand-written note becomes this project's knowledge. The callers refuse AI agents.

// everywhere is the visibility of a promoted note. It counts only below aitk/Global.
const everywhere = "all"

func (v *Vault) globalDir() string { return filepath.Join(v.Dir, "aitk", "Global") }

// Promotion is a note a person can promote, or did.
type Promotion struct {
	ID       string   `json:"id"` // lesson/…, rule/… or decision/…, without the project
	Type     string   `json:"type"`
	Title    string   `json:"title"`
	State    string   `json:"state,omitempty"` // of its copy in aitk/Global; empty: there is none
	Path     string   `json:"path,omitempty"`  // of that copy, relative to the vault
	DryRun   bool     `json:"dry_run,omitempty"`
	Written  bool     `json:"written,omitempty"` // this call wrote (in a dry run: would write) the copy
	Warnings []string `json:"-"`
}

// States of a copy.
const (
	Promoted = "promoted"
	Outdated = "outdated" // the repository changed since: promote again
	Edited   = "edited"   // by a person: neither recalled nor overwritten
	Renamed  = "renamed"  // from this repository under another project name, or from the same starter
	Withheld = "withheld" // the note has secret-like text: the title says what to change
	Orphan   = "orphan"   // nothing in the repository matches it any more (a lesson's id follows its text)
)

// shortID is a note's id without the project, which a rename changes.
func shortID(id string) string {
	_, short, _ := strings.Cut(id, "/")
	return short
}

// globalRel is the one place of a promoted note below aitk/Global. A decision or rule keeps it
// when its title changes, so promoting again rewrites the file and never has to move or delete
// one. The same note anywhere else is a person's own copy: it is neither recalled nor touched.
func globalRel(f front, title string) string {
	id := shortID(f.ID)
	sum := sha256.Sum256([]byte(f.Repo + "\n" + id))
	_, name, _ := strings.Cut(id, "/")
	if f.Type == Lesson { // its id is a hash; its title says more
		name = title
	}
	return map[string]string{Lesson: "Lessons/", Rule: "Rules/", Decision: "Decisions/"}[f.Type] + slugOr(name, "note") + "-" + hex.EncodeToString(sum[:])[:6] + ".md"
}

type globalCopy struct {
	path, text, title string
	front             front
	clean             bool
}

// globalCopies finds this repository's promoted notes, by id without the project.
func globalCopies(v *Vault) (map[string]globalCopy, error) {
	root := v.globalDir()
	if err := noLinks(v, root); err != nil {
		return nil, err
	}
	out := map[string]globalCopy{}
	err := filepath.WalkDir(root, func(at string, d fs.DirEntry, err error) error {
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if d.IsDir() && at != root && strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		if !d.Type().IsRegular() || !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		b, err := readCapped(at)
		if err != nil {
			return nil
		}
		text := normalize(string(b))
		f, ok := parseFront(text)
		if !ok || f.Schema != Schema || !v.ours(f.Repo) {
			return nil
		}
		_, body, _ := doc.Split(text)
		title, _ := titleAndBody(body, d.Name())
		c := globalCopy{path: at, text: text, title: clip(title, 300), front: f, clean: clean(v, text, f.ID)}
		own := filepath.Join(root, filepath.FromSlash(globalRel(f, title)))
		if samePath(at, own) {
			out[shortID(f.ID)] = c
		} else if _, found := out[shortID(f.ID)]; !found && f.Type == Lesson && !c.clean &&
			samePath(filepath.Dir(at), filepath.Dir(own)) && strings.HasSuffix(at, own[len(own)-10:]) {
			out[shortID(f.ID)] = c // a lesson's file is named after its title: an edited heading is still that copy
		}
		return nil
	})
	return out, err
}

// copySuffix is the end of a promoted file's name (-1a2b3c.md): a hash that tells hidden names apart.
func copySuffix(at string) string { return at[max(0, len(at)-len("-1a2b3c.md")):] }

// shown is the copy's path for a message. See shownPath.
func (c globalCopy) shown(v *Vault) string {
	at := rel(v.Dir, c.path)
	if s := shownPath(at, c.front.Type, c.front.Source); s != at {
		return s + copySuffix(at)
	}
	return at
}

func (c globalCopy) state(v *Vault, current string) string {
	switch {
	case !c.clean:
		return Edited
	case c.front.Project != v.Project:
		return Renamed
	case c.text != current:
		return Outdated
	}
	return Promoted
}

// Promotions lists the lessons, rules and decisions of this repository with the state of their
// copies, and the copies nothing in the repository matches any more.
func Promotions(p *project.Project, v *Vault) ([]Promotion, error) {
	notes, copies, err := promotable(p, v)
	if err != nil {
		return nil, err
	}
	out := []Promotion{}
	for _, n := range notes {
		if secretIn(n) != "" {
			id, why := withheldAs(n)
			pr := Promotion{ID: shortID(id), Type: n.Type, Title: why, State: Withheld}
			if c, ok := copies[shortID(n.ID)]; ok { // promoted before the secret came in, or by an older aitk
				pr.Path = c.shown(v)
			}
			out = append(out, pr)
			continue
		}
		pr := Promotion{ID: shortID(n.ID), Type: n.Type, Title: n.Title}
		if c, ok := copies[pr.ID]; ok {
			text, _ := promotedText(n)
			pr.State, pr.Path = c.state(v, text), rel(v.Dir, c.path)
		}
		out = append(out, pr)
	}
	return append(out, orphans(p, v, notes, copies)...), nil
}

// orphans lists the copies without a source. As in a sync, only the default branch can say that
// a source is gone: another branch may just not have it.
func orphans(p *project.Project, v *Vault, notes []*note, copies map[string]globalCopy) []Promotion {
	if gitx.Branch(p.Root) != p.Config.DefaultBranch() {
		return nil
	}
	has := map[string]bool{}
	for _, n := range notes {
		has[shortID(n.ID)] = true
	}
	var out []Promotion
	for id, c := range copies {
		if !has[id] {
			state := Orphan
			if s := c.state(v, c.text); s != Promoted {
				state = s
			}
			pr := Promotion{ID: id, Type: c.front.Type, Title: c.title, State: state, Path: c.shown(v)}
			if pr.Path != rel(v.Dir, c.path) { // the id and title come from the hidden name too
				pr.ID, pr.Title = c.front.Type+"/withheld"+strings.TrimSuffix(copySuffix(c.path), ".md"), "its source's name has a secret: delete the file"
			}
			out = append(out, pr)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

func promotable(p *project.Project, v *Vault) ([]*note, map[string]globalCopy, error) {
	all, err := collect(p, v)
	if err != nil {
		return nil, nil, err
	}
	var out []*note
	for _, n := range all {
		if n.Type == Lesson || n.Type == Rule || n.Type == Decision {
			out = append(out, n)
		}
	}
	copies, err := globalCopies(v)
	return out, copies, err
}

// promotedText renders the copy of a note and names its file below aitk/Global.
func promotedText(n *note) (string, string) {
	c := *n
	c.Visibility, c.promoted = everywhere, true
	return render(&c), globalRel(c.front, c.Title)
}

// Promote copies one note, as the repository has it now, to aitk/Global. ref is its id, its path
// in the vault, or the path of its copy.
func Promote(p *project.Project, v *Vault, ref string, dry bool) (*Promotion, error) {
	notes, copies, err := promotable(p, v)
	if err != nil {
		return nil, err
	}
	want := strings.TrimSuffix(path.Clean(filepath.ToSlash(strings.TrimSpace(ref))), ".md")
	var n *note
	for _, c := range notes {
		names := []string{c.ID, shortID(c.ID), strings.TrimSuffix(c.Rel, ".md"), link(v, c.Rel), "aitk/Global/" + strings.TrimSuffix(globalRel(c.front, c.Title), ".md")}
		if secretIn(c) != "" {
			id, _ := withheldAs(c)
			names = append(names, shortID(id))
		}
		for _, name := range names {
			if strings.EqualFold(want, name) {
				n = c
			}
		}
	}
	if n == nil {
		return nil, apperr.New("E_BRAIN_NOTE", apperr.ExitUsage, "aitk brain promote (lists the notes and their ids)", "no lesson, rule or decision %q in this repository", clip(ref, 120))
	}
	if rule := secretIn(n); rule != "" {
		id, why := withheldAs(n)
		return nil, apperr.New("E_SECRET", apperr.ExitGate, why, "%s has secret-like text (%s); it was not promoted", id, rule)
	}
	text, name := promotedText(n)
	target := filepath.Join(v.globalDir(), filepath.FromSlash(name))
	if err := noLinks(v, filepath.Dir(target)); err != nil {
		return nil, err
	}
	res := &Promotion{ID: shortID(n.ID), Type: n.Type, Title: n.Title, Path: rel(v.Dir, target), DryRun: dry}
	for _, o := range orphans(p, v, notes, copies) {
		if o.State == Orphan {
			res.Warnings = append(res.Warnings, "nothing in this repository matches "+o.Path+" any more ("+clip(o.Title, 100)+"): delete that file if this note replaces it")
		}
	}
	cur, err := os.ReadFile(target)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if err == nil {
		have := normalize(string(cur))
		f, _ := parseFront(have)
		switch {
		case have == text:
			res.State = Promoted
			return res, nil
		case shortID(f.ID) != res.ID || !clean(v, have, f.ID):
			return nil, apperr.New("E_BRAIN_EDITED", apperr.ExitGate, "move that file out of aitk/Global, or delete it, then promote again", "%s was edited by hand or is not aitk's; it was not changed", res.Path)
		case f.Project != v.Project:
			return nil, apperr.New("E_BRAIN_EDITED", apperr.ExitGate, "if this project was renamed, delete that file and promote again; if both come from one starter, set [brain] id in each", "%s was promoted from project %s; it was not changed", res.Path, clip(f.Project, 60))
		}
		res.State = Outdated
	}
	if res.Written = true; dry {
		return res, nil
	}
	res.State = Promoted
	return res, fsx.WriteFile(target, []byte(text), 0o644)
}

// ImportLimit is the longest note taken over as it is: knowledge is a finding, not a document.
const ImportLimit = 600

// Import is a hand-written vault note as a knowledge entry.
type Import struct {
	Path   string `json:"path"` // relative to the vault
	Text   string `json:"text"`
	Source string `json:"source"`
}

// ReadImport reads one hand-written note of the vault. text, when given, replaces its content.
func ReadImport(v *Vault, ref, text string) (*Import, error) {
	file := expandHome(strings.TrimSpace(ref))
	if !filepath.IsAbs(file) {
		file = filepath.Join(v.Dir, filepath.FromSlash(file))
	}
	bad := func(why string) error {
		return apperr.New("E_BRAIN_NOTE", apperr.ExitUsage, "give the path of a hand-written .md note, relative to "+v.Dir, "%q %s", clip(ref, 200), why)
	}
	file, err := filepath.EvalSymlinks(file)
	if err != nil {
		return nil, bad("is not in the vault")
	}
	if !within(file, v.Dir) {
		return nil, bad("is outside the vault")
	}
	if within(file, filepath.Join(v.Dir, "aitk")) {
		return nil, bad("is below aitk/, the folder aitk writes to: those notes already come from a repository")
	}
	if rule := pathSecret(rel(v.Dir, file)); rule != "" { // the path is stored as the source, and other refusals repeat it
		return nil, apperr.New("E_SECRET", apperr.ExitGate, "rename the note (or its folder) without the secret, then import it", "the note's path has secret-like text (%s); it was not imported", rule)
	}
	if fi, err := os.Stat(file); err != nil || !fi.Mode().IsRegular() || !strings.EqualFold(filepath.Ext(file), ".md") {
		return nil, bad("is not a Markdown note")
	}
	b, err := readCapped(file)
	if err != nil {
		return nil, bad("cannot be read, or is larger than 256 KB")
	}
	raw := normalize(strings.TrimPrefix(string(b), "\ufeff"))
	if f, ok := parseFront(raw); ok && f.Schema == Schema {
		return nil, bad("is a copy of a note aitk wrote")
	}
	im := &Import{Path: rel(v.Dir, file)}
	im.Source = "vault:" + (&url.URL{Path: im.Path}).EscapedPath() // no spaces: the entry's fields are split on them
	written, given := text, strings.TrimSpace(text) != ""          // as the person wrote it, line by line
	if !given {
		_, body, ok := doc.Split(raw)
		if !ok {
			body = raw
		}
		if knowledge.Normalize(body) == "" {
			return nil, bad("has no text to import")
		}
		written = body
		title, rest := titleAndBody(body, filepath.Base(file))
		if text = title; rest != "" {
			text = strings.TrimRight(title, ".:") + ": " + rest
		}
	}
	// Scan the lines before they are joined: many secret rules look at the start of a line.
	im.Text = oneFinding(text)
	for i, l := range append(secrets.Lines(written), im.Text) {
		if fs := secrets.ScanLine(im.Path, i+1, l); len(fs) > 0 {
			if given {
				return nil, apperr.New("E_SECRET", apperr.ExitGate, "say the finding without the secret, and refer to it by name", "--text has secret-like text (%s); it was not imported", fs[0].Rule)
			}
			return nil, apperr.New("E_SECRET", apperr.ExitGate, "remove the secret from the note, or say the finding without it: --text \"<finding>\"", "%s has secret-like text (%s); it was not imported", im.Path, fs[0].Rule)
		}
	}
	if n := len([]rune(im.Text)); n < 3 {
		return nil, apperr.New("E_BRAIN_NOTE", apperr.ExitUsage, `say the finding in one or two sentences: --text "<finding>"`, "%q is too short to be a finding", im.Text)
	} else if n > ImportLimit {
		return nil, apperr.New("E_BRAIN_NOTE", apperr.ExitUsage, `say the finding in one or two sentences: --text "<finding>"`, "%s is too long to be one finding (%d characters, the limit is %d)", im.Path, n, ImportLimit)
	}
	return im, nil
}

// oneFinding makes text one line without comment marks, so that it cannot add entries or fields
// to the knowledge file. A space takes the place of a mark: nothing around it can form a new one.
func oneFinding(text string) string {
	return clip(strings.NewReplacer("<!--", " ", "-->", " ").Replace(text), len(text)+1)
}
