---
id: T-7zy8
title: Write character/talk rules into every tool's always-loaded files
status: in_progress
profile: standard
tags:
  - feature
created: "2026-12-17T15:10:59Z"
updated: "2026-12-17T15:18:36Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: e8e70c06f29db84830054e2487f7de685c9d14d9
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 85354
    summary: |-
      …a-tech/ai-toolkit/v2/internal/doc	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/doctor	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/fsx	0.542s
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/gates	83.479s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/gitx	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/handoff	0.221s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/heal	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/jsonedit	0.003s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/knowledge	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/mcpserver	0.800s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/migrate	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/ops	0.414s
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugins	1.750s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/proc	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/profile	0.733s
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/project	0.100s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/release	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/schema	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/secrets	0.005s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/session	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/slash	0.008s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/slop	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/standards	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/style	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/task	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/textx	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/schemas	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/skills	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/standards	[no test files]
    at: "2026-12-17T15:18:36Z"
    tree: 8fbd7f2ea31794c43c4f7dc8678ccc7ac74f35c411f36dbc5e29b27c6c0cd004
---

## Objective
(describe the outcome in one paragraph)

## Acceptance criteria
- [ ] AGENTS.md carries a managed style block matching aitk.toml [assistant]
- [ ] tool rule files (windsurf, cline, roo, kiro, cursor, copilot, junie) carry the same rules
- [ ] MCP server instructions carry the rules, with per-person env overrides
- [ ] brief and doctor report a stale style block; adapters sync fixes it

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes
