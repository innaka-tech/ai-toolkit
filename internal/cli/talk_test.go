package cli

import (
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
	f := filepath.Join(t.TempDir(), "in")
	os.WriteFile(f, []byte(in), 0o600)
	r, err := os.Open(f)
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = old; r.Close() }()
	out := aitk(t, dir, "talk", "--hook")
	mustOK(t, out)
	d := data(out)
	mode, _ = d["talk"].(string)
	rule, _ = d["rule"].(string)
	return mode, rule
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
	want("a", "file: x.go\n/aitk-caveman lite\r\n", "lite") // an editor's context lines come first
	want("a", "/aitk-caveman loud", "lite")
	want("a", "/aitk-caveman-x full", "lite")
	want("a", "Stop caveman.", "normal")
	want("a", "next", "normal")
	want("a", "/aitk-caveman", "caveman")
	want("a", "/aitk-caveman off", "normal")
	want("", "/aitk-caveman", "caveman") // no session id: this prompt only
	want("../../x", "/aitk-caveman", "caveman")
	want("../../x", "hi", "caveman")

	// A mode the person or team set yields to the session's, and says so.
	t.Setenv("AITK_TALK", "caveman")
	want("c", "hi", "caveman")
	if m, rule := talkHook(t, dir, "a", "hi"); m != "normal" || !strings.Contains(rule, "turned short replies off") {
		t.Fatalf("off in the session wins over AITK_TALK: %q %q", m, rule)
	}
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
	past := time.Now().Add(-talkKeep - time.Hour)
	os.Chtimes(old, past, past)
	talkHook(t, dir, "new", "/aitk-caveman lite")
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("an expired session must be dropped")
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
