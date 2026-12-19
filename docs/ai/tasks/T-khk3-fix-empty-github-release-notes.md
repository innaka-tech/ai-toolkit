---
id: T-khk3
title: Fix empty GitHub release notes
status: done
profile: strict
tags:
  - bug
created: "2026-11-26T15:46:59Z"
updated: "2026-12-19T14:04:56Z"
closed: "2026-12-19T14:04:56Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: ef8eecdf068776b29cb6ed701bc3c7a57ad2d304
paths:
  - .claude-plugin/marketplace.json
  - .github/workflows/ci.yml
  - .github/workflows/go.yml
  - .github/workflows/release.yml
  - .goreleaser.yaml
  - CHANGELOG.md
  - README.en.md
  - README.md
  - cmd/aitk/release_config_test.go
  - commands/aitk-caveman.md
  - commands/aitk-creative.md
  - commands/aitk-deslop.md
  - commands/aitk-review.md
  - docs/how-to/ai-tools.md
  - docs/how-to/assistant.md
  - docs/how-to/autopilot.md
  - docs/how-to/commands.md
  - docs/how-to/quality.md
  - docs/how-to/standards.md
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
  - internal/cli/assistant_test.go
  - internal/cli/autopilot_test.go
  - internal/cli/cli.go
  - internal/cli/independent_review_test.go
  - internal/cli/init_adapters_test.go
  - internal/cli/plugin_test.go
  - internal/cli/review_loop_test.go
  - internal/cli/slop_test.go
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
  - internal/ops/slop.go
  - internal/ops/verify_staged_test.go
  - internal/ops/work.go
  - internal/plugin/detect.go
  - internal/plugin/gen/main.go
  - internal/plugin/hook_test.go
  - internal/plugin/plugin.go
  - internal/plugin/plugin_test.go
  - internal/profile/profile.go
  - internal/profile/profile_test.go
  - internal/project/gitrel_test.go
  - internal/project/project.go
  - internal/slash/slash.go
  - internal/slash/slash_test.go
  - internal/slop/slop.go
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
  - standards/anti-slop.md
  - standards/character.md
  - standards/review.md
  - standards/sdlc.md
review:
  passes:
    - "n": 1
      by: claude-code
      at: "2026-11-27T10:46:13Z"
      findings: 1
    - "n": 2
      by: claude-code
      at: "2026-11-28T14:40:13Z"
      findings: 0
      tree: a99c8aaa0d548e7ac070a064ba9dcc07582d5c1bd71daed04be09216a6aaa4ec
    - "n": 3
      by: claude-code
      at: "2026-11-28T14:43:16Z"
      findings: 0
      tree: 214f30565d1203f0830c4bf7e074f1e7ee9ba1ff776fe95e3327d4eab8cc5388
    - "n": 4
      by: claude-code
      at: "2026-11-28T14:43:24Z"
      findings: 0
      tree: 214f30565d1203f0830c4bf7e074f1e7ee9ba1ff776fe95e3327d4eab8cc5388
    - "n": 5
      by: claude-code
      at: "2026-12-19T14:03:16Z"
      findings: 3
      tree: 544dd875ba84ceb5da375a1b3f63ef830248c9f5c3333d1498566e8c5ad302e5
      independent: true
    - "n": 6
      by: claude-code
      at: "2026-12-19T14:04:17Z"
      findings: 1
      tree: 806c7ffa15733a1e5736b5537c4be80e0d0da3b5e0f83b91b6298cc5568febd0
      independent: true
    - "n": 7
      by: claude-code
      at: "2026-12-19T14:04:53Z"
      findings: 0
      tree: 806c7ffa15733a1e5736b5537c4be80e0d0da3b5e0f83b91b6298cc5568febd0
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 1571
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
    at: "2026-12-19T14:04:55Z"
    tree: 806c7ffa15733a1e5736b5537c4be80e0d0da3b5e0f83b91b6298cc5568febd0
  commits:
    - 00bf8f0
    - 0221cc0
    - 0746fc6
    - 0c38018
    - 0ca2b01
    - 0ca960f
    - 10a36ff
    - 136aa5f
    - 1a7016d
    - 1d9ae2e
    - 1f1bcac
    - 1fdc93e
    - "2155763"
    - 2415b48
    - 2496d40
    - "2643352"
    - 2664d21
    - 271b064
    - 2b90944
    - 2bc464e
    - 32d94da
    - "3377204"
    - 373d39f
    - 37d0caf
    - 3819aac
    - 39e5d8e
    - 3c22d6f
    - 3ce17cb
    - 433cacd
    - 43bbf78
    - 469218a
    - 4961d77
    - 4bb5164
    - 4da32ae
    - 4ed1ca1
    - 4f31a99
    - 521ceca
    - "5380689"
    - 55cf91d
    - 580b195
    - 5889ef8
    - 5ce4175
    - 5dc3b26
    - 5dd4fc8
    - 5f56ed7
    - 5fc985a
    - 614e445
    - 65f8d68
    - 6650ce0
    - 68e2ffc
    - "6931668"
    - 69f7ff5
    - 6ae4851
    - 6b0bbbf
    - 6b2f877
    - 6cf4673
    - 6d9db31
    - 703609d
    - 711f87a
    - 720eee5
    - 72f7def
    - 737962a
    - 76d18c2
    - "7749632"
    - 781f9b4
    - 79b5a8b
    - 7a6ad38
    - 7b4bd3b
    - 7ddb2c2
    - 7eb7ba8
    - 817b9f5
    - 823ee55
    - "8293849"
    - 835cf8a
    - 857eefd
    - 88582ea
    - 892a156
    - 8ac10dc
    - 8bb70ee
    - 8bdb7f4
    - 8db728f
    - 8ec7704
    - 8fd4b18
    - 90bc06e
    - 9155a0d
    - 93a44bc
    - 9427c27
    - 961f947
    - 965a3d9
    - 9a9e96a
    - 9aa0399
    - 9c18578
    - 9da9b10
    - 9f30046
    - a17c74b
    - a6fd853
    - b1f62bc
    - b3aa2d8
    - b3ab982
    - b8e2331
    - b94e03e
    - b9e10b0
    - bbe2988
    - bbfeef2
    - bf351e0
    - c00b1b6
    - c107372
    - c17d016
    - c199ad6
    - c2e801e
    - c564ac6
    - c5b27f3
    - c7e68ea
    - c94fb32
    - ca8c3cd
    - cc296fa
    - cca8318
    - d1d9725
    - d2fbdac
    - d5ea5b1
    - d62c3e1
    - d8ad330
    - d97b7d7
    - d9eb219
    - dad3cf3
    - db37267
    - db878f8
    - ddf02aa
    - de079f7
    - debacdc
    - e48ddeb
    - e4ef629
    - e8e70c0
    - ea0e71e
    - ea96777
    - eb4bc02
    - eb97883
    - ed6b80b
    - ed8da68
    - f0f9f97
    - f11e69b
    - f15ea21
    - f29fa53
    - f6617ba
    - f6c44b0
    - f79d8cf
    - fce0337
    - ff1cf8c
    - ff6c940
  acceptance:
    total: 2
    done: 2
  audit:
    at: "2026-12-19T14:04:55Z"
    passed: true
    tree: 806c7ffa15733a1e5736b5537c4be80e0d0da3b5e0f83b91b6298cc5568febd0
    results:
      - name: aitk secret scan (tracked files)
        exit_code: 0
  regression_tests:
    - cmd/aitk/release_config_test.go
    - docs/spec/cli.md
    - docs/spec/workflow.md
    - internal/audit/legacy_test.go
    - internal/cli/assistant_test.go
    - internal/cli/autopilot_test.go
    - internal/cli/init_adapters_test.go
    - internal/cli/review_loop_test.go
    - internal/cli/slop_test.go
    - internal/cli/symlink_docs_test.go
---

## Objective
(describe the outcome in one paragraph)

## Acceptance criteria
- [x] Given a v2.* tag, when release.yml runs GoReleaser with --release-notes from CHANGELOG.md, then the GitHub release body is that CHANGELOG section
- [x] Given .goreleaser.yaml, when goreleaser check runs, then the configuration is valid

## Risk
Impact: release pipeline only (.goreleaser.yaml changelog block). Binaries, archives, checksums, SBOM and cosign signing are untouched; only the GitHub release body changes from empty to the CHANGELOG.md section that release.yml already extracts.
Security (STRIDE): no new input or credential; release notes come from CHANGELOG.md in the tagged commit (tampering requires a merged commit, same as today). No change to token scope or signing.
Rollback: restore `changelog: disable: true` (one line) before the next tag; already published releases are unaffected.
Validation: regression test cmd/aitk/release_config_test.go (fails on the old config); goreleaser v2.20.3 local release with --skip=publish,sign,sbom,validate: old config skips the changelog pipe (0 'generating changelog'), new config runs it and loads --release-notes; `goreleaser check` validates the config; aitk check passes.

## Notes

## Security checklist (OWASP ASVS 4.0.3)
<!-- Check each item when verified, or write "N/A: <reason>" after the text and check it. -->
- [x] V1 Architecture: trust boundaries and the components handling sensitive data are identified for this change Verified: the only boundary is CHANGELOG.md (tagged commit) → GoReleaser → GitHub release body; no sensitive data handled.
- [x] V2 Authentication: credentials are verified server-side; no default, hard-coded, or weak secrets N/A: no authentication change; GITHUB_TOKEN usage in release.yml unchanged.
- [x] V3 Session management: session tokens are random, protected, invalidated on logout and expiry N/A: no sessions.
- [x] V4 Access control: every endpoint/action checks authorization server-side, deny by default (no IDOR) N/A: no endpoints; release permissions in release.yml unchanged.
- [x] V5 Validation, sanitization and encoding: all input validated; output encoded; no injection (SQL, OS, template) Verified: release notes are markdown from CHANGELOG.md passed as a file, not interpolated into a shell command or template.
- [x] V6 Stored cryptography: sensitive data at rest uses approved algorithms; keys are not in the code N/A: no stored cryptography; cosign signing config unchanged.
- [x] V7 Error handling and logging: errors reveal no internals; security events are logged without secrets N/A: no error handling or logging change.
- [x] V8 Data protection: personal/sensitive data is minimized, not cached or logged, and removable N/A: no personal data; release notes are public changelog text.
- [x] V9 Communication: TLS for all external traffic; certificates validated N/A: no new network traffic.
- [x] V10 Malicious code: no backdoors, time bombs, or unexplained network calls; dependencies are trusted Verified: config-only deletion plus a test; no new dependency (test uses go.yaml.in/yaml/v3 already in go.mod).
- [x] V11 Business logic: flows cannot be abused (limits, ordering, replay, race conditions) N/A: no business flow.
- [x] V12 Files and resources: uploads are type/size limited and stored safely; no path traversal or SSRF N/A: no file uploads or paths from users.
- [x] V13 API and web service: API inputs/outputs are schema-validated; CORS and rate limits are deliberate N/A: no API.
- [x] V14 Configuration: secure defaults, security headers, no debug in production, dependencies up to date Verified: goreleaser check passes; only the changelog block changed.

## Evidence
<!-- Generated by aitk close. -->
- Check: `go vet ./... && go test -short ./...` → exit 0 at 2026-12-19T14:04:55Z (1571 ms)
- Acceptance criteria: 2/2 satisfied
- Commits: 00bf8f0, 0221cc0, 0746fc6, 0c38018, 0ca2b01, 0ca960f, 10a36ff, 136aa5f, 1a7016d, 1d9ae2e, 1f1bcac, 1fdc93e, 2155763, 2415b48, 2496d40, 2643352, 2664d21, 271b064, 2b90944, 2bc464e, 32d94da, 3377204, 373d39f, 37d0caf, 3819aac, 39e5d8e, 3c22d6f, 3ce17cb, 433cacd, 43bbf78, 469218a, 4961d77, 4bb5164, 4da32ae, 4ed1ca1, 4f31a99, 521ceca, 5380689, 55cf91d, 580b195, 5889ef8, 5ce4175, 5dc3b26, 5dd4fc8, 5f56ed7, 5fc985a, 614e445, 65f8d68, 6650ce0, 68e2ffc, 6931668, 69f7ff5, 6ae4851, 6b0bbbf, 6b2f877, 6cf4673, 6d9db31, 703609d, 711f87a, 720eee5, 72f7def, 737962a, 76d18c2, 7749632, 781f9b4, 79b5a8b, 7a6ad38, 7b4bd3b, 7ddb2c2, 7eb7ba8, 817b9f5, 823ee55, 8293849, 835cf8a, 857eefd, 88582ea, 892a156, 8ac10dc, 8bb70ee, 8bdb7f4, 8db728f, 8ec7704, 8fd4b18, 90bc06e, 9155a0d, 93a44bc, 9427c27, 961f947, 965a3d9, 9a9e96a, 9aa0399, 9c18578, 9da9b10, 9f30046, a17c74b, a6fd853, b1f62bc, b3aa2d8, b3ab982, b8e2331, b94e03e, b9e10b0, bbe2988, bbfeef2, bf351e0, c00b1b6, c107372, c17d016, c199ad6, c2e801e, c564ac6, c5b27f3, c7e68ea, c94fb32, ca8c3cd, cc296fa, cca8318, d1d9725, d2fbdac, d5ea5b1, d62c3e1, d8ad330, d97b7d7, d9eb219, dad3cf3, db37267, db878f8, ddf02aa, de079f7, debacdc, e48ddeb, e4ef629, e8e70c0, ea0e71e, ea96777, eb4bc02, eb97883, ed6b80b, ed8da68, f0f9f97, f11e69b, f15ea21, f29fa53, f6617ba, f6c44b0, f79d8cf, fce0337, ff1cf8c, ff6c940
- Review pass 1 by claude-code: 1 findings
- Review pass 2 by claude-code: 0 findings
- Review pass 3 by claude-code: 0 findings
- Review pass 4 by claude-code: 0 findings
- Review pass 5 by claude-code (independent session of the same tool): 3 findings
- Review pass 6 by claude-code (independent session of the same tool): 1 findings
- Review pass 7 by claude-code (independent session of the same tool): 0 findings
