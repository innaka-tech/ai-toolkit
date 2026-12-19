---
id: T-b5nd
title: Count a docs/ai symlink blob and a docs -> . layout as aitk's own files in the risk profile
status: done
profile: standard
created: "2026-12-19T14:01:10Z"
updated: "2026-12-19T15:54:51Z"
closed: "2026-12-19T15:54:51Z"
created_by: claude-code
workers:
  - claude-code
branch: claude/epic-franklin-wwvbv3
base: de03b4efdc711d048f1334a625db1110f5d19b01
paths:
  - CHANGELOG.md
  - docs/spec/workflow.md
  - internal/gates/run_e2e_test.go
  - internal/ops/history_link_test.go
  - internal/ops/ops.go
  - internal/ops/quality.go
  - internal/ops/run.go
  - internal/ops/taskless_layout_test.go
  - internal/profile/profile.go
  - internal/profile/profile_test.go
review:
  passes:
    - "n": 1
      by: claude-code
      at: "2026-12-19T14:36:24Z"
      findings: 3
      tree: 3bd4a6ba6b76af8cf1ea4d8e52b31ea65ce7d9b7886f19dcf95a69aca992f897
      independent: true
    - "n": 2
      by: claude-code
      at: "2026-12-19T14:42:09Z"
      findings: 4
      tree: 2f0c1f6377acf7e608cbc577f1d6439eecc61d3914beb17d3a515a55e77a202d
      independent: true
    - "n": 3
      by: claude-code
      at: "2026-12-19T14:48:06Z"
      findings: 5
      tree: 958bf3d36a7fe1c5440f250645842683700ae85316d97c137e56442ab12ad277
      independent: true
    - "n": 4
      by: claude-code
      at: "2026-12-19T14:54:19Z"
      findings: 4
      tree: fd7eab2d94d5d57b760cd8e0ae8669349af6a55080a608e5a71ba1d751af8e61
      independent: true
    - "n": 5
      by: claude-code
      at: "2026-12-19T14:58:59Z"
      findings: 3
      tree: 10f2ee2bc92c147601bd7bb4c6ebf8addf9eb4c7e59366077a16a0da268ddc50
      independent: true
    - "n": 6
      by: claude-code
      at: "2026-12-19T15:02:36Z"
      findings: 1
      tree: 6e096ac645834a88d1637b95f7065972c8764c015175f85a87073e520060039a
      independent: true
    - "n": 7
      by: claude-code
      at: "2026-12-19T15:07:20Z"
      findings: 2
      tree: bd6f204bfe89ab7982888fa3bbb6de865be78c82d3e53d728dd9c932d7347bfb
      independent: true
    - "n": 8
      by: claude-code
      at: "2026-12-19T15:14:56Z"
      findings: 2
      tree: 86e281d5768a76842df037fc1bc1ac7671c1ff6a66c5e5d6753a26147ab58bd3
      independent: true
    - "n": 9
      by: claude-code
      at: "2026-12-19T15:18:36Z"
      findings: 1
      tree: e2898daaace45a35d2ef6dca55787456128ad4379c99280c518755c9c949a110
      independent: true
    - "n": 10
      by: claude-code
      at: "2026-12-19T15:22:09Z"
      findings: 2
      tree: e49e2c6875ac67d63997a541ba136140fbf08e3cb6d7b242f678f2978c48152b
      independent: true
    - "n": 11
      by: claude-code
      at: "2026-12-19T15:26:47Z"
      findings: 1
      tree: 427dbc57dca8d8194b09d084dc8bfedc80985ab3fef97f71a13df3b259e03935
      independent: true
    - "n": 12
      by: claude-code
      at: "2026-12-19T15:33:50Z"
      findings: 1
      tree: 6ad745c21b52b24b54948b80483b08030348c9470bc2070dcb95035b99fec3c8
      independent: true
    - "n": 13
      by: claude-code
      at: "2026-12-19T15:42:50Z"
      findings: 2
      tree: 7bc9d56b94b6793f2aa8a3efd37010d2fa974b9147908e8cb5e67a883c2581ea
      independent: true
    - "n": 14
      by: claude-code
      at: "2026-12-19T15:48:19Z"
      findings: 1
      tree: 7c23fa968708450154ebcbfb8ff164dc82cb3c123f0da4153b51da73437d3baa
      independent: true
    - "n": 15
      by: claude-code
      at: "2026-12-19T15:54:45Z"
      findings: 0
      tree: 7c23fa968708450154ebcbfb8ff164dc82cb3c123f0da4153b51da73437d3baa
      independent: true
evidence:
  check:
    cmd: go vet ./... && go test -short ./...
    exit_code: 0
    duration_ms: 2281
    summary: |-
      …internal/fsx	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/gates	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/gitx	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/handoff	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/heal	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/jsonedit	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/knowledge	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/mcpserver	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/migrate	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/ops	(cached)
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugin	(cached)
      ?   	github.com/innaka-tech/ai-toolkit/v2/internal/plugin/gen	[no test files]
      ok  	github.com/innaka-tech/ai-toolkit/v2/internal/plugins	(cached)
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
    at: "2026-12-19T15:54:51Z"
    tree: 7c23fa968708450154ebcbfb8ff164dc82cb3c123f0da4153b51da73437d3baa
  commits:
    - 0d07449
    - 2a76df1
    - 37b2fc1
    - 3817cdd
    - 3978a07
    - 545a74b
    - 55c382d
    - 60a77fe
    - 65f8d68
    - 6c2c7ba
    - 701cc25
    - 895303e
    - a60b05f
    - b260639
    - ccbfc25
    - cdc9703
    - d98deda
    - de03b4e
    - e55a16e
  acceptance:
    total: 2
    done: 2
---

## Objective
Paths behind a symlink to aitk's directories count as aitk's own only when the link already exists, with the same target, where the change started; an established link and the files behind it are not code changes. A link the change creates or retargets cannot hide the code behind it from the risk profile, fingerprint, impact or release.

## Acceptance criteria
- [x] once a docs/ai or docs symlink is on the default branch, neither the link nor aitk's files behind it count as code changes; a link the change creates or retargets, and the files behind it, are counted (security review: docs/ai -> ../src hid src/)
- [x] with docs linked to the repository root, aitk's own files are not counted as code changes in profile and impact

## Risk
(Required for strict profile. Impact:, Security (STRIDE):, Rollback:, Validation:)

## Notes

## Evidence
<!-- Generated by aitk close. -->
- Check: `go vet ./... && go test -short ./...` → exit 0 at 2026-12-19T15:54:51Z (2281 ms)
- Acceptance criteria: 2/2 satisfied
- Commits: 0d07449, 2a76df1, 37b2fc1, 3817cdd, 3978a07, 545a74b, 55c382d, 60a77fe, 65f8d68, 6c2c7ba, 701cc25, 895303e, a60b05f, b260639, ccbfc25, cdc9703, d98deda, de03b4e, e55a16e
- Review pass 1 by claude-code (independent session of the same tool): 3 findings
- Review pass 2 by claude-code (independent session of the same tool): 4 findings
- Review pass 3 by claude-code (independent session of the same tool): 5 findings
- Review pass 4 by claude-code (independent session of the same tool): 4 findings
- Review pass 5 by claude-code (independent session of the same tool): 3 findings
- Review pass 6 by claude-code (independent session of the same tool): 1 findings
- Review pass 7 by claude-code (independent session of the same tool): 2 findings
- Review pass 8 by claude-code (independent session of the same tool): 2 findings
- Review pass 9 by claude-code (independent session of the same tool): 1 findings
- Review pass 10 by claude-code (independent session of the same tool): 2 findings
- Review pass 11 by claude-code (independent session of the same tool): 1 findings
- Review pass 12 by claude-code (independent session of the same tool): 1 findings
- Review pass 13 by claude-code (independent session of the same tool): 2 findings
- Review pass 14 by claude-code (independent session of the same tool): 1 findings
- Review pass 15 by claude-code (independent session of the same tool): 0 findings
