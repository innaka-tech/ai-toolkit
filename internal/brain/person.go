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
	ID     string `json:"id"` // lesson/…, rule/… or decision/…, without the project
	Type   string `json:"type"`
	Title  string `json:"title"`
	State  string `json:"state,omitempty"` // of its copy in aitk/Global; empty: there is none
	Path   string `json:"path,omitempty"`  // of that copy, relative to the vault
	Moved  string `json:"moved_from,omitempty"`
	DryRun bool   `json:"dry_run,omitempty"`
	// Written says that this call wrote (in a dry run: would write) the copy.
	Written  bool     `json:"written,omitempty"`
	Warnings []string `json:"-"`
}

// States of a copy.
const (
	Promoted = "promoted"
	Outdated = "outdated" // the repository changed since: promote again
	Edited   = "edited"   // by a person: neither recalled nor overwritten
	Orphan   = "orphan"   // nothing in the repository matches it any more (a lesson's id follows its text)
)

type globalCopy struct {
	path  string
	text  string
	front front
	title string
	clean bool
}

// shortID is a note's id without the project, which a rename changes.
func shortID(id string) string {
	_, short, _ := strings.Cut(id, "/")
	return short
}

// globalCopies finds this repository's notes below aitk/Global, whatever the project was called.
func globalCopies(v *Vault) (map[string][]globalCopy, error) {
	root := v.globalDir()
	if err := noLinks(v, root); err != nil {
		return nil, err
	}
	out := map[string][]globalCopy{}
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
		out[shortID(f.ID)] = append(out[shortID(f.ID)], globalCopy{path: at, text: text, front: f, title: clip(title, 300), clean: clean(v, text, f.ID)})
		return nil
	})
	return out, err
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
		id := shortID(n.ID)
		pr := Promotion{ID: id, Type: n.Type, Title: n.Title}
		text, _ := promotedText(v, n)
		for i, c := range copies[id] {
			state := Promoted
			if !c.clean {
				state = Edited
			} else if c.text != text {
				state = Outdated
			}
			if i == 0 || state == Promoted {
				pr.State, pr.Path = state, rel(v.Dir, c.path)
			}
		}
		out = append(out, pr)
	}
	return append(out, orphans(v, notes, copies)...), nil
}

func orphans(v *Vault, notes []*note, copies map[string][]globalCopy) []Promotion {
	has := map[string]bool{}
	for _, n := range notes {
		has[shortID(n.ID)] = true
	}
	var out []Promotion
	for id, cs := range copies {
		for _, c := range cs {
			if !has[id] {
				out = append(out, Promotion{ID: id, Type: c.front.Type, Title: c.title, State: Orphan, Path: rel(v.Dir, c.path)})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

func promotable(p *project.Project, v *Vault) ([]*note, map[string][]globalCopy, error) {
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
func promotedText(v *Vault, n *note) (string, string) {
	c := *n
	c.Visibility, c.promoted = everywhere, true
	sum := sha256.Sum256([]byte(v.Repo + "\n" + shortID(n.ID)))
	return render(&c), strings.TrimSuffix(n.Rel, ".md") + "-" + hex.EncodeToString(sum[:])[:6] + ".md"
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
		names := []string{c.ID, shortID(c.ID), strings.TrimSuffix(c.Rel, ".md"), link(v, c.Rel)}
		for _, g := range copies[shortID(c.ID)] {
			names = append(names, strings.TrimSuffix(rel(v.Dir, g.path), ".md"))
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
		return nil, apperr.New("E_SECRET", apperr.ExitGate, "remove the secret from "+n.Source, "%s has secret-like text (%s); it was not promoted", n.ID, rule)
	}
	text, name := promotedText(v, n)
	target := filepath.Join(v.globalDir(), filepath.FromSlash(name))
	if err := noLinks(v, filepath.Dir(target)); err != nil {
		return nil, err
	}
	edited := func(at string) error {
		return apperr.New("E_BRAIN_EDITED", apperr.ExitGate, "move that file out of aitk/Global, or delete it, then promote again", "%s was edited by hand or is not aitk's; it was not changed", rel(v.Dir, at))
	}
	res := &Promotion{ID: shortID(n.ID), Type: n.Type, Title: n.Title, State: Promoted, Path: rel(v.Dir, target), DryRun: dry}
	// The copy at another path: its title changed, so it moves. Several mean a person copied it:
	// then they stay, as in a sync.
	var others []globalCopy
	atTarget := false
	for _, c := range copies[res.ID] {
		if samePath(c.path, target) {
			atTarget = true
			if c.clean && c.front.Project != v.Project {
				res.Warnings = append(res.Warnings, "this replaces the copy promoted from "+clip(c.front.Project, 60)+": the same repository under an older name, or one from the same starter (then set [brain] id in each)")
			}
		} else {
			others = append(others, c)
		}
	}
	moveFrom := ""
	if len(others) == 1 && !atTarget {
		if !others[0].clean {
			return nil, edited(others[0].path)
		}
		moveFrom = others[0].path
		res.Moved = rel(v.Dir, moveFrom)
	} else {
		for _, c := range others {
			res.Warnings = append(res.Warnings, "another copy stays as it is: "+rel(v.Dir, c.path))
		}
	}
	for _, o := range orphans(v, notes, copies) {
		res.Warnings = append(res.Warnings, "nothing in this repository matches "+o.Path+" any more ("+o.Title+"): delete it if this note replaces it")
	}
	cur, err := os.ReadFile(target)
	switch {
	case err == nil && normalize(string(cur)) == text:
		return res, nil
	case err == nil:
		if f, _ := parseFront(normalize(string(cur))); shortID(f.ID) != res.ID || !clean(v, string(cur), f.ID) {
			return nil, edited(target)
		}
	case !os.IsNotExist(err):
		return nil, err
	}
	if res.Written = true; dry {
		return res, nil
	}
	if err := fsx.WriteFile(target, []byte(text), 0o644); err != nil {
		return nil, err
	}
	if moveFrom != "" {
		if err := os.Remove(moveFrom); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	return res, nil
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
	written := text                                                // as the person wrote it, line by line
	if strings.TrimSpace(text) == "" {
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
	for i, l := range append(strings.Split(normalize(written), "\n"), im.Text, im.Path) {
		if fs := secrets.ScanLine(im.Path, i+1, l); len(fs) > 0 {
			return nil, apperr.New("E_SECRET", apperr.ExitGate, "remove the secret from the note, or say the finding without it: --text \"<finding>\"", "%s has secret-like text (%s); it was not imported", im.Path, fs[0].Rule)
		}
	}
	if n := len([]rune(im.Text)); n < 3 {
		return nil, bad("has no text to import")
	} else if n > ImportLimit {
		return nil, apperr.New("E_BRAIN_NOTE", apperr.ExitUsage, `say the finding in one or two sentences: --text "<finding>"`, "%s is too long to be one finding (%d characters, the limit is %d)", im.Path, n, ImportLimit)
	}
	return im, nil
}

// oneFinding makes text one line without comment marks, so that it cannot add entries or fields
// to the knowledge file. Removing a mark can form a new one, hence the loop.
func oneFinding(text string) string {
	for strings.Contains(text, "<!--") || strings.Contains(text, "-->") {
		text = strings.ReplaceAll(strings.ReplaceAll(text, "<!--", ""), "-->", "")
	}
	return clip(text, len(text)+1)
}
