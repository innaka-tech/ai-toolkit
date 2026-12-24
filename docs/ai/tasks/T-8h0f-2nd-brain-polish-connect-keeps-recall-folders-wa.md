---
id: T-8h0f
title: '2nd brain polish: connect keeps recall folders, warns on AITK_BRAIN_DIR; E_BRAIN_CONFIG exit; recall walk limit counts …'
status: todo
profile: standard
tags:
  - feature
created: "2026-12-24T14:59:59Z"
updated: "2026-12-24T14:59:59Z"
created_by: claude-code
---

## Objective
Small follow-ups from the T-hnvd review: re-running brain connect without --recall-folder keeps saved folders; connect warns when AITK_BRAIN_DIR overrides the file; E_BRAIN_CONFIG uses exit 3 as the spec says; recall's maxFiles counts folders too; refuse a vault whose aitk/Projects folder is inside a worktree.

## Acceptance criteria

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes
