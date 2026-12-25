---
id: T-dpf1
title: '2nd brain phase 3: a person promotes notes to every project and imports hand-written notes'
status: done
profile: strict
tags:
  - feature
created: "2026-12-25T01:05:23Z"
updated: "2026-12-25T01:46:08Z"
closed: "2026-12-25T01:46:08Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: 92797639f70e785db6e5a2ecc05e0fc764158737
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
      at: "2026-12-25T01:16:53Z"
      findings: 12
      tree: a4fff03a1b328a03d1426cac6f719f39f5b4ab5ab8dec32e27fafdbd1992944d
      independent: true
    - "n": 2
      by: claude-code
      at: "2026-12-25T01:29:42Z"
      findings: 5
      tree: 4efec530121a10ca11bf124339861894d3a4c3ba05adccff59bbbff6ed912f59
      independent: true
    - "n": 3
      by: claude-code
      at: "2026-12-25T01:38:08Z"
      findings: 1
      tree: 5b346219a9300999da5a864e4616ade637ff80ea0ec8e1e9ea55cf7fbb8b6d2c
      independent: true
    - "n": 4
      by: claude-code
      at: "2026-12-25T01:43:55Z"
      findings: 0
      tree: 3ecc5031c8c0afb9ae40e5b90e1cef5fabf8b3907bc0fc930e726131cf173981
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 78712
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
    at: "2026-12-25T01:45:58Z"
    tree: 7ee503540894b5ffc3a9aba41fc59232b22313d22d5660cefe3157165d9afe8d
  commits:
    - "0179918"
    - 27efad1
    - 32d404a
    - e83c142
    - ff0c2d3
  acceptance:
    total: 4
    done: 4
  audit:
    at: "2026-12-25T01:45:58Z"
    passed: true
    tree: 7ee503540894b5ffc3a9aba41fc59232b22313d22d5660cefe3157165d9afe8d
    results:
      - name: aitk secret scan (tracked files)
        exit_code: 0
---

## Objective
(describe the outcome in one paragraph)

## Acceptance criteria
- [x] aitk brain promote copies a lesson, rule or decision to aitk/Global, only for a person, never over an edited file, never with secrets
- [x] promoted notes are recalled in projects of any visibility, once, and never in their own repository
- [x] aitk brain import previews one hand-written note and writes it to the knowledge inbox only with --yes from a person
- [x] ADR-0012, spec, how-to, CHANGELOG, READMEs and reference updated

## Risk

Impact: two new commands and a shared line splitter for secret scans (close, knowledge add, sync, recall, import). Projects without `[brain] enabled` see only the wider scan. No stored format changes; knowledge entries may carry `source=vault:<path>`.
Security (STRIDE): Tampering: vault text cannot add entries or fields to the knowledge file (one line, comment marks removed) and paths resolve inside the vault only. Information disclosure: work notes reach personal projects only when a person promotes one; secrets are scanned on the original lines before promote and import. Elevation: both writes are refused for AI agents by environment markers, which is cooperative, not a sandbox (ADR-0012).
Rollback: revert the commits, or stay on v2.14.0; files in `aitk/Global/` are plain Markdown and can be deleted. Imported entries are ordinary lines in git.
Validation: tests for every refusal and state, mutation checks of the guards, four independent review passes ending at 0, `aitk check`, CI on three systems.

## Notes

## Security checklist (OWASP ASVS 4.0.3)
<!-- Check each item when verified, or write "N/A: <reason>" after the text and check it. -->
- [x] V1 Architecture: trust boundaries and the components handling sensitive data are identified for this change Verified: two boundaries, vault to repository (import) and project to all projects (promote); both need a person (ADR-0012).
- [x] V2 Authentication: credentials are verified server-side; no default, hard-coded, or weak secrets N/A: no authentication; no secrets in the code.
- [x] V3 Session management: session tokens are random, protected, invalidated on logout and expiry N/A: no sessions.
- [x] V4 Access control: every endpoint/action checks authorization server-side, deny by default (no IDOR) Verified: agents are refused for both writes (tests); the check reads environment markers, so it is cooperative, as ADR-0012 states.
- [x] V5 Validation, sanitization and encoding: all input validated; output encoded; no injection (SQL, OS, template) Verified: imported text becomes one line without comment marks, source paths are URL-escaped, and the entry is schema-validated (tests, including nested marks).
- [x] V6 Stored cryptography: sensitive data at rest uses approved algorithms; keys are not in the code N/A: no stored cryptography; SHA-256 only names files and detects edits.
- [x] V7 Error handling and logging: errors reveal no internals; security events are logged without secrets Verified: refusals name the rule and the file, never the secret value (tests).
- [x] V8 Data protection: personal/sensitive data is minimized, not cached or logged, and removable Verified: secret-like text is refused in promote, import and preview; work notes reach personal projects only by promote; a copy is removed by deleting its file.
- [x] V9 Communication: TLS for all external traffic; certificates validated N/A: no network traffic.
- [x] V10 Malicious code: no backdoors, time bombs, or unexplained network calls; dependencies are trusted Verified: go.mod and go.sum are unchanged and no network or process code was added.
- [x] V11 Business logic: flows cannot be abused (limits, ordering, replay, race conditions) Verified: import writes under the project lock and only once per finding. Promote reads and then writes atomically without a lock: a person's edit within that instant could be lost; accepted.
- [x] V12 Files and resources: uploads are type/size limited and stored safely; no path traversal or SSRF Verified: links are resolved and must stay in the vault, notes are limited to 256 KB and 600 characters, links below aitk/ are refused (tests).
- [x] V13 API and web service: API inputs/outputs are schema-validated; CORS and rate limits are deliberate Verified: the result envelope and knowledge entry are schema-validated; no web service, and no MCP tool for these commands.
- [x] V14 Configuration: secure defaults, security headers, no debug in production, dependencies up to date Verified: off by default ([brain] enabled and a connected vault); import previews by default.

## Evidence
<!-- Generated by aitk close. -->
- Check: `go vet ./... && go test -short ./...` → exit 0 at 2026-12-25T01:45:58Z (78712 ms)
- Acceptance criteria: 4/4 satisfied
- Commits: 0179918, 27efad1, 32d404a, e83c142, ff0c2d3
- Review pass 1 by claude-code (independent session of the same tool): 12 findings
- Review pass 2 by claude-code (independent session of the same tool): 5 findings
- Review pass 3 by claude-code (independent session of the same tool): 1 findings
- Review pass 4 by claude-code (independent session of the same tool): 0 findings
