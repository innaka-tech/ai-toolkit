# Knowledge inbox

<!-- New entries land here; `aitk knowledge compact` files them by topic. -->

- aitk run must re-derive outcomes from a pre-attempt snapshot plus its own check/audit, because agents can write aitk's own files <!-- aitk:k date=2026-10-09 task=T-9ycc tags=autopilot -->
- Built-in standards live in standards/*.md (embedded) and are overridden per project by docs/ai/standards/<topic>.md, mirroring how commands/ and docs/ai/commands/ work <!-- aitk:k date=2026-11-26 task=T-7m0j -->
- cobra StringVar silently keeps only the last value of a repeated flag; list-like flags must be StringArray <!-- aitk:k date=2026-11-26 task=T-cy5a tags=bug -->
- A task's changes are measured from the newest merge base of local and origin default branch; gates.DefaultBase (CI) prefers origin/ on purpose <!-- aitk:k date=2026-11-27 task=T-5w2x tags=bug -->
- Everything that must apply automatically to every agent goes into aitk brief: every tool starts there (AGENTS.md, SessionStart hook, MCP instructions) <!-- aitk:k date=2026-11-27 task=T-gt80 -->
- aitk run's guard must fail closed and re-derive from a per-task snapshot; every new probe class came from trusting something the agent can write (files, links, git config/attributes, index, sequencer state, unprotected task fields). Treat aitk run as raising cost, not as a sandbox. <!-- aitk:k date=2026-11-28 task=T-3918 tags=security -->
- one_task is a workflow aid, not the quality gate: trust the close and let acceptance/close re-apply the DoD; every rule that tried to re-judge the worktree from the current tree found new edge cases. Handoff order within one second must come from the write number in the file name, applied as a second pass after a total order (a mixed comparator is not transitive). <!-- aitk:k date=2026-11-28 task=T-tzq8 -->
- Slop rules stay narrow and advisory: a repo-wide scan of aitk itself must stay at zero hits, or the rule is too broad <!-- aitk:k date=2026-11-27 task=T-yy6r -->
- Git tracks files behind an in-repo directory symlink under the link target and refuses pathspecs through the link: map aitk paths with Project.GitRel/GitPath before passing them to git, and git's paths back with AitkRel before comparing with aitk's names. <!-- aitk:k date=2026-11-28 task=T-bq2a -->
- Everything aitk generates for AI tools must be Managed, or installing it makes the next task look standard and the check stale. <!-- aitk:k date=2026-11-28 task=T-cc2p -->
- Turn new safety behaviour on by default through the absent key, not by writing the key: older aitk rejects unknown keys (E_SCHEMA), but ignores a key that is not there. <!-- aitk:k date=2026-11-28 task=T-3bp7 -->
- Review independen satu alat tidak bisa diverifikasi aitk; jadi harus opt-in pemilik proyek dan selalu tercatat terang (independent: true), tidak pernah menyamar sebagai alat lain. <!-- aitk:k date=2026-12-07 task=T-xq1v -->
- ops never regenerates the compat indexes (only the CLI does after each command), so any ops code that changes task state and then commits must call compat.Write itself before staging, and again after stashing work it indexes. <!-- aitk:k date=2026-12-17 task=T-30sk -->
- Rules that must reach every model go into the files each tool loads on its own, not only aitk brief: weaker models skip the brief. Committed files take aitk.toml only; per-person AITK_* overrides apply only in brief and MCP. <!-- aitk:k date=2026-12-17 task=T-7zy8 tags=feature -->
- Claude Code plugin mode is signalled by env AITK_PLUGIN=1 (not a flag) so older binaries ignore it; plugin enablement resolves local > project > user settings, first that sets it wins; adapters.Notes() must be surfaced by callers. <!-- aitk:k date=2026-12-18 task=T-w29p tags=feature -->
- Tests comparing committed files on Windows must normalise CRLF: go.yml runs windows-latest with autocrlf, ci.yml does not run Windows. <!-- aitk:k date=2026-12-19 task=T-kmmv -->
- git status, add -A and stash -u all honour $GIT_COMMON_DIR/info/exclude, so it belongs in aitk run's guarded git configuration like info/attributes <!-- aitk:k date=2026-12-19 task=T-13kg -->
- Workflow shell steps can be unit-tested by parsing the YAML and running the step's run: script with bash against fixtures <!-- aitk:k date=2026-12-19 task=T-khk3 tags=bug -->
- A layout read from anything an agent can write (refs, HEAD, handoffs, commit dates) can be forged; map aitk's directories only where the protected task start, the merge base and the guarded working tree all agree, and fail closed otherwise. <!-- aitk:k date=2026-12-19 task=T-b5nd -->
- internal/cli takes 6-7 minutes under -race on Windows runners; keep the go test timeout well above that. <!-- aitk:k date=2026-12-20 task=T-8vt3 -->
