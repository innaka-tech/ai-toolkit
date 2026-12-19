---
id: T-bq2a
title: Fix aitk close when docs/ is a symlink
status: done
profile: strict
created: "2026-11-28T02:09:55Z"
updated: "2026-12-19T14:01:22Z"
closed: "2026-12-19T14:01:22Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: 781f9b4a6f130828994f0f1fa20253c581af2946
paths:
  - .claude-plugin/marketplace.json
  - .github/workflows/ci.yml
  - .github/workflows/go.yml
  - .goreleaser.yaml
  - CHANGELOG.md
  - README.en.md
  - README.md
  - cmd/aitk/release_config_test.go
  - commands/aitk-review.md
  - docs/how-to/ai-tools.md
  - docs/how-to/assistant.md
  - docs/how-to/autopilot.md
  - docs/how-to/quality.md
  - docs/reference/cli.md
  - docs/spec/cli.md
  - docs/spec/integrations.md
  - docs/spec/workflow.md
  - internal/adapters/adapters.go
  - internal/adapters/adapters_test.go
  - internal/adapters/global.go
  - internal/adapters/plugin_test.go
  - internal/adapters/style_test.go
  - internal/audit/audit.go
  - internal/audit/legacy_test.go
  - internal/brief/assistant.go
  - internal/brief/brief.go
  - internal/cli/autopilot_test.go
  - internal/cli/cli.go
  - internal/cli/independent_review_test.go
  - internal/cli/init_adapters_test.go
  - internal/cli/plugin_test.go
  - internal/cli/review_loop_test.go
  - internal/cli/standards.go
  - internal/cli/style_files_test.go
  - internal/cli/symlink_docs_test.go
  - internal/compat/gitattributes.go
  - internal/doctor/doctor.go
  - internal/gates/gates.go
  - internal/gates/run_e2e_test.go
  - internal/handoff/handoff.go
  - internal/handoff/handoff_test.go
  - internal/heal/heal.go
  - internal/knowledge/knowledge.go
  - internal/mcpserver/server.go
  - internal/mcpserver/server_test.go
  - internal/migrate/migrate.go
  - internal/ops/debt.go
  - internal/ops/impact.go
  - internal/ops/import_frameworks.go
  - internal/ops/ops.go
  - internal/ops/quality.go
  - internal/ops/release.go
  - internal/ops/run.go
  - internal/ops/run_independent_test.go
  - internal/ops/verify_staged_test.go
  - internal/ops/work.go
  - internal/plugin/detect.go
  - internal/plugin/gen/main.go
  - internal/plugin/hook_test.go
  - internal/plugin/plugin.go
  - internal/plugin/plugin_test.go
  - internal/profile/profile.go
  - internal/project/gitrel_test.go
  - internal/project/project.go
  - internal/slash/slash.go
  - internal/style/style.go
  - internal/task/task.go
  - plugins/aitk/.claude-plugin/plugin.json
  - plugins/aitk/.mcp.json
  - plugins/aitk/commands/analyst.md
  - plugins/aitk/commands/architect.md
  - plugins/aitk/commands/auditor.md
  - plugins/aitk/commands/caveman.md
  - plugins/aitk/commands/check.md
  - plugins/aitk/commands/close.md
  - plugins/aitk/commands/creative.md
  - plugins/aitk/commands/dba.md
  - plugins/aitk/commands/deslop.md
  - plugins/aitk/commands/devops.md
  - plugins/aitk/commands/fix.md
  - plugins/aitk/commands/handover.md
  - plugins/aitk/commands/hunt.md
  - plugins/aitk/commands/impact.md
  - plugins/aitk/commands/lean.md
  - plugins/aitk/commands/next.md
  - plugins/aitk/commands/plan.md
  - plugins/aitk/commands/pm.md
  - plugins/aitk/commands/qa.md
  - plugins/aitk/commands/release.md
  - plugins/aitk/commands/review.md
  - plugins/aitk/commands/security.md
  - plugins/aitk/commands/start.md
  - plugins/aitk/commands/status.md
  - plugins/aitk/commands/team.md
  - plugins/aitk/commands/uat.md
  - plugins/aitk/commands/ux.md
  - plugins/aitk/commands/writer.md
  - plugins/aitk/hooks/hooks.json
  - plugins/aitk/skills/aitk/SKILL.md
  - schemas/config.schema.json
  - schemas/task.schema.json
  - standards/review.md
  - standards/sdlc.md
review:
  passes:
    - "n": 1
      by: claude-code
      at: "2026-11-28T02:19:51Z"
      findings: 4
    - "n": 2
      by: claude-code
      at: "2026-11-28T02:32:20Z"
      findings: 3
    - "n": 3
      by: claude-code
      at: "2026-11-28T06:49:39Z"
      findings: 3
    - "n": 4
      by: claude-code
      at: "2026-11-28T06:54:35Z"
      findings: 0
    - "n": 5
      by: claude-code
      at: "2026-11-28T14:40:13Z"
      findings: 2
      tree: a99c8aaa0d548e7ac070a064ba9dcc07582d5c1bd71daed04be09216a6aaa4ec
    - "n": 6
      by: claude-code
      at: "2026-11-28T14:48:26Z"
      findings: 1
      tree: 214f30565d1203f0830c4bf7e074f1e7ee9ba1ff776fe95e3327d4eab8cc5388
    - "n": 7
      by: claude-code
      at: "2026-12-19T14:01:10Z"
      findings: 0
      tree: 8220ae2b0c632cb4d86b1a9b9e18c34792d7690e684ab3858e80b61e85b345da
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 3000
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
    at: "2026-12-19T14:01:19Z"
    tree: 8220ae2b0c632cb4d86b1a9b9e18c34792d7690e684ab3858e80b61e85b345da
  commits:
    - 00bf8f0
    - 0c38018
    - 10a36ff
    - 136aa5f
    - 1a7016d
    - 1f1bcac
    - "2155763"
    - 2415b48
    - "2643352"
    - 2664d21
    - 271b064
    - 2b90944
    - 2bc464e
    - "3377204"
    - 37d0caf
    - 39e5d8e
    - 3c22d6f
    - 3ce17cb
    - 4961d77
    - 4bb5164
    - 4da32ae
    - 4ed1ca1
    - 4f31a99
    - 521ceca
    - 580b195
    - 5889ef8
    - 5ce4175
    - 5dc3b26
    - 5f56ed7
    - 5fc985a
    - 6650ce0
    - 68e2ffc
    - "6931668"
    - 69f7ff5
    - 6ae4851
    - 6b2f877
    - 6cf4673
    - 6d9db31
    - 703609d
    - 711f87a
    - 720eee5
    - 72f7def
    - 737962a
    - 76d18c2
    - 79b5a8b
    - 7a6ad38
    - 7ddb2c2
    - 817b9f5
    - "8293849"
    - 857eefd
    - 892a156
    - 8bb70ee
    - 8bdb7f4
    - 8db728f
    - 90bc06e
    - 9155a0d
    - 9427c27
    - 9a9e96a
    - 9da9b10
    - 9f30046
    - a6fd853
    - b1f62bc
    - b8e2331
    - b94e03e
    - b9e10b0
    - bbe2988
    - bbfeef2
    - bf351e0
    - c00b1b6
    - c17d016
    - c199ad6
    - c564ac6
    - c5b27f3
    - c94fb32
    - ca8c3cd
    - cc296fa
    - d1d9725
    - d62c3e1
    - d97b7d7
    - db878f8
    - de079f7
    - debacdc
    - e48ddeb
    - e4ef629
    - e8e70c0
    - ea0e71e
    - eb4bc02
    - eb97883
    - ed6b80b
    - ed8da68
    - f0f9f97
    - f15ea21
    - f6617ba
    - f79d8cf
    - fce0337
    - ff6c940
  acceptance:
    total: 2
    done: 2
  audit:
    at: "2026-12-19T14:01:21Z"
    passed: true
    tree: 8220ae2b0c632cb4d86b1a9b9e18c34792d7690e684ab3858e80b61e85b345da
    results:
      - name: aitk secret scan (tracked files)
        exit_code: 0
---

## Objective
(describe the outcome in one paragraph)

## Acceptance criteria
- [x] Given a repo whose docs/ is a symlink inside the repo, when the agent runs aitk check then aitk close, then close succeeds
- [x] aitk run can commit a handover in such a repo

## Risk
Impact: path mapping for aitk's own files in the fingerprint, change list, pre-commit/ci schema gate, audit secret scan, doctor, impact, import bmad, release and run handover. In a repository without symlinks GitRel/AitkRel return paths unchanged, so behaviour there is identical (full suite passes; a .gitattributes byte-for-byte check in a plain repo). Performance: GitRel is cached per Project; aitk check on 40k untracked files 0.57 s (main) vs 0.60 s.
Security (STRIDE): Tampering/Elevation — the pre-commit and ci schema gates now see task files behind a link that they previously skipped (a gap closed, not opened); a link pointing outside the repository, to the root, or unresolvable is never mapped, so aitk does not start excluding or reading paths outside the repo. Information disclosure — the secret scan still scans everything except _legacy; the _legacy skip only matches inside the repo. No new network, no new writes outside the repo.
Rollback: revert the PR; no data or schema migration (no new fields in task, handoff or config files).
Validation: e2e tests for close, run --commit handover, pre-commit schema rejection, symlinked CLAUDE.md, impact/import/release behind the link; unit tests for GitRel/AitkRel (plain, missing, docs link, docs/ai link, outside link, link to root) and the audit _legacy skip; each fix mutation-checked; aitk check passes.

## Notes

## Security checklist (OWASP ASVS 4.0.3)
<!-- Check each item when verified, or write "N/A: <reason>" after the text and check it. -->
- [x] V1 Architecture: trust boundaries and the components handling sensitive data are identified for this change — the boundary is the repository root: GitRel maps only paths that resolve inside it
- [x] V2 Authentication: credentials are verified server-side; no default, hard-coded, or weak secrets — N/A: no authentication in this change
- [x] V3 Session management: session tokens are random, protected, invalidated on logout and expiry — N/A: no sessions
- [x] V4 Access control: every endpoint/action checks authorization server-side, deny by default (no IDOR) — N/A: no endpoints or actions with authorization
- [x] V5 Validation, sanitization and encoding: all input validated; output encoded; no injection (SQL, OS, template) — mapped paths go to git as separate arguments after `--` (no shell); they come from the filesystem layout and aitk.toml, as before
- [x] V6 Stored cryptography: sensitive data at rest uses approved algorithms; keys are not in the code — N/A: no cryptography
- [x] V7 Error handling and logging: errors reveal no internals; security events are logged without secrets — unchanged; an unresolvable path falls back to its literal name
- [x] V8 Data protection: personal/sensitive data is minimized, not cached or logged, and removable — N/A: no personal data
- [x] V9 Communication: TLS for all external traffic; certificates validated — N/A: no network traffic
- [x] V10 Malicious code: no backdoors, time bombs, or unexplained network calls; dependencies are trusted — no new dependencies or network calls
- [x] V11 Business logic: flows cannot be abused (limits, ordering, replay, race conditions) — the pre-commit/ci schema gates now see task files behind a link (a gap closed); GitRel results are cached per Project (one command), so a layout change mid-command is not seen until the next command
- [x] V12 Files and resources: uploads are type/size limited and stored safely; no path traversal or SSRF — links resolving outside the repository, to the root, or unresolvable are never mapped (unit-tested)
- [x] V13 API and web service: API inputs/outputs are schema-validated; CORS and rate limits are deliberate — N/A: no API or web service
- [x] V14 Configuration: secure defaults, security headers, no debug in production, dependencies up to date — no configuration changes

## Evidence
<!-- Generated by aitk close. -->
- Check: `go vet ./... && go test -short ./...` → exit 0 at 2026-12-19T14:01:19Z (3000 ms)
- Acceptance criteria: 2/2 satisfied
- Commits: 00bf8f0, 0c38018, 10a36ff, 136aa5f, 1a7016d, 1f1bcac, 2155763, 2415b48, 2643352, 2664d21, 271b064, 2b90944, 2bc464e, 3377204, 37d0caf, 39e5d8e, 3c22d6f, 3ce17cb, 4961d77, 4bb5164, 4da32ae, 4ed1ca1, 4f31a99, 521ceca, 580b195, 5889ef8, 5ce4175, 5dc3b26, 5f56ed7, 5fc985a, 6650ce0, 68e2ffc, 6931668, 69f7ff5, 6ae4851, 6b2f877, 6cf4673, 6d9db31, 703609d, 711f87a, 720eee5, 72f7def, 737962a, 76d18c2, 79b5a8b, 7a6ad38, 7ddb2c2, 817b9f5, 8293849, 857eefd, 892a156, 8bb70ee, 8bdb7f4, 8db728f, 90bc06e, 9155a0d, 9427c27, 9a9e96a, 9da9b10, 9f30046, a6fd853, b1f62bc, b8e2331, b94e03e, b9e10b0, bbe2988, bbfeef2, bf351e0, c00b1b6, c17d016, c199ad6, c564ac6, c5b27f3, c94fb32, ca8c3cd, cc296fa, d1d9725, d62c3e1, d97b7d7, db878f8, de079f7, debacdc, e48ddeb, e4ef629, e8e70c0, ea0e71e, eb4bc02, eb97883, ed6b80b, ed8da68, f0f9f97, f15ea21, f6617ba, f79d8cf, fce0337, ff6c940
- Review pass 1 by claude-code: 4 findings
- Review pass 2 by claude-code: 3 findings
- Review pass 3 by claude-code: 3 findings
- Review pass 4 by claude-code: 0 findings
- Review pass 5 by claude-code: 2 findings
- Review pass 6 by claude-code: 1 findings
- Review pass 7 by claude-code (independent session of the same tool): 0 findings
