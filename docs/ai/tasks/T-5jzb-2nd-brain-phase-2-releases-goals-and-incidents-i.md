---
id: T-5jzb
title: '2nd brain phase 2: releases, goals and incidents in the vault; recall at task start, before an ADR and when check keeps…'
status: in_progress
profile: standard
tags:
  - feature
created: "2026-12-25T00:24:52Z"
updated: "2026-12-25T00:24:52Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: ff07cd72f3877689294b864e725b9f57871af882
---

## Objective
(describe the outcome in one paragraph)

## Acceptance criteria
- [ ] sync writes dated CHANGELOG releases, goals and deploy incidents; release, goal and a failed post_check sync on their own
- [ ] a failed deploy.post_check records an incident file in the repository without secrets, only with [brain] enabled
- [ ] task start, adr new and a repeatedly failing check show related vault notes as data, and never fail because of the vault
- [ ] aitk brain connect --mcp <server> makes the brief hand the agent a search for a vault aitk cannot reach
- [ ] ADR, spec, how-to, schema, CHANGELOG and reference updated

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes
