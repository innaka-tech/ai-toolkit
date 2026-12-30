---
id: T-xxdx
title: 'Caveman replies are really short: hard limits, example, per-prompt reminder, full accepted'
status: in_review
profile: standard
tags:
  - bug
created: "2026-12-30T05:45:39Z"
updated: "2026-12-30T06:05:31Z"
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
    - "n": 2
      by: claude-code
      at: "2026-12-30T06:01:13Z"
      findings: 3
      tree: 061c479924a722686e46d46e9c881885d1a3a94c787131f0be7336af99b4111c
      independent: true
    - "n": 3
      by: claude-code
      at: "2026-12-30T06:04:27Z"
      findings: 1
      tree: 6b48a201ab2ce71b20d8853ed8e67428f1b515fa7a95df2c24f7ab9bc4129df5
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 62809
    summary: |-
      …toolkit/v2/internal/fsx	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/gates	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/gitx	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/handoff	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/heal	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/jsonedit	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/knowledge	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/mcpserver	0.565s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/migrate	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/ops	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugin	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/plugin/gen	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugins	1.240s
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
    at: "2026-12-30T06:05:31Z"
    tree: 68dfc3018570861f82b2a775cf8108a925cdd42b0d80c24f7bfa1095e7d4049f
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
