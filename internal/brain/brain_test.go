package brain

import "testing"

func TestNormalizeRemoteAgreesAcrossURLForms(t *testing.T) {
	want := "github.com/org/repo"
	for _, u := range []string{"https://github.com/Org/Repo.git", "git@github.com:org/repo.git", "ssh://git@github.com/org/repo", "https://user@github.com/org/repo/"} {
		if got := normalizeRemote(u); got != want {
			t.Errorf("%s: got %q, want %q", u, got, want)
		}
	}
	if normalizeRemote("https://github.com/other/repo") == want {
		t.Error("different repositories must not agree")
	}
}
