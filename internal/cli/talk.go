package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/innaka-tech/ai-toolkit/v2/internal/fsx"
	"github.com/innaka-tech/ai-toolkit/v2/internal/plugin"
	"github.com/innaka-tech/ai-toolkit/v2/internal/style"
)

// talkKeep is how long a session's talk mode is remembered after it was set.
const talkKeep = 30 * 24 * time.Hour

// talkCmd prints the active talk mode's rule. With --hook it is the per-prompt reminder of
// Claude Code (UserPromptSubmit): rules read once at session start fade in a long session.
func (a *app) talkCmd() *cobra.Command {
	var hook bool
	c := &cobra.Command{Use: "talk", Short: "Print the active reply style (nothing when it is normal)", Args: cobra.NoArgs}
	c.Flags().BoolVar(&hook, "hook", false, "read a Claude Code prompt event on stdin and follow the mode the user set in that session")
	c.RunE = a.wrap(func(cmd *cobra.Command, _ []string) (*result, error) {
		p, err := a.open()
		if plugin.Active() && (noConfig(err) || err == nil && plugin.ProjectRunsTalk(p.Root)) {
			return &result{}, nil // as for brief: the project's own hook already does it
		}
		if err != nil {
			return nil, err
		}
		project := p.Config.TalkMode()
		mode := project
		if hook {
			if s := sessionTalk(cmd.InOrStdin()); s != "" {
				mode = s
			}
		}
		rule := style.Talk(mode)
		if mode == "normal" && project != "normal" { // AGENTS.md and the brief still say otherwise
			rule = "Talk normal: the user turned short replies off in this session."
		}
		human := ""
		if rule != "" {
			human = "Reply style for this reply (aitk): " + rule
			if hook {
				human += " If the user asked for another style in this session, follow that instead."
			}
		}
		return &result{data: map[string]any{"talk": mode, "rule": rule}, human: human, warnings: p.Config.StyleWarnings()}, nil
	})
	return c
}

// talkCommand matches the slash command as typed (/aitk-caveman full, /aitk:caveman). An editor
// may put context lines before it, so it only has to start a line.
var talkCommand = regexp.MustCompile(`(?m)^[ \t]*/aitk[-:]caveman(?:[ \t]+(\S+))?[ \t]*\r?$`)

// promptTalk is the talk mode a prompt sets: "" when it sets none.
func promptTalk(prompt string) string {
	if m := talkCommand.FindStringSubmatch(prompt); m != nil {
		switch strings.ToLower(m[1]) {
		case "", "full":
			return "caveman"
		case "lite":
			return "lite"
		case "off":
			return "normal"
		}
		return ""
	}
	switch strings.ToLower(strings.Trim(prompt, " \t\r\n.!")) {
	case "normal mode", "stop caveman":
		return "normal"
	}
	return ""
}

// sessionTalk reads a prompt event, remembers a mode its prompt sets, and returns the session's
// mode ("" when the user set none). Trouble with the event or the state file never fails a
// prompt: the project's mode then applies. Only the mode is stored, never the prompt.
func sessionTalk(in io.Reader) string {
	var ev struct {
		Session string `json:"session_id"`
		Prompt  string `json:"prompt"`
	}
	if json.NewDecoder(in).Decode(&ev) != nil {
		return ""
	}
	set := promptTalk(ev.Prompt)
	if ev.Session == "" {
		return set
	}
	sum := sha256.Sum256([]byte(ev.Session)) // the id comes from outside: never a path
	dir := filepath.Join(stateDir(), "talk")
	file := filepath.Join(dir, hex.EncodeToString(sum[:16]))
	if set != "" {
		if os.MkdirAll(dir, 0o700) == nil {
			dropOldTalk(dir)
			fsx.WriteFile(file, []byte(set+"\n"), 0o600)
		}
		return set
	}
	b, _ := os.ReadFile(file)
	switch s := strings.TrimSpace(string(b)); s {
	case "normal", "lite", "caveman":
		return s
	}
	return ""
}

func dropOldTalk(dir string) {
	es, _ := os.ReadDir(dir)
	for _, e := range es {
		if i, err := e.Info(); err == nil && i.Mode().IsRegular() && time.Since(i.ModTime()) > talkKeep {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}
