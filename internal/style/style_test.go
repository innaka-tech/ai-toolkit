package style

import (
	"strings"
	"testing"
)

// "Short sentences" alone still let a model write many of them: each mode needs a number.
func TestTalkRulesCarryALimitAndWhatIsExempt(t *testing.T) {
	for mode, want := range map[string][]string{
		"caveman": {"at most 5 short lines or 3 bullets", "Test fail. Null id.", "asks for detail"},
		"lite":    {"at most 8 lines", "asks for detail"},
	} {
		got := Talk(mode)
		for _, w := range append(want, "Never shorten code", "warnings", "questions for the user", "do not count against the limit") {
			if !strings.Contains(got, w) {
				t.Errorf("%s: missing %q in %q", mode, w, got)
			}
		}
	}
	if Talk("normal") != "" {
		t.Error("normal has no rule")
	}
}
