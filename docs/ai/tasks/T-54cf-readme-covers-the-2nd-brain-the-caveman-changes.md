---
id: T-54cf
title: README covers the 2nd brain, the caveman changes and updating
status: in_review
profile: lite
profile_pinned: true
tags:
  - docs
created: "2026-12-30T11:31:18Z"
updated: "2026-12-30T11:35:18Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: 7939dfe648e48ddc6f13ef8f1b10bae637c600b1
review:
  passes:
    - "n": 1
      by: claude-code
      at: "2026-12-30T11:35:06Z"
      findings: 4
      tree: d6ce8736c594ea4ef2449fa7496929f33269877b8d7335f1febe8622eafaf987
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 1953
    summary: |-
      …kit/v2/internal/fsx	(cached)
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
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/style	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/task	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/textx	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/schemas	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/skills	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/standards	[no test files]
    at: "2026-12-30T11:35:18Z"
    tree: 5d987de5579093c121e83b4fb2c35a6ce81a8b99d586206986c3479ef1ec0a83
---

## Objective
(describe the outcome in one paragraph)

## Acceptance criteria
- [ ] README.md and README.en.md describe v2.15.0 to v2.16.1 correctly and in step

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes
