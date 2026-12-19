---
description: Show what is ready to work on and start the next task
argument-hint: '[--goal G-x | --tag t]'
---
<!-- Generated from commands/aitk-next.md by `go run ./internal/plugin/gen`; do not edit -->

Filter given (may be empty): $ARGUMENTS

Run `aitk task next`, adding the filter above if one was given (MCP: `task_next`). Explain in one line each what is ready and what is waiting (and on what).
Then start the first ready task with `aitk task next --start` (same filter), read its file, and begin. If the active task is unfinished, finish or hand it over first (`/aitk:close` or `/aitk:handover`).
