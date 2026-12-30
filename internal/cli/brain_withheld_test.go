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
	os.Remove(std) // renamed: the old notes have no source any more
	for _, args := range [][]string{{"brain", "sync"}, {"brain", "status"}, {"brain", "promote"}, {"brain", "promote", "rule/standard-plain"}} {
		r := aitk(t, dir, args...)
		mustOK(t, r)
		if out := clean("old notes: "+strings.Join(args, " "), r); len(args) == 2 && !strings.Contains(out, "Rules/(name withheld") {
			t.Fatalf("%v says in which folder the old note is: %s", args, out)
		}
	}
}
