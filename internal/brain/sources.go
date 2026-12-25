package brain

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"

	"go.yaml.in/yaml/v3"

	"github.com/innaka-tech/ai-toolkit/v2/internal/apperr"
	"github.com/innaka-tech/ai-toolkit/v2/internal/doc"
	"github.com/innaka-tech/ai-toolkit/v2/internal/fsx"
	"github.com/innaka-tech/ai-toolkit/v2/internal/project"
	"github.com/innaka-tech/ai-toolkit/v2/internal/secrets"
	"github.com/innaka-tech/ai-toolkit/v2/internal/task"
	"github.com/innaka-tech/ai-toolkit/v2/internal/textx"
)

// ---------- releases ----------

// A dated section of a changelog: "## [1.4.0] - 2026-12-21", or release-please's
// "## [1.4.0](link) (2026-12-21)".
var releaseRe = regexp.MustCompile(`^## \[?v?(\d+\.\d+\.\d+[0-9A-Za-z.+-]*)\]?(?:\([^)]*\))? +(?:[-–—] +|\()(\d{4}-\d{2}-\d{2})`)

// A code fence, also one that starts on a list item or in a quote.
var fenceRe = regexp.MustCompile("^\\s*(?:(?:[-*+>]|\\d+[.)])\\s+)*(`{3,}|~{3,})(.*)$")
var linkRefRe = regexp.MustCompile(`^\[[^\]]+\]:\s`)

type releaseSection struct {
	version, date, body string
	yanked              bool
}

// closes reports whether a code block that is open before these lines ends in them: up to the
// first release heading after a fence, the fences pair up, except the one that closes it.
// Headings before any fence may be further examples in the same block.
func closes(lines []string) bool {
	n := 0
	for _, l := range lines {
		if n > 0 && releaseRe.MatchString(l) {
			break
		}
		if m := fenceRe.FindStringSubmatch(l); m != nil && (m[1][0] == '~' || !strings.Contains(m[2], "`")) {
			n++
		}
	}
	return n%2 == 1
}

// releases reads the released (dated) sections of the changelog.
func releases(p *project.Project) []releaseSection {
	file := p.Config.ChangelogFile()
	if !filepath.IsLocal(filepath.FromSlash(file)) {
		return nil // only a file of this repository
	}
	b, err := os.ReadFile(p.Path(file))
	if err != nil {
		return nil
	}
	var out []releaseSection
	var body []string
	open, fence := false, ""
	seen := map[string]bool{}
	flush := func() {
		if open {
			out[len(out)-1].body = strings.TrimSpace(strings.Join(body, "\n"))
		}
		body, open = nil, false
	}
	lines := strings.Split(normalize(string(b)), "\n")
	for i, l := range lines {
		inFence := fence != ""
		if inFence && releaseRe.MatchString(l) && !closes(lines[i+1:]) {
			inFence, fence = false, "" // the block was never closed: it must not swallow older releases
		}
		if m := fenceRe.FindStringSubmatch(l); m != nil {
			if !inFence {
				if m[1][0] == '~' || !strings.Contains(m[2], "`") { // else it is inline code
					fence = m[1]
				}
			} else if strings.HasPrefix(m[1], fence) && strings.TrimSpace(m[2]) == "" {
				fence = ""
			}
		}
		if !inFence && strings.HasPrefix(l, "## ") { // a heading inside a code block is an example
			flush()
			if m := releaseRe.FindStringSubmatch(l); m != nil && !seen[strings.ToLower(m[1])] {
				seen[strings.ToLower(m[1])] = true
				out, open = append(out, releaseSection{version: m[1], date: m[2], yanked: strings.Contains(strings.ToUpper(l), "[YANKED]")}), true
			}
			continue
		}
		if open && (inFence || !linkRefRe.MatchString(l)) {
			body = append(body, l)
		}
	}
	flush()
	return out
}

// ---------- goals ----------

var goalRe = regexp.MustCompile(`^G-[A-Za-z0-9.-]{1,16}$`)

type goal struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Parent string `json:"parent"`
}

// goals reads ai-state.json. An unreadable file is an error, not "no goals": a sync would
// otherwise archive every goal because of one broken edit.
func goals(p *project.Project) ([]goal, error) {
	b, err := os.ReadFile(p.Path(project.StateFile))
	if os.IsNotExist(err) {
		return nil, nil
	}
	var st struct {
		Goals []goal `json:"goals"`
	}
	if err == nil {
		err = json.Unmarshal(b, &st)
	}
	if err != nil {
		return nil, apperr.New("E_SCHEMA", apperr.ExitGate, "aitk doctor", "cannot read the goals in %s: %v", project.StateFile, err)
	}
	return st.Goals, nil
}

func goalBody(g goal, tasks []*task.Task) string {
	var lines []string
	done := 0
	for _, t := range tasks {
		if !strings.EqualFold(t.Goal, g.ID) || t.Status == task.Cancelled {
			continue
		}
		if t.Status == task.Done {
			done++
		}
		lines = append(lines, fmt.Sprintf("- %s · %s · %s", t.ID, t.Status, clip(t.Title, 200)))
	}
	s := fmt.Sprintf("Status: %s. %d of %d tasks done.", clip(g.Status, 40), done, len(lines))
	if g.Parent != "" {
		s += " Part of " + clip(g.Parent, 40) + "."
	}
	if len(lines) > 0 {
		s += "\n\n" + strings.Join(lines, "\n")
	}
	return s
}

// ---------- incidents ----------

// IncidentsDir holds one file per failed post-deploy check.
const IncidentsDir = project.DocsAI + "/incidents"

type incidentFront struct {
	At     string `yaml:"at"`
	Target string `yaml:"target"`
	Status string `yaml:"status"` // open, or resolved once a person wrote down the cause
	Commit string `yaml:"commit,omitempty"`
}

type incident struct {
	incidentFront
	file, title, body string
}

// The fixed text of an incident file. It is the same in every incident, so recall ignores it, and
// the reminder does not reach the vault.
const (
	incidentLead   = "Deploy to "
	incidentFailed = ": the post-deploy check failed"
	incidentOutput = "## Output (last lines)"
	incidentCause  = "## Cause and fix"
	lineLeftOut    = "[line left out: it may hold a credential]"
	incidentTodo   = "Write down what was wrong and how it was fixed, then set `status: resolved` above and commit this file."
)

var incidentExitRe = regexp.MustCompile(`The check exited -?\d+ after the deploy command succeeded\.`)

// incidentSays is what one incident says: the target, then what a person wrote, then the output.
func incidentSays(title, body string) (string, string) {
	title = strings.TrimSuffix(strings.TrimPrefix(title, incidentLead), incidentFailed)
	body = incidentExitRe.ReplaceAllString(body, "")
	body = strings.ReplaceAll(body, lineLeftOut, "")
	output, cause, _ := strings.Cut(body, incidentCause)
	return title, strings.TrimSpace(strings.TrimSpace(cause) + "\n" + strings.TrimSpace(strings.Replace(output, incidentOutput, "", 1)))
}

var incidentNameRe = regexp.MustCompile(`^(\d{4})(\d{2})(\d{2})T\d{6}Z`)

func incidents(p *project.Project) []incident {
	files, _ := os.ReadDir(p.Path(IncidentsDir))
	var out []incident
	for _, f := range files {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".md") {
			continue
		}
		rel := IncidentsDir + "/" + f.Name()
		b, err := os.ReadFile(p.Path(rel))
		if err != nil {
			continue
		}
		fm, body, ok := doc.Split(strings.TrimPrefix(string(b), "\ufeff"))
		if _, after, found := strings.Cut(body, "\n# "); !ok && found {
			body = "# " + after // the frontmatter never closes: the text starts at the heading
		}
		in := incident{file: rel}
		if !ok || yaml.Unmarshal([]byte(fm), &in.incidentFront) != nil {
			in.incidentFront = incidentFront{} // people edit this by hand: a typo must not archive the note
		}
		if !dayRe.MatchString(in.At) {
			m := incidentNameRe.FindStringSubmatch(f.Name())
			if m == nil {
				continue // not an incident file
			}
			in.At = m[1] + "-" + m[2] + "-" + m[3]
		}
		in.title = headingRe.ReplaceAllString(textx.FirstLine(body), "")
		body = strings.TrimSpace(strings.Replace(dropHeading(body), incidentTodo, "", 1))
		in.body = strings.TrimSpace(strings.TrimSuffix(body, incidentCause)) // nothing written yet
		if in.Status = strings.ToLower(strings.TrimSpace(in.Status)); in.Status != "resolved" {
			in.Status = "open"
		}
		out = append(out, in)
	}
	return out
}

// RecordIncident writes a failed post-deploy check into the repository, for a person to complete
// and commit. Lines of the output with secret-like text are left out.
func RecordIncident(p *project.Project, target, commit string, exit int, output string) (string, error) {
	now := time.Now().UTC()
	fm, err := yaml.Marshal(incidentFront{At: now.Format(time.RFC3339), Target: target, Status: "open", Commit: commit})
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "---\n%s---\n\n# %s%s%s\n\nThe check exited %d after the deploy command succeeded.\n\n%s\n\n", fm, incidentLead, clip(target, 60), incidentFailed, exit, incidentOutput)
	for _, l := range outputTail(output, 40) {
		b.WriteString("    " + l + "\n") // indented code: the output cannot add headings
	}
	b.WriteString("\n" + incidentCause + "\n\n" + incidentTodo + "\n")
	base := IncidentsDir + "/" + now.Format("20060102T150405Z") + "-" + project.Slug(target, 40)
	rel := base + ".md"
	for i := 2; ; i++ { // two in one second
		if _, err := os.Lstat(p.Path(rel)); os.IsNotExist(err) {
			break
		} else if err != nil {
			return "", err
		}
		rel = fmt.Sprintf("%s-%d.md", base, i)
	}
	return rel, fsx.WriteFile(p.Path(rel), []byte(b.String()), 0o644)
}

// credentialRe finds credentials that verbose HTTP clients print and the secret scan does not
// know: headers, bearer tokens, assignments anywhere in a line, and passwords in URLs. A line too
// many left out costs little; a credential in git costs a lot.
var credentialRe = regexp.MustCompile(`(?i)(?:(?:proxy-)?authorization|(?:set-)?cookie)\\?["']?\s*[:=]|(?:password|passwd|passphrase|pwd|secret|token|apikey|accesskey|secretkey|privatekey|[a-z0-9]+[_-]key|signature)(?:[_-][a-z0-9]+)*\\?["']?\s*[:=]\s*\\?["']?[^\s"'&;,]{4,}|\bbearer\s+\S{8,}|://[^/\s@]+@|\s(?:-u|--user)[\s=]+\S+:\S`)

var ansiRe = regexp.MustCompile("\x1b\\[[0-9;?]*[A-Za-z]")

// outputTail keeps the last n lines of a command's output, safe to store: no control characters,
// no long lines, no line with secret-like text.
func outputTail(output string, n int) []string {
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(normalize(output), "\r", "\n")), "\n") // a lone CR (progress bars) starts a line too
	// A multi-line secret (a private key) starts on a line that may fall outside the tail, so
	// every line is scanned, and a key block is dropped to its end.
	var out []string
	inKey := false
	for i, l := range lines {
		l = strings.Map(func(r rune) rune {
			if r == '\t' {
				return ' '
			}
			if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
				return -1
			}
			return r
		}, ansiRe.ReplaceAllString(l, ""))
		begins := strings.Contains(l, "-----BEGIN ")
		if begins || inKey || credentialRe.MatchString(l) || len(secrets.ScanLine("output", i+1, l)) > 0 {
			inKey = (begins || inKey) && !strings.Contains(l, "-----END ")
			out = append(out, lineLeftOut)
			continue
		}
		out = append(out, textx.Truncate(l, 300))
	}
	if len(out) > n {
		out = out[len(out)-n:]
	}
	return out
}
