---
id: T-hnvd
title: '2nd brain: sync verified knowledge, decisions and rules to a Markdown vault, recall into the brief'
status: in_review
profile: standard
tags:
  - feature
created: "2026-12-24T12:41:09Z"
updated: "2026-12-24T14:46:52Z"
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
    - "n": 2
      by: claude-code
      at: "2026-12-24T13:09:36Z"
      findings: 4
      tree: b03534289669b6be92f6780930977f9abc4dcb11dadb87631aa9e8e6b9b527da
    - "n": 3
      by: claude-code
      at: "2026-12-24T13:18:10Z"
      findings: 2
      tree: 6fb702c2bb4b9eeb38c2decb4441912fea5a762fb6598d100e7220bf720aedd9
    - "n": 4
      by: claude-code
      at: "2026-12-24T13:26:12Z"
      findings: 4
      tree: 652a11aea5b5dbc5dfaf4a61b8ef4baa6518cfda2ec2dfd3a3985fcd68693ba9
    - "n": 5
      by: claude-code
      at: "2026-12-24T13:35:23Z"
      findings: 4
      tree: f3c919a1505af977d42bb112a01b16e37341ca4e0289e0d55ca9b8263020a4b4
    - "n": 6
      by: claude-code
      at: "2026-12-24T14:03:01Z"
      findings: 3
      tree: 6d675b9f9a89758294374b26314c433083c8fb47af8617e1a5eb7c45ec771216
    - "n": 7
      by: claude-code
      at: "2026-12-24T14:15:45Z"
      findings: 3
      tree: c3711ffcc6e7993eefb13d8ce8208c45aa036d8be36c3ed0ffbd4129042f6a40
    - "n": 8
      by: claude-code
      at: "2026-12-24T14:31:34Z"
      findings: 3
      tree: f93766d4561bfcd1c6d3a1462476942bfb8b0d3c7e93a87f8b2b358178384622
    - "n": 9
      by: claude-code
      at: "2026-12-24T14:44:45Z"
      findings: 3
      tree: bc11f4ff0750f0822e3578390ae28b92a6a3aed91e6a213425fa9094cea6c9ed
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 72747
    summary: |-
      …lkit/v2/internal/fsx	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/gates	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/gitx	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/handoff	0.409s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/heal	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/jsonedit	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/knowledge	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/mcpserver	0.944s
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/migrate	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/ops	2.669s
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugin	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/plugin/gen	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugins	1.696s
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
    at: "2026-12-24T14:46:52Z"
    tree: 0880c51abdfdf6298e338090ec221f0c1a741bce1b382bf2f695c2a2901be4bb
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
