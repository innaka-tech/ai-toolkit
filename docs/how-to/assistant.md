# Automatic assistant: character, talk, and personas

Every agent in every tool starts a session with `aitk brief` (AGENTS.md, the SessionStart hook, and the MCP server's instructions make sure of it). aitk puts the working character, the reply style, and the personas the task needs into that brief, so they apply without anyone typing a slash command.

```toml
# aitk.toml
[assistant]
character = "full"    # lite | full | ultra | off
talk = "normal"       # normal | lite | caveman (or full); off = normal
auto_persona = true   # the brief picks the personas and standards the task needs
```

| Setting | Default | Effect in the brief |
|---|---|---|
| `character` | `full` | `lite`: propose the smaller option and let the user pick. `full`: smallest change that fully works, never cutting safety. `ultra`: challenge the request first. `off`: no character rules. All but `off` end replies with **Skipped:** and **Risk:**. |
| `talk` | `normal` | `lite`: terse sentences, at most 8 lines. `caveman`: at most 5 short lines or 3 bullets. Longer only when the user asks for detail. Code, commands, paths, errors, warnings, questions for the user, and Skipped/Risk are never shortened and do not count. `full` and `off` (the names `/aitk-caveman` uses) mean `caveman` and `normal`; aitk 2.15.0 and older refuse them in `aitk.toml`. |
| `auto_persona` | `true` | Lists the personas the active task needs and tells the agent to run them before close. |

One person can use a different style without changing the team's file:

```bash
export AITK_TALK=caveman AITK_CHARACTER=ultra
```

A value that is no mode is ignored, and the brief says so.

## Staying short in a long session

A rule read once at the start fades as a session grows. In Claude Code, a `UserPromptSubmit` hook (`aitk talk --hook`) therefore repeats the active talk mode with every prompt:

- It also follows `/aitk-caveman full|lite|off` at the start of a prompt, and a prompt that is just "normal mode" or "stop caveman", in that session; these win over `AITK_TALK` and `aitk.toml`. aitk stores only the mode, under a hash of the session id in `$XDG_STATE_HOME/aitk/talk/` (else `~/.local/state/aitk/talk/`), and ignores it 30 days after it was set.
- With no short style set it prints nothing and costs no tokens. Turned off against a style set in `aitk.toml` or `AITK_TALK`, it prints one line saying so. Otherwise roughly 100 to 150 tokens per prompt.
- It never blocks a prompt, also with an older aitk or none.

The Claude Code plugin brings the hook, for repositories with `aitk.toml`. A project without the plugin gets it from `aitk adapters sync` (or `aitk doctor --fix`). Other tools have the rule from the files below, without the per-prompt reminder. `aitk talk` shows the mode `aitk.toml` and `AITK_TALK` give.

## With any tool and any model

The rules are plain text for the model, so they work with any provider (Claude, GPT, Gemini, Qwen, DeepSeek, a local model). So that they apply even when an agent never runs `aitk brief`, aitk also writes them into the files each tool loads on its own:

| Where | Who reads it | Person's `AITK_*` override |
|---|---|---|
| `aitk brief` | every agent that runs it (SessionStart hook in Claude Code and Gemini CLI) | yes |
| MCP server instructions | every tool with the aitk MCP server, at startup | yes |
| Style block in `AGENTS.md` (`<!-- aitk:style:begin -->`) | Codex, OpenCode, Claude Code, Gemini CLI, Qwen Code, Aider, Amp, Zed, … | no (committed for the team) |
| Tool rule files (`.windsurf/rules/aitk.md`, `.clinerules/aitk.md`, `.roo/rules/aitk.md`, `.kiro/steering/aitk.md`, `.cursor/rules/aitk.mdc`, `.github/copilot-instructions.md`, `.junie/guidelines.md`) | that tool, in every session | no |

`aitk init` writes them. After changing `[assistant]` in `aitk.toml`, run `aitk doctor --fix` and commit: it rewrites AGENTS.md and the rule files of tools already set up, and installs no new tool files (`aitk adapters sync` does the same but also installs files for every detected tool). Until then `aitk brief` says the AGENTS.md block is stale, and `aitk doctor` reports every stale file. aitk never creates AGENTS.md for the style block alone. With `character = "off"` and `talk = "normal"` the style block is removed. How closely an agent follows the rules still depends on the model.

## When a persona runs

| Signal | Persona | Standards |
|---|---|---|
| No active task | `aitk-team` (finds the phase, routes the request) | sdlc |
| Task tagged `bug` | `aitk-fix` (failing test first) | testing |
| Task tagged `security`, or a strict task | `aitk-security` | security, review |
| Migrations, `.sql`, `schema.prisma` changed | `aitk-dba` | database |
| `.tsx`, `.jsx`, `.vue`, `.svelte`, `.css`, `.html`, Blade changed | `aitk-ux` | ux |
| Dockerfile, compose, CI workflows, Terraform, Helm, k8s changed | `aitk-devops` | operations |
| OpenAPI/Swagger or `routes/` changed | `aitk-architect` | api |
| Code changed with no test change (standard or strict profile) | `aitk-qa` | testing |
| Task tagged `spike`, `idea`, `creative`, or `design` | `aitk-creative` | |
| `aitk slop` finds hits in the changed files | `aitk-deslop` (shows the first hit) | anti-slop |

The brief shows each one as a command, for example `aitk prompt aitk-dba fix`. The agent prints the prompt and follows it, in a subagent if its tool can start one. The signals are simple file and tag rules, so you can predict them; turn the list off with `auto_persona = false`.

Not automatic, on purpose: the independent review of strict work (`/aitk-review`) must run in a different tool than the one that built the change, and only a person accepts UAT.

Limits: character and talk are instructions to the model, not gates; how closely an agent follows them depends on the model. Each picked persona adds a step (time and tokens) to the task that triggered it.
