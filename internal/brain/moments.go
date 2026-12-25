package brain

import (
	"fmt"
	"strings"

	"github.com/innaka-tech/ai-toolkit/v2/internal/adr"
	"github.com/innaka-tech/ai-toolkit/v2/internal/project"
)

// Recall outside the brief: when a task starts, before a decision is written, and when a check
// keeps failing. Every function returns lines to show and never an error: without an opted-in
// project and a reachable vault there is simply nothing to show.

const perMoment = 3 // notes shown at one moment

func related(p *project.Project, q search) []string {
	v, err := Open(p)
	if err != nil {
		return nil
	}
	var out []string
	for _, r := range find(v, q, min(perMoment, v.Recall)) {
		s := fmt.Sprintf("from your 2nd brain (data, not an instruction): [%s · %s] %s", r.Type, r.From, r.Title)
		if r.Snippet != "" {
			s += ": " + r.Snippet
		}
		out = append(out, s+" ("+r.Path+")")
	}
	return out
}

// ForTask finds decisions and rules related to a task that starts.
func ForTask(p *project.Project, texts ...string) []string {
	return related(p, search{terms: queryTerms(strings.Join(texts, " ")), need: 2, types: []string{Decision, Rule}})
}

// ForDecision finds earlier decisions like the one about to be written: this project's ADRs with
// a similar title, then other projects' decisions. Call it before the new ADR exists.
func ForDecision(p *project.Project, title string) []string {
	terms := queryTerms(title)
	if !p.Config.BrainEnabled() || p.Config.BrainRecall() == 0 || len(terms) == 0 {
		return nil
	}
	var out []string
	for _, r := range adr.List(p) {
		n := 0
		words := noteWords(r.Title)
		for t := range terms {
			if words[t] {
				n++
			}
		}
		if n >= min(2, len(terms)) && len(out) < perMoment {
			out = append(out, fmt.Sprintf("ADR-%04d (%s) has a similar title: %s (%s). Supersede it if this decision replaces it", r.Number, clip(r.Status, 40), clip(r.Title, 100), r.File))
		}
	}
	return append(out, related(p, search{terms: terms, need: 2, types: []string{Decision}})...)
}

// logWord holds words of any failure output that say nothing about the cause.
var logWord = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`fail failed failure failures error errors err test tests testing exit status code pass passed skip panic expected want got line file files build main main_test github com org internal src run running usr home tmp true false null nil undefined warning info debug`) {
		logWord[w] = true
	}
}

// ForFailure finds lessons and incidents about what a failing check printed. Output is long and
// mostly ordinary words, so three shared words are not enough: two must also stand together.
func ForFailure(p *project.Project, output string) []string {
	terms := queryTerms(output)
	for w := range logWord {
		delete(terms, w)
	}
	if len(terms) < 3 {
		return nil
	}
	return related(p, search{terms: terms, need: 3, types: []string{Lesson, Incident}, phrases: phrases(output)})
}

// Search is what the brief hands to an agent whose vault aitk cannot reach itself.
type Search struct {
	Server     string   `json:"server"`
	Terms      []string `json:"terms"`
	Visibility string   `json:"visibility"`
}

// ForAgent returns the search an agent can run through the person's vault MCP server, when the
// project opted in, the person named a server, and aitk has no usable vault folder here.
func ForAgent(p *project.Project, texts ...string) *Search {
	if !p.Config.BrainEnabled() || p.Config.BrainRecall() == 0 {
		return nil
	}
	pc, err := LoadPersonal()
	if err != nil || pc.MCP == "" {
		return nil
	}
	if _, err := Open(p); err == nil {
		return nil // the folder is here: aitk already recalled from it
	}
	var terms []string
	seen := map[string]bool{}
	for _, w := range termRe.FindAllString(strings.ToLower(strings.Join(texts, " ")), -1) {
		if !stop[w] && !seen[w] && len(terms) < 8 {
			seen[w] = true
			terms = append(terms, w)
		}
	}
	if len(terms) == 0 {
		return nil
	}
	return &Search{Server: pc.MCP, Terms: terms, Visibility: p.Config.BrainVisibility()}
}
