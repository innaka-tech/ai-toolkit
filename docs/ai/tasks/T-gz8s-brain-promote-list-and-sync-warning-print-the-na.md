---
id: T-gz8s
title: brain promote list and sync warning print the name of a withheld secret-named file
status: todo
profile: standard
tags:
  - bug
  - security
created: "2026-12-30T11:35:16Z"
updated: "2026-12-30T11:35:16Z"
created_by: claude-code
---

## Objective
A rule's id comes from its file name, so a secret there shows in the list, in the sync warning and in --json, although the note itself is withheld.

## Acceptance criteria
- [ ] Given docs/ai/standards/DB_PASSWORD=<secret>.md, when aitk brain promote (list) or sync runs, then no output holds the secret, and the person can still tell which file to rename

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes
