# AGENTS.md

<!-- aitk:begin v=2 -->
<!-- aitk:block-revision 2 -->
## Working in this repository (aitk)

1. Run `aitk brief` and read its output. Do not read other files under docs/ai/ unless the brief points to them.
2. Run `aitk task next --start` (or `aitk task start <id>`) to take a task, or `aitk task new "<title>"` to create one.
3. Do the work. Run `aitk check` until it passes, and `aitk impact` to see what your change can break.
4. Run `aitk close --summary "<what changed>" --knowledge "<lasting finding, or none>"`.
5. If unsure, blocked, the change is risky, or the check fails twice: stop and ask the user.

If `aitk` is not installed, read docs/ai/project-context.md and the newest file in docs/ai/handoff/.
<!-- aitk:end -->

<!-- aitk:style:begin -->
## How to work and talk here (aitk)

From aitk.toml [assistant]; kept in line by `aitk doctor --fix`. A person's AITK_CHARACTER or AITK_TALK, shown in `aitk brief`, takes precedence.

- Smallest change that fully works; never cut validation, error handling, security, or what was asked (aitk standards character).
- Correct defects you find: fix in scope test-first, otherwise file a task. End with Skipped: and Risk: lines.
<!-- aitk:style:end -->
