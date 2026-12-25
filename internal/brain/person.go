package brain

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/innaka-tech/ai-toolkit/v2/internal/apperr"
	"github.com/innaka-tech/ai-toolkit/v2/internal/doc"
	"github.com/innaka-tech/ai-toolkit/v2/internal/fsx"
	"github.com/innaka-tech/ai-toolkit/v2/internal/project"
)

// What only a person decides (ADR-0012): which of a project's notes every project may see, and
// which hand-written note becomes this project's knowledge. The callers refuse AI agents.

// everywhere is the visibility of a promoted note. It counts only below aitk/Global.
const everywhere = "all"

func (v *Vault) globalDir() string { return filepath.Join(v.Dir, "aitk", "Global") }

// Promotion is one note a person can promote, or did.
type Promotion struct {
	ID       string `json:"id"` // lesson/…, rule/… or decision/…, without the project
	Type     string `json:"type"`
	Title    string `json:"title"`
	Path     string `json:"path,omitempty"` // of the promoted copy, relative to the vault
	Promoted bool   `json:"promoted"`
	Changed  bool   `json:"changed,omitempty"` // this call wrote it
}

// Promotions lists the lessons, rules and decisions of this repository, and which are promoted.
func Promotions(p *project.Project, v *Vault) ([]Promotion, error) {
	notes, copies, err := promotable(p, v)
	if err != nil {
		return nil, err
	}
	out := []Promotion{}
	for _, n := range notes {
		pr := Promotion{ID: strings.TrimPrefix(n.ID, v.Project+"/"), Type: n.Type, Title: n.Title}
		if c := copies.byID[n.ID]; len(c) > 0 {
			pr.Promoted, pr.Path = true, rel(v.Dir, c[0].path)
		}
		out = append(out, pr)
	}
	return out, nil
}

func promotable(p *project.Project, v *Vault) ([]*note, existingSet, error) {
	all, err := collect(p, v)
	if err != nil {
		return nil, existingSet{}, err
	}
	var out []*note
	for _, n := range all {
		if n.Type == Lesson || n.Type == Rule || n.Type == Decision {
			out = append(out, n)
		}
	}
	if err := noLinks(v, v.globalDir()); err != nil {
		return nil, existingSet{}, err
	}
	copies, err := scan(v, v.globalDir())
	return out, copies, err
}

// Promote copies one note, as the repository has it now, to aitk/Global. ref is its id or its
// path in the vault.
func Promote(p *project.Project, v *Vault, ref string, dry bool) (*Promotion, error) {
	notes, copies, err := promotable(p, v)
	if err != nil {
		return nil, err
	}
	want := strings.TrimSuffix(path.Clean(filepath.ToSlash(strings.TrimSpace(ref))), ".md")
	var n *note
	for _, c := range notes {
		for _, name := range []string{c.ID, strings.TrimPrefix(c.ID, v.Project+"/"), strings.TrimSuffix(c.Rel, ".md"), link(v, c.Rel)} {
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
	id := strings.TrimPrefix(n.ID, v.Project+"/")
	sum := sha256.Sum256([]byte(v.Repo + "\n" + n.ID))
	n.Visibility, n.promoted = everywhere, true
	n.Rel = strings.TrimSuffix(n.Rel, ".md") + "-" + hex.EncodeToString(sum[:])[:6] + ".md"
	target := filepath.Join(v.globalDir(), filepath.FromSlash(n.Rel))
	if err := noLinks(v, filepath.Dir(target)); err != nil {
		return nil, err
	}
	edited := func(at string) error {
		return apperr.New("E_BRAIN_EDITED", apperr.ExitGate, "move or delete that file, then promote again", "%s was edited by hand or is not aitk's; it was not changed", rel(v.Dir, at))
	}
	for _, c := range copies.byID[n.ID] {
		if !c.clean {
			return nil, edited(c.path)
		}
	}
	text := render(n)
	res := &Promotion{ID: id, Type: n.Type, Title: n.Title, Path: rel(v.Dir, target), Promoted: true}
	cur, err := os.ReadFile(target)
	switch {
	case err == nil && normalize(string(cur)) == text:
		return res, nil
	case err == nil && !clean(v, string(cur), n.ID):
		return nil, edited(target)
	case err != nil && !os.IsNotExist(err):
		return nil, err
	}
	if res.Changed = true; dry {
		return res, nil
	}
	if err := fsx.WriteFile(target, []byte(text), 0o644); err != nil {
		return nil, err
	}
	for _, c := range copies.byID[n.ID] { // its title changed: one copy, under the new name
		if !samePath(c.path, target) {
			if err := os.Remove(c.path); err != nil && !os.IsNotExist(err) {
				return nil, err
			}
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
		return nil, bad("is one of aitk's own notes: it already comes from a repository, and the brief recalls it")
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
	if strings.TrimSpace(text) == "" {
		_, body, ok := doc.Split(raw)
		if !ok {
			body = raw
		}
		title, rest := titleAndBody(body, filepath.Base(file))
		if text = title; rest != "" {
			text = strings.TrimRight(title, ".:") + ": " + rest
		}
	}
	// One line without comments: a note cannot add entries or fields to the knowledge file.
	text = strings.NewReplacer("<!--", "", "-->", "").Replace(text)
	im.Text = clip(text, len(text)+1)
	if n := len([]rune(im.Text)); n > ImportLimit {
		return nil, apperr.New("E_BRAIN_NOTE", apperr.ExitUsage, `say the finding in one or two sentences: --text "<finding>"`, "%s is too long to be one finding (%d characters, the limit is %d)", im.Path, n, ImportLimit)
	}
	return im, nil
}
