package brain

import "testing"

// A note written from another repository is never "clean" for this one, so a sync cannot
// overwrite it even if two repositories ever end up in one folder.
func TestCleanNeedsTheSameRepository(t *testing.T) {
	n := &note{front: front{Schema: Schema, ID: "api/decision/adr-0001", Repo: "alpha", Type: Decision, Project: "api", Visibility: "work", Status: "active"}, Title: "ADR-0001: X", Body: "Text."}
	text := render(n)
	if !clean(text, n.ID, "alpha") {
		t.Fatal("a note this repository wrote, unchanged, is clean")
	}
	if clean(text, n.ID, "beta") {
		t.Fatal("a note of another repository must never count as clean")
	}
	if clean(text+"edit\n", n.ID, "alpha") {
		t.Fatal("an edited note is not clean")
	}
}
