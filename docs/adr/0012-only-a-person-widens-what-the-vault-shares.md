---
status: accepted
date: 2026-12-25
---

# ADR-0012: Only a person promotes notes to every project or imports vault notes

## Context and Problem Statement

[ADR-0011](0011-sync-verified-project-memory-one-way-to-a-person-s-markdown.md) copies verified project memory one way to a vault, keeps `work` and `personal` projects apart, and reads nothing back into a repository. Two needs remain: a lesson that holds everywhere should reach every project, and a finding a person wrote by hand in the vault should be able to become project knowledge. Both cross a boundary ADR-0011 set: the first can carry work content into personal projects, the second puts private vault text into a repository others read and into every later brief.

## Considered Options

1. Do both automatically, by a tag on the note or by ranking.
2. Do both only as a command a person runs on one note, refused for AI agents.
3. Do neither; people copy text by hand.

## Decision Outcome

Chosen option: 2.

* **Promote.** `aitk brain promote <id>` copies one lesson, rule or decision, as the repository has it now, to `<vault>/aitk/Global/` with `visibility: all`. That visibility counts only there. Notes with secret-like text are refused, and a copy a person edited is never overwritten. It is a snapshot: sync never changes it, promoting again refreshes it, deleting the file takes it back. A lesson is identified by its text, so a corrected lesson is a new note; the old copy is reported as an orphan for the person to delete.
* **Import.** `aitk brain import <note>` shows what one hand-written note would become; `--yes` writes it as one line to the knowledge inbox with `source=vault:<path>`. A long note needs the finding in the person's own words (`--text`): cutting it off would change what it says. aitk's own notes, files outside the vault, and secret-like text are refused.
* **A person only.** Both writes are refused when an AI agent runs them (`E_BRAIN_AGENT`), like user acceptance, and neither is a tool of the MCP server. An agent may list and preview.

### Consequences

* Good, because nothing crosses between work, personal and repository without a person choosing that one note.
* Good, because the repository stays the source of truth: an imported note is ordinary knowledge, in git, reviewed like any change.
* Bad, because a promoted copy grows old when its source changes; the list shows which copies are outdated or orphaned, and promoting again refreshes the former.
* Bad, because agent detection reads environment variables: it stops an agent that follows the rules, not one that hides itself.
* Option 1 was rejected because one wrong tag or match would leak work content or let vault text steer later sessions. Option 3 was rejected because hand copies lose their origin and the secret check.
