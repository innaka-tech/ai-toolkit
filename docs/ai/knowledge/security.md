# Knowledge: security

- aitk run's guard must fail closed and re-derive from a per-task snapshot; every new probe class came from trusting something the agent can write (files, links, git config/attributes, index, sequencer state, unprotected task fields). Treat aitk run as raising cost, not as a sandbox. <!-- aitk:k date=2026-11-28 task=T-3918 tags=security -->
