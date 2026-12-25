---
id: T-8h0f
title: '2nd brain polish: connect keeps recall folders, warns on AITK_BRAIN_DIR; E_BRAIN_CONFIG exit; recall walk limit counts …'
status: in_review
profile: standard
tags:
  - feature
created: "2026-12-24T14:59:59Z"
updated: "2026-12-25T00:21:40Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: 4b043e1681827f311a750efaa887840737486056
review:
  passes:
    - "n": 1
      by: claude-code
      at: "2026-12-25T00:21:40Z"
      findings: 3
      tree: 50a42dfb2eaa4653ee139ca1d181616a4f78cf6c79282724b22eb3bb3998cbd5
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 93756
    summary: |-
      …/ai-toolkit/v2/internal/fsx	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/gates	91.696s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/gitx	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/handoff	0.206s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/heal	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/jsonedit	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/knowledge	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/mcpserver	1.164s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/migrate	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/ops	3.111s
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugin	0.070s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/plugin/gen	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugins	1.406s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/proc	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/profile	7.968s
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/project	0.084s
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
    at: "2026-12-25T00:19:04Z"
    tree: 13987ae5fe0c1ef33dd23af5517631c39fbe8e3c434aab4edb9028af2f23ec7a
---

## Objective
Small follow-ups from the T-hnvd review: re-running brain connect without --recall-folder keeps saved folders; connect warns when AITK_BRAIN_DIR overrides the file; E_BRAIN_CONFIG uses exit 3 as the spec says; recall's maxFiles counts folders too; refuse a vault whose aitk/Projects folder is inside a worktree.

## Acceptance criteria
- [ ] connect without --recall-folder keeps the saved folders of the same vault; --clear-recall-folders empties them
- [ ] connect warns when AITK_BRAIN_DIR overrides the saved vault
- [ ] E_BRAIN_CONFIG always exits 3; recall's entry limit counts folders; a repository inside <vault>/aitk is refused

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes
