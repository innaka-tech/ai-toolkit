---
id: T-bwjh
title: 'End-to-end tests as their own gate: [e2e] cmd and aitk e2e'
status: in_review
profile: standard
created: "2026-12-20T13:27:02Z"
updated: "2026-12-20T13:44:41Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: 53e83fbeeaa4fa8608d25dcd35aef4d14028d754
review:
  passes:
    - "n": 1
      by: claude-code
      at: "2026-12-20T13:34:55Z"
      findings: 5
      tree: 73add6f691bb829f2e7126038999b58f6c07a4761a11d69d7daa31a6caaeac8f
      independent: true
    - "n": 2
      by: claude-code
      at: "2026-12-20T13:38:55Z"
      findings: 2
      tree: 03ece475d0cdb7a1947932c994ccbefb6736c106d03c184a524a288c6125d941
      independent: true
    - "n": 3
      by: claude-code
      at: "2026-12-20T13:44:41Z"
      findings: 2
      tree: c10338bbac6c18fa7c374ffddf4abf4209226402cbddf79dc44df4f2b0efe924
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 63541
    summary: |-
      …internal/fsx	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/gates	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/gitx	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/handoff	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/heal	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/jsonedit	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/knowledge	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/mcpserver	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/migrate	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/ops	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugin	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/plugin/gen	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugins	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/proc	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/profile	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/project	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/release	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/schema	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/secrets	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/session	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/slash	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/slop	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/standards	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/style	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/task	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/textx	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/schemas	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/skills	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/standards	[no test files]
    at: "2026-12-20T13:44:40Z"
    tree: c10338bbac6c18fa7c374ffddf4abf4209226402cbddf79dc44df4f2b0efe924
---

## Objective
Projects can declare a slower end-to-end suite separately from the check: `[e2e] cmd` (timeout, required = strict|standard|all|off). `aitk e2e` runs it and records evidence; a passing `aitk check` runs it automatically when the active task's profile needs it; `aitk close` refuses with E_DOD_E2E until a run passed on the current code; `aitk run` reruns it itself and protects its evidence. Lite work (by default) never pays for the slow suite.

## Acceptance criteria
- [ ] a passing aitk check on a task whose profile e2e.required covers runs [e2e] cmd and records it; lite work skips it by default
- [ ] aitk close refuses with E_DOD_E2E while the end-to-end run is missing, failing or older than the code
- [ ] aitk run reruns the end-to-end tests itself and restores their evidence like the audit's
- [ ] aitk e2e, the MCP tool, the config schema, the spec, README and CHANGELOG describe the feature

## Risk
Impact: new optional config section and gate; projects without [e2e] cmd behave exactly as before (E2ERequired is false without a cmd).
Security (STRIDE): Tampering — an agent could forge e2e evidence in the task file; aitk run restores it from the snapshot and reruns the suite itself, and close compares the recorded fingerprint with the current tree. No new input surface beyond a command the project owner configures in aitk.toml (same trust as [check] cmd).
Rollback: remove the [e2e] section from aitk.toml (gate off), or revert the commit.
Validation: unit test of dod (none/failed/stale/fresh, default strict-only), CLI tests (auto-run after a passing check on strict work, skipped on lite, required=all, not configured), aitk run e2e test (rerun catches a suite broken after close); each mutation-checked.

## Notes
