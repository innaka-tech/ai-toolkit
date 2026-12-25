---
status: accepted
date: 2026-12-24
---

# ADR-0011: Sync verified project memory one way to a person's Markdown vault

Amended by [ADR-0012](0012-only-a-person-widens-what-the-vault-shares.md): a person, never aitk on its own, may promote a note to every project and import a vault note.

## Context and Problem Statement

People keep a "2nd brain": a vault of Markdown notes (Memora, Obsidian, Logseq, Foam, or a plain folder). What aitk verifies in one repository (lessons, decisions, rules, what was done, what is blocked) stays in that repository, so a person cannot find it next to their other notes, and an agent working in project B never learns what project A already found out.

aitk's constraints still apply: git is the storage (ADR-0005), aitk is offline by default, and nothing an agent can write may become a source of instructions.

## Considered Options

1. A one-way projection: render what the repository already verified into Markdown files under a folder of the vault, and read other notes back into the brief as data.
2. An event outbox: queue each event (ADR accepted, close, release) and replay it to the vault.
3. Two-way sync with a notes service API (Notion and similar), or a vector database for recall.

## Decision Outcome

Chosen option: 1, the one-way projection, because it adds no state of its own and recovers by itself.

* **The repository stays the source of truth.** The vault holds a copy. `aitk brain sync` renders every verified item (filed knowledge and knowledge recorded at close, ADRs that were decided, the project's conventions and standards, finished sessions by month, open blockers, goals, released changelog sections, incidents recorded by a failed post-deploy check, and a project index) and writes only what changed. A missed sync (vault offline, a cloud session) is caught up by the next one, so no outbox is needed; the repository is the outbox.
* **Opt-in twice.** The project owner sets `[brain] enabled = true` in `aitk.toml`; each person connects their own vault with `aitk brain connect <dir>` (a per-person file outside the repository, or `AITK_BRAIN_DIR`). Without both, aitk does nothing.
* **Offline.** aitk writes to and reads from a folder. Sync apps and note apps take it from there. A vault that only speaks MCP is reached by the agent, not by aitk: the person names the server, and the brief gives the agent the words to search for.
* **aitk owns one folder.** It writes only below `<vault>/aitk/Projects/<project>/`, never follows a link out of it, refuses a vault inside the repository (the sync would change the tree it verifies), never overwrites a note a person edited (each note carries the hash of what aitk wrote), and archives rather than deletes notes whose source is gone.
* **No secrets leave.** A note with secret-like text is withheld.
* **Recall is data, bounded.** The brief shows a few notes from other projects of the same visibility (`work` or `personal`) and from vault folders the person opted in, ranked by the task, labelled as notes and never as instructions.
* **Automatic.** `aitk close` syncs when both opt-ins are set; a failed sync is a note on the close, never a failed close.

### Consequences

* Good, because a person's vault fills itself with verified knowledge, and agents in one project see what other projects learned, without network access or tokens.
* Good, because the projection is idempotent and needs no recovery logic.
* Bad, because recall uses keyword ranking, not semantic search; enough for hundreds of notes, revisit if vaults grow far beyond that.
* Bad, because a vault reachable only through MCP needs the agent to follow the brief; aitk cannot verify it did.
* Option 2 was rejected: an outbox is a second state to keep consistent and repair. Option 3 was rejected: it needs network access and tokens, ties aitk to a vendor, and two-way sync would let anyone who can edit the vault write into the repository's memory.
