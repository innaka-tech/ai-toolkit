# Knowledge inbox

<!-- New entries land here; `aitk knowledge compact` files them by topic. -->

- Anything that identifies a repository from outside must not guess: remotes change, shallow clones fake roots, starters share history, worktrees see other branches. Use an explicit id with a stable default (main-line root), never take over notes by inference, and let only the default branch delete or archive. <!-- aitk:k date=2026-12-24 task=T-hnvd tags=feature -->
- Compare user-typed folders with os.SameFile, never as strings: ~, links, trailing slashes and letter case spell one folder many ways. <!-- aitk:k date=2026-12-25 task=T-8h0f tags=feature -->
- Raw command output must pass its own broad credential filter before it is written to a committed file: split on lone CR first, and match assignments and headers anywhere in a line, because the shared secret scan only knows anchored and vendor formats. <!-- aitk:k date=2026-12-25 task=T-5jzb tags=feature -->
- Scan text for secrets on its original lines before joining, prefixing or clipping it: line-anchored rules go blind after any transformation. Give a derived file one path computed from its id, so updates never need to move or delete files. <!-- aitk:k date=2026-12-25 task=T-dpf1 tags=feature -->
- A style rule needs a number and an example: 'short sentences' alone still gave long replies (1638 words with the old rule, 488 with the new one; T-xxdx notes). Rules set once fade, so repeat them per prompt. A Claude Code UserPromptSubmit hook must end with exit 0: exit 2 blocks the prompt, and an older aitk exits 2 on unknown commands. <!-- aitk:k date=2026-12-30 task=T-xxdx tags=bug -->
- Scan a file path for secrets part by part, without its extension and both with and without a leading number: 'KEY=value.md' looks like code (a.b), and a folder or number in front hides rules anchored to the line start. <!-- aitk:k date=2026-12-30 task=T-1p9h tags=bug -->
