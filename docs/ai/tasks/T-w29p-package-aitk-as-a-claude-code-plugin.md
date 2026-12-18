---
id: T-w29p
title: Package aitk as a Claude Code plugin
status: in_progress
profile: standard
tags:
  - feature
created: "2026-12-18T15:00:30Z"
updated: "2026-12-18T15:06:04Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: 8db728fd99ebc75d787b627eeb64b7c1e405e800
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 93755
    summary: |-
      …a-tech/ai-toolkit/v2/internal/doctor	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/fsx	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/gates	91.538s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/gitx	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/handoff	0.405s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/heal	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/jsonedit	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/knowledge	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/mcpserver	1.322s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/migrate	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/ops	0.568s
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugin	0.045s
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugins	1.659s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/proc	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/profile	0.765s
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/project	0.099s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/release	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/schema	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/secrets	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/session	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/slash	0.011s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/slop	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/standards	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/style	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/task	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/textx	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/schemas	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/skills	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/standards	[no test files]
    at: "2026-12-18T15:06:04Z"
    tree: a4f332931546417cc5267fae6f7feafe5015b7e19ec6808dd78df6937d65837e
---

## Objective
(describe the outcome in one paragraph)

## Acceptance criteria
- [ ] repo is a plugin marketplace: .claude-plugin/marketplace.json and plugins/aitk with skill, commands, SessionStart hook, MCP server, generated from the embedded sources
- [ ] a test fails when the plugin files are stale; claude plugin validate passes where available
- [ ] plugin hook and MCP are inert outside aitk projects and when the project or user already registers aitk
- [ ] adapters and setup skip Claude Code files when the plugin is enabled, so nothing runs twice
- [ ] README and CHANGELOG document install and the /aitk:<name> command names

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes
