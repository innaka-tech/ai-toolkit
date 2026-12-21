package ops

import (
	"strings"
	"time"

	"github.com/innaka-tech/ai-toolkit/v2/internal/apperr"
	"github.com/innaka-tech/ai-toolkit/v2/internal/checkrun"
	"github.com/innaka-tech/ai-toolkit/v2/internal/profile"
	"github.com/innaka-tech/ai-toolkit/v2/internal/project"
	"github.com/innaka-tech/ai-toolkit/v2/internal/session"
	"github.com/innaka-tech/ai-toolkit/v2/internal/task"
)

// E2EResult is one run of [e2e] cmd.
type E2EResult struct {
	task.Check
	Task     string `json:"task,omitempty"`
	TimedOut bool   `json:"timed_out,omitempty"`
}

// taskProfile is the profile close applies to t: the one its changes compute, or a pinned one
// unless the changes make it strict.
func taskProfile(p *project.Project, t *task.Task) string {
	prof := t.Profile
	if computed := profile.Compute(p, TaskChanges(p, t)); !t.ProfilePinned || computed == "strict" {
		prof = computed
	}
	return prof
}

// runE2E runs [e2e] cmd and returns its record, fingerprinted with tree.
func runE2E(p *project.Project, tree string, stream bool) (*task.Check, bool) {
	timeout, err := time.ParseDuration(p.Config.E2ETimeout())
	if err != nil {
		timeout = 30 * time.Minute
	}
	r := checkrun.Run(p.Root, p.Config.E2E.Cmd, timeout, stream)
	return &task.Check{Cmd: p.Config.E2E.Cmd, ExitCode: r.ExitCode, DurationMs: r.DurationMs,
		Summary: checkrun.Summary(strings.TrimSpace(r.Output), 2000), At: task.Now(), Tree: tree}, r.TimedOut
}

// E2E runs the project's end-to-end tests and records evidence on the active task (if any).
func E2E(p *project.Project, stream bool) (*E2EResult, error) {
	if p.Config.E2E.Cmd == "" {
		return nil, apperr.New("E_E2E_NOT_CONFIGURED", apperr.ExitGate, `add [e2e] cmd = "<command>" to aitk.toml`, "no end-to-end test command configured")
	}
	if _, err := time.ParseDuration(p.Config.E2ETimeout()); err != nil {
		return nil, apperr.Usage("invalid e2e.timeout %q", p.Config.E2ETimeout())
	}
	c, timedOut := runE2E(p, profile.FingerprintAt(p, activeBase(p)), stream)
	res := &E2EResult{Check: *c, TimedOut: timedOut}
	if err := WithLock(p, func() error {
		s := session.Load(p)
		e := res.Check
		s.LastE2E = &e
		return session.Save(p, s)
	}); err != nil {
		return res, err
	}
	failures := 0
	if id := session.Load(p).Active(); id != "" {
		if err := WithLock(p, func() error {
			t, err := task.Find(p, id)
			if err != nil {
				return nil
			}
			if t.Evidence == nil {
				t.Evidence = &task.Evidence{}
			}
			e := res.Check
			t.Evidence.E2E = &e
			if e.ExitCode != 0 {
				t.Evidence.E2EFailures++
			} else {
				t.Evidence.E2EFailures = 0
			}
			failures = t.Evidence.E2EFailures
			t.Updated = task.Now()
			res.Task = t.ID
			return task.Save(p, t)
		}); err != nil {
			return res, err
		}
	}
	if c.ExitCode != 0 {
		msg := "end-to-end tests failed"
		if timedOut {
			msg = "end-to-end tests timed out after " + p.Config.E2ETimeout()
		}
		if failures >= StopAfterFailures {
			return res, apperr.New("E_E2E_FAILED", apperr.ExitRuntime,
				`stop and ask the user, or hand over: aitk close --status blocked --summary "<what you tried>" --knowledge "<what you learned>"`,
				"%s (exit %d); this is failure %d in a row for %s, so stop retrying", msg, c.ExitCode, failures, res.Task)
		}
		return res, apperr.New("E_E2E_FAILED", apperr.ExitRuntime, "fix the failures, then run: aitk e2e", "%s (exit %d)", msg, c.ExitCode)
	}
	return res, nil
}
