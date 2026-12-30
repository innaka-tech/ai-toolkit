---
id: T-xxdx
title: 'Caveman replies are really short: hard limits, example, per-prompt reminder, full accepted'
status: in_review
profile: standard
tags:
  - bug
created: "2026-12-30T05:45:39Z"
updated: "2026-12-30T05:57:05Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: b3e4ee9b549e4a7df3af5e1a71a215f0a05dfb60
review:
  passes:
    - "n": 1
      by: claude-code
      at: "2026-12-30T05:55:41Z"
      findings: 7
      tree: 1ad01b55006ff96eb695ea68d408476f2c6795a7a81543de33756ba6a091daeb
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 76547
    summary: |-
      …ka-tech/ai-toolkit/v2/internal/fsx	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/gates	74.321s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/gitx	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/handoff	0.212s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/heal	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/jsonedit	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/knowledge	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/mcpserver	0.590s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/migrate	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/ops	2.074s
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugin	0.056s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/plugin/gen	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugins	1.290s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/proc	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/profile	6.895s
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/project	0.057s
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
    at: "2026-12-30T05:57:05Z"
    tree: 061c479924a722686e46d46e9c881885d1a3a94c787131f0be7336af99b4111c
---

## Objective
Users who turn caveman on see short replies for the whole session, however they turned it on.

## Acceptance criteria
- [ ] caveman and lite rules carry a hard length limit, an example, and what never counts
- [ ] talk full means caveman and off means normal in aitk.toml and AITK_TALK; an invalid AITK_* value is reported, not silently ignored
- [ ] in Claude Code every prompt repeats the active talk mode, including one set with /aitk-caveman in the session; no mode, no output; an older or missing binary never blocks a prompt
- [ ] docs, spec, reference, changelog, plugin files are current

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes
