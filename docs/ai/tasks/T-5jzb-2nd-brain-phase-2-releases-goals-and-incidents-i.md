---
id: T-5jzb
title: '2nd brain phase 2: releases, goals and incidents in the vault; recall at task start, before an ADR and when check keeps…'
status: in_review
profile: standard
tags:
  - feature
created: "2026-12-25T00:24:52Z"
updated: "2026-12-25T01:02:41Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: ff07cd72f3877689294b864e725b9f57871af882
review:
  passes:
    - "n": 1
      by: claude-code
      at: "2026-12-25T00:42:11Z"
      findings: 10
      tree: 4925aded7f5adde90ded8119a21435f580ec4da202002be37f64c3c57729bf02
      independent: true
    - "n": 2
      by: claude-code
      at: "2026-12-25T00:53:21Z"
      findings: 3
      tree: 2f1e4650f9b740bd7d688a1334acbb6d3d5b78c35c3ce32b9524c65ae38ee14b
      independent: true
    - "n": 3
      by: claude-code
      at: "2026-12-25T00:58:41Z"
      findings: 2
      tree: 4d504b834ee739d870c1f793d4a883b7e572adac6c3ee11a4de5c1c337b570a5
      independent: true
    - "n": 4
      by: claude-code
      at: "2026-12-25T01:02:41Z"
      findings: 1
      tree: 2f4fd44261b1eaca18261c909947af062637e431535b65bfab5a8b438bf403dc
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 78323
    summary: |-
      …it/v2/internal/fsx	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/gates	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/gitx	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/handoff	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/heal	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/jsonedit	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/knowledge	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/mcpserver	0.824s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/migrate	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/ops	2.631s
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugin	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/plugin/gen	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugins	1.638s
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
    at: "2026-12-25T01:00:00Z"
    tree: 2f4fd44261b1eaca18261c909947af062637e431535b65bfab5a8b438bf403dc
---

## Objective
(describe the outcome in one paragraph)

## Acceptance criteria
- [ ] sync writes dated CHANGELOG releases, goals and deploy incidents; release, goal and a failed post_check sync on their own
- [ ] a failed deploy.post_check records an incident file in the repository without secrets, only with [brain] enabled
- [ ] task start, adr new and a repeatedly failing check show related vault notes as data, and never fail because of the vault
- [ ] aitk brain connect --mcp <server> makes the brief hand the agent a search for a vault aitk cannot reach
- [ ] ADR, spec, how-to, schema, CHANGELOG and reference updated

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes
