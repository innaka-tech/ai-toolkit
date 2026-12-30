---
id: T-xxdx
title: 'Caveman replies are really short: hard limits, example, per-prompt reminder, full accepted'
status: done
profile: standard
tags:
  - bug
created: "2026-12-30T05:45:39Z"
updated: "2026-12-30T06:09:02Z"
closed: "2026-12-30T06:09:02Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: b3e4ee9b549e4a7df3af5e1a71a215f0a05dfb60
paths:
  - CHANGELOG.md
  - README.en.md
  - README.md
  - commands/aitk-caveman.md
  - docs/how-to/assistant.md
  - docs/how-to/commands.md
  - docs/reference/cli.md
  - docs/spec/cli.md
  - docs/spec/integrations.md
  - internal/adapters/adapters.go
  - internal/brief/assistant.go
  - internal/brief/brief.go
  - internal/cli/cli.go
  - internal/cli/talk.go
  - internal/cli/talk_test.go
  - internal/mcpserver/server.go
  - internal/plugin/detect.go
  - internal/plugin/hook_test.go
  - internal/plugin/plugin.go
  - internal/project/project.go
  - internal/style/style.go
  - internal/style/style_test.go
  - plugins/aitk/commands/caveman.md
  - plugins/aitk/hooks/hooks.json
  - schemas/config.schema.json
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
    - "n": 4
      by: claude-code
      at: "2026-12-30T06:07:03Z"
      findings: 0
      tree: 68dfc3018570861f82b2a775cf8108a925cdd42b0d80c24f7bfa1095e7d4049f
      independent: true
    - "n": 5
      by: claude-code
      at: "2026-12-30T06:07:57Z"
      findings: 1
      tree: 335be15a6f03a0d40a7c3a1c9cca1837844bb85abd39d789dbd54b2de8144a10
      independent: true
    - "n": 6
      by: claude-code
      at: "2026-12-30T06:08:33Z"
      findings: 1
      tree: 6b2ad9b2861be94bca6d5df7e31ba72b798198762074f9b2a2572d3dac7d09f6
      independent: true
    - "n": 7
      by: claude-code
      at: "2026-12-30T06:09:02Z"
      findings: 0
      tree: 6b2ad9b2861be94bca6d5df7e31ba72b798198762074f9b2a2572d3dac7d09f6
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 2004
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
    at: "2026-12-30T06:07:59Z"
    tree: 6b2ad9b2861be94bca6d5df7e31ba72b798198762074f9b2a2572d3dac7d09f6
  commits:
    - 2ebf53d
    - 56521ae
    - 71aac42
    - a6c3c92
    - c5f12b1
    - e340b85
    - f3ce1a6
  acceptance:
    total: 4
    done: 4
  regression_tests:
    - docs/spec/cli.md
    - docs/spec/integrations.md
    - internal/cli/talk_test.go
    - internal/plugin/hook_test.go
    - internal/style/style_test.go
---

## Objective
Users who turn caveman on see short replies for the whole session, however they turned it on.

## Acceptance criteria
- [x] caveman and lite rules carry a hard length limit, an example, and what never counts
- [x] talk full means caveman and off means normal in aitk.toml and AITK_TALK; an invalid AITK_* value is reported, not silently ignored
- [x] in Claude Code every prompt repeats the active talk mode, including one set with /aitk-caveman in the session; no mode, no output; an older or missing binary never blocks a prompt
- [x] docs, spec, reference, changelog, plugin files are current

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes
Measurement (2026-12-30): `claude -p` with the default model and no tools, the old and the new caveman rule as appended system prompt, 3 Indonesian questions (SQL Server index, PostgreSQL backup, a status report), 2 runs each. Total words: old rule 1638, new rule 488.


## Evidence
<!-- Generated by aitk close. -->
- Check: `go vet ./... && go test -short ./...` → exit 0 at 2026-12-30T06:07:59Z (2004 ms)
- Acceptance criteria: 4/4 satisfied
- Commits: 2ebf53d, 56521ae, 71aac42, a6c3c92, c5f12b1, e340b85, f3ce1a6
- Review pass 1 by claude-code (independent session of the same tool): 7 findings
- Review pass 2 by claude-code (independent session of the same tool): 3 findings
- Review pass 3 by claude-code (independent session of the same tool): 1 findings
- Review pass 4 by claude-code (independent session of the same tool): 0 findings
- Review pass 5 by claude-code (independent session of the same tool): 1 findings
- Review pass 6 by claude-code (independent session of the same tool): 1 findings
- Review pass 7 by claude-code (independent session of the same tool): 0 findings
