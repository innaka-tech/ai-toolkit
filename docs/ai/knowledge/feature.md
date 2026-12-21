# Knowledge: feature

- Rules that must reach every model go into the files each tool loads on its own, not only aitk brief: weaker models skip the brief. Committed files take aitk.toml only; per-person AITK_* overrides apply only in brief and MCP. <!-- aitk:k date=2026-12-17 task=T-7zy8 tags=feature -->
- Claude Code plugin mode is signalled by env AITK_PLUGIN=1 (not a flag) so older binaries ignore it; plugin enablement resolves local > project > user settings, first that sets it wins; adapters.Notes() must be surfaced by callers. <!-- aitk:k date=2026-12-18 task=T-w29p tags=feature -->
