---
id: T-8vt3
title: 'Give the Windows test job room: go test -timeout 20m in go.yml'
status: done
profile: strict
created: "2026-12-20T13:15:25Z"
updated: "2026-12-20T13:26:58Z"
closed: "2026-12-20T13:26:58Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: 1f15efab0e9919c74afba22e67898d157ff8e721
paths:
  - .github/workflows/go.yml
review:
  passes:
    - "n": 1
      by: claude-code
      at: "2026-12-20T13:26:58Z"
      findings: 0
      tree: ab90dfff8c59df40110abefe98d54a98fb024a84d12166ce6dbe0863b11d2e8d
    - "n": 2
      by: claude-code
      at: "2026-12-20T13:26:58Z"
      findings: 0
      tree: ab90dfff8c59df40110abefe98d54a98fb024a84d12166ce6dbe0863b11d2e8d
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 2122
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
    at: "2026-12-20T13:26:23Z"
    tree: ab90dfff8c59df40110abefe98d54a98fb024a84d12166ce6dbe0863b11d2e8d
  commits:
    - eb6ac8c
  acceptance:
    total: 1
    done: 1
  audit:
    at: "2026-12-20T13:26:34Z"
    passed: true
    tree: ab90dfff8c59df40110abefe98d54a98fb024a84d12166ce6dbe0863b11d2e8d
    results:
      - name: aitk secret scan (tracked files)
        exit_code: 0
---

## Objective
The go.yml test step on windows-latest timed out on main at 1f15efa: internal/cli hit the default 10m package timeout (385-423s on earlier runs, stuck in FlushFileBuffers on a slow runner disk). Give the step -timeout 20m so a slow runner does not fail CI.

## Acceptance criteria
- [x] go.yml runs the test step with -timeout 20m and the Windows job passes on the PR

## Risk
Impact: only the go.yml test step's per-package timeout changes (10m default -> 20m); a hung test now fails after 20 minutes instead of 10.
Security (STRIDE): none; no new permissions, inputs, secrets or third-party actions.
Rollback: revert the one-line change in .github/workflows/go.yml.
Validation: go.yml dispatched on the branch at eb6ac8c; test (windows-latest), ubuntu, macos and vulncheck all passed.

## Notes

## Security checklist (OWASP ASVS 4.0.3)
<!-- Check each item when verified, or write "N/A: <reason>" after the text and check it. -->
- [x] V1 Architecture: trust boundaries and the components handling sensitive data are identified for this change — N/A: CI timeout flag only; no application code, data or endpoints change
- [x] V2 Authentication: credentials are verified server-side; no default, hard-coded, or weak secrets — N/A: CI timeout flag only; no application code, data or endpoints change
- [x] V3 Session management: session tokens are random, protected, invalidated on logout and expiry — N/A: CI timeout flag only; no application code, data or endpoints change
- [x] V4 Access control: every endpoint/action checks authorization server-side, deny by default (no IDOR) — N/A: CI timeout flag only; no application code, data or endpoints change
- [x] V5 Validation, sanitization and encoding: all input validated; output encoded; no injection (SQL, OS, template) — N/A: CI timeout flag only; no application code, data or endpoints change
- [x] V6 Stored cryptography: sensitive data at rest uses approved algorithms; keys are not in the code — N/A: CI timeout flag only; no application code, data or endpoints change
- [x] V7 Error handling and logging: errors reveal no internals; security events are logged without secrets — N/A: CI timeout flag only; no application code, data or endpoints change
- [x] V8 Data protection: personal/sensitive data is minimized, not cached or logged, and removable — N/A: CI timeout flag only; no application code, data or endpoints change
- [x] V9 Communication: TLS for all external traffic; certificates validated — N/A: CI timeout flag only; no application code, data or endpoints change
- [x] V10 Malicious code: no backdoors, time bombs, or unexplained network calls; dependencies are trusted — verified: only a timeout flag changes; no new action, dependency or network call
- [x] V11 Business logic: flows cannot be abused (limits, ordering, replay, race conditions) — N/A: CI timeout flag only; no application code, data or endpoints change
- [x] V12 Files and resources: uploads are type/size limited and stored safely; no path traversal or SSRF — N/A: CI timeout flag only; no application code, data or endpoints change
- [x] V13 API and web service: API inputs/outputs are schema-validated; CORS and rate limits are deliberate — N/A: CI timeout flag only; no application code, data or endpoints change
- [x] V14 Configuration: secure defaults, security headers, no debug in production, dependencies up to date — verified: CI configuration only; no secrets or permissions touched

## Evidence
<!-- Generated by aitk close. -->
- Check: `go vet ./... && go test -short ./...` → exit 0 at 2026-12-20T13:26:23Z (2122 ms)
- Acceptance criteria: 1/1 satisfied
- Commits: eb6ac8c
- Review pass 1 by claude-code: 0 findings
- Review pass 2 by claude-code (independent session of the same tool): 0 findings
