---
id: T-hnvd
title: '2nd brain: sync verified knowledge, decisions and rules to a Markdown vault, recall into the brief'
status: in_review
profile: standard
tags:
  - feature
created: "2026-12-24T12:41:09Z"
updated: "2026-12-24T13:04:36Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: f898082fa6434151b5556083dcaf3fa608c57e1a
review:
  passes:
    - "n": 1
      by: claude-code
      at: "2026-12-24T12:57:26Z"
      findings: 5
      tree: f0d405f30b9eb87f518d24daa469a1c27fe1d6f74072ed7119ff17b859d3d225
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 63005
    summary: |-
      …it/v2/internal/fsx	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/gates	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/gitx	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/handoff	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/heal	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/jsonedit	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/knowledge	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/mcpserver	0.918s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/migrate	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/ops	2.514s
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugin	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/plugin/gen	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugins	1.633s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/proc	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/profile	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/project	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/release	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/schema	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/secrets	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/session	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/slash	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/slop	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/standards	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/style	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/task	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/textx	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/schemas	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/skills	[no test files]
      ?   	github.com/innaka-tech/ai-toolkit/v2/standards	[no test files]
    at: "2026-12-24T13:04:36Z"
    tree: 0e74326ca085567bcf1f999efa9ea4c56e490aef05c957f0bfaae1536919563a
---

## Objective
Let aitk keep a person's 2nd brain (a Markdown vault such as Memora or Obsidian) filled with what the project verified, and bring relevant notes back into the brief, without network access and without letting the vault become a second source of truth.

## Acceptance criteria
- [ ] ADR records the one-way projection design (repo is the source of truth; vault is a copy; offline; opt-in per project and per person)
- [ ] aitk brain connect/status/sync/recall commands; sync writes lessons, decisions, rules, sessions, blockers and a project index as Markdown + frontmatter under <vault>/aitk/Projects/<project>/
- [ ] sync is idempotent, never overwrites a note a person edited, archives notes whose source is gone, withholds notes with secret-like text, refuses a vault inside the repository
- [ ] close syncs automatically when connected; a sync failure never fails close
- [ ] brief recalls relevant notes from other projects and opted-in vault folders, bounded, labelled as data, filtered by visibility
- [ ] docs, schema, CHANGELOG and CLI reference updated

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes
