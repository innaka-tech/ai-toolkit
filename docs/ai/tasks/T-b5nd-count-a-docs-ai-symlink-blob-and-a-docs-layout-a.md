---
id: T-b5nd
title: Count a docs/ai symlink blob and a docs -> . layout as aitk's own files in the risk profile
status: in_review
profile: standard
created: "2026-12-19T14:01:10Z"
updated: "2026-12-19T14:42:09Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: de03b4efdc711d048f1334a625db1110f5d19b01
review:
  passes:
    - "n": 1
      by: claude-code
      at: "2026-12-19T14:36:24Z"
      findings: 3
      tree: 3bd4a6ba6b76af8cf1ea4d8e52b31ea65ce7d9b7886f19dcf95a69aca992f897
      independent: true
    - "n": 2
      by: claude-code
      at: "2026-12-19T14:42:09Z"
      findings: 4
      tree: 2f0c1f6377acf7e608cbc577f1d6439eecc61d3914beb17d3a515a55e77a202d
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 50198
    summary: |-
      …lkit/v2/internal/fsx	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/gates	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/gitx	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/handoff	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/heal	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/jsonedit	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/knowledge	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/mcpserver	0.905s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/migrate	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/ops	0.407s
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugin	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/plugin/gen	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugins	1.784s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/proc	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/profile	4.640s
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
    at: "2026-12-19T14:41:49Z"
    tree: c56f959873bbabc6b75a74c8f79d9d1e0a38ae10e70e3d8ad0f4c6d9361c661e
---

## Objective
Paths behind a symlink to aitk's directories count as aitk's own only when the link already exists, with the same target, where the change started; an established link and the files behind it are not code changes. A link the change creates or retargets cannot hide the code behind it from the risk profile, fingerprint, impact or release.

## Acceptance criteria
- [ ] once a docs/ai or docs symlink is on the default branch, neither the link nor aitk's files behind it count as code changes; a link the change creates or retargets, and the files behind it, are counted (security review: docs/ai -> ../src hid src/)
- [ ] with docs linked to the repository root, aitk's own files are not counted as code changes in profile and impact

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes
