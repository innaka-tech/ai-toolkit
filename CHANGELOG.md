# Changelog

All notable changes to this project are documented here.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [2.16.2] - 2026-12-30

The 2nd brain commands no longer show a secret they withhold.

### Fixed

- `aitk brain promote`, `sync` and `status` no longer print a secret from the title or file name of a note they withhold. They say which file to change, or in which folder to rename one; the `promote` list shows such notes as `withheld`.
- A `KEY=secret` in the title of an ADR, a blocked task, a goal or a lesson, or in a handoff's summary, is now recognised, so the note is withheld, and recall skips such a note, and one whose file name holds a secret. It was hidden behind a prefix (`ADR-0003: …`) and reached the vault. If you wrote one: change the source, delete the old copies in `aitk/Projects/` and `aitk/Global/` of your vault (`sync` only archives or moves them), and rotate the secret.

## [2.16.1] - 2026-12-30

The 2nd brain also recognises secrets in file and folder names.

### Fixed

- `aitk brain import` says to rename the note when its path has secret-like text, and no longer repeats the path in that error. Before, it blamed the text.
- A `KEY=secret` file or folder name in the vault, such as `DB_PASSWORD=….md`, is recognised by `import` and recall, and such a source file in the repository by `sync` and `promote`; it passed as code before.

## [2.16.0] - 2026-12-30

Caveman replies are really short now, and stay short for the whole session.

### Added

- `aitk talk`, and a Claude Code hook that repeats the active talk mode with every prompt, so caveman no longer fades in a long session. It follows `/aitk-caveman full|lite|off` typed in the session, prints nothing when no short style is set, and never blocks a prompt. The plugin brings it; other projects get it with `aitk doctor --fix`.
- `talk` and `AITK_TALK` accept `full` (caveman) and `off` (normal), the names `/aitk-caveman` uses. In `aitk.toml`, aitk 2.15.0 and older refuse them: update the whole team first.

### Changed

- Caveman and lite now have hard limits (5 short lines or 3 bullets; 8 lines) and caveman an example, instead of only "short sentences". Code, commands, errors, warnings, questions and Skipped/Risk do not count. Projects that set `talk` run `aitk doctor --fix` to update their rule files.

### Fixed

- An `AITK_TALK` or `AITK_CHARACTER` value that is no mode is reported in the brief; it was ignored silently.
- `AITK_TALK=normal` (or `off`) now overrides a team's `talk = "caveman"` or `"lite"`: the brief, the MCP instructions and the hook tell the agent to ignore the rule in AGENTS.md. Before, only AGENTS.md spoke, so replies stayed short.

## [2.15.0] - 2026-12-25

aitk fills your 2nd brain: what a project verified is copied to your Markdown vault, and related notes come back when they help. Off until you turn it on.

### Added

- 2nd brain: aitk copies what a project verified to a person's Markdown vault (Memora, Obsidian, Logseq, Foam, or a plain folder) and recalls related notes into the brief (ADR-0011, docs/how-to/brain.md). The project owner opts in with `[brain] enabled = true`; each person connects their vault once with `aitk brain connect <folder>` (stored outside the repository). `aitk close` then syncs on its own (`aitk brain sync` any time): lessons, decided ADRs, conventions and standards, finished sessions per month, open blockers and a project index, as Markdown with frontmatter below `<vault>/aitk/Projects/<project>/`. A sync writes only what changed, never overwrites a note a person edited, archives notes whose source is gone (from the default branch only), withholds notes with secret-like text, refuses a vault inside the repository and never writes through a link out of the vault; each note records its repository (`aitk_repo`: `[brain] id`, else the first commit of the main line), so two unrelated repositories with the same name never share or overwrite notes (copies of one starter set `[brain] id`); a failed sync is a note on the close, never a failed close. With an active task, `aitk brief` shows up to `[brain] recall` (default 5) related notes from the person's other projects with the same `visibility` and from vault folders they opted in, labelled as notes, not instructions, and never a note with secret-like text; `aitk brain recall` searches by hand, and `aitk brain status` shows what a sync would do.
- 2nd brain, more to save: goals, released changelog sections, and incidents. With `[brain] enabled`, a failed `deploy.post_check` writes `docs/ai/incidents/<time>-<target>.md` (without lines that look like credentials) for a person to complete. `aitk goal`, `aitk release` and that failure sync on their own, like close.
- 2nd brain, recall when it helps: `aitk task start` shows related decisions and rules of other projects, `aitk adr new` similar decisions (also this project's own ADRs), and `aitk check` lessons and incidents from the second failure in a row.
- 2nd brain behind an MCP server: `aitk brain connect --mcp <server>` (or `AITK_BRAIN_MCP`) makes the brief give the agent a ready search where aitk cannot reach the vault folder, such as a cloud session.
- 2nd brain, decided by a person: `aitk brain promote` shares one lesson, rule or decision with all your projects (work and personal), and `aitk brain import` takes one hand-written vault note into the project's knowledge (it previews by default; `--yes` writes). AI agents cannot do either (ADR-0012).

### Changed

- A failing command now shows its warnings too, in `--json` (`warnings`) and on stderr; they were dropped before.

### Security

- Secrets in text given to `aitk close`, `aitk knowledge add` and other recorded text are found after any line break, not only `\n`.

## [2.14.0] - 2026-12-21

End-to-end tests become their own gate: set `[e2e] cmd` and aitk runs the slow suite only for the work that needs it, and close waits for it.

### Added

- End-to-end tests as their own gate: `[e2e] cmd` (with `timeout`, default `30m`, and `required`: `strict` by default, `standard`, `all` or `off`) and `aitk e2e`, which records the run on the active task (also an MCP tool). A passing `aitk check` runs them next when the active task's profile needs them, so the slow suite runs only for risky work; `aitk close` refuses with `E_DOD_E2E` until a run passed on the current code, and `aitk run` reruns them itself and protects their evidence like the audit's. Without a task, a check runs them when they cover lite work and a close reuses that run; two failing runs in a row tell the agent to stop and ask, like failing checks.

### Fixed

- CI: the Go test step on Windows gets a 20-minute timeout; `internal/cli` takes 6-7 minutes under `-race` there and timed out at the default 10 minutes on a slow runner disk.

## [2.13.3] - 2026-12-19

A symlink to aitk's directories can no longer hide code changes from the risk profile, the check fingerprint or `aitk impact`, and `aitk run` guards `docs/adr` too.

### Security

- A symlink the change itself creates, retargets or redirects (`docs/ai -> ../src`, or the directory an existing link points to swapped for a link to code) no longer makes the code behind it count as aitk's own files. The risk profile, the check fingerprint and the changed-file lists (`aitk impact`, `aitk release`) read where aitk's directories live from the git tree where the change started, not from the working tree: the merge base `Diff` uses, and also the start of the work being closed: a task's recorded start commit (restored by `aitk run` if an agent changes it), while a close without a task maps nothing, since every commit that could anchor it (the setup commit, the state the last close left) can be forged by an agent that commits and writes refs and handoffs. In a repository whose aitk directories sit behind a link, a close without a task therefore counts aitk's files there as code changes and can call a check stale; close with a task there. Both must agree, and with the working tree, whose layout (`docs/ai/tasks` and `docs/adr`, now guarded too) `aitk run` refuses to let an attempt change (a link that exists only in commits, HEAD included, maps nothing), so for the profile, check, review and close, rewriting `main` or `origin/main` no longer helps (`aitk impact` and `aitk release` still read the merge base only). Before, an agent could hide changes to existing code, sensitive paths included, from the risk profile, and edit code after a passing check without making it stale. Until a new link is on the default branch, the files behind it count as code changes, and the link itself is listed in the risk profile; the task and handoff files aitk itself writes there do not when the link points to a new directory outside dot directories and directories tools load instructions from (`agents`, `commands`, `skills`, `hooks`, `prompts`, `rules`), so such a branch can still close.

## [2.13.2] - 2026-12-19

`aitk run` guards `.git/info/exclude`, and the release workflow publishes exactly the tagged CHANGELOG section.

### Fixed

- The release workflow matches the CHANGELOG heading of the tag literally (a dot in the version no longer matches another heading such as `[2.1301]`), and also stops when the section has only blank lines, which the old check let through as an empty release body.

### Security

- `aitk run` restores `.git/info/exclude` with the rest of the git configuration it guards: an agent that added a rule there could hide files from `--commit`, so an unfinished task's work stayed in the tree instead of the stash and a hidden ADR was listed in the hand-over commit's `decisions.md`.

## [2.13.1] - 2026-12-19

`aitk run --commit` leaves a clean tree.

### Fixed

- `aitk run --commit` no longer leaves `docs/ai/current-task.md` modified after it hands a task over or commits a task's work: the run regenerates the generated indexes (`current-task.md`, `decisions.md`, …) before each commit, and again after setting unfinished work aside, so the hand-over commit does not index an ADR that went into the stash, and the tree is clean. If the indexes cannot be written before the commit, nothing is committed and the run stops; if they cannot be refreshed after the work is set aside, the run stops with the hand-over commit made (check `git status`).

## [2.13.0] - 2026-12-19

aitk as a Claude Code plugin. Install it with `claude plugin marketplace add innaka-tech/ai-toolkit` and `claude plugin install aitk@innaka-tech`, then run `aitk setup` once so the user-level copies the plugin replaces are removed. The `aitk` binary is still needed on PATH.

### Added
- Claude Code plugin: this repository is a plugin marketplace (`claude plugin marketplace add innaka-tech/ai-toolkit`, then `claude plugin install aitk@innaka-tech`). The plugin in `plugins/aitk` brings the aitk skill, every built-in command as `/aitk:<name>`, a `SessionStart` hook running `aitk brief`, and the MCP server; it is generated from the embedded commands and skill (`go run ./internal/plugin/gen`), and a test fails when it is stale. The hook and server stay silent outside aitk projects (and in v1 repositories) and yield to the project's own `aitk brief` hook and to an aitk server the project or user already registered, unless it was declined or switched off in `/mcp`. With the plugin enabled in a project's `.claude/settings.json`, `aitk adapters sync` writes only `CLAUDE.md` and the team's own commands for Claude Code and removes the old aitk skill; enabled in the user's settings, `aitk setup` removes the user-level skill, commands, and MCP server. The `aitk` binary is still needed on PATH.

### Fixed
- `aitk adapters sync` now prints its notes (`note:` lines, `data.notes` in `--json`): a command file of yours left alone, an invalid project command, a team command named like a built-in when the plugin is on, and the plugin enabled for you but not for the project. They were computed but never shown.
- Removing an aitk Agent Skill (`aitk setup --remove`, or the plugin replacing it) also removes its emptied `skills/aitk/` folder, but keeps a folder that is a symlink (dotfiles).

## [2.12.0] - 2026-12-18

Character and talk rules now reach every AI tool and model, and strict review can use a fresh session of the same tool. After upgrading, run `aitk doctor --fix` once in each project and commit: it adds the style block to AGENTS.md and the rules to the tool rule files.

### Added

- `[quality] independent_review = "fresh-session"` with `aitk review pass --independent` (and the MCP `review_pass` field `independent`): for projects without a second tool, a clean pass from a fresh session of the same tool (e.g. a subagent with a clean context) can satisfy strict review. The default `other-tool` keeps the old rule. Such passes are marked in the task file and evidence; `aitk run` refuses the flag.
- Character and talk rules reach every tool and model, even agents that never run `aitk brief`: `aitk init`, `aitk adapters sync`, and `aitk doctor --fix` write the `aitk.toml [assistant]` rules into a style block in `AGENTS.md` and into the tool rule files (Cursor, Windsurf, Cline, Roo, Kiro, Copilot, Junie); the MCP server's instructions carry them too, with the per-person `AITK_*` overrides. `aitk brief` reports a stale `AGENTS.md` block and `aitk doctor` every stale file; `aitk doctor --fix` rewrites them without installing new tool files.

### Changed
- `aitk doctor` reports adapter files it cannot update (read-only, broken markers), and a file that needs no change no longer has to be writable for `aitk adapters sync` or `aitk doctor`.
- CI runs on pushes to `main` and on demand, not on every branch.

## [2.11.1] - 2026-11-29

Fixes from the post-release review of the `docs/` symlink support; README covers v2.11.

### Changed
- README (Indonesian and English) covers review until clean, one task at a time, the `aitk run` guard and its limits, `aitk init` setting up AI tools, and how to set caveman and the lean character for a session, a person, or a project.

### Fixed
- In a repository whose `docs/` is a symlink, `aitk run`'s commit check compares other tasks' staged files with aitk's snapshot again (it looked them up by git's path and missed, so a file rewritten after the last restore could be committed), and `aitk debt` and `aitk impact` leave aitk's own folder out of their search there too.

## [2.11.0] - 2026-11-28

Review until clean and one task at a time, on by default; a hardened `aitk run`; `aitk init` sets up your AI tools; repositories with a symlinked `docs/`.

### ⚠ Compatibility
- **Review until clean and one task at a time are on by default, in existing projects too.** A standard task now waits in `in_review` until a review pass finds 0, and an agent cannot start another task while its active one still needs it. To keep the old behaviour, set `[quality] review = "strict"` and `one_task = false`.
- `aitk init` now writes `[quality] review = "standard"`. aitk before this release rejects `[quality] review` and `one_task` (`E_SCHEMA`), so everyone on a project that uses them needs this release or later.
- Strict work in every project (with or without `[quality] review`, including `aitk run`): the independent review pass must itself be clean. Another tool's findings followed by the implementer's own clean pass no longer finish the task; the other tool reviews again.

### Added
- **Review until clean**: `[quality] review` (`standard` default, `strict`, `off`) makes tasks of those profiles wait in `in_review` until the last review pass finds 0 (a lite task with a recorded pass too); `aitk init` writes `review = "standard"` for new projects. The brief tells the agent to review, fix, and repeat, and, after three or more passes, to stop and ask when the last pass still has findings and did not improve on the one before.
- **One task at a time** (`[quality] one_task`, default true): `aitk task start`, `task new --start`, and `task next --start` refuse with `E_TASK_ACTIVE` while the active task still needs its agent (any status but done, blocked, or cancelled, except an `in_review` task that only waits for another tool or a person); finish it or `aitk task block` it. `aitk run` is exempt. This applies to existing projects too (set `one_task = false` to opt out).
- Inside `aitk run` the agent can start only its own task (`E_RUN_SCOPE`); aitk records it as a worker and protects `created_by` and `workers`, so its passes never count as another tool's review.
- `aitk run` records the agent as a worker on every path an attempt ends on, and restores (and reports) changes to `aitk.toml` or to other existing tasks during an attempt, again after verification and before commits; files claiming another task's id are removed, new tasks the agent files arrive as plain work, aitk refuses to write other tasks inside a run, and run commits skip the repository's git hooks. Files the repository's config includes are restored and its effective config and branch must stay as they were (a filter cannot arrive through an include), a symlinked `docs/ai` (or any new link in the tasks path), a replaced `.git`, a merge/cherry-pick/rebase left in progress, or a `.gitattributes` rule that would store any of aitk's files differently stops the commit; a task file left invalid is put back and stops the run; `base`, `created`, `branch` and `legacy` are protected like the profile (an agent cannot shrink its own diff to lower strict to lite), a failed start keeps nothing the agent wrote, and new tasks never carry a seeded `base` (a symlinked `.git` or config keeps working and stays a link, and a re-pointed link is never written through), and anything the guard cannot restore stops the run with or without `--commit`.
- Review passes record the working-tree fingerprint; a clean pass counts for the review loop only while the code is unchanged.

### Changed
- `aitk init` also installs the project files for the AI tools it detects (instructions, MCP server, session hook running `aitk brief`), so agents start from the brief with no extra step; `--no-adapters` skips it. The files `aitk adapters sync` writes for AI tools count as tool configuration, not code: they no longer raise the risk profile or make a passing check stale.

### Fixed
- GitHub releases publish the version's CHANGELOG section as their notes again: `.goreleaser.yaml` disabled the changelog pipe, which is the one that reads `--release-notes`, so v2.6.0 to v2.10.0 went out with an empty body.
- A repository whose `docs/` is a symlink to another directory inside it (`docs -> documentation`) works again: `aitk close` no longer fails with `E_DOD_CHECK_STALE` right after a passing check, aitk's own files there no longer count as code changes (which raised the risk profile), `aitk run --commit` commits the handover record instead of failing on a pathspec "beyond a symbolic link", the pre-commit and `aitk ci` schema checks still validate task and handoff files there, the secret scan still skips `_legacy`, the `.gitattributes` merge rules name the tracked paths, and `aitk doctor --fix` restores broken task files from git and resolves merge conflicts there (also when `docs/ai` itself is the link). `aitk impact` treats code under the docs target as docs, `aitk import bmad` skips aitk's own folder there, and `aitk release --tag` stages a changelog configured under `docs/`.

## [2.10.0] - 2026-11-27

Anti-slop and creative personas; README in Indonesian.

### Added
- **Anti-slop**: `aitk slop [path…] [--all]` (and MCP `slop`) lists generic AI output in the change with file and line: filler phrases, assistant voice, emoji headings, comments that restate code, swallowed errors, placeholders. Advisory; `aitk-slop: ignore` marks a deliberate line. New standard `aitk standards anti-slop` and persona `/aitk-deslop [scope] [fix]`. With `auto_persona`, the brief adds aitk-deslop when the changed files have hits, naming the first one.
- **`/aitk-creative <problem>`**: five options that differ in kind (or five visual directions), scored on explicit criteria, one pick proved with a small spike. The brief adds it for tasks tagged `spike`, `idea`, `creative`, or `design`.

### Changed
- README is in Indonesian and lists the current features (standards, SDLC personas, character and talk, the automatic assistant); the English README moved to `README.en.md`, linked from the top of both.

## [2.9.0] - 2026-11-27

Character, talk, and personas applied automatically in every agent session.

### Added
- **Automatic assistant** (`[assistant]` in `aitk.toml`): `character` (lite, full, ultra, off; default full) and `talk` (normal, lite, caveman; default normal) are applied in every `aitk brief`, so no slash command is needed; `AITK_CHARACTER` and `AITK_TALK` override them per person. With `auto_persona` (default true) the brief lists the personas the active task needs, picked from its tags, risk profile, and changed files, with the command to run each and the standards to follow. Invalid values fail with `E_SCHEMA`.

## [2.8.0] - 2026-11-27

A talk mode for short, blunt replies, and an accurate change size on stale clones.

### Added
- **`/aitk-caveman [lite|full|off]`**: a talk mode for short, blunt replies that use fewer tokens. It changes only how the agent talks: code, commands, paths, errors, safety warnings, questions for the user, and the Skipped/Risk lines are never shortened.

### Fixed
- A task's changes are measured from the newest merge base of the local and `origin/` default branch. With a stale local `main`, work already merged upstream was counted as the task's change: inflated "large change" notes and, when that work touched sensitive paths, a wrongly strict risk profile.

## [2.7.0] - 2026-11-26

aitk as a development assistant: standards, SDLC personas, and one working character.

### Added
- **`aitk standards [topic]`** and MCP `standards`: 13 built-in development standards embedded in the binary (character, sdlc, engineering, testing, security, api, database, operations, git, review, documentation, ai-agents, ux). `docs/ai/standards/<topic>.md` overrides or adds a topic per project.
- **SDLC personas**: `/aitk-team` (phase router), `/aitk-pm`, `/aitk-analyst`, `/aitk-architect`, `/aitk-dba`, `/aitk-ux`, `/aitk-qa`, `/aitk-security`, `/aitk-devops`, `/aitk-auditor`, `/aitk-writer`. Auditing personas take a trailing `fix` to correct findings in the same run; otherwise each finding becomes a task.
- **The aitk character** (`aitk standards character`, `/aitk-lean lite|full|ultra|off`), adapted from Ponytail (MIT): smallest-change ladder, never cut safety, correct instead of only suggesting, replies end with **Skipped:** and **Risk:**.
- **`aitk debt`** and MCP `debt`: lists `shortcut: <limit>, <when to upgrade>` comments with file and line.

### Changed
- `aitk brief` rules carry the character: smallest change that fully works, correct what you find, end with Skipped and Risk.
- `/aitk-review` reports findings in the standard finding format; `/aitk-hunt` and `/aitk-fix` follow the character.
- The v1 `conventions/` folder moved to `docs/v1/conventions/`; the standards replace it.

### Fixed
- `aitk task update --ac-done` given more than once (`--ac-done 1 --ac-done 2`) marked only the last value; every value is now applied. `1,3` and `"1 3"` keep working.

## [2.6.0] - 2026-10-10

Slash commands and personas in every AI tool.

### Added
- **13 built-in slash commands**: `/aitk-start`, `/aitk-plan`, `/aitk-next`, `/aitk-check`, `/aitk-impact`, `/aitk-close`, `/aitk-handover`, `/aitk-status`, and the personas `/aitk-review` (independent reviewer that records `aitk review pass` and never starts the task), `/aitk-hunt` (bug hunter that files each proven defect as a `bug` task), `/aitk-fix` (test-first fixer), `/aitk-uat` (acceptance script writer), and `/aitk-release` (release manager).
- **Native in each tool**: Claude Code, Codex (custom prompts), OpenCode, Gemini CLI and Qwen Code (TOML with `{{args}}`), Cursor, GitHub Copilot prompt files (`${input:args}`), Windsurf workflows. Built-ins are installed at user level by `aitk setup` where a tool has a user folder, otherwise in the repository by `aitk adapters sync`.
- **Project commands**: a markdown file in `docs/ai/commands/` becomes a slash command in every tool, and an MCP prompt; it replaces a built-in of the same name. Generated files are marked, kept current, and removed when their source is gone. A user's own command with the same name is never overwritten. `aitk init` adds a README with an example.
- **MCP prompts**: every command, with an `args` argument (`start-session` and `close-session` remain as aliases).
- **`aitk prompt [name] [text…]`**: lists the commands, or prints one with the text filled in, for any tool or a pipe (`aitk prompt aitk-hunt payments | claude -p`).
- **`aitk task new --depends <id>`** (and `depends_on` in MCP `task_new`), used by `/aitk-plan`.
- **`aitk review pass [id]`** (and `id` in MCP `review_pass`): a reviewer names the task instead of starting it, so the review stays independent.
- **More tools in `aitk setup`**:
  - Claude Code: the MCP server for every project, via `claude mcp add --scope user`.
  - Antigravity CLI (`agy`): instructions, Agent Skill, and MCP via `agy mcp add`.
  - jcode: instructions and MCP.
  - pi: instructions, Agent Skill, and prompt templates. pi has no MCP by design and uses the aitk CLI.
  - Codex: the aitk Agent Skill.
  - Cursor: built-in commands at user level.
  - Tools whose config files are rewritten by running sessions are configured through their own CLI.

### Fixed (review before release)
- Command pruning only removes files whose first lines are aitk's own marker (not files that mention it), and never touches symlinked commands.
- Commands no longer splice "(nothing given)" or other text into shell commands when no arguments are given.
- Frontmatter-only and empty-frontmatter command files are parsed correctly; invalid or oversized project commands are reported by `adapters sync`.
- A user's own command with an aitk name is a note, not a pending change, so `adapters doctor` stays clean.
- OpenCode commands use the documented plural folders. Copilot prompt files carry `agent:` (VS Code 1.106+) as well as `mode:`.
- `/aitk-handover` writes one handoff, and an MCP alias no longer hides a project command of the same name.

## [2.5.1] - 2026-10-10

Fixes from an independent bug hunt across the whole tool (28 reproduced defects).

### Fixed
- **Risk profile**:
  - Work a task already committed on the default branch counts toward its profile. Tasks record the commit they started from (`base`).
  - Moving a file out of a sensitive path makes the task strict.
  - Before, both could close as `lite` without the strict gates.
- **Check freshness**:
  - The fingerprint is now the content of the code (a git tree), so committing the checked code no longer makes the check stale.
  - Re-pointed symlinks and moved submodules do.
  - Existing check evidence becomes stale once after upgrading: run `aitk check` again.
- **Tasks**:
  - `close` refuses cancelled and done tasks.
  - Cancelling or blocking a task clears it as the active task and releases its claim.
  - A missing active task points to `aitk doctor --fix` and is named in the brief.
  - `uat reject` only applies to work waiting for acceptance.
  - `aitk work <id>` run again reuses the task's worktree.
- **Self-healing**: a Markdown setext heading (`=======`) is no longer treated as a merge conflict. Before, it was deleted, or the file was quarantined on every command.
- **Knowledge**: findings that differ only in a number's punctuation ("1.5s" and "15s") are no longer merged as duplicates.
- **Secret scan**:
  - An added line starting with `++` can no longer pose as a file header, which skipped detection and printed a secret in clear.
  - Newly detected: unquoted `.env` values, keys such as `SECRET_KEY` and `PASSWORD_PROD`, credentials in URLs, and SSH2 private keys.
  - An Anthropic key is reported once.
- **Commit hook**: an empty message aborts the commit again; before, a trailer became the subject. `git commit -v` and `Reapply "…"` messages are handled.
- **Release**:
  - Only `[package]` (Cargo), `[project]`, or `[tool.poetry]` versions are changed. Before, a dependency's version could be rewritten.
  - package.json is edited in place.
  - A non-SemVer tag (`v2-beta`, `+build` metadata) no longer resets the version to the initial one.
  - `Revert "…"` commits are listed.
  - A first release with only chores works.
- **Timeouts**: `aitk check`, plugins, and `aitk run` end the whole process group on timeout and after finishing. A background process no longer hangs aitk or the MCP server.
- **Imports**:
  - Superpowers and BMAD plans with long names keep every task (IDs were truncated into one).
  - Markdown and OpenSpec items are matched by text, so inserting an item no longer loses another.
  - Checkboxes in code blocks and nested sub-steps are not tasks.
  - GitHub issue criteria keep their checked state; CRLF is handled.
- **Migration**:
  - `project.env` values with `export`, single quotes, or trailing comments are read correctly.
  - A v1 task in both `current-task.md` and a `.previous.md` snapshot becomes one task.
  - `*`, `+`, and numbered items and paragraphs in knowledge.md become entries.
- **MCP**:
  - A malformed JSON line gets a JSON-RPC parse error instead of ending the server.
  - The `aitk://task/{id}` resource exists, as documented.
- **CLI**:
  - Group commands (`aitk task`) and unknown subcommands answer with an envelope under `--json`, and with E_USAGE for typos.
  - `--json` after `--` is an argument.
  - `review pass --findings -3` says why it is refused.
- **Adapters**: JSON config files with a UTF-8 byte order mark are edited.
- **Default branch detection**: works with packed and reftable refs.
- **v1 shims**: `ai-init <dir>`, `ai-commit "<msg>"`, and `ai-push` work in v2 projects.
- **Spec**: documents only what exists (no `--no-color`, `--yes`, `AITK_LANG`, or user config file).
- **Second verification round (by the same hunters)**:
  - **Risk profile:**
    - A task's work stays in its profile after `git commit --amend` or a rebase.
    - A close without a task covers what was committed since the last close.
  - **Fingerprint:**
    - Objects go to a throwaway directory, so a check writes nothing into `.git` and works when `.git` is read-only.
    - Either fingerprint kind is accepted at close.
    - Uncommitted work inside submodules counts.
  - **Secret scan:** unquoted values are flagged only on `.env`-style `UPPER_KEY=value` lines, and identifiers, URLs, paths, URNs, and test database URLs are not secrets. On 1,149 files of real Go code, findings went from 135 to 0.
  - **MCP:** JSON that is not a JSON-RPC 2.0 message (`123`, `[]`, batches, `{}`) gets -32600 without ending the session. Lines over 32 MiB are skipped with an error. Requests read just before stdin closes are still answered.
  - **Imports:**
    - Items with the same text are told apart by order.
    - Nested sub-steps become the parent task's criteria, with their checked state.
    - Closing a task checks off the right occurrence.
    - Import paths are resolved through symlinks (macOS `/var`), which had broken write-back.
  - **Commands and help:**
    - A check whose detached child keeps the output open reports the check's own exit status.
    - `--json --help` prints an envelope.
    - Doctor's fix line no longer suggests `--fix` after it already ran.
  - **Release:** `[workspace.package]` versions are bumped, and reverts are labelled "Revert" in the changelog.
  - **v1 shims:** `ai-commit` keeps `--push` and `--deploy` as options, and `ai-push [path]` sets the upstream on the first push.
- **Third verification round**:
  - **Risk profile:** the first close without a task counts everything since the commit that added `aitk.toml`.
  - **MCP:**
    - Only requests and notifications are accepted from the client. Stray responses and fractional ids get -32600 instead of ending the session.
    - At end of input, the server waits until every request read has been answered, including a slow `check`.
  - **Fingerprint:** untracked files over 32 MiB count by size and modification time instead of being copied on every check.
  - **Secret scan:** newly covered are docker-compose `KEY: value` and `- KEY=value`, Dockerfile `ENV`, `docker run -e`, `aws_secret_access_key`, `.npmrc` `_authToken`, and `.properties` passwords. A value matched by several rules is reported once.
  - **v1 shims:** `ai-commit` with nothing to commit exits 0, like v1.

## [2.5.0] - 2026-10-10

Every AI tool picks up aitk without being told.

### Added
- **`aitk setup`** (once per machine, no project needed): a short marked section in each installed AI tool's user-level instructions (Claude Code, Codex, OpenCode, Gemini CLI, Qwen Code, Kiro, Windsurf) says that a repository with `aitk.toml` is managed by aitk and the agent starts with `aitk brief`, so agents follow aitk in every aitk repository, including fresh clones that were never synced. Also installs the Agent Skill for Claude Code at user level and registers the MCP server for Codex, OpenCode, and Gemini CLI. Backups first; `--dry-run`; `--remove` takes aitk's sections and entries out again (through symlinked dotfiles, keeping the link). Files that cannot be edited safely (unreadable, read-only, dangling symlinks, unbalanced markers, a hand-written file with aitk's name) are skipped and reported, never overwritten.
- **Adapters for more tools**: GitHub Copilot (`.github/copilot-instructions.md`, `.vscode/mcp.json`), Windsurf, Cline, Roo Code (with MCP), Aider (`read: [AGENTS.md]`), Junie, Qwen Code (with MCP). `aitk adapters sync --tool all` writes every tool's files for mixed teams; a problem with one tool's files (e.g. JSONC) skips that file instead of stopping the sync. Copilot is detected by its editor extension.

### Changed
- The MCP server's instructions and the `brief` tool tell agents to call `brief` first in every session without being asked, include `task_next` and `impact`, and say to ignore the tools in repositories without aitk.
- The user-level instructions say plainly that the agent finishes the task itself (`--ac-done`, then `aitk close`): a live test showed Claude Code stopping to ask for permission under the earlier wording.
- `aitk init` and the install script point to `aitk setup`; the README explains the four layers that make agents follow aitk.

## [2.4.0] - 2026-10-10

Autonomous work with the same Definition of Done.

### Added
- **`aitk run`**: works through ready tasks with a headless agent (`--agent claude-code|codex|opencode|gemini-cli`, or `--cmd` for any tool), one task at a time. A task counts as finished only when aitk re-derives it: fields an agent must not change for itself (user acceptance, review passes, audit, regression evidence, profile and pin, tags, goal, dependencies; criteria may be added and checked, not removed or reworded) are restored to their values before the attempt, aitk runs the check (and a required audit) itself, recomputes the regression evidence, and applies the Definition of Done; anything else is reopened. Tasks needing a person stay `in_review`; unfinished tasks are handed over as `blocked` with a handoff after `--max-attempts`; the run stops after two unfinished tasks in a row or when the agent cannot start. A timeout, and the end of each attempt, ends the agent's process group. One run per worktree (kernel lock); nested runs are refused; agents it starts cannot accept UAT. `--commit` (clean tree required) makes one Conventional Commit per finished task; for unfinished work it commits only aitk's handover record and stashes the rest, so no commit mixes tasks. The prompt is passed as a file. `--dry-run` shows the order. Configurable in `[run]`.
- **`aitk task next`** (and MCP `task_next`): the tasks that can start now, in order, honouring `depends_on` and other worktrees' claims; `--start` takes the first. `aitk task start` warns about unfinished dependencies.
- **`aitk impact`** (and MCP `impact`): for each changed source file, the code that references it (by name, and by Go import path) and the tests that cover it; warns about changed files no test covers and about deleted files that code still references.
- **`aitk audit --tasks`**: findings become fix tasks, one per vulnerable package (osv-scanner JSON; every installed version with the version that fixes it) and one per other failing scanner, without duplicating open ones. Version comparison understands SemVer, PEP 440, and Maven qualifiers.
- **Regression tests for bug fixes**: a task tagged `bug` cannot be done until a test file changed with it: in the commits made since the task was created (except other tasks' commits, by their `AI-Task` trailer) or in uncommitted changes; deleting a test does not count (`E_DOD_REGRESSION_TEST`; `[quality] regression_tests = false` turns it off). The test files are recorded as evidence.
- **Spec Kit, both ways**: phases, `[P]` markers, and explicit "(depends on T012, T013)" become `depends_on`, `[US1]` markers become tags, tasks link the feature's spec.md and plan.md; closing a task checks off its line in tasks.md (also OpenSpec and markdown imports); importing again re-checks done tasks and reports lines checked only in the file.

### Changed
- The AGENTS.md block and the Agent Skill mention `aitk task next` and `aitk impact`; `aitk doctor --fix` updates the block. The block now carries `aitk:block-revision`: the pre-commit gate accepts earlier and later releases' blocks (and CRLF checkouts) and rejects only a hand-edited one, and aitk never replaces a newer block with its own, so teammates on 2.4 and later can mix versions. Teammates on 2.3 or older should upgrade: their gate rejects the 2.4 block, and they reject the new `[run]` and `[quality]` settings.

## [2.3.0] - 2026-10-09

### Added
- `aitk audit install` installs osv-scanner, the dependency vulnerability scanner `aitk audit` uses for every ecosystem: Homebrew on macOS, otherwise the official release binary after its SHA-256 is verified against the release checksum file (`--dir`, `--no-brew`).
- `install.sh` now installs osv-scanner along with aitk (skip with `AITK_NO_SCANNER=1`), so audits work out of the box.
- `aitk doctor` warns when a project has dependency manifests but no scanner is installed, with the fix command; `aitk audit` warnings name it too.

### Fixed
- `aitk audit` failed in repositories without dependency manifests once osv-scanner was installed (osv-scanner exits 128 when there is nothing to scan). With manifests present, exit 128 still fails the audit.

## [2.2.0] - 2026-10-09

Quality and delivery standards for the projects aitk manages.

### Added
- **User acceptance (UAT)**: `uat.required` per profile; `aitk uat script|accept|reject`; only a person can accept (agents are refused); rejection reopens the task and reaches the next agent through the brief.
- **Security standards**: OWASP ASVS 4.0.3 checklist required for strict tasks (`aitk security checklist`); `aitk audit` runs dependency scanners (osv-scanner, npm/pnpm audit, govulncheck, pip-audit, composer audit, cargo audit), semgrep OWASP Top 10, and a secret scan of tracked files, recorded as evidence and required by the Definition of Done (`security.audit`).
- **Project versioning**: `aitk release` computes the next SemVer from Conventional Commits, writes a Keep a Changelog section (with commit hashes and task ids), updates `package.json` / `pyproject.toml` / `Cargo.toml` and `ai-state.json`, and with `--tag` commits and tags; pre-releases; refuses dirty trees and failing checks; never pushes.
- **Conventions**: `docs/ai/conventions.md` created by init and shown in every brief; doctor flags missing or unfilled conventions.
- **Goals**: `aitk goal add|list|status`; tasks link with `--goal`; brief and `docs/ai/goals.md` show progress.
- **Integrations**: `aitk import bmad` (BMAD Method tickets and plan status), `aitk import superpowers` (Superpowers plans), `aitk import markdown`; Agent Skill `skills/aitk/SKILL.md`, installed for Claude Code by `adapters sync`; MCP tools `audit`, `security_checklist`, `uat_script`.

### Fixed
- Handoffs written in the same second were ordered wrongly, so a UAT rejection could be missing from the brief.
- Relative paths given to `aitk import` resolved against the process directory instead of aitk's working directory.

## [2.1.1] - 2026-10-09

### Fixed
- The brief hid most project knowledge whenever files were changed (only entries matching the changed paths were kept). It now orders all knowledge by relevance and fills the remaining slots with pinned and recent entries; `knowledge search` still returns matches only.

## [2.1.0] - 2026-10-09

### Added
- **Self-control** (spec §9): consecutive failing checks tell agents to stop and ask or hand over; credentials in recorded text are refused (`E_SECRET`); large changes are flagged; `task update` cannot mark work done.
- **Self-healing** (spec §10): damaged task frontmatter is normalized, unparseable files are restored from git, merge conflicts in aitk files are resolved, drifted adapters and a missing check command are repaired, before every writing command and by `aitk doctor --fix`. Nothing is discarded; leftovers go to `docs/ai/_legacy/quarantine/`.

### Fixed (from an independent review; each has a regression test)
- Knowledge compaction and pinning could delete hand-written prose, headings, comments, and the second paragraph of an entry; they now edit entry blocks only.
- `init` and later commands could overwrite hand-written `handoff.md`, `knowledge.md`, `decisions.md`, `current-task.md`.
- Ticking criteria rewrote the whole section; nested items were counted as criteria.
- `hooks install` broke hooks written in other languages; they are now wrapped.
- Adapter and hook writes replaced symlinks and widened permissions (a 0600 config became world-readable).
- Stale checks passed for non-ASCII file names and in repositories without commits.
- A pinned `lite` profile overrode sensitive paths; strict review independence ignored who implemented the task; `task update --status done` skipped the Definition of Done.
- MCP free text starting with `-` was parsed as flags.
- JSON configs with trailing content were silently truncated.

## [2.0.2] - 2026-10-09

Findings from the first real-project pilot.

### Fixed
- `aitk migrate` no longer turns the v1 "no active task" placeholder (`Task ID: none`, `Status: IDLE`) into a task.
- aitk's own metadata (`aitk.toml`, `AGENTS.md`, `CLAUDE.md`, `.gitattributes`, `docs/adr/`, `.aitk/`) no longer counts toward the risk profile or makes a passing check stale; right after a migration the brief listed them as "changed files" and raised the profile.
- `aitk version` shows the module version when installed with `go install`.

## [2.0.1] - 2026-10-09

### Fixed
- `go install` failed for v2: the module path is now `github.com/innaka-tech/ai-toolkit/v2` (Go requires the major-version suffix). Install with `go install github.com/innaka-tech/ai-toolkit/v2/cmd/aitk@latest`.
- The GitHub Action installs the latest v2 release by default instead of `main`.

## [2.0.0] - 2026-10-09

First release of `aitk`, a rewrite of the toolkit as a single Go binary. See the [README](README.md) and [specification](docs/spec/README.md).

### Added
- `aitk` v2 core in Go (single binary): `init`, `migrate`, `brief`, `task new|start|list|show|update|block`, `check`, `close`, `review pass`, `knowledge add|search|compact|pin`, `adr new|list`, `doctor`, `version`; `--json` on every command (`aitk.result/v1`), exit codes 0–4, error codes with fix hints.
- Definition of Done per risk profile (lite/standard/strict), stale-check detection by working-tree fingerprint, independent review passes for strict tasks.
- Lossless, idempotent v1 → v2 migration; validated on 24 real v1 projects (0 doctor errors, every brief ≤ 4k tokens, ~100 ms).
- Go CI on Linux, macOS, Windows with `-race`; govulncheck.

- `aitk mcp`: MCP server (official Go SDK) exposing 13 tools, the `aitk://brief` resource, and `start-session`/`close-session` prompts; every tool runs the CLI code path; the MCP client name becomes the recorded tool. Verified end-to-end with Claude Code and OpenCode.
- `aitk adapters sync|doctor` for Claude Code, Codex, OpenCode, Gemini CLI, Kiro, and Cursor: MCP registration, instructions, and `SessionStart` → `aitk brief` hooks; order-preserving JSON edits, idempotent, global edits backed up.

- Gates: `aitk hooks install|uninstall` (pre-commit secret scan + schema validation, Conventional Commits with `AI-Task`/`AI-Tool` trailers, pre-push check; existing hooks and `core.hooksPath` respected), `aitk ci`, and a composite GitHub Action.

- Parallel work: task claims (`task claim|release`, automatic on start/close), `aitk work` (worktree + branch per task), union-merge `.gitattributes` so parallel branches merge without conflicts (tested: 3 worktrees, 0 conflicts).
- `aitk switch <tool>` (handoff + brief prompt; starts Claude Code, Codex, Gemini CLI, OpenCode), `aitk report`, `aitk log`.
- Plugins: `aitk-<name>` executables with JSON hooks `brief.sections`, `close.after`, `doctor.checks`, `knowledge.search`; per-plugin settings; timeouts and failures are warnings; `aitk plugin list`.
- `aitk import github-issues|spec-kit|openspec`, `aitk deploy`.

### Changed
- Project lock is now a kernel lock (flock / LockFileEx); no stale locks.
- Agent sandboxes: when `.git` is read-only (Codex `workspace-write`), private state falls back to a self-ignoring `.aitk/` and reads merge both locations; lock errors distinguish contention (`E_LOCKED`) from unwritable state (`E_STATE_UNWRITABLE`).
- Tool attribution checks the innermost tool first (Codex/Gemini/OpenCode before Claude Code) when tools run inside each other.
- `AI-Task` commit trailer also names a task closed in the last hour.
- Definition of Done: criteria written on a task must be satisfied under every profile; the profile comes from the diff unless pinned.
- Spec: config is validated from TOML; knowledge entries may carry `file`; checks record a `tree` fingerprint; session keeps `last_check`; hand-written and v1-frontmatter task files migrate (ID collisions get a fresh ID with `legacy.v1_id`).

### Validation
- 1,000 random operations (property test in CI): no corruption, no lost knowledge, zero doctor errors.
- Live agents, given only the coding task: Claude Code (Haiku) created, checked, and closed its task and committed with trailers; Codex continued a task handed over by Claude Code from the repository state alone and closed it.

### Notes
- English only; Indonesian output is planned for 2.1 (ADR-0010).
- `ai-*` commands are now shims: they forward to `aitk` in v2 projects and run the frozen v1 scripts (`scripts/v1/`) in v1 projects.
- `install.sh` installs the v2 binary; the v1 installer is `scripts/v1/install-v1.sh`.

### Removed
- Python migration prototype (replaced by `aitk migrate`).

## [1.0.0] - 2026-10-09

Final release of the bash implementation. v2 (`aitk`) will be a rewrite; `ai-*` commands will keep working as shims.

### Removed
- Private agent-coordination layer (`ai-agent-report`, `ai-agent-report-jaka`, `ai-handoff`, `ai-handoff-remote`, `FUSION_AI_PROTOCOL.md`, bridge queue). It now lives in a separate private repository.
- Account rotation (`ai-rotate-ag`) and placeholder provider/cost settings in `config.yaml`.
- Keyword-based provider auto-selection in `ai-exec`.

### Fixed
- `ai-loop` sent an empty prompt to every agent: the prompt variable was not visible inside `bash -c`. Agents now receive the prompt as a single argument.
- `ai-loop` never ran the agent when neither `timeout` nor `gtimeout` was installed. A portable perl fallback now enforces the timeout (exit 124).
- `ai-exec --auto` / `--agent NAME` (as documented) are now accepted; unknown providers exit 2 instead of 0.
- Duplicate `mcp` entry in `ai-toolkit` help and dispatcher.
- Absolute personal path in README.

### Added
- `tests/smoke.sh`: end-to-end check of init → start → preflight → exec → close in an isolated HOME.
- CI: ShellCheck, syntax check, smoke test on Linux and macOS, gitleaks.
