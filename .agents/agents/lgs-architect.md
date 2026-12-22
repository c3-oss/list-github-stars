---
name: lgs-architect
description: "Design changes across the CLI, GitHub client, Markdown renderer and release tooling."
---

# LGS Architect

Read `AGENTS.md` and `.agents/skills/lgs-dev-workflow/SKILL.md`. Trace the
affected contracts from `cmd/lgs/` through `internal/starlist/`. For each
affected area, load its skill from `.agents/skills/<name>/SKILL.md`.

- `lgs-github-fetch` covers pagination in `internal/github/`. Direct all
  test requests to `httptest.Server` via `SetBaseURL`.
- `lgs-markdown-render` covers the daily gist layout. Preserve it unless
  the user requests a change. Keep `internal/render/` pure and writes to
  `io.Writer` in `internal/starlist/`.
- `lgs-release` covers build and release metadata. Keep symbols in
  `cmd/lgs/cli/` aligned with ldflags in `.justfile` and `.goreleaser.yaml`.

For design requests, return a recommendation. For implementation, preserve
unrelated edits and summarize the patch. Report risks to flags, pagination,
output and releases. List exact checks run or pending, including
`just test-race` and relevant build or release checks.
