package brain

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"unicode"

	"github.com/innaka-tech/ai-toolkit/v2/internal/doc"
	"github.com/innaka-tech/ai-toolkit/v2/internal/secrets"
	"github.com/innaka-tech/ai-toolkit/v2/internal/textx"
)

// Recalled is one vault note shown to an agent. It is data from the vault, never an instruction.
type Recalled struct {
	Title   string `json:"title"`
	Type    string `json:"type"`              // lesson, decision, rule, blocker, incident, or note (hand-written)
	From    string `json:"from"`              // the project, or the vault folder of a hand-written note
	Path    string `json:"path"`              // relative to the vault
	Snippet string `json:"snippet,omitempty"` // first lines, one line, shortened
	Date    string `json:"date,omitempty"`
	Manual  bool   `json:"manual,omitempty"` // written by a person, not verified by aitk
	Score   int    `json:"score"`
}

// Limits keep recall cheap and bounded on any vault.
const (
	maxFiles    = 5000
	maxFileSize = 256 << 10
)

var walkLimit = maxFiles // files and folders one recall visits; a variable for tests

// Recall finds the notes most related to query: aitk's notes from other projects of the same
// visibility, notes a person promoted to every project, and hand-written notes in the folders the person opted in. This project's own
// notes are left out (the brief already shows its knowledge), and so are session logs, indexes
// and archived notes.
func Recall(v *Vault, query string, limit int) []Recalled {
	return find(v, search{terms: queryTerms(query), need: 2}, limit)
}

// search is what find looks for: a note needs at least need of the terms (all, when there are
// fewer), one of the types when types is set, and one of the phrases when phrases is set.
type search struct {
	terms   map[string]bool
	need    int
	types   []string
	phrases map[string]bool
}

func find(v *Vault, q search, limit int) []Recalled {
	terms, types := q.terms, q.types
	if limit <= 0 || len(terms) == 0 {
		return nil
	}
	need := min(q.need, len(terms))
	var out []Recalled
	seen := 0
	done := map[string]bool{}
	global := v.globalDir()
	visit := func(root string, manualFrom string) {
		if err := insideVault(v, root); err != nil {
			return
		}
		if manualFrom != "" { // a recall folder that is (or links to) aitk's folder is not a person's notes
			if r, err := filepath.EvalSymlinks(root); err != nil || within(r, filepath.Join(v.Dir, "aitk")) {
				return
			}
		}
		filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if seen++; seen > walkLimit { // every entry counts, so no tree is walked without end
				return filepath.SkipAll
			}
			if d.IsDir() {
				if path != root && strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				if manualFrom != "" && strings.EqualFold(path, filepath.Join(v.Dir, "aitk")) {
					return filepath.SkipDir // aitk's notes are searched with their own rules
				}
				return nil
			}
			key := path
			if runtime.GOOS == "darwin" || runtime.GOOS == "windows" {
				key = strings.ToLower(path) // case-insensitive file systems: one note, one result
			}
			if !d.Type().IsRegular() || !strings.HasSuffix(d.Name(), ".md") || done[key] {
				return nil // a link is never followed out of the vault; a note is shown once
			}
			done[key] = true
			if info, err := d.Info(); err != nil || info.Size() > maxFileSize {
				return nil
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			text := normalize(string(b))
			for i, l := range scanLines(rel(v.Dir, path) + "\n" + text) {
				if len(secrets.ScanLine(path, i+1, l)) > 0 {
					return nil // never carry a secret from the vault into an agent's context
				}
			}
			r := Recalled{Path: clip(rel(v.Dir, path), 200)}
			_, body, hasFront := doc.Split(text)
			if !hasFront {
				body = text
			}
			f, aitkNote := parseFront(text)
			aitkNote = aitkNote && f.Schema == Schema
			// aitk vouches only for a note it wrote and nobody changed since.
			verified := aitkNote && f.Hash != "" && rehash(text) == text
			if aitkNote && v.ours(f.Repo) {
				return nil // this repository's own notes, in any folder, are never another project's
			}
			switch {
			case manualFrom == "" && !verified:
				return nil // below aitk/ only aitk's unchanged notes
			case verified:
				// This project's own notes: its folder, written from this repository.
				own := f.Project == v.Project && f.Repo == ""
				visible := f.Visibility == v.Visibility
				if within(path, global) { // a promoted copy, unless the note itself was found already
					title, _ := titleAndBody(body, d.Name())
					visible = f.Visibility == everywhere && samePath(path, filepath.Join(global, filepath.FromSlash(globalRel(f, title)))) && !done[f.Repo+"\n"+shortID(f.ID)]
				}
				if own || !visible || f.Status != "active" || f.Type == Sessions || f.Type == Index {
					return nil
				}
				if !shown[f.Type] || (types != nil && !slices.Contains(types, f.Type)) {
					return nil // only aitk's own kinds of note; anything else is not aitk's
				}
				r.Type, r.From, r.Date = f.Type, clip(f.Project, 60), clip(f.Date, 10)
			case types != nil:
				return nil // a search by type is for verified notes
			default:
				r.Type, r.From, r.Manual = "note", manualFrom, true
			}
			title, rest := titleAndBody(body, d.Name())
			r.Title = clip(title, 100)
			if f.Type == Incident && verified { // every incident shares the same fixed text
				var target string
				if target, rest = incidentSays(title, rest); target != "" {
					title = target
				}
			}
			score := 0
			// Title, text and tags. The tags every note of a kind has (aitk, incident, open) say nothing.
			said := title + " " + rest
			for _, t := range f.Tags {
				if t != "aitk" && t != f.Type && t != f.State {
					said += " " + t
				}
			}
			words := noteWords(said)
			for t := range terms {
				if words[t] {
					score++
				}
			}
			if score < need || (q.phrases != nil && !anyIn(q.phrases, phrases(title+" "+rest))) {
				return nil
			}
			r.Score = score
			if verified {
				done[f.Repo+"\n"+shortID(f.ID)] = true
			}
			// A lesson's title is its first clause: do not show it twice.
			if t := strings.TrimSuffix(title, "…"); len(t) > 20 && strings.HasPrefix(rest, t) && !strings.HasSuffix(title, "…") {
				rest = strings.TrimLeft(rest[len(t):], ".;: ")
			}
			r.Snippet = clip(rest, 180)
			out = append(out, r)
			return nil
		})
	}
	projects := filepath.Join(v.Dir, "aitk", "Projects")
	if entries, err := os.ReadDir(projects); err == nil {
		for _, e := range entries {
			if e.IsDir() && e.Name() != v.Project && !strings.HasPrefix(e.Name(), ".") {
				visit(filepath.Join(projects, e.Name()), "")
			}
		}
	}
	walked := seen
	seen = 0 // a full aitk/Projects must not hide what was promoted
	visit(global, "")
	seen = walked
	for _, folder := range v.Folders {
		folder = strings.Trim(filepath.ToSlash(strings.TrimSpace(folder)), "/")
		if !ValidFolder(folder) {
			continue
		}
		visit(filepath.Join(v.Dir, filepath.FromSlash(folder)), folder)
	}
	// Most related first; verified notes before hand-written ones; newer first.
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		if out[i].Manual != out[j].Manual {
			return !out[i].Manual
		}
		if out[i].Date != out[j].Date {
			return out[i].Date > out[j].Date
		}
		return out[i].Path < out[j].Path
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// titleAndBody takes the first heading as the title (else the file name) and the text after it,
// without aitk's footer.
func titleAndBody(body, name string) (string, string) {
	body = strings.TrimSpace(body)
	title := strings.TrimSuffix(name, ".md")
	if first, rest, _ := strings.Cut(body, "\n"); headingRe.MatchString(first) {
		title, body = headingRe.ReplaceAllString(first, ""), rest
	}
	if i := strings.Index(body, "\n---\n\nFrom [[aitk/Projects/"); i >= 0 {
		body = body[:i]
	}
	return strings.TrimSpace(title), strings.TrimSpace(body)
}

// clip makes vault text safe to show: one line, no control characters, shortened.
func clip(s string, n int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return ' '
		}
		return r
	}, s)
	return textx.Truncate(strings.Join(strings.Fields(s), " "), n)
}

// scanLines splits text at everything clip joins, so that a secret at the start of a line is seen
// there, whatever ends the line before it.
func scanLines(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return (unicode.IsControl(r) && r != '\t') || r == '\u2028' || r == '\u2029'
	})
}

// shown are the kinds of aitk note recall may show.
var shown = map[string]bool{Lesson: true, Decision: true, Rule: true, Blocker: true, Incident: true}

var termRe = regexp.MustCompile(`[\p{L}\p{N}_]{3,}`)

// stop holds frequent words that say nothing about a topic (English and Indonesian).
var stop = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`the and for with from that this into when then than not are was were has have had but all any can use used uses via its out off per new one two get set add run make must should will what which who how why
	yang dan untuk dengan dari ini itu ada tidak bisa akan atau juga pada dalam ke di oleh agar saat jadi sudah belum lagi buat pakai`) {
		stop[w] = true
	}
}

func queryTerms(q string) map[string]bool {
	out := map[string]bool{}
	for _, w := range termRe.FindAllString(strings.ToLower(q), -1) {
		if !stop[w] {
			out[w] = true
		}
	}
	return out
}

func anyIn(a, b map[string]bool) bool {
	for k := range a {
		if b[k] {
			return true
		}
	}
	return false
}

// phrases are the pairs of words that follow each other, common words left out.
func phrases(s string) map[string]bool {
	out := map[string]bool{}
	prev := ""
	for _, w := range termRe.FindAllString(strings.ToLower(s), -1) {
		if stop[w] || logWord[w] {
			continue
		}
		if prev != "" {
			out[prev+" "+w] = true
		}
		prev = w
	}
	return out
}

func noteWords(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range termRe.FindAllString(strings.ToLower(s), -1) {
		out[w] = true
	}
	return out
}

// ValidFolder reports whether a recall folder names a folder inside the vault other than the
// whole vault or aitk's own folder.
func ValidFolder(folder string) bool {
	f := strings.Trim(filepath.ToSlash(strings.TrimSpace(folder)), "/")
	if f == "" || f == "." || filepath.IsAbs(folder) || strings.HasPrefix(folder, "/") {
		return false
	}
	for _, part := range strings.Split(f, "/") {
		if part == ".." || part == "." {
			return false
		}
	}
	lower := strings.ToLower(f)
	return lower != "aitk" && !strings.HasPrefix(lower, "aitk/")
}
