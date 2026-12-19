---
id: T-13kg
title: 'aitk run: guard .git/info/exclude so an agent cannot hide files from the stash'
status: todo
profile: standard
created: "2026-12-17T15:22:33Z"
updated: "2026-12-17T15:22:33Z"
created_by: claude-code
---

## Objective
(describe the outcome in one paragraph)

## Acceptance criteria
- [ ] an agent that adds a rule to .git/info/exclude during aitk run has it restored before the commit, and a file it hid is neither indexed in decisions.md of the hand-over commit nor silently left out of the stash

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes
