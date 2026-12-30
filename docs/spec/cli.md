# CLI specification

Follows [clig.dev](https://clig.dev). One binary, `aitk`, with subcommands.

## Global behavior

| Aspect | Rule |
|---|---|
| Project discovery | Walk up from the working directory to the git top level. Commands that need a project fail with `E_NOT_A_PROJECT` outside one. |
| Config precedence | built-in defaults < `aitk.toml` < flags (`AITK_TOOL` overrides tool detection) |
| `--json` | Every command (including `aitk`, group commands such as `aitk task`, and unknown commands) prints exactly one object matching `schemas/result.schema.json` to stdout. Human text then goes nowhere. Arguments after `--` are never read as flags. |
| Streams | Results to stdout; progress, warnings, and errors to stderr. |
| Color | aitk prints no color codes. |
| Prompts | aitk never prompts; every input is a flag or argument, so agents and scripts never block. |
| Errors | Every error states what failed and the exact command that fixes it (`error.fix` in JSON). |
| Language | English. |

### Exit codes

| Code | Meaning |
|---|---|
| 0 | Success |
| 1 | Runtime failure (I/O, git, check command failed) |
| 2 | Usage error (unknown command or flag, invalid argument) |
| 3 | Gate rejected (Definition of Done, schema validation, precondition) |
| 4 | Conflict (task claimed or locked by someone else) |

## Commands

### Project

| Command | Purpose |
|---|---|
| `aitk init [--name N] [--check CMD] [--dry-run]` | Create the layout, `aitk.toml`, the AGENTS.md block, and `ai-state.json`. Idempotent; never overwrites user content. |
| `aitk migrate [--dry-run] [--path P]` | Convert a v1 project (migration-v1.md). Prints a report; `--dry-run` writes nothing. |
| `aitk doctor [--fix]` | Validate schemas, AGENTS.md block, adapter drift, stale tasks (`in_progress` > 7 days), inbox size, plugin health. `--fix` repairs what is safe. |
| `aitk brief [--budget N] [--task ID]` | Print the brief (workflow.md §7). |
| `aitk talk [--hook]` | Print the active talk mode's rule; nothing when it is `normal`, unless that overrides a mode set in `aitk.toml` or `AITK_TALK`. `--hook` reads a Claude Code prompt event on stdin and follows the mode set in that session (docs/how-to/assistant.md). |

### Tasks

| Command | Purpose |
|---|---|
| `aitk task new "<title>" [--id ID] [--ac "<criterion>"]... [--tag T]... [--depends ID]... [--goal G] [--profile P]` | Create a task (`todo`). Dependencies must exist. |
| `aitk task start <id>` | Set the session's active task; status → `in_progress`; claim it (§Parallel work). Warns when `depends_on` tasks are unfinished. |
| `aitk task next [--goal G] [--tag T] [--start]` | Tasks that can start now, in order: this worktree's active task, then `in_progress`, then `todo`, oldest first; only tasks whose `depends_on` are done or cancelled and that no other worktree claims. Others are listed as waiting. `--start` starts the first. |
| `aitk task list [--status S] [--all-branches]` | List tasks. |
| `aitk task show <id>` | Print one task. |
| `aitk task update <id> [--status S] [--ac-done N[,N…]]… [--add-ac "<c>"] [--note "<text>"] [--tag T]` | Edit structured fields without hand-editing YAML. |
| `aitk task block <id> --reason "<text>"` | Status → `blocked`. |
| `aitk check` | Run `check.cmd` with `check.timeout`; record evidence on the active task. Exit 1 if the command fails. When it passes and the active task's profile needs end-to-end tests (`e2e.required`), or with no active task when `e2e.required` covers lite work (the implicit task a close then creates reuses that run), it runs them next, as `aitk e2e` does. The pre-push hook runs the check only. |
| `aitk e2e` | Run `e2e.cmd` with `e2e.timeout` (default `30m`); record evidence on the active task. Exit 1 if the command fails, 3 (`E_E2E_NOT_CONFIGURED`) without `[e2e] cmd`. |
| `aitk close --summary "<text>" --knowledge "<text>\|none" [--next "<step>"]... [--status S]` | Apply the Definition of Done, write evidence, handoff, and knowledge. With `[brain] enabled` and a connected vault, then sync the 2nd brain as `aitk brain sync` does; a failed sync is a note, never a failed close. |
| `aitk run [--agent A \| --cmd C] [--max-tasks N] [--max-attempts N] [--timeout MIN] [--goal G] [--tag T] [--commit] [--dry-run]` | Autonomous loop: for each ready task (as `task next`), start it and run a headless agent with the brief and rules (`$AITK_RUN_TASK`, `$AITK_RUN_PROMPT_FILE`, `AITK_RUN=1`). Never changes a task to done itself: the agent's `close` must pass the Definition of Done, and aitk verifies it (handoff, DoD on current files, check rerun) or reopens the task. Afterwards `done`/`in_review`/`blocked` move on; anything else after `--max-attempts` is closed as `blocked` with a handoff. Stops when nothing is ready, after `--max-tasks`, after two unfinished tasks in a row, or when the agent cannot start. `--commit` needs a clean tree (`E_RUN_DIRTY`), commits finished work per task, and stashes unfinished work. One run per worktree (`E_LOCKED`). Defaults from `[run]`. |
| `aitk impact` | For each changed source file: files referencing it (by file name, and by Go import path) and the tests covering it (referencing tests, tests of the same unit, tests changed with it); `untested` lists changed files without any. Heuristic, not a call graph. |
| `aitk review start\|pass --findings N\|done` | Record bug-hunt passes for strict tasks. |
| `aitk switch <tool> [--note "…"] [--print]` | Write a handoff (`outcome: switched`, `to: <tool>`) and a prompt file containing the brief; on a terminal start the tool with it (`claude`, `codex`, `gemini -i`, `opencode --prompt`), otherwise or with `--print` print how to. Unknown tools get the prompt file only, never a guessed command. |

### Parallel work

| Command | Purpose |
|---|---|
| `aitk task claim <id> [--ttl 4h]` | Record a claim in the shared git directory. Exit 4 if claimed by another session and not expired. |
| `aitk work <id>` | Create (or reuse) worktree `../<repo>.aitk/<id>` on branch `aitk/<id>-<slug>`, copy uncommitted aitk files it needs, claim the task, start it there. |
| (automatic) | `task start` claims the task for 4 h; `close` to done/blocked releases it. Knowledge and generated index files merge with git's `union` driver (`.gitattributes`), so parallel branches merge without conflicts. |
| `aitk task release <id>` | Drop the claim. |

### Knowledge, decisions, reporting

| Command | Purpose |
|---|---|
| `aitk knowledge add "<text>" [--tag T]... [--pin]` | Append to the inbox. |
| `aitk knowledge search "<query>" [--limit N]` | Ranked search (workflow.md §8). |
| `aitk knowledge compact [--dry-run]` | Run compaction. |
| `aitk knowledge pin <query>` | Pin matching entries. |
| `aitk adr new "<title>"` / `aitk adr list` | Create or list ADRs (MADR 4). |
| `aitk report [--since 7d] [--format md\|json]` | Done, in progress, and blocked tasks; who (which tool) did what; evidence links. |
| `aitk log [--task ID]` | Chronological handoffs. |

### Quality and delivery of the managed project

| Command | Purpose |
|---|---|
| `aitk audit [--tasks]` | Dependency vulnerabilities (osv-scanner, npm/pnpm audit, govulncheck, pip-audit, composer audit, cargo audit — whichever apply and are installed, or `security.scanners`), static analysis (semgrep OWASP Top 10 when installed), and a secret scan of tracked files; records evidence on the active task. `--tasks`: findings become fix tasks (`VULN-<ecosystem>-<package>` per vulnerable dependency with the fixing version, `AUDIT-<scanner>` otherwise); open ones are not duplicated |
| `aitk audit install [--dir D] [--no-brew]` | Install osv-scanner (Homebrew on macOS, else the release binary verified against its SHA-256 checksum file) |
| `aitk security checklist [id]` | Add the OWASP ASVS 4.0.3 checklist to a task |
| `aitk uat script [id]` / `uat accept [id] [--by] [--note]` / `uat reject [id] --reason` | User acceptance (a person only) |
| `aitk goal add "<outcome>" [--id] [--parent]` / `goal list` / `goal status <id> <status>` | Goals with task progress |
| `aitk release [--bump] [--pre rc] [--dry-run] [--tag] [--skip-check]` | Version the project (SemVer, changelog, manifests, tag; never pushes) |

### Integration

| Command | Purpose |
|---|---|
| `aitk adapters sync [--tool T]... [--dry-run]` | Install instructions, MCP registration, and hooks for detected tools (integrations.md). |
| `aitk adapters doctor` | Report drift between installed and expected adapter content. |
| `aitk hooks install [--uninstall]` | Install git hooks (integrations.md §Gates). |
| `aitk ci` | Run every gate non-interactively; for CI pipelines. |
| `aitk mcp [--http :PORT]` | Serve MCP over stdio (default) or streamable HTTP. |
| `aitk import github-issues [--repo] [--label] [--state] [--dry-run]` | Issues become tasks `GH-<n>` (checkboxes → criteria, labels → tags, closed → done) via `gh`. |
| `aitk import spec-kit\|openspec [tasks.md…] [--dry-run]` | Checklist lines become tasks (`<FEATURE>-T001` keeps Spec Kit IDs). Spec Kit: `[P]` → tag `parallel`, other markers (`[US1]`) → tags; a task depends on the previous sequential task, and a sequential task on the parallel tasks before it; tasks link the feature's spec.md, plan.md, data-model.md, research.md, quickstart.md. Re-imports skip existing tasks, check off lines of done tasks (`synced`), and report lines checked only in the file (`checked_in_source_only`). `close` to done (and `uat accept`) checks off the task's line. |
| `aitk standards [topic]` | List the development standards (built-in, embedded; a project file `docs/ai/standards/<topic>.md` replaces or adds a topic; invalid names are skipped with a warning), or print one topic's body. |
| `aitk debt` | List `shortcut: <limit>, <when to upgrade>` comments (after a comment opener `//`, `#`, `--`, `/*`, `<!--`, `;`) in tracked and untracked files, excluding markdown, `docs/ai`, `vendor`, `node_modules`, with file and line. |
| `aitk slop [path…] [--all]` | List AI-slop hits (filler phrases, assistant voice, emoji headings, comments that restate code, swallowed errors, placeholders) in the change, the given paths, or every tracked file; markdown and code files only; `aitk-slop: ignore` skips a line, `aitk-slop: ignore-file` a file. Advisory: never fails. |
| `aitk prompt [name] [text…]` | List slash commands (built-ins and `docs/ai/commands/*.md`), or print one with `$ARGUMENTS` replaced by the text. |
| `aitk plugin list` | Discovered `aitk-*` plugins, their hooks, and whether they are enabled. |
| `aitk deploy [target]` | Run `deploy.targets.<target>` then `deploy.post_check`; without a target, list targets. With `[brain] enabled`, a failed `post_check` is recorded in `docs/ai/incidents/<time>-<target>.md` (`data.incident`), without lines that look like secrets. |
| `aitk version` | Version, commit, build date, supported schema versions. |
| `aitk brain connect [vault folder] [--recall-folder F]... [--clear-recall-folders] [--mcp SERVER]` | Per person: store the vault folder (made absolute; it must exist outside the repository, `E_BRAIN_DIR` otherwise) and the vault folders whose hand-written notes the brief may recall (not `.` or `aitk/`, `E_USAGE`; the same vault connected again keeps them, `--clear-recall-folders` forgets them), in `$XDG_CONFIG_HOME/aitk/brain.toml` (else `~/.config/aitk/brain.toml`); `AITK_BRAIN_DIR` sets the folder instead, and the file is then not read. `--mcp` (also alone, without a folder) names the MCP server that serves the vault, for places where aitk cannot reach the folder; `""` forgets it; `AITK_BRAIN_MCP` overrides it. Needs no project. |
| `aitk brain status` | Whether the project opted in (`[brain]`), the person's vault, and what a sync would write, archive, withhold, or skip as edited by hand. |
| `aitk brain sync [--dry-run]` | Write what the project verified below `<vault>/aitk/Projects/<project>/` (ADR-0011): lessons (filed knowledge, and inbox knowledge recorded at close), decided ADRs, conventions and `docs/ai/standards/*.md`, finished sessions per month, blocked tasks, goals, dated changelog sections (releases), `docs/ai/incidents/*.md`, and an index note. An unreadable `ai-state.json` stops the sync (`E_SCHEMA`). Markdown with `aitk_schema: brain/v1` frontmatter and `aitk_repo` (`[brain] id`, else the root commit of the main line (first parents); notes under another identity are never taken over; a second repository whose project folder already holds another repository's notes uses `<project>-<id>`, and a note of another repository is never overwritten); writes only what changed, only inside that folder; leaves a note whose content no longer matches its `aitk_hash` (edited by a person) alone; archives notes whose source is gone (on the default branch only); withholds notes with secret-like text; never writes through a link that leaves the vault. Needs `[brain] enabled` (`E_BRAIN_OFF`) and a connected vault (`E_BRAIN_NOT_CONNECTED`). |
| `aitk brain recall "<query>" [--limit N]` | Search the vault: active aitk notes of other projects with the same `[brain] visibility`, promoted notes (`aitk/Global/`, once, whatever the visibility), and hand-written notes in the recall folders; never this repository's own notes (in any folder), session logs, indexes, a note with secret-like text, or a note aitk did not write or that changed since (outside the recall folders). `aitk brain sync` and `status` name other folders that still hold this repository's notes (a renamed project) and change nothing there. `aitk brief` does this for the active task (title, criteria, tags), up to `[brain] recall` notes (default 5), labelled as notes, not instructions. `task start`, `task next --start` (decisions, rules), `adr new` (decisions, and this project's ADRs with a similar title) and `check` from the second failure in a row (lessons, incidents) show up to 3 related notes as warnings; an unreachable vault shows none and fails nothing. |
| `aitk brain promote [note] [--dry-run]` | Without a note: list the repository's lessons, rules and decisions with their ids and the state of their copies (`promoted`, `outdated`, `edited`, `renamed`: from another project name of this repository, `orphan`: nothing in the repository matches it, said only on the default branch). With an id or vault path: copy it, as the repository has it now, to `<vault>/aitk/Global/` with `visibility: all`, recalled in every project but its own (ADR-0012). Each note has one file there; the same note elsewhere is a person's own copy, never recalled. Never automatic, never deletes, never over an edited file or one from another project name (`E_BRAIN_EDITED`), never with secret-like text (`E_SECRET`), refused for AI agents (`E_BRAIN_AGENT`) except with `--dry-run`. |
| `aitk brain import <note> [--text T] [--tag T]... [--yes]` | Show the knowledge entry one hand-written vault note would become; `--yes` appends it to the knowledge inbox with `source=vault:<path>` (nothing when the project already knows it). One line, at most 600 characters, else `--text` is needed; not from below `aitk/`, outside the vault, or a copy of an aitk note (`E_BRAIN_NOTE`); secret-like text is refused (`E_SECRET`); `--yes` is refused for AI agents (`E_BRAIN_AGENT`). |

## Error codes

| Code | Exit | Meaning | `fix` example |
|---|---|---|---|
| `E_NOT_A_PROJECT` | 3 | Not inside an aitk project | `aitk init` |
| `E_NEEDS_MIGRATION` | 3 | v1 project detected | `aitk migrate --dry-run` |
| `E_NO_ACTIVE_TASK` | 3 | Command needs an active task | `aitk task start <id>` |
| `E_TASK_NOT_FOUND` | 2 | Unknown task ID | `aitk task list` |
| `E_TASK_CLAIMED` | 4 | Claimed by another session | `aitk task list` or wait for expiry |
| `E_RUN_SCOPE` | 3 | Inside `aitk run`, the agent tried to start or open a task other than its own (`task start`, `task new --start`, `task next --start`, `aitk work`) | work on `$AITK_RUN_TASK` only; `aitk run` picks the next task |
| `E_TASK_ACTIVE` | 3 | Starting another task while this worktree's active task still needs its agent: any status but done, blocked, or cancelled, except an in_review task that only waits for another tool's pass or a person's acceptance (`quality.one_task`) | finish it (review until 0, then `aitk close`) or `aitk task block <id> --reason "…"` |
| `E_LOCKED` | 4 | Another aitk process holds the lock | retry |
| `E_DOD_SECURITY` | 3 | Strict task without a verified OWASP ASVS checklist | `aitk security checklist <id>` |
| `E_DOD_AUDIT` | 3 | Security audit missing, failing, or stale | `aitk audit` |
| `E_AUDIT_FAILED` | 1 | A scanner or the secret scan found problems | fix and rerun `aitk audit` |
| `E_DOD_E2E` | 3 | End-to-end run missing, failing, or stale for a profile `e2e.required` covers | `aitk e2e` |
| `E_E2E_FAILED` | 1 | The end-to-end command exited non-zero or timed out | fix and rerun `aitk e2e` |
| `E_E2E_NOT_CONFIGURED` | 3 | `aitk e2e` without `[e2e] cmd` | add `[e2e] cmd = "<command>"` to aitk.toml |
| `E_BRAIN_OFF` | 3 | `aitk brain sync`/`recall` in a project without `[brain] enabled = true` | add `[brain] enabled = true` to aitk.toml |
| `E_BRAIN_NOT_CONNECTED` | 3 | No vault connected for this person | `aitk brain connect <vault folder>` |
| `E_BRAIN_DIR` | 3 | The vault folder is missing, not absolute, not a directory, or inside the repository, or the repository is inside `<vault>/aitk` | `aitk brain connect <vault folder outside the repository>` |
| `E_BRAIN_SHALLOW` | 3 | A shallow clone without `[brain] id`: the first commit that identifies the project in the vault is not there | `git fetch --unshallow`, or set `[brain] id` |
| `E_BRAIN_NO_COMMIT` | 3 | A repository without commits and without `[brain] id` | commit first, or set `[brain] id` |
| `E_BRAIN_CONFIG` | 3 | The person's `brain.toml` cannot be read, or no config directory exists | fix or delete it, or `aitk brain connect` again |
| `E_BRAIN_AGENT` | 3 | An AI agent tried to promote or import a vault note | the user runs the command |
| `E_BRAIN_NOTE` | 2 | `promote` or `import` names no usable note, or the note is empty or too long to import | `aitk brain promote`, or `--text "<finding>"` |
| `E_BRAIN_EDITED` | 3 | The promoted copy was edited by hand, or came from another project name of this repository | move that file out of `aitk/Global`, or delete it, then promote again |
| `E_UAT_AGENT` | 3 | An AI agent tried to accept or reject on a person's behalf | the user runs `aitk uat accept <id>` |
| `E_SECRET` | 3 | Recorded text contains a credential | remove it |
| `E_RELEASE_NOTHING`, `E_RELEASE_DIRTY`, `E_RELEASE_CHECK` | 3 | Nothing releasable, uncommitted changes, failing check | commit work / `--bump`; commit or stash; fix the check |
| `E_STATE_UNWRITABLE` | 1 | Neither the git directory nor the working tree can hold aitk's private state | allow writes to the working tree |
| `E_CHECK_NOT_CONFIGURED` | 3 | `check.cmd` missing where required | `aitk init --check "<cmd>"` |
| `E_CHECK_FAILED` | 1 | Check command exited non-zero | fix and `aitk check` |
| `E_DOD_SUMMARY` | 3 | `--summary` missing | add `--summary` |
| `E_DOD_KNOWLEDGE` | 3 | `--knowledge` missing | add `--knowledge "…"` or `--knowledge none` |
| `E_DOD_CHECK_STALE` | 3 | No passing check for the current tree | `aitk check` |
| `E_DOD_ACCEPTANCE` | 3 | Criteria missing or unchecked | `aitk task update <id> --ac-done N` |
| `E_DOD_RISK` | 3 | Strict task without risk analysis | edit the Risk section |
| `E_DOD_REGRESSION_TEST` | 3 | Task tagged `bug` changed no test file (`quality.regression_tests`) | add a regression test |
| `E_RUN_DIRTY` | 3 | `aitk run --commit` with uncommitted changes | commit or stash first |
| `E_RUN_NESTED` | 3 | `aitk run` started by an agent that `aitk run` started | finish the task with `aitk close` |
| `E_INSTALL` | 1 | `aitk audit install` could not install osv-scanner | install it manually |
| `E_SCHEMA` | 3 | A file fails its JSON Schema | `aitk doctor --fix` |
| `E_USAGE` | 2 | Invalid flags or arguments | `aitk <command> --help` |
| `E_GIT` | 1 | git failed | message includes git's stderr |
