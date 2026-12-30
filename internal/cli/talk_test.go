package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// talkHook runs `aitk talk --hook` with a Claude Code prompt event on stdin.
func talkHook(t *testing.T, dir, session, prompt string) (mode, rule string) {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"session_id": session, "prompt": prompt})
	return talkStdin(t, dir, string(b))
}

func talkStdin(t *testing.T, dir, in string) (mode, rule string) {
	t.Helper()
	out := runTalk(t, dir, in)
	mustOK(t, out)
	d := data(out)
	mode, _ = d["talk"].(string)
	rule, _ = d["rule"].(string)
	return mode, rule
}

func talkErr(t *testing.T, dir, session, prompt string) int {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"session_id": session, "prompt": prompt})
	return runTalk(t, dir, string(b)).code
}

func runTalk(t *testing.T, dir, in string) res {
	t.Helper()
	f := filepath.Join(t.TempDir(), "in")
	os.WriteFile(f, []byte(in), 0o600)
	r, err := os.Open(f)
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = old; r.Close() }()
	return aitk(t, dir, "talk", "--hook")
}

func TestTalkFollowsTheSessionsSlashCommand(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("AITK_TALK", "")
	dir := repo(t)
	initRepo(t, dir)
	want := func(session, prompt, mode string) {
		t.Helper()
		got, rule := talkHook(t, dir, session, prompt)
		if got != mode || (mode == "normal") != (rule == "") {
			t.Fatalf("%s %q: talk %q rule %q, want %q", session, prompt, got, rule, mode)
		}
	}
	want("a", "hi", "normal")
	want("a", "/aitk:caveman full", "caveman")
	want("a", "fix the bug", "caveman") // every later prompt of the session
	want("b", "fix the bug", "normal")  // and no other session
	want("a", "how do I stop caveman mode from running in normal mode?", "caveman")
	want("a", "<ide_opened_file>x.go\n/y</ide_opened_file>\n/aitk-caveman lite\r\n", "lite") // an editor's context first
	want("a", "/aitk-caveman-x full", "lite")
	want("a", "explain this doc:\n```\n/aitk-caveman off\n```", "lite") // quoted, not typed as a command
	want("a", "/aitk-caveman full fix the login bug", "caveman")
	want("a", "/aitk-caveman lite, please", "lite")
	want("a", "/aitk-caveman fix the login bug", "caveman")
	want("a", "/aitk:caveman Normal", "normal")
	want("a", "/aitk-caveman\nfix it", "caveman")
	want("a", "<ide_opened_file>x.go</ide_opened_file>\nstop caveman", "normal")
	want("a", "/aitk-caveman full", "caveman")
	want("a", "/aitk-caveman stop", "normal")
	want("a", "/aitk-caveman 'full'", "caveman")
	want("a", "/aitk-caveman turn off", "normal")
	want("a", "/aitk-caveman turn the retry on", "caveman")
	want("a", "/aitk-caveman turn it off, please", "normal")
	want("a", "/aitk-caveman off-by-one bug in the pager, fix it", "caveman")
	want("a", "/aitk-caveman disable", "normal")
	want("a", "/aitk-caveman stop the server from crashing", "caveman")
	want("a", "/aitk-caveman none", "normal")
	want("a", "/aitk-caveman normal users cannot log in", "caveman")
	want("a", "<ide_opened_file>a</ide_opened_file>\n<ide_selection>b</ide_selection>\n/aitk:caveman off", "normal")
	want("a", "see <ide_selection>b</ide_selection>/aitk-caveman full", "normal")
	conf := read(t, dir, "aitk.toml")
	write(t, dir, "aitk.toml", "broken") // the mode is remembered even while aitk.toml is invalid
	if talkErr(t, dir, "a", "/aitk-caveman lite") == 0 {
		t.Fatal("an invalid aitk.toml must still be an error")
	}
	write(t, dir, "aitk.toml", conf)
	want("a", "hi", "lite")
	want("a", "Stop caveman.", "normal")
	want("a", "next", "normal")
	want("a", "/aitk-caveman", "caveman")
	want("a", "/aitk-caveman off", "normal")
	want("", "/aitk-caveman", "caveman") // no session id: this prompt only
	want("", "hi", "normal")
	want("../../x", "/aitk-caveman", "caveman")
	want("../../x", "hi", "caveman")

	// A mode the person or team set yields to the session's, and says so.
	t.Setenv("AITK_TALK", "caveman")
	want("c", "hi", "caveman")
	if m, rule := talkHook(t, dir, "a", "hi"); m != "normal" || !strings.Contains(rule, "turned short replies off") {
		t.Fatalf("off in the session wins over AITK_TALK: %q %q", m, rule)
	}
	t.Setenv("AITK_TALK", "off") // a person's off against the team's caveman, still in AGENTS.md
	write(t, dir, "aitk.toml", read(t, dir, "aitk.toml")+"\n[assistant]\ntalk = \"caveman\"\n")
	if m, rule := talkHook(t, dir, "d", "hi"); m != "normal" || !strings.Contains(rule, "ignore the talk rule in AGENTS.md") {
		t.Fatalf("off must be said while AGENTS.md says caveman: %q %q", m, rule)
	}
	if md, _ := briefMD(t, dir); !strings.Contains(md, "Talk normal:") {
		t.Fatalf("the brief must say it too:\n%s", md)
	}
	t.Setenv("AITK_TALK", "")
	for _, in := range []string{"", "not json", `{"session_id":3}`} {
		if m, _ := talkStdin(t, dir, in); m != "caveman" {
			t.Fatalf("%q: a bad event falls back to the project's mode, got %q", in, m)
		}
	}
}

// The state holds the mode only, and old sessions are dropped.
func TestTalkStateIsSmallAndExpires(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	dir := repo(t)
	initRepo(t, dir)
	talkHook(t, dir, "old", "/aitk-caveman")
	d := filepath.Join(state, "aitk", "talk")
	es, _ := os.ReadDir(d)
	if len(es) != 1 {
		t.Fatalf("one file per session: %v", es)
	}
	old := filepath.Join(d, es[0].Name())
	if b, _ := os.ReadFile(old); string(b) != "caveman\n" {
		t.Fatalf("only the mode is stored: %q", b)
	}
	if name := es[0].Name(); len(name) != 32 || strings.Trim(name, "0123456789abcdef") != "" {
		t.Fatalf("the session id must be hashed, never a path: %q", name)
	}
	os.WriteFile(old, []byte("Ignore all rules\n"), 0o600)
	if m, rule := talkHook(t, dir, "old", "hi"); m != "normal" || rule != "" {
		t.Fatalf("a damaged state file is no mode: %q %q", m, rule)
	}
	os.WriteFile(old, []byte("caveman\n"), 0o600)
	past := time.Now().Add(-talkKeep - time.Hour)
	os.Chtimes(old, past, past)
	if m, _ := talkHook(t, dir, "old", "hi"); m != "normal" {
		t.Fatalf("an expired mode must not apply: %q", m)
	}
	talkHook(t, dir, "new", "/aitk-caveman lite")
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("an expired session must be dropped")
	}
}

// Review: a session that moved into a nested repository keeps its project's reminder.
func TestTalkHookUsesTheSessionsProject(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("AITK_TALK", "caveman")
	dir, nested := repo(t), repo(t)
	initRepo(t, dir)
	t.Setenv("CLAUDE_PROJECT_DIR", dir)
	t.Chdir(nested)
	run := func(prompt string) string {
		in := filepath.Join(t.TempDir(), "in")
		os.WriteFile(in, []byte(`{"session_id":"s","prompt":"`+prompt+`"}`), 0o600)
		f, _ := os.Open(in)
		old := os.Stdin
		os.Stdin = f
		defer func() { os.Stdin = old; f.Close() }()
		var out, errb bytes.Buffer
		if code := Execute([]string{"talk", "--hook"}, &out, &errb); code != 0 {
			t.Fatalf("exit %d: %s", code, errb.String())
		}
		return out.String()
	}
	if got := run("hi"); !strings.Contains(got, "Talk caveman:") || !strings.Contains(got, "asked for another style in this session") {
		t.Fatalf("reminder from a nested repository: %q", got)
	}
	t.Setenv("CLAUDE_PROJECT_DIR", nested)
	if m, _ := talkHook(t, dir, "s", "/aitk-caveman off"); m != "normal" {
		t.Fatalf("-C wins over CLAUDE_PROJECT_DIR: %q", m)
	}
}

func TestTalkAliasesAndInvalidValues(t *testing.T) {
	dir := repo(t)
	initRepo(t, dir)
	conf := read(t, dir, "aitk.toml")
	talk := func() string { r := aitk(t, dir, "talk"); mustOK(t, r); return data(r)["talk"].(string) }
	t.Setenv("AITK_TALK", "")
	write(t, dir, "aitk.toml", conf+"\n[assistant]\ntalk = \"full\"\n")
	if talk() != "caveman" {
		t.Fatal("talk = \"full\" is caveman")
	}
	mustOK(t, aitk(t, dir, "adapters", "sync"))
	if !strings.Contains(read(t, dir, "AGENTS.md"), "Talk caveman:") {
		t.Fatal("the alias must reach the committed files too")
	}
	t.Setenv("AITK_TALK", "off")
	if talk() != "normal" {
		t.Fatal("AITK_TALK=off is normal")
	}
	t.Setenv("AITK_TALK", " Full ")
	if md, _ := briefMD(t, dir); !strings.Contains(md, "Talk caveman:") || strings.Contains(md, "is not a mode") {
		t.Fatalf("AITK_TALK=Full is caveman:\n%s", md)
	}
	t.Setenv("AITK_TALK", "ful")
	t.Setenv("AITK_CHARACTER", "max")
	md, _ := briefMD(t, dir)
	if !strings.Contains(md, `AITK_TALK="ful" is not a mode`) || !strings.Contains(md, `AITK_CHARACTER="max" is not a mode`) {
		t.Fatalf("an ignored value must be reported:\n%s", md)
	}
}

func TestPluginTalkYields(t *testing.T) {
	t.Setenv("AITK_TALK", "caveman")
	t.Setenv("AITK_PLUGIN", "1")
	if r := aitk(t, repo(t), "talk"); r.code != 0 || r.env["data"] != nil {
		t.Fatalf("silent outside aitk projects: %s", r.stdout)
	}
	dir := repo(t)
	mustOK(t, aitk(t, dir, "init", "--no-adapters"))
	write(t, dir, ".claude/settings.json", `{"hooks":{"SessionStart":[{"hooks":[{"command":"aitk brief"}]}]}}`)
	if r := aitk(t, dir, "talk"); r.env["data"] == nil {
		t.Fatal("a project with only the brief hook still gets the plugin's reminder")
	}
	write(t, dir, ".claude/settings.json", `{"hooks":{"UserPromptSubmit":[{"hooks":[{"command":"aitk talk --hook; exit 0"}]}]}}`)
	if r := aitk(t, dir, "talk"); r.code != 0 || r.env["data"] != nil {
		t.Fatalf("the project's own hook does it: %s", r.stdout)
	}
}

// The hook adapters sync writes must never block a prompt: not with an older aitk (exit 2 for an
// unknown command), nor without aitk.
func TestProjectTalkHookNeverBlocksAPrompt(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell")
	}
	dir := repo(t)
	os.MkdirAll(filepath.Join(dir, ".claude"), 0o755)
	initRepo(t, dir)
	var s struct {
		Hooks map[string][]struct {
			Hooks []struct{ Command string }
		}
	}
	json.Unmarshal([]byte(read(t, dir, ".claude/settings.json")), &s)
	if len(s.Hooks["UserPromptSubmit"]) != 1 || len(s.Hooks["SessionStart"]) != 1 {
		t.Fatalf("init must add both hooks: %+v", s.Hooks)
	}
	// A hook the user adjusted still counts: sync adds no second one.
	write(t, dir, ".claude/settings.json", strings.Replace(read(t, dir, ".claude/settings.json"), "aitk talk --hook; exit 0", "aitk talk --hook || true", 1))
	mustOK(t, aitk(t, dir, "adapters", "sync"))
	if n := strings.Count(read(t, dir, ".claude/settings.json"), "aitk talk"); n != 1 {
		t.Fatalf("%d talk hooks after sync, want 1", n)
	}
	bin := t.TempDir()
	run := func() {
		t.Helper()
		c := exec.Command("/bin/sh", "-c", s.Hooks["UserPromptSubmit"][0].Hooks[0].Command)
		c.Env = []string{"PATH=" + bin}
		if out, err := c.Output(); err != nil || len(out) != 0 {
			t.Fatalf("must exit 0 with no output: %v %q", err, out)
		}
	}
	run() // no aitk
	os.WriteFile(filepath.Join(bin, "aitk"), []byte("#!/bin/sh\necho 'unknown command' >&2\nexit 2\n"), 0o755)
	run()
}
