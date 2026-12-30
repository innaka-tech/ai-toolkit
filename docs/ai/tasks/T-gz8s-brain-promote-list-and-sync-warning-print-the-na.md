---
id: T-gz8s
title: brain promote list and sync warning print the name of a withheld secret-named file
status: in_review
profile: standard
tags:
  - bug
  - security
created: "2026-12-30T11:35:16Z"
updated: "2026-12-30T14:38:03Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: 344b286e393380a74a7300cc6e51bc5f18f19d5a
review:
  passes:
    - "n": 1
      by: claude-code
      at: "2026-12-30T14:18:05Z"
      findings: 5
      tree: bd220c17fdca6f02cc9a2d6fe21bcb75bcf34a144aeff02dd9d7b5195089ef09
      independent: true
    - "n": 2
      by: claude-code
      at: "2026-12-30T14:25:24Z"
      findings: 3
      tree: c2a47327b0154791f5520971a67c97602476f4cc4afcd09e75b96529210372e9
      independent: true
    - "n": 3
      by: claude-code
      at: "2026-12-30T14:32:31Z"
      findings: 3
      tree: db3a49a512785cceef0f64bcf50bd9b559225698d889f479f17b3dcc2d7296d8
      independent: true
    - "n": 4
      by: claude-code
      at: "2026-12-30T14:36:55Z"
      findings: 2
      tree: 3d7dc3bbff68d6419a34757bda35a8c74580dc9eb99803e687d901420dfdf5f7
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 66430
    summary: |-
      …i-toolkit/v2/internal/fsx	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/gates	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/gitx	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/handoff	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/heal	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/jsonedit	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/knowledge	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/mcpserver	0.592s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/migrate	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/ops	2.045s
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugin	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/plugin/gen	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugins	1.302s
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
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/style	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/task	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/textx	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/schemas	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/skills	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/standards	[no test files]
    at: "2026-12-30T14:38:03Z"
    tree: cec8aeb7ca59689cd448e9b18d8ad090b5d6203f89e97c3e8c085e0c6fe5ba43
---

## Objective
A rule's id comes from its file name, so a secret there shows in the list, in the sync warning and in --json, although the note itself is withheld.

## Acceptance criteria
- [ ] Given docs/ai/standards/DB_PASSWORD=<secret>.md, when aitk brain promote (list) or sync runs, then no output holds the secret, and the person can still tell which file to rename

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes
