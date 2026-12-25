---
id: T-b7e9
title: Release v2.15.0
status: done
profile: strict
profile_pinned: true
tags:
  - release
created: "2026-12-25T01:46:08Z"
updated: "2026-12-25T01:49:45Z"
closed: "2026-12-25T01:49:45Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: 7091b498012c22bf6ce7cc9bd569dfdce8121a53
paths:
  - CHANGELOG.md
  - README.en.md
  - README.md
  - docs/how-to/brain.md
  - docs/reference/cli.md
  - docs/spec/cli.md
  - docs/spec/workflow.md
  - internal/brain/brain.go
  - internal/brain/moments.go
  - internal/brain/person.go
  - internal/brain/recall.go
  - internal/brain/sources.go
  - internal/brain/sources_test.go
  - internal/brain/sync.go
  - internal/brain/sync_test.go
  - internal/brief/brief.go
  - internal/cli/brain.go
  - internal/cli/brain_moments_test.go
  - internal/cli/brain_person_test.go
  - internal/cli/brain_test.go
  - internal/cli/cli.go
  - internal/ops/ops.go
  - internal/project/project.go
  - internal/secrets/secrets.go
  - schemas/config.schema.json
  - schemas/knowledge-entry.schema.json
review:
  passes:
    - "n": 1
      by: claude-code
      at: "2026-12-25T01:49:21Z"
      findings: 1
      tree: 5386d7f5477cb9e2c865ce5da4242a555e7f0f8e1614b6e6dd7cc3990058ac07
      independent: true
    - "n": 2
      by: claude-code
      at: "2026-12-25T01:49:44Z"
      findings: 0
      tree: 4806127636c35012ecc1754503b575c977ab6c3e12b8fca5da6975e4b58fd553
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 2740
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
    at: "2026-12-25T01:49:24Z"
    tree: 4806127636c35012ecc1754503b575c977ab6c3e12b8fca5da6975e4b58fd553
  commits:
    - 534aedb
    - b8bf291
  acceptance:
    total: 1
    done: 1
  audit:
    at: "2026-12-25T01:49:44Z"
    passed: true
    tree: 4806127636c35012ecc1754503b575c977ab6c3e12b8fca5da6975e4b58fd553
    results:
      - name: aitk secret scan (tracked files)
        exit_code: 0
---

## Objective
v2.15.0 is ready to tag once PR 50 is merged: the CHANGELOG describes everything since v2.14.0.

## Acceptance criteria
- [x] CHANGELOG has a dated 2.15.0 section with everything since v2.14.0

## Risk

Impact: releases the 2nd brain (off by default), warnings on failing commands, and a secret scan that splits at every line break. This task itself only adds the CHANGELOG section.
Security (STRIDE): the release carries T-hnvd, T-8h0f, T-5jzb and T-dpf1; their boundaries are repository to vault (secrets withheld), vault to brief (data, one line), and vault to repository (a person only). Raw deploy output is filtered before it reaches a committed incident file; the filter is best effort.
Rollback: install v2.14.0 again with the installer (`AITK_VERSION=v2.14.0`); `[brain] enabled = false` turns the feature off; vault notes are plain Markdown.
Validation: independent reviews of each task to 0, mutation checks, `aitk check`, `aitk audit`, CI on three systems must pass at the final head before the merge.

## Notes

## Security checklist (OWASP ASVS 4.0.3)
<!-- Check each item when verified, or write "N/A: <reason>" after the text and check it. -->
- [x] V1 Architecture: trust boundaries and the components handling sensitive data are identified for this change Verified: see T-dpf1, T-5jzb and T-hnvd; boundaries are listed under Risk.
- [x] V2 Authentication: credentials are verified server-side; no default, hard-coded, or weak secrets N/A: no authentication; no secrets in the code (aitk audit).
- [x] V3 Session management: session tokens are random, protected, invalidated on logout and expiry N/A: no sessions.
- [x] V4 Access control: every endpoint/action checks authorization server-side, deny by default (no IDOR) Verified: promote and import refuse agents (tests); cooperative, as ADR-0012 states.
- [x] V5 Validation, sanitization and encoding: all input validated; output encoded; no injection (SQL, OS, template) Verified: vault text is one line in the brief and the knowledge file; MCP server names are validated (tests).
- [x] V6 Stored cryptography: sensitive data at rest uses approved algorithms; keys are not in the code N/A: SHA-256 only names files and detects edits.
- [x] V7 Error handling and logging: errors reveal no internals; security events are logged without secrets Verified: refusals name the rule, not the value; incident output is filtered (tests).
- [x] V8 Data protection: personal/sensitive data is minimized, not cached or logged, and removable Verified: secret-like text is withheld in sync, recall, incidents, promote and import; visibility keeps work and personal apart.
- [x] V9 Communication: TLS for all external traffic; certificates validated N/A: no network traffic added.
- [x] V10 Malicious code: no backdoors, time bombs, or unexplained network calls; dependencies are trusted Verified: go.mod and go.sum are unchanged since v2.14.0; CI vulncheck passes.
- [x] V11 Business logic: flows cannot be abused (limits, ordering, replay, race conditions) Verified: syncs are idempotent; imports hold the project lock.
- [x] V12 Files and resources: uploads are type/size limited and stored safely; no path traversal or SSRF Verified: links and paths leaving the vault are refused; file sizes are capped (tests).
- [x] V13 API and web service: API inputs/outputs are schema-validated; CORS and rate limits are deliberate Verified: envelopes, config and knowledge entries are schema-validated.
- [x] V14 Configuration: secure defaults, security headers, no debug in production, dependencies up to date Verified: off until the project and the person both opt in.

## Evidence
<!-- Generated by aitk close. -->
- Check: `go vet ./... && go test -short ./...` → exit 0 at 2026-12-25T01:49:24Z (2740 ms)
- Acceptance criteria: 1/1 satisfied
- Commits: 534aedb, b8bf291
- Review pass 1 by claude-code (independent session of the same tool): 1 findings
- Review pass 2 by claude-code (independent session of the same tool): 0 findings
