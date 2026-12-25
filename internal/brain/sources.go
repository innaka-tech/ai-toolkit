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

// A dated section of a Keep a Changelog file: "## [1.4.0] - 2026-12-21".
var releaseRe = regexp.MustCompile(`^## \[?v?(\d+\.\d+\.\d+[0-9A-Za-z.+-]*)\]?(?:\([^)]*\))? +[-–—] +(\d{4}-\d{2}-\d{2})`)
var linkRefRe = regexp.MustCompile(`^\[[^\]]+\]:\s`)

type releaseSection struct{ version, date, body string }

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
	open := false
	flush := func() {
		if open {
			out[len(out)-1].body = strings.TrimSpace(strings.Join(body, "\n"))
		}
		body, open = nil, false
	}
	for _, l := range strings.Split(normalize(string(b)), "\n") {
		if strings.HasPrefix(l, "## ") {
			flush()
			if m := releaseRe.FindStringSubmatch(l); m != nil {
				out, open = append(out, releaseSection{version: m[1], date: m[2]}), true
			}
			continue
		}
		if open && !linkRefRe.MatchString(l) {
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
		lines = append(lines, fmt.Sprintf("- %s · %s · %s", t.ID, t.Status, t.Title))
	}
	s := fmt.Sprintf("Status: %s. %d of %d tasks done.", g.Status, done, len(lines))
	if g.Parent != "" {
		s += " Part of " + g.Parent + "."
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
		fm, body, ok := doc.Split(string(b))
		in := incident{file: rel, title: textx.FirstLine(body), body: dropHeading(body)}
		if !ok || yaml.Unmarshal([]byte(fm), &in.incidentFront) != nil || !dayRe.MatchString(in.At) {
			continue
		}
		in.title = headingRe.ReplaceAllString(in.title, "")
		if in.Status != "resolved" {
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
	fmt.Fprintf(&b, "---\n%s---\n\n# Deploy to %s: the post-deploy check failed\n\nThe check exited %d after the deploy command succeeded.\n\n## Output (last lines)\n\n", fm, clip(target, 60), exit)
	for _, l := range outputTail(output, 40) {
		b.WriteString("    " + l + "\n") // indented code: the output cannot add headings
	}
	b.WriteString("\n## Cause and fix\n\nWrite down what was wrong and how it was fixed, then set `status: resolved` above and commit this file.\n")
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

var ansiRe = regexp.MustCompile("\x1b\\[[0-9;?]*[A-Za-z]")

// outputTail keeps the last n lines of a command's output, safe to store: no control characters,
// no long lines, no line with secret-like text.
func outputTail(output string, n int) []string {
	lines := strings.Split(strings.TrimSpace(normalize(output)), "\n")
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
		if begins || inKey || len(secrets.ScanLine("output", i+1, l)) > 0 {
			inKey = (begins || inKey) && !strings.Contains(l, "-----END ")
			out = append(out, "[line left out: secret-like text]")
			continue
		}
		out = append(out, textx.Truncate(l, 300))
	}
	if len(out) > n {
		out = out[len(out)-n:]
	}
	return out
}
