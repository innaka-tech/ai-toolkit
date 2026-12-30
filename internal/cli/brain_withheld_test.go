package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A withheld note's id and title come from the file's name and text, so they can hold the secret
// that withheld it: no brain command may print it, and each must still say what to change.
func TestBrainNeverPrintsAWithheldSecret(t *testing.T) {
	const secret = "Zk3qP9vLx7Rt2WmB"
	token := "ghp_" + strings.Repeat("A1b2", 9)
	v := vault(t)
	dir := brainRepo(t, true, "")
	mustOK(t, aitk(t, dir, "brain", "connect", v))
	std := filepath.Join(dir, "docs/ai/standards/DB_PASSWORD="+secret+".md")
	write(t, dir, "docs/ai/standards/plain.md", "# Plain\n\nUse queues.\n")
	mustOK(t, aitk(t, dir, "brain", "sync"))
	asPerson(t)
	mustOK(t, aitk(t, dir, "brain", "promote", "rule/standard-plain"))

	clean := func(what string, r res) string {
		t.Helper()
		out := r.stdout + r.stderr
		if low := strings.ToLower(out); strings.Contains(low, strings.ToLower(secret)) || strings.Contains(low, strings.ToLower(token)) {
			t.Fatalf("%s prints the secret: %s", what, out)
		}
		return out
	}
	write(t, dir, "docs/ai/standards/DB_PASSWORD="+secret+".md", "# Database\n\nRotate keys.\n")
	write(t, dir, "docs/adr/0009-x.md", "---\nstatus: accepted\ndate: 2026-12-01\n---\n\n# ADR-0009: Deploy with "+token+"\n\nBecause.\n")

	r := aitk(t, dir, "brain", "promote")
	mustOK(t, r)
	clean("the list", r)
	named, adr := "", false
	for _, x := range r.env["data"].([]any) {
		n := x.(map[string]any)
		title, _ := n["title"].(string)
		switch {
		case n["state"] == "withheld" && strings.Contains(title, "rename a file in docs/ai/standards"):
			named = n["id"].(string)
		case n["id"] == "decision/adr-0009":
			adr = n["state"] == "withheld" && strings.Contains(title, "docs/adr/0009-x.md")
		}
	}
	if named == "" || !adr {
		t.Fatalf("the list says what to rename and which file to change: %s", r.stdout)
	}
	p := aitk(t, dir, "brain", "promote", named)
	expect(t, p, 3, "E_SECRET")
	if out := clean("promote", p); !strings.Contains(out, "rename a file in docs/ai/standards") {
		t.Fatalf("promote says what to rename: %s", out)
	}
	p = aitk(t, dir, "brain", "promote", "decision/adr-0009")
	expect(t, p, 3, "E_SECRET")
	clean("promote of a title with a secret", p)
	for _, args := range [][]string{{"brain", "sync", "--dry-run"}, {"brain", "sync"}, {"brain", "status"}} {
		r := aitk(t, dir, args...)
		mustOK(t, r)
		if out := clean(strings.Join(args, " "), r); !strings.Contains(out, "rename a file in docs/ai/standards") {
			t.Fatalf("%v says what to rename: %s", args, out)
		}
	}

	// Notes an older aitk already wrote for such a file: archived or edited, their names hold it too.
	name := "standard-db-password-" + strings.ToLower(secret)
	for _, f := range []string{"aitk/Projects", "aitk/Global"} {
		filepath.Walk(filepath.Join(v, filepath.FromSlash(f)), func(at string, i os.FileInfo, err error) error {
			if err == nil && strings.Contains(i.Name(), "standard-plain") {
				b, _ := os.ReadFile(at)
				s := strings.NewReplacer("standards/plain.md", "standards/DB_PASSWORD="+secret+".md", "standard-plain", name).Replace(string(b))
				to := strings.Replace(i.Name(), "standard-plain", name, 1)
				if f == "aitk/Global" { // the name a promoted copy has: its id and a hash of repository and id
					_, repo, _ := strings.Cut(s, "aitk_repo: ")
					repo, _, _ = strings.Cut(repo, "\n")
					sum := sha256.Sum256([]byte(strings.Trim(repo, "\"'") + "\nrule/" + name))
					to = to[:len(to)-len("123456.md")] + hex.EncodeToString(sum[:3]) + ".md"
				}
				os.WriteFile(filepath.Join(filepath.Dir(at), to), []byte(s), 0o644)
			}
			return nil
		})
	}
	r = aitk(t, dir, "brain", "promote") // the source is still there: its old copy is listed below it
	mustOK(t, r)
	if out := clean("the list with an old copy", r); !strings.Contains(out, "aitk/Global/Rules/(name withheld: it has a secret)-") {
		t.Fatalf("the old copy is still shared, so the list shows where: %s", out)
	}
	os.Remove(std) // renamed: the old notes have no source any more
	for _, args := range [][]string{{"brain", "sync"}, {"brain", "status"}, {"brain", "promote"}, {"brain", "promote", "rule/standard-plain"}} {
		r := aitk(t, dir, args...)
		mustOK(t, r)
		if out := clean("old notes: "+strings.Join(args, " "), r); len(args) == 2 && !strings.Contains(out, "Rules/(name withheld") {
			t.Fatalf("%v says in which folder the old note is: %s", args, out)
		}
	}
}

// aitk's own prefix ("ADR-0003: ", "Blocked: ", "- date · task · ") or joining a paragraph's
// lines must not hide a KEY=value from the scan.
func TestBrainWithholdsASecretBehindAPrefix(t *testing.T) {
	const kv = "DB_PASSWORD=Zk3qP9vLx7Rt2WmB"
	v := vault(t)
	dir := brainRepo(t, true, "")
	mustOK(t, aitk(t, dir, "brain", "connect", v))
	write(t, dir, "docs/adr/0003-x.md", "---\nstatus: accepted\ndate: 2026-12-01\n---\n\n# ADR-0003: "+kv+"\n\nBecause.\n")
	mustOK(t, aitk(t, dir, "goal", "add", "Fast deploys", "--id", "G-1"))
	mustOK(t, aitk(t, dir, "task", "new", "PLACEHOLDER", "--id", "T-aaaa", "--goal", "G-1", "--ac", "x"))
	mustOK(t, aitk(t, dir, "task", "block", "T-aaaa", "--reason", "Waiting"))
	mustOK(t, aitk(t, dir, "task", "new", "Plain", "--id", "T-bbbb", "--ac", "x"))
	mustOK(t, aitk(t, dir, "task", "block", "T-bbbb", "--reason", "Waiting"))
	hand := func(name, at, task, outcome string) {
		write(t, dir, "docs/ai/handoff/"+name+"-"+task+".md", "---\nschema: aitk.handoff/v1\ntask: "+task+"\ntool: x\nat: \""+at+"\"\noutcome: "+outcome+"\n---\n\n## Work\n\nWaiting for\n"+kv+"\n")
	}
	const aws = "AKIAZ3QP9VLX7RT2WMBQ" // ids and versions come from text
	write(t, dir, "docs/ai/incidents/"+kv+".md", "---\nat: \"2026-12-01T01:01:01Z\"\ntarget: prod\nstatus: open\n---\n\n# Failed\n\nIt failed.\n")
	write(t, dir, "CHANGELOG.md", "# Changelog\n\n## [1.0.0-"+aws+"] - 2026-11-01\n\n- First\n")
	write(t, dir, "docs/ai/tasks/odd.md", strings.NewReplacer("T-bbbb", aws).Replace(readTask(t, dir, "T-bbbb")))
	// Text a note leaves out does not withhold it.
	mustOK(t, aitk(t, dir, "goal", "add", "Calm nights", "--id", "G-2"))
	mustOK(t, aitk(t, dir, "task", "new", "PLACEHOLDER", "--id", "T-dddd", "--goal", "G-2", "--ac", "x"))
	mustOK(t, aitk(t, dir, "task", "update", "T-dddd", "--status", "cancelled"))
	write(t, dir, "docs/ai/handoff/20261001T010101Z-T-eeee.md", "---\ntask: T-eeee\nat: \"2026-10-01T01:01:01Z\"\noutcome: done\n---\n\n## Work\n\n"+strings.Repeat("Long summary line.\n", 20)+kv+"\n")
	hand("20261201T010101Z", "2026-12-01T01:01:01Z", "T-bbbb", "blocked")
	hand("20261101T010101Z", "2026-11-01T01:01:01Z", "T-cccc", "done")
	filepath.Walk(filepath.Join(dir, "docs/ai"), func(at string, i os.FileInfo, err error) error { // by hand: aitk refuses to record it
		if b, _ := os.ReadFile(at); err == nil && !i.IsDir() && strings.Contains(string(b), "PLACEHOLDER") {
			os.WriteFile(at, []byte(strings.ReplaceAll(string(b), "PLACEHOLDER", kv)), 0o644)
		}
		return nil
	})
	r := aitk(t, dir, "brain", "sync")
	mustOK(t, r)
	for at, text := range notes(t, v) {
		if strings.Contains(text, "Zk3qP9vLx7Rt2WmB") {
			t.Errorf("%s holds the secret", at)
		}
	}
	if out := strings.ToLower(r.stdout + r.stderr); strings.Contains(out, "zk3qp9vlx7rt2wmb") || strings.Contains(out, strings.ToLower(aws)) {
		t.Errorf("sync prints a secret: %s", out)
	}
	if strings.Contains(r.stdout, "goal/g-2") || strings.Contains(r.stdout, "Goals/g-2.md") || // written at goal add, unchanged since
		!strings.Contains(read(t, v, "aitk/Projects/"+filepath.Base(dir)+"/Goals/g-2.md"), "status: active") || !strings.Contains(r.stdout, "Sessions/2026-10.md") {
		t.Errorf("a cancelled task's title and text past the summary withhold nothing: %s", r.stdout)
	}
	for _, id := range []string{"decision/adr-0003", "blocker/t-aaaa", "goal/g-1", "blocker/t-bbbb", "sessions/2026-11", "incident/withheld-", "release/withheld-", "blocker/withheld-"} {
		if !strings.Contains(r.stdout, id) {
			t.Errorf("%s must be withheld: %s", id, r.stdout)
		}
	}
}

func readTask(t *testing.T, dir, id string) string {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(dir, "docs/ai/tasks", id+"*.md"))
	if len(m) != 1 {
		t.Fatalf("%s: %v", id, m)
	}
	b, _ := os.ReadFile(m[0])
	return string(b)
}
