# Knowledge inbox

<!-- New entries land here; `aitk knowledge compact` files them by topic. -->

- Anything that identifies a repository from outside must not guess: remotes change, shallow clones fake roots, starters share history, worktrees see other branches. Use an explicit id with a stable default (main-line root), never take over notes by inference, and let only the default branch delete or archive. <!-- aitk:k date=2026-12-24 task=T-hnvd tags=feature -->
- Compare user-typed folders with os.SameFile, never as strings: ~, links, trailing slashes and letter case spell one folder many ways. <!-- aitk:k date=2026-12-25 task=T-8h0f tags=feature -->
- Raw command output must pass its own broad credential filter before it is written to a committed file: split on lone CR first, and match assignments and headers anywhere in a line, because the shared secret scan only knows anchored and vendor formats. <!-- aitk:k date=2026-12-25 task=T-5jzb tags=feature -->
