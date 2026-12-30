---
id: T-1p9h
title: '2nd brain nits: name the file when import finds a secret in its name; cover the lesson and exact-match conditions of gl…'
status: done
profile: standard
tags:
  - bug
created: "2026-12-25T01:43:56Z"
updated: "2026-12-30T08:18:39Z"
closed: "2026-12-30T08:18:39Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: f2aa5ead1739bb8d25360e8724715b25b8b337d6
paths:
  - CHANGELOG.md
  - internal/brain/person.go
  - internal/brain/recall.go
  - internal/brain/sync.go
  - internal/cli/brain_person_test.go
  - internal/cli/brain_test.go
review:
  passes:
    - "n": 1
      by: claude-code
      at: "2026-12-30T08:09:05Z"
      findings: 2
      tree: 33c5067a663f465fa6b169e45eaf8f359fba6b98a9c55fe1643fecb7ebd06409
      independent: true
    - "n": 2
      by: claude-code
      at: "2026-12-30T08:11:25Z"
      findings: 1
      tree: b3a0e0e8fae1b498e29df730b522a1793f3638ebc85d8ff378102625f2257457
      independent: true
    - "n": 3
      by: claude-code
      at: "2026-12-30T08:13:30Z"
      findings: 3
      tree: 853ddbfaa3faf87732ea1796a141e75f40de4f9b68aeaaea11ce293d43cc3f0b
      independent: true
    - "n": 4
      by: claude-code
      at: "2026-12-30T08:16:45Z"
      findings: 1
      tree: fa38b6925abeddec12700e5569bd10979f96ccdc531f3ca0298fe6fabbedc911
      independent: true
    - "n": 5
      by: claude-code
      at: "2026-12-30T08:18:39Z"
      findings: 0
      tree: d7a0257a10aed0635afc9172c1831e50abb866e10eef6099bc66d050790498e1
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 61531
    summary: |-
      …i-toolkit/v2/internal/fsx	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/gates	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/gitx	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/handoff	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/heal	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/jsonedit	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/knowledge	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/mcpserver	0.558s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/migrate	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/ops	1.913s
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugin	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/plugin/gen	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugins	1.263s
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
    at: "2026-12-30T08:17:48Z"
    tree: d7a0257a10aed0635afc9172c1831e50abb866e10eef6099bc66d050790498e1
  commits:
    - 132ebd5
    - 27efad1
    - 2ebf53d
    - 485fc86
    - 4d81b22
    - 534aedb
    - 55c6fbd
    - 56521ae
    - 7091b49
    - 71aac42
    - 7743bb9
    - 93546ea
    - a4c4726
    - a6c3c92
    - b3e4ee9
    - b8bf291
    - c5f12b1
    - e340b85
    - f09eed4
    - f2aa5ea
    - f3ce1a6
  acceptance:
    total: 2
    done: 2
  regression_tests:
    - docs/spec/cli.md
    - docs/spec/integrations.md
    - internal/brain/sources_test.go
    - internal/cli/brain_moments_test.go
    - internal/cli/brain_person_test.go
    - internal/cli/brain_test.go
    - internal/cli/talk_test.go
    - internal/plugin/hook_test.go
    - internal/style/style_test.go
---

## Objective
Import errors name the right thing to change, and the two guards of globalCopies are covered by tests.

## Acceptance criteria
- [x] import of a note whose file name holds a secret says to rename the note
- [x] removing the Lesson or !found condition in globalCopies fails a test

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes

## Evidence
<!-- Generated by aitk close. -->
- Check: `go vet ./... && go test -short ./...` → exit 0 at 2026-12-30T08:17:48Z (61531 ms)
- Acceptance criteria: 2/2 satisfied
- Commits: 132ebd5, 27efad1, 2ebf53d, 485fc86, 4d81b22, 534aedb, 55c6fbd, 56521ae, 7091b49, 71aac42, 7743bb9, 93546ea, a4c4726, a6c3c92, b3e4ee9, b8bf291, c5f12b1, e340b85, f09eed4, f2aa5ea, f3ce1a6
- Review pass 1 by claude-code (independent session of the same tool): 2 findings
- Review pass 2 by claude-code (independent session of the same tool): 1 findings
- Review pass 3 by claude-code (independent session of the same tool): 3 findings
- Review pass 4 by claude-code (independent session of the same tool): 1 findings
- Review pass 5 by claude-code (independent session of the same tool): 0 findings
