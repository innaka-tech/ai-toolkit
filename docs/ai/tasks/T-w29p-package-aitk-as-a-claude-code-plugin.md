---
id: T-w29p
title: Package aitk as a Claude Code plugin
status: done
profile: standard
tags:
  - feature
created: "2026-12-18T15:00:30Z"
updated: "2026-12-18T16:58:57Z"
closed: "2026-12-18T16:58:57Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: 8db728fd99ebc75d787b627eeb64b7c1e405e800
paths:
  - .claude-plugin/marketplace.json
  - CHANGELOG.md
  - README.en.md
  - README.md
  - docs/spec/integrations.md
  - internal/adapters/adapters.go
  - internal/adapters/adapters_test.go
  - internal/adapters/global.go
  - internal/adapters/plugin_test.go
  - internal/cli/cli.go
  - internal/cli/plugin_test.go
  - internal/cli/standards.go
  - internal/mcpserver/server.go
  - internal/plugin/detect.go
  - internal/plugin/gen/main.go
  - internal/plugin/hook_test.go
  - internal/plugin/plugin.go
  - internal/plugin/plugin_test.go
  - internal/slash/slash.go
  - plugins/aitk/.claude-plugin/plugin.json
  - plugins/aitk/.mcp.json
  - plugins/aitk/commands/analyst.md
  - plugins/aitk/commands/architect.md
  - plugins/aitk/commands/auditor.md
  - plugins/aitk/commands/caveman.md
  - plugins/aitk/commands/check.md
  - plugins/aitk/commands/close.md
  - plugins/aitk/commands/creative.md
  - plugins/aitk/commands/dba.md
  - plugins/aitk/commands/deslop.md
  - plugins/aitk/commands/devops.md
  - plugins/aitk/commands/fix.md
  - plugins/aitk/commands/handover.md
  - plugins/aitk/commands/hunt.md
  - plugins/aitk/commands/impact.md
  - plugins/aitk/commands/lean.md
  - plugins/aitk/commands/next.md
  - plugins/aitk/commands/plan.md
  - plugins/aitk/commands/pm.md
  - plugins/aitk/commands/qa.md
  - plugins/aitk/commands/release.md
  - plugins/aitk/commands/review.md
  - plugins/aitk/commands/security.md
  - plugins/aitk/commands/start.md
  - plugins/aitk/commands/status.md
  - plugins/aitk/commands/team.md
  - plugins/aitk/commands/uat.md
  - plugins/aitk/commands/ux.md
  - plugins/aitk/commands/writer.md
  - plugins/aitk/hooks/hooks.json
  - plugins/aitk/skills/aitk/SKILL.md
review:
  passes:
    - "n": 1
      by: claude-code
      at: "2026-12-18T15:16:57Z"
      findings: 5
      tree: a4f332931546417cc5267fae6f7feafe5015b7e19ec6808dd78df6937d65837e
    - "n": 2
      by: claude-code
      at: "2026-12-18T15:23:30Z"
      findings: 4
      tree: 01fb0bb3561b7adb9ec6da1650b9b07b8fe1a567acfa0b9999f443357cce3d32
    - "n": 3
      by: claude-code
      at: "2026-12-18T15:29:24Z"
      findings: 3
      tree: 046c811296eb776fc00a308e08e4887ff9828f9eb801e63b6f9e26579efd834e
    - "n": 4
      by: claude-code
      at: "2026-12-18T15:35:53Z"
      findings: 2
      tree: 796cfea79286e03fbc5c661693eebbe081b8dfec094f37db4fa41813b016bbbe
    - "n": 5
      by: claude-code
      at: "2026-12-18T15:43:29Z"
      findings: 2
      tree: 0e5fbf5800a6d51475cf3eaa09b6f65574aa2146e2babb310019dda8c35a5453
    - "n": 6
      by: claude-code
      at: "2026-12-18T15:49:39Z"
      findings: 3
      tree: e5ce76ba668e780bf2791a67f5d15d5940d781b12bfaf248536c603ae3771a20
    - "n": 7
      by: claude-code
      at: "2026-12-18T15:55:31Z"
      findings: 2
      tree: 4bfeeaf2f5ff25871c797014866411f2f9918a179741bdf2a1b513fbae8dbbeb
    - "n": 8
      by: claude-code
      at: "2026-12-18T16:01:36Z"
      findings: 1
      tree: 0c8dbf19ec05ffbd1a17dd0a3f8615e168136614bd1e0f2b0b2c5eae735f61ec
    - "n": 9
      by: claude-code
      at: "2026-12-18T16:12:58Z"
      findings: 2
      tree: 93dd63169a1b943d5cd3b010d1ae9db93d671af8a7665995aed36d244ac645ed
    - "n": 10
      by: claude-code
      at: "2026-12-18T16:21:05Z"
      findings: 2
      tree: 2b27c17c8a4badd7a9a913a8ed08dda0ae8799b637195500f0149e3c0ddba45e
    - "n": 11
      by: claude-code
      at: "2026-12-18T16:27:14Z"
      findings: 3
      tree: aa59fb366d9d218b186ec3cf6e6ce1560267ed2f04be2bf9fdbe1b54629fa2d6
    - "n": 12
      by: claude-code
      at: "2026-12-18T16:31:44Z"
      findings: 2
      tree: 0988e9083290296e2319e8534413f32dc39374484dc827b9228bb7c6e79e8acb
    - "n": 13
      by: claude-code
      at: "2026-12-18T16:39:00Z"
      findings: 2
      tree: ee0cc4bbec331486f6ca787d634b5f45a0e3c4ff78954548bb343710b224f90d
    - "n": 14
      by: claude-code
      at: "2026-12-18T16:44:02Z"
      findings: 1
      tree: 77c4ceb8f9d40c7c11abf5a6ae583d813156f98ea644278e6a8ce97e00610bf5
    - "n": 15
      by: claude-code
      at: "2026-12-18T16:52:47Z"
      findings: 0
      tree: 8f96a54fd6242a767b71b6709d72cba4f7ae4f4772df2a77d87bad230a811511
    - "n": 16
      by: claude-code
      at: "2026-12-18T16:54:11Z"
      findings: 2
      tree: 5ecba4f333b377fdb91e325c4a7e4ca4fd0e924185fd4bc17092681362b5c43d
    - "n": 17
      by: claude-code
      at: "2026-12-18T16:55:31Z"
      findings: 1
      tree: 54ae77693617e001743a72d844f2ec5897e1a05b4432d47e1b009236addd8e35
    - "n": 18
      by: claude-code
      at: "2026-12-18T16:56:51Z"
      findings: 1
      tree: a88306d36f157bc3e9bde0c12645b284399c8527b1a96339b79e7865fcd000fa
    - "n": 19
      by: claude-code
      at: "2026-12-18T16:57:58Z"
      findings: 1
      tree: f87c38dbb65632452a44aa3ebed03677cf78c051e65a5289e766c1f7994c5484
    - "n": 20
      by: claude-code
      at: "2026-12-18T16:58:56Z"
      findings: 0
      tree: e2381e7977e27f77be04d48edc11b87067346436c0f9d0cf1fce7b6fd53ec1db
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 4178
    summary: |-
      …2/internal/fsx	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/gates	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/gitx	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/handoff	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/heal	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/jsonedit	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/knowledge	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/mcpserver	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/migrate	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/ops	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugin	0.086s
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
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/style	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/task	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/textx	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/schemas	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/skills	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/standards	[no test files]
    at: "2026-12-18T16:58:02Z"
    tree: e2381e7977e27f77be04d48edc11b87067346436c0f9d0cf1fce7b6fd53ec1db
  commits:
    - "2643352"
    - 2b90944
    - 2bc464e
    - 3ce17cb
    - 5ce4175
    - 5fc985a
    - 737962a
    - "8293849"
    - 9427c27
    - 9da9b10
    - b1f62bc
    - b8e2331
    - ca8c3cd
    - cc296fa
    - d62c3e1
    - db878f8
    - de079f7
    - e48ddeb
    - e4ef629
    - eb97883
  acceptance:
    total: 5
    done: 5
---

## Objective
(describe the outcome in one paragraph)

## Acceptance criteria
- [x] repo is a plugin marketplace: .claude-plugin/marketplace.json and plugins/aitk with skill, commands, SessionStart hook, MCP server, generated from the embedded sources
- [x] a test fails when the plugin files are stale; claude plugin validate passes where available
- [x] plugin hook and MCP are inert outside aitk projects and when the project or user already registers aitk
- [x] adapters and setup skip Claude Code files when the plugin is enabled, so nothing runs twice
- [x] README and CHANGELOG document install and the /aitk:<name> command names

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes

## Evidence
<!-- Generated by aitk close. -->
- Check: `go vet ./... && go test -short ./...` → exit 0 at 2026-12-18T16:58:02Z (4178 ms)
- Acceptance criteria: 5/5 satisfied
- Commits: 2643352, 2b90944, 2bc464e, 3ce17cb, 5ce4175, 5fc985a, 737962a, 8293849, 9427c27, 9da9b10, b1f62bc, b8e2331, ca8c3cd, cc296fa, d62c3e1, db878f8, de079f7, e48ddeb, e4ef629, eb97883
- Review pass 1 by claude-code: 5 findings
- Review pass 2 by claude-code: 4 findings
- Review pass 3 by claude-code: 3 findings
- Review pass 4 by claude-code: 2 findings
- Review pass 5 by claude-code: 2 findings
- Review pass 6 by claude-code: 3 findings
- Review pass 7 by claude-code: 2 findings
- Review pass 8 by claude-code: 1 findings
- Review pass 9 by claude-code: 2 findings
- Review pass 10 by claude-code: 2 findings
- Review pass 11 by claude-code: 3 findings
- Review pass 12 by claude-code: 2 findings
- Review pass 13 by claude-code: 2 findings
- Review pass 14 by claude-code: 1 findings
- Review pass 15 by claude-code: 0 findings
- Review pass 16 by claude-code: 2 findings
- Review pass 17 by claude-code: 1 findings
- Review pass 18 by claude-code: 1 findings
- Review pass 19 by claude-code: 1 findings
- Review pass 20 by claude-code: 0 findings
