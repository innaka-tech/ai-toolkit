---
id: T-bwjh
title: 'End-to-end tests as their own gate: [e2e] cmd and aitk e2e'
status: done
profile: strict
created: "2026-12-20T13:27:02Z"
updated: "2026-12-20T13:46:55Z"
closed: "2026-12-20T13:46:55Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: 53e83fbeeaa4fa8608d25dcd35aef4d14028d754
paths:
  - .github/workflows/go.yml
  - CHANGELOG.md
  - README.en.md
  - README.md
  - docs/how-to/autopilot.md
  - docs/how-to/ci.md
  - docs/how-to/quality.md
  - docs/reference/cli.md
  - docs/spec/cli.md
  - docs/spec/integrations.md
  - docs/spec/workflow.md
  - internal/brief/brief.go
  - internal/cli/cli.go
  - internal/cli/e2e_test.go
  - internal/gates/run_e2e_test.go
  - internal/mcpserver/server.go
  - internal/ops/e2e.go
  - internal/ops/e2e_test.go
  - internal/ops/ops.go
  - internal/ops/run.go
  - internal/project/project.go
  - internal/session/session.go
  - internal/task/task.go
  - schemas/config.schema.json
  - schemas/session.schema.json
  - schemas/task.schema.json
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
    - "n": 4
      by: claude-code
      at: "2026-12-20T13:46:42Z"
      findings: 0
      tree: c10338bbac6c18fa7c374ffddf4abf4209226402cbddf79dc44df4f2b0efe924
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 2574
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
    at: "2026-12-20T13:46:45Z"
    tree: c10338bbac6c18fa7c374ffddf4abf4209226402cbddf79dc44df4f2b0efe924
  commits:
    - 36a96de
    - 3f5beac
    - dc26b54
    - e66f756
  acceptance:
    total: 4
    done: 4
  audit:
    at: "2026-12-20T13:46:54Z"
    passed: true
    tree: c10338bbac6c18fa7c374ffddf4abf4209226402cbddf79dc44df4f2b0efe924
    results:
      - name: aitk secret scan (tracked files)
        exit_code: 0
---

## Objective
Projects can declare a slower end-to-end suite separately from the check: `[e2e] cmd` (timeout, required = strict|standard|all|off). `aitk e2e` runs it and records evidence; a passing `aitk check` runs it automatically when the active task's profile needs it; `aitk close` refuses with E_DOD_E2E until a run passed on the current code; `aitk run` reruns it itself and protects its evidence. Lite work (by default) never pays for the slow suite.

## Acceptance criteria
- [x] a passing aitk check on a task whose profile e2e.required covers runs [e2e] cmd and records it; lite work skips it by default
- [x] aitk close refuses with E_DOD_E2E while the end-to-end run is missing, failing or older than the code
- [x] aitk run reruns the end-to-end tests itself and restores their evidence like the audit's
- [x] aitk e2e, the MCP tool, the config schema, the spec, README and CHANGELOG describe the feature

## Risk
Impact: new optional config section and gate; projects without [e2e] cmd behave exactly as before (E2ERequired is false without a cmd).
Security (STRIDE): Tampering — an agent could forge e2e evidence in the task file; aitk run restores it from the snapshot and reruns the suite itself, and close compares the recorded fingerprint with the current tree. No new input surface beyond a command the project owner configures in aitk.toml (same trust as [check] cmd).
Rollback: remove the [e2e] section from aitk.toml (gate off), or revert the commit.
Validation: unit test of dod (none/failed/stale/fresh, default strict-only), CLI tests (auto-run after a passing check on strict work, skipped on lite, required=all, not configured), aitk run e2e test (rerun catches a suite broken after close); each mutation-checked.

## Notes

## Security checklist (OWASP ASVS 4.0.3)
<!-- Check each item when verified, or write "N/A: <reason>" after the text and check it. -->
- [x] V1 Architecture: trust boundaries and the components handling sensitive data are identified for this change — verified: trust boundary unchanged — [e2e] cmd comes from aitk.toml, owned by the project like [check] cmd, and aitk run restores aitk.toml after each attempt
- [x] V2 Authentication: credentials are verified server-side; no default, hard-coded, or weak secrets — N/A: no authentication, sessions, access control, crypto, personal data, TLS, uploads or API endpoints are involved
- [x] V3 Session management: session tokens are random, protected, invalidated on logout and expiry — N/A: no authentication, sessions, access control, crypto, personal data, TLS, uploads or API endpoints are involved
- [x] V4 Access control: every endpoint/action checks authorization server-side, deny by default (no IDOR) — N/A: no authentication, sessions, access control, crypto, personal data, TLS, uploads or API endpoints are involved
- [x] V5 Validation, sanitization and encoding: all input validated; output encoded; no injection (SQL, OS, template) — verified: the command string is run through the same checkrun.Run as the check; no new parsing of untrusted input; config validated by schema (unknown keys rejected)
- [x] V6 Stored cryptography: sensitive data at rest uses approved algorithms; keys are not in the code — N/A: no authentication, sessions, access control, crypto, personal data, TLS, uploads or API endpoints are involved
- [x] V7 Error handling and logging: errors reveal no internals; security events are logged without secrets — verified: e2e output is summarized (2000 chars) into evidence like the check's; errors carry exit code only
- [x] V8 Data protection: personal/sensitive data is minimized, not cached or logged, and removable — N/A: no authentication, sessions, access control, crypto, personal data, TLS, uploads or API endpoints are involved
- [x] V9 Communication: TLS for all external traffic; certificates validated — N/A: no authentication, sessions, access control, crypto, personal data, TLS, uploads or API endpoints are involved
- [x] V10 Malicious code: no backdoors, time bombs, or unexplained network calls; dependencies are trusted — verified: no new dependency, network call or background process
- [x] V11 Business logic: flows cannot be abused (limits, ordering, replay, race conditions) — verified: gate cannot be skipped by profile games — profile computed like close/run decide; evidence fingerprinted with the task base; aitk run reruns the suite and restores evidence from its snapshot
- [x] V12 Files and resources: uploads are type/size limited and stored safely; no path traversal or SSRF — N/A: no authentication, sessions, access control, crypto, personal data, TLS, uploads or API endpoints are involved
- [x] V13 API and web service: API inputs/outputs are schema-validated; CORS and rate limits are deliberate — N/A: no authentication, sessions, access control, crypto, personal data, TLS, uploads or API endpoints are involved
- [x] V14 Configuration: secure defaults, security headers, no debug in production, dependencies up to date — verified: default required=strict; projects without [e2e] cmd unchanged

## Evidence
<!-- Generated by aitk close. -->
- Check: `go vet ./... && go test -short ./...` → exit 0 at 2026-12-20T13:46:45Z (2574 ms)
- Acceptance criteria: 4/4 satisfied
- Commits: 36a96de, 3f5beac, dc26b54, e66f756
- Review pass 1 by claude-code (independent session of the same tool): 5 findings
- Review pass 2 by claude-code (independent session of the same tool): 2 findings
- Review pass 3 by claude-code (independent session of the same tool): 2 findings
- Review pass 4 by claude-code (independent session of the same tool): 0 findings
