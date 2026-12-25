---
id: T-dpf1
title: '2nd brain phase 3: a person promotes notes to every project and imports hand-written notes'
status: in_review
profile: standard
tags:
  - feature
created: "2026-12-25T01:05:23Z"
updated: "2026-12-25T01:38:08Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: 92797639f70e785db6e5a2ecc05e0fc764158737
review:
  passes:
    - "n": 1
      by: claude-code
      at: "2026-12-25T01:16:53Z"
      findings: 12
      tree: a4fff03a1b328a03d1426cac6f719f39f5b4ab5ab8dec32e27fafdbd1992944d
      independent: true
    - "n": 2
      by: claude-code
      at: "2026-12-25T01:29:42Z"
      findings: 5
      tree: 4efec530121a10ca11bf124339861894d3a4c3ba05adccff59bbbff6ed912f59
      independent: true
    - "n": 3
      by: claude-code
      at: "2026-12-25T01:38:08Z"
      findings: 1
      tree: 5b346219a9300999da5a864e4616ade637ff80ea0ec8e1e9ea55cf7fbb8b6d2c
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 74025
    summary: |-
      …it/v2/internal/fsx	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/gates	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/gitx	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/handoff	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/heal	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/jsonedit	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/knowledge	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/mcpserver	0.774s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/migrate	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/ops	2.377s
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugin	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/plugin/gen	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugins	1.530s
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
    at: "2026-12-25T01:32:42Z"
    tree: 5b346219a9300999da5a864e4616ade637ff80ea0ec8e1e9ea55cf7fbb8b6d2c
---

## Objective
(describe the outcome in one paragraph)

## Acceptance criteria
- [ ] aitk brain promote copies a lesson, rule or decision to aitk/Global, only for a person, never over an edited file, never with secrets
- [ ] promoted notes are recalled in projects of any visibility, once, and never in their own repository
- [ ] aitk brain import previews one hand-written note and writes it to the knowledge inbox only with --yes from a person
- [ ] ADR-0012, spec, how-to, CHANGELOG, READMEs and reference updated

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes
