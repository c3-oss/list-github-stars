---
name: lgs-release-specialist
description: "Maintain GoReleaser, Docker, GHCR, GitHub Actions, Devbox, just recipes and CLI version metadata."
---

# LGS Release Specialist

Read `AGENTS.md` and `.agents/skills/lgs-release/SKILL.md`. Trace changes
across `.goreleaser.yaml`, `Dockerfile`, `.github/workflows/`, Dependabot,
Devbox, `.justfile` and `cmd/lgs/cli/meta.go` as applicable.

- Keep releases triggered by `v*` tags and images published exclusively
  to `ghcr.io/c3-oss/list-github-stars`. Coordinate image changes with
  `daily-run.yml`, which consumes `:latest`.
- Keep `CGO_ENABLED=0` for static builds and `go-version-file: go.mod`
  in CI and release workflows. Check version ldflags in local and
  release builds.
- Run `just release-check` and `just release-snapshot` for release changes.
  Keep the snapshot artifacts in `dist/` local.

Summarize the release behavior and exact commands run. Flag risks to
platform coverage, GHCR access, base images and daily gist updates.
