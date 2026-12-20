---
id: T-8vt3
title: 'Give the Windows test job room: go test -timeout 20m in go.yml'
status: in_progress
profile: standard
created: "2026-12-20T13:15:25Z"
updated: "2026-12-20T13:15:39Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: 1f15efab0e9919c74afba22e67898d157ff8e721
---

## Objective
The go.yml test step on windows-latest timed out on main at 1f15efa: internal/cli hit the default 10m package timeout (385-423s on earlier runs, stuck in FlushFileBuffers on a slow runner disk). Give the step -timeout 20m so a slow runner does not fail CI.

## Acceptance criteria
- [ ] go.yml runs the test step with -timeout 20m and the Windows job passes on the PR

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes
