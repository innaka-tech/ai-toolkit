# aitk

[Bahasa Indonesia](README.md) · **English**

**Continuity and quality control for AI coding agents.**
aitk keeps a project's working state in git as plain files that every agent can read: Claude Code, Codex, OpenCode, Gemini CLI, Copilot, Cursor, Windsurf, Cline, Roo Code, Aider, Kiro, Junie, Qwen Code, or a human. Any agent picks up where another stopped, several agents work in parallel without colliding, and a task is *done* only when a machine has verified it. Agents work this way on their own: you don't have to explain aitk in your prompts.

```bash
curl -fsSL https://raw.githubusercontent.com/innaka-tech/ai-toolkit/main/install.sh | sh
aitk setup             # once per machine: your AI tools recognise aitk projects on their own
cd your-repo
aitk init              # AGENTS.md block, aitk.toml, docs/ai/, and files for the AI tools it detects (commit them for your team)
```

Then just ask your agent for the work ("add a CSV export"). It reads the brief, takes a task, runs the check, and closes the task through the Definition of Done.

## Why

| Problem | Without aitk | With aitk |
|---|---|---|
| Agents forget between sessions | Every session re-explains the project; switching tools starts from zero | `aitk brief`: one bounded summary (≤ 4k tokens by default) of the active task, last handoff, conventions, and relevant knowledge |
| Memory files rot | Notes grow without bound (we measured 180k tokens of "context" in one real project) | Knowledge is filed by topic, deduplicated, archived, and ranked by the files you are touching |
| "Done" isn't done | The agent says it's finished; tests are red, criteria unmet | `aitk close` refuses until the check passes on the current code and every acceptance criterion is satisfied |
| Review findings get left behind | The agent reviews once, notes problems, and moves on | Review until clean (on by default): a task waits in `in_review` until a review pass finds 0, and the agent cannot start another task until its active one is finished |
| Risky changes ship without end-to-end tests | The slow suite either runs on every change or gets skipped | `[e2e] cmd` in `aitk.toml` (e.g. `npx playwright test`): `aitk check` runs it after a passing check only for tasks that need it (strict by default; `required = "standard"` or `"all"`), and close waits until it passes on the final code |
| What one project learned never reaches your notes or your other projects | Lessons and decisions stay buried in one repository | [2nd brain](#2nd-brain): verified lessons, decisions and rules are saved to your Markdown vault (Memora, Obsidian, Logseq, a plain folder) on their own, and come back when they help |
| Fixes break other things | A fix ships without a test; the bug returns, or something that depended on the code breaks | Bug fixes need a regression test; `aitk impact` shows what references the changed code and what no test covers |
| Parallel agents collide | Two agents edit the same task or files | Task claims, one worktree and branch per task, merge rules that keep parallel branches conflict-free |
| Rules in prompts get skipped | Long instructions are ignored on small tasks | Gates run in git hooks, CI, the MCP server, and `aitk run`, not in the prompt |
| Autopilot agents grade their own work | An unattended agent edits its task file, other tasks, or the config to get "done" | `aitk run` restores what the agent changed outside its task, checks every commit's content, and stops when it cannot restore something |
| Every tool is configured differently | Instructions, MCP, and hooks set up by hand per tool | `aitk init` sets up the AI tools it detects; `aitk setup` once per machine; `aitk adapters sync` after installing another tool |

## How agents know what to do

Nobody has to tell an agent to use aitk. Four layers make sure it finds out:

| Layer | What it does | Set up by |
|---|---|---|
| **User-level instructions** | A short section in each AI tool's own user instructions says that a repository with `aitk.toml` is managed by aitk and the agent starts with `aitk brief`. It works in every aitk repository on the machine, including fresh clones. | `aitk setup` (once per machine; `--remove` undoes it) |
| **AGENTS.md** | The aitk block in the repository: five steps, shell commands only, read natively by most agents. | `aitk init` |
| **Tool-specific files** | For tools that don't read AGENTS.md by themselves: a rule or instruction file pointing to it, the MCP server, and a session hook that runs `aitk brief`. | `aitk adapters sync` |
| **MCP server** | 24 tools (`brief`, `task_next`, `check`, `impact`, `close`, …) and every slash command as a prompt. Its instructions tell the agent to call `brief` first, without being asked. | registered by both commands above |

| Tool | Repository (`adapters sync`) | Machine (`setup`) |
|---|---|---|
| Claude Code | `CLAUDE.md` → `@AGENTS.md`, `.mcp.json`, SessionStart and UserPromptSubmit hooks, Agent Skill | `~/.claude/CLAUDE.md`, user-level Agent Skill, commands, MCP via `claude mcp add --scope user` |
| Codex CLI | `AGENTS.md` (native) | `~/.codex/AGENTS.md`, MCP in `~/.codex/config.toml`, prompts, Agent Skill |
| OpenCode | `AGENTS.md` (native), `opencode.json` MCP | `~/.config/opencode/AGENTS.md`, MCP in `opencode.json` |
| Gemini CLI | `.gemini/settings.json`: AGENTS.md as context, MCP, SessionStart hook | `~/.gemini/GEMINI.md`, MCP in `settings.json` |
| GitHub Copilot (VS Code) | `.github/copilot-instructions.md`, `.vscode/mcp.json` | |
| Cursor | `.cursor/rules/aitk.mdc` (always on), `.cursor/mcp.json` | |
| Windsurf | `.windsurf/rules/aitk.md` (always on) | `~/.codeium/windsurf/memories/global_rules.md` |
| Cline | `.clinerules` | |
| Roo Code | `.roo/rules/aitk.md`, `.roo/mcp.json` | |
| Kiro | `.kiro/steering/aitk.md`, `.kiro/settings/mcp.json` | `~/.kiro/steering/aitk.md` |
| Aider | `.aider.conf.yml`: `read: [AGENTS.md]` | |
| Junie | `.junie/guidelines.md` | |
| Qwen Code | `.qwen/settings.json`: AGENTS.md as context, MCP | `~/.qwen/QWEN.md` |
| Antigravity CLI (`agy`) | `AGENTS.md` (native) | `~/.gemini/antigravity-cli/AGENTS.md`, Agent Skill, MCP via `agy mcp add` |
| jcode | `AGENTS.md` (native) | `~/.jcode/prompt-overlay.md`, MCP in `~/.jcode/mcp.json` |
| pi | `AGENTS.md` (native) | `~/.pi/agent/AGENTS.md`, Agent Skill, prompt templates (no MCP: pi uses the aitk CLI) |
| Amp, Zed, Jules, Factory, others | `AGENTS.md` (native) | |
| anything else | `AGENTS.md`; git hooks enforce the rules for everyone | |

`adapters sync` configures the tools it detects; `--tool all` writes every tool's files, for teams whose members use different tools. Your own settings and text are kept: aitk changes only its own marked section or `aitk` entry (JSON files may be re-indented). A file it cannot edit safely (unreadable, read-only, JSON with comments, markers edited by hand) is skipped and reported, never overwritten.

## Slash commands and personas

Besides working on their own, agents take commands. `aitk setup` and `aitk adapters sync` install them natively in Claude Code, Codex, OpenCode, Gemini CLI, Qwen Code, Cursor, Copilot, and Windsurf, and `aitk mcp` serves them as MCP prompts:

`/aitk-start` · `/aitk-plan <request>` · `/aitk-next` · `/aitk-check` · `/aitk-impact` · `/aitk-close` · `/aitk-handover` · `/aitk-status` and the personas `/aitk-review` (independent reviewer), `/aitk-hunt` (bug hunter), `/aitk-fix` (test-first fixer), `/aitk-uat` (acceptance script writer), `/aitk-release` (release manager).

**SDLC personas**: `/aitk-team` (routes a request to the right phase and persona), `/aitk-pm`, `/aitk-analyst`, `/aitk-architect`, `/aitk-dba`, `/aitk-ux`, `/aitk-qa`, `/aitk-security`, `/aitk-devops`, `/aitk-auditor`, `/aitk-writer`, `/aitk-creative` (options that differ in kind, scored, proved with a spike), `/aitk-deslop` (removes AI-slop). Auditing personas take a trailing `fix` and correct what they find instead of only reporting it. All of them work in one character, a lean senior engineer (`/aitk-lean lite|full|ultra`, adapted from Ponytail; `/aitk-caveman` for short, blunt replies): the smallest change that fully works, never cutting validation, error handling, or security, and every reply ending with what was skipped and the risk.

**Standards built in**: `aitk standards` serves 14 development standards to every project and every agent (character, SDLC with Definition of Ready/Done, engineering, testing, security on OWASP/ASVS, API, database, operations and DR, git, review and finding format, documentation, AI agents, UX/WCAG, anti-slop). `aitk slop` lists generic AI output in the change (filler phrases, comments that restate code, swallowed errors, placeholders). A project overrides or extends any topic with `docs/ai/standards/<topic>.md`. `aitk debt` lists the `shortcut:` comments that record deliberate limits. See [standards](docs/how-to/standards.md).

**Character and talk, three ways**: for the rest of a chat session, type `/aitk-lean ultra` or `/aitk-caveman full` (it lasts until you change it, type `off`, or say "normal mode"); for yourself in every project, `export AITK_CHARACTER=ultra AITK_TALK=caveman`; for the whole team in one project, `[assistant]` in `aitk.toml`. Character modes: `lite` builds what you asked and names the smaller option in one line, `full` (default) does the smallest change that fully works, `ultra` challenges the request first, `off` drops the rules. Talk modes: `normal` (default), `lite` (terse, at most 8 lines), `caveman` (short and blunt: at most 5 short lines or 3 bullets unless you ask for detail); `full` and `off` also mean `caveman` and `normal`, a wrong `AITK_*` value is reported in the brief, and `aitk talk` prints the talk rule that `aitk.toml` and `AITK_TALK` give (nothing when `normal`). In Claude Code the mode is repeated with every prompt, so it does not fade in a long session; other tools read the rule only at the start; code, commands, errors, questions for you, and the Skipped/Risk lines are never shortened. They are instructions to the model, not gates. They work with any tool and model provider: besides `aitk brief` and the MCP server's instructions, the `aitk.toml` rules are written into a style block in `AGENTS.md` and each tool's rule file (Cursor, Windsurf, Cline, Roo, Kiro, Copilot, Junie), so they apply from the first message even when the agent never runs `aitk brief`. `aitk init` writes them; after changing `[assistant]`, run `aitk doctor --fix` (it installs no new tool files) and commit; `aitk brief` reminds you when the `AGENTS.md` block is stale, and `aitk doctor` also checks the tool rule files. Personal `AITK_*` overrides apply only through `aitk brief`, MCP and, for talk, the Claude Code prompt hook, never in team files.

**Automatic**: `[assistant]` in `aitk.toml` sets the character (`lite|full|ultra|off`) and reply style (`normal|lite|caveman`) for every agent session, and the brief picks the personas a task needs (migrations → `aitk-dba`, UI → `aitk-ux`, CI/Docker → `aitk-devops`, bug → `aitk-fix`, strict → `aitk-security`, code without tests → `aitk-qa`) and tells the agent to run them before close. See [automatic assistant](docs/how-to/assistant.md).

Your own: a markdown file in `docs/ai/commands/` becomes a slash command in every tool your team uses. `aitk prompt <name> <text>` prints any command for scripting (`aitk prompt aitk-hunt payments | claude -p`). See [slash commands and personas](docs/how-to/commands.md).

## How it works

```
1. aitk brief                  → the agent reads one bounded brief
2. aitk task next --start      → or: aitk task new "<title>" --ac "Given …, when …, then …"
3. work; aitk check            → runs your test command, records evidence; aitk impact shows what the change touches
4. aitk close --summary "…" --knowledge "…|none"
```

`close` applies the **Definition of Done** for the change's risk profile, chosen automatically from the diff:

| Profile | When | Requires |
|---|---|---|
| `lite` | ≤ 3 files and ≤ 100 lines | passing check on the final code, summary, knowledge; criteria optional, but any written must be met |
| `standard` | default | + every acceptance criterion satisfied, and review passes until one finds 0 (`[quality] review = "standard"`, on by default; `strict` restores the old behaviour) |
| `strict` | touches `risk.sensitive_paths` (auth, migrations, infra…) | + risk analysis (STRIDE), OWASP ASVS checklist, passing security audit, passing end-to-end tests when `[e2e] cmd` is set, and two review passes (the last with zero findings, one clean pass by a tool that did not work on the task) |

On every profile, a task tagged `bug` needs a test file among its changes, and user acceptance by a person can be required (`uat.required`). When `close` refuses, the error says exactly what to run next (`fix: aitk task update T-k3m9 --ac-done 2`), so even small models recover on their own.

Everything is stored in your repository:

```
AGENTS.md                 # one aitk block; your own text stays untouched
aitk.toml                 # check command, sensitive paths, run settings, deploy targets, plugins
docs/ai/tasks/            # one file per task (YAML frontmatter, JSON Schema validated)
docs/ai/handoff/          # one file per session: who (which tool) did what, check result, next steps
docs/ai/knowledge/        # lasting findings, by topic
docs/ai/incidents/        # incidents of a deploy whose post_check failed (with the 2nd brain on)
docs/ai/conventions.md    # your project's coding conventions, shown in every brief
docs/adr/                 # architecture decisions (MADR)
```

No server, no account, works offline. The active task lives in the git directory of each worktree, never in a shared committed file.

## Autopilot

```bash
aitk task next                                   # what is ready, in dependency order
aitk run --agent claude-code --commit --max-tasks 5
```

`aitk run` works through the ready tasks one at a time with a headless agent: `claude-code`, `codex`, `opencode`, `gemini-cli`, or any command (`--cmd`). aitk does not take the agent's word that a task is done. It restores what an agent must not change for itself (user acceptance, reviews, risk profile, tags, criteria), runs the check, any required audit and any required end-to-end tests itself, and applies the Definition of Done. Work that needs a person waits for them; unfinished work is handed over as blocked with a handoff (and, with `--commit`, stashed); the run stops when it gets stuck. See [how far the verification goes](docs/how-to/autopilot.md#how-far-the-verification-goes).

During an attempt aitk guards `aitk.toml`, other tasks' files, the fields that set the task's own gates (profile, reviewers, UAT, `base`), and the git configuration its own git commands read. Whatever the agent changed is put back and named in the task's note. Commits skip the repository's hooks, rebuild the index from `HEAD`, and check the content of every aitk state file before committing; anything aitk cannot restore stops the run. `aitk run` is not a sandbox: run agents you do not trust in a container or VM, and review their commits like any contributor's.

## 2nd brain

aitk fills your Markdown vault with what a project verified, and brings it back in your other projects. It is off by default and takes two opt-ins: the project owner sets `enabled = true` in `aitk.toml`, and each person connects their vault once.

```toml
[brain]
enabled = true
visibility = "work"   # work (default) | personal: aitk's notes show only in projects of the same visibility
```

```bash
aitk brain connect ~/vault --recall-folder Runbooks   # once per person; --recall-folder: a folder of your own notes it may show
aitk brain sync --dry-run                             # see first what it would write
```

| | When | What |
|---|---|---|
| **Saved** | on its own at `aitk close`, `goal`, `release`, and a `deploy` whose `post_check` fails | lessons, decisions (ADRs), rules, sessions, blockers, goals, releases, incidents |
| **Recalled** | `aitk brief`, `task start`, `adr new`, and `check` from the second failure in a row | related notes, marked as data, not instructions |
| **By a person only** | `aitk brain promote`, `aitk brain import` | share one note with every project; take one vault note into the project |

- **Work and personal stay apart, with two exceptions**: notes you promote and notes in a `--recall-folder` show in all your projects that turn the 2nd brain on.
- **The repository stays the source of truth.** The vault holds copies; a note you edited is never overwritten, and nothing is deleted.
- **Offline.** aitk only reads and writes a folder. Where the vault is reachable only through an MCP server (a cloud session, for example), `aitk brain connect --mcp <server>` makes the brief give the agent the words to search for.
- **Secrets are withheld**, in file and folder names too. The filter cannot know every form of credential: read an incident file before you commit it.

See the [2nd brain guide](docs/how-to/brain.md).

## More than a task list

- **Bug hunting**: `aitk audit` runs dependency scanners (osv-scanner, installed with aitk), static analysis, and a secret scan; `aitk audit --tasks` turns the findings into fix tasks, one per vulnerable package with the version that fixes it.
- **Parallel work**: `aitk work <id>` creates a worktree and branch, claims the task, and starts it there. Three agents on three tasks, merged back with zero conflicts, is part of the test suite.
- **Switch tools mid-task**: `aitk switch codex` writes a handoff and starts Codex with the brief.
- **Gates**: `aitk hooks install` adds a secret scan, schema validation, Conventional Commits with `AI-Task`/`AI-Tool` trailers, and a pre-push check. Your existing hooks keep running. `aitk ci` runs the same gates in CI (GitHub Action: `uses: innaka-tech/ai-toolkit/action@v2`).
- **Plans from other tools**: import Spec Kit (phases and `[P]` markers become dependencies; finished tasks are checked off in `tasks.md`), OpenSpec, BMAD, Superpowers, GitHub Issues, or any markdown checklist, then execute them with aitk's verification.
- **Delivery standards**: OWASP ASVS checklist for risky work, user acceptance by a person (`aitk uat accept`), `aitk release` for SemVer, changelog, and tags from Conventional Commits, project conventions, goals with progress.
- **Reports**: `aitk report --since 7d` shows what was done, by which tool, with evidence.
- **Plugins**: any `aitk-<name>` executable on PATH can add to briefs, doctor checks, and knowledge search (JSON over stdin/stdout).
- **Self-control**: aitk tells agents to stop after repeated failing checks, refuses credentials in anything it records, and keeps `done` behind the Definition of Done.
- **Self-healing**: hand-edited or conflicted aitk files are repaired before the next command (`self-healed:` warnings), and `aitk doctor --fix` restores drifted adapters and settings. Nothing is thrown away.
- **Migration from v1**: `aitk migrate` is lossless and idempotent. Every original file is kept byte for byte in `docs/ai/_legacy/`.

## Install

| Method | Command |
|---|---|
| Script (macOS, Linux) | `curl -fsSL https://raw.githubusercontent.com/innaka-tech/ai-toolkit/main/install.sh \| sh` (verifies SHA-256, and the cosign signature when cosign is installed) |
| Go | `go install github.com/innaka-tech/ai-toolkit/v2/cmd/aitk@latest` |
| Manual / Windows | download from [Releases](https://github.com/innaka-tech/ai-toolkit/releases) and check `checksums.txt` |

One static binary, no runtime dependencies besides git. The script also installs [osv-scanner](https://google.github.io/osv-scanner/) for `aitk audit` (skip with `AITK_NO_SCANNER=1`; elsewhere run `aitk audit install`). Then run `aitk setup` once.

**Update**: run the same install command again check with `aitk version`, then run `aitk setup` again to update the user-level commands. Claude Code plugin users also run the command below and reopen Claude Code. After an update, `aitk doctor --fix` in each project brings its hooks and rule files up to date; commit what it changed.

```bash
claude plugin marketplace update innaka-tech && claude plugin update aitk@innaka-tech
```

### Claude Code plugin

Claude Code users can install aitk as a plugin. It brings the skill, every slash command, hooks that run `aitk brief` at session start and repeat the talk mode with every prompt, and the MCP server. The `aitk` binary is still installed one of the ways above: a plugin cannot install programs.

```bash
claude plugin marketplace add innaka-tech/ai-toolkit
claude plugin install aitk@innaka-tech
```

- Commands are namespaced: `/aitk:caveman`, `/aitk:lean`, `/aitk:next`, and so on (not `/aitk-…`). A team command in `docs/ai/commands` named like a built-in (`aitk-next.md`) no longer replaces it; `aitk adapters sync` warns you to rename it.
- Outside aitk projects the plugin's hook and MCP server stay silent and add no tools. This needs aitk 2.13.0 or later (2.16.0 for the talk reminder); an older binary still works without errors, but its MCP server lists tools in every repository, and in a project with its own `aitk brief` hook the brief shows twice.
- After `claude plugin install`, run `aitk setup` once so the user-level skill, commands, and MCP server are removed (the plugin brings them). In a project that does not enable the plugin, the project skill is still written for teammates without it; `aitk adapters sync` notes that the skill shows twice and suggests enabling the plugin for the project. A project that turns it off (`"aitk@innaka-tech": false`) gets no note, but there `/aitk-…` commands are missing for anyone who ran `aitk setup` with the plugin; the project's skill, hook, and MCP server still work.
- For a whole team, enable it in the project's `.claude/settings.json`: `"enabledPlugins": {"aitk@innaka-tech": true}`; each person still runs `claude plugin install` once. While it is enabled there, `aitk adapters sync` writes only `CLAUDE.md` and the team's own commands from `docs/ai/commands` for Claude Code, and removes the old aitk skill from `.claude/skills`.
- A project's existing hook and MCP server keep working; the plugin yields so nothing runs twice.

## Documentation

- [Tutorial: your first project in 10 minutes](docs/tutorial.md)
- How-to: [set up AI tools](docs/how-to/ai-tools.md) · [slash commands and personas](docs/how-to/commands.md) · [automatic assistant](docs/how-to/assistant.md) · [2nd brain](docs/how-to/brain.md) · [autopilot: aitk run](docs/how-to/autopilot.md) · [security, UAT, conventions](docs/how-to/quality.md) · [release your project](docs/how-to/release.md) · [Spec Kit, BMAD, Superpowers](docs/how-to/planning-tools.md) · [work in parallel](docs/how-to/parallel.md) · [gates and CI](docs/how-to/ci.md) · [migrate from v1](docs/how-to/migrate-v1.md) · [write a plugin](docs/how-to/plugins.md)
- Reference: [CLI](docs/reference/cli.md) · [specification](docs/spec/README.md) · [JSON Schemas](schemas/) · [changelog](CHANGELOG.md)
- Explanation: [architecture decisions](docs/adr/README.md)

## Status

v2 is a rewrite of the v1 bash toolkit (still available at tag [`v1.0.0`](https://github.com/innaka-tech/ai-toolkit/releases/tag/v1.0.0); the `ai-*` commands keep working: they forward to `aitk` in v2 projects and run v1 unchanged in v1 projects).

- **v2 migration**: validated on 24 real v1 projects. All migrate losslessly, `aitk doctor` reports zero errors, and every brief fits in 4k tokens and renders in about 100 ms.
- **Autonomous runs**: validated live with Claude Code and Codex, which finished real tasks through `aitk run`, including bug fixes with regression tests.
- **Reviews**: the autonomous features went through three independent review rounds plus passes by Codex and OpenCode. In v2.11, review until clean went through 27 independent review rounds to zero findings, and the `aitk run` guard through nine security review rounds; every fix has a regression test that fails without it. In v2.12, character and talk rules in every tool went through seven independent review rounds to zero findings. In v2.13, the Claude Code plugin went through 20 independent review rounds to zero findings. In v2.15 and v2.16, every phase of the 2nd brain and the caveman reminder were reviewed in independent sessions to zero findings.
- **CI**: the full test suite runs with the race detector on Linux, macOS, and Windows.
- **Dogfooding**: aitk is developed with aitk.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Security issues: [SECURITY.md](SECURITY.md). Licensed under [Apache-2.0](LICENSE).
