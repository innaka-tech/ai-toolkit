---
id: T-7zy8
title: Write character/talk rules into every tool's always-loaded files
status: done
profile: standard
tags:
  - feature
created: "2026-12-17T15:10:59Z"
updated: "2026-12-17T15:55:37Z"
closed: "2026-12-17T15:55:37Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: e8e70c06f29db84830054e2487f7de685c9d14d9
paths:
  - CHANGELOG.md
  - README.en.md
  - README.md
  - docs/how-to/assistant.md
  - docs/spec/integrations.md
  - internal/adapters/adapters.go
  - internal/adapters/style_test.go
  - internal/brief/assistant.go
  - internal/brief/brief.go
  - internal/cli/cli.go
  - internal/cli/style_files_test.go
  - internal/doctor/doctor.go
  - internal/mcpserver/server.go
  - internal/mcpserver/server_test.go
  - internal/project/project.go
  - internal/style/style.go
review:
  passes:
    - "n": 1
      by: claude-code
      at: "2026-12-17T15:21:52Z"
      findings: 3
      tree: 8fbd7f2ea31794c43c4f7dc8678ccc7ac74f35c411f36dbc5e29b27c6c0cd004
    - "n": 2
      by: claude-code
      at: "2026-12-17T15:27:21Z"
      findings: 3
      tree: 6d80e7ccebe60807761c141c7dd0311a72b02948db5add6673b8d708f15216da
    - "n": 3
      by: claude-code
      at: "2026-12-17T15:36:22Z"
      findings: 2
      tree: 5324a0debaf636bb8d48ab2142d3b2128b808e8709dc4b5304ffaecbae6f6018
    - "n": 4
      by: claude-code
      at: "2026-12-17T15:41:52Z"
      findings: 3
      tree: 9153f8f7700c12f7486326bac614e84a2011ecb3fa2cc20ceb3fb0736db721ba
    - "n": 5
      by: claude-code
      at: "2026-12-17T15:46:42Z"
      findings: 1
      tree: d2b3275ff71a6559c1b35e797abd65fa728c731f3b5141b35c38ecb782ebe138
    - "n": 6
      by: claude-code
      at: "2026-12-17T15:51:14Z"
      findings: 2
      tree: 81facae63f8e11ca536cf76dd3b7fe5319d51fb3411087fdfde7dfe019a316bc
    - "n": 7
      by: claude-code
      at: "2026-12-17T15:55:32Z"
      findings: 0
      tree: 5e837d72cb930126124da5c468549bc48d704a7f628158ad01ee5cecc4d3cf4d
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 50135
    summary: |-
      …/v2/internal/doc	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/doctor	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/fsx	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/gates	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/gitx	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/handoff	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/heal	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/jsonedit	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/knowledge	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/mcpserver	0.940s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/migrate	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/ops	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugins	1.583s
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
    at: "2026-12-17T15:53:54Z"
    tree: 5e837d72cb930126124da5c468549bc48d704a7f628158ad01ee5cecc4d3cf4d
  commits:
    - 00bf8f0
    - 271b064
    - 5dc3b26
    - 68e2ffc
    - b9e10b0
    - bbfeef2
    - c199ad6
  acceptance:
    total: 4
    done: 4
---

## Objective
(describe the outcome in one paragraph)

## Acceptance criteria
- [x] AGENTS.md carries a managed style block matching aitk.toml [assistant]
- [x] tool rule files (windsurf, cline, roo, kiro, cursor, copilot, junie) carry the same rules
- [x] MCP server instructions carry the rules, with per-person env overrides
- [x] brief and doctor report a stale style block; adapters sync fixes it

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes

## Evidence
<!-- Generated by aitk close. -->
- Check: `go vet ./... && go test -short ./...` → exit 0 at 2026-12-17T15:53:54Z (50135 ms)
- Acceptance criteria: 4/4 satisfied
- Commits: 00bf8f0, 271b064, 5dc3b26, 68e2ffc, b9e10b0, bbfeef2, c199ad6
- Review pass 1 by claude-code: 3 findings
- Review pass 2 by claude-code: 3 findings
- Review pass 3 by claude-code: 2 findings
- Review pass 4 by claude-code: 3 findings
- Review pass 5 by claude-code: 1 findings
- Review pass 6 by claude-code: 2 findings
- Review pass 7 by claude-code: 0 findings
