// Package style turns [assistant] character and talk into rules. aitk brief prints them, and
// adapters write them into the files every AI tool loads on its own (AGENTS.md, rule files),
// so the rules apply with any tool and any model, even one that never runs aitk brief.
package style

import "strings"

// Rules for a character mode (lite|full|ultra|off) and a talk mode (normal|lite|caveman).
func Rules(character, talk string) []string {
	r := []string{}
	switch character {
	case "lite":
		r = append(r, "Character lite: build what was asked; name a smaller option in one line and let the user choose (aitk standards character).")
	case "full":
		r = append(r, "Smallest change that fully works; never cut validation, error handling, security, or what was asked (aitk standards character).")
	case "ultra":
		r = append(r, "Character ultra: challenge the request first and push back, with reasons, on any part the need does not justify; then the smallest change that fully works, never cutting safety (aitk standards character).")
	}
	if character != "off" {
		r = append(r, "Correct defects you find: fix in scope test-first, otherwise file a task. End with Skipped: and Risk: lines.")
	}
	switch talk {
	case "lite":
		r = append(r, "Talk lite: terse full sentences, one line per point, no filler. Never shorten code, commands, paths, errors, warnings, questions for the user, or Skipped/Risk.")
	case "caveman":
		r = append(r, "Talk caveman: short blunt sentences, no filler, fragments fine. Never shorten code, commands, paths, errors, warnings, questions for the user, or Skipped/Risk.")
	}
	return r
}

// Section renders rules for a file that is committed: it names aitk.toml as the source and the
// per-person override, which only aitk brief can apply. No rules give "".
func Section(rules []string) string {
	if len(rules) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("## How to work and talk here (aitk)\n\n")
	b.WriteString("From aitk.toml [assistant]; kept in line by `aitk doctor --fix`. A person's AITK_CHARACTER or AITK_TALK, shown in `aitk brief`, takes precedence.\n\n")
	for _, l := range rules {
		b.WriteString("- " + l + "\n")
	}
	return b.String()
}

// Markers of the style block in AGENTS.md. They differ from the protocol block's markers, so
// agentsmd.Inspect never sees this block.
const (
	Begin = "<!-- aitk:style:begin -->"
	End   = "<!-- aitk:style:end -->"
)
