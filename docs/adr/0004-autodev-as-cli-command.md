# 0004: autodev as a command of the Go CLI, not a TypeScript action

- **Status:** Draft (Claude's notes, to be written up)
- **Date:** 2026-12-27

## Context
- autodev was designed as a TypeScript action (pnpm, ncc, vitest), modeled on a
  TypeScript reference action. No code written yet.
- ADR 0001 made the gitops code a Go CLI with installer actions; the release,
  install and auth (one GitHub App) machinery exists once.
- Go is the focus language.

## Options
### A: `autodev` command in the same Go CLI (chosen)
- + One language, one release, one installer pattern, one TODO.
- + Shares auth, console and GitHub helpers in `internal/`.
- + Testable against real git repos in `t.TempDir()`.
- − No `@actions/*` toolkit; use `go-githubactions` + `go-github`.
- − Releases of gitops and autodev are coupled (already true via ADR 0002).
### B: Separate TypeScript action (original plan)
- + Matches the reference implementation; rich `@actions/*` libraries.
- − Second language, toolchain, build (`dist/` committed) and release path.
### C: Separate Go binary (`cmd/ekko-autodev`)
- + Independent binary.
- − Two GoReleaser builds for no gain; same repo, same version anyway.

## Decision
autodev is a subcommand of the one Go CLI; `autodev/action.yml` installs the CLI and runs it.

## Consequences
- One `docs/planning/TODO.md` for all commands.
- `docs/planning/autodev-plan.md` algorithm stays; its TypeScript tooling sections don't apply.
- Open: CLI name (`ekko-gitops` no longer fits everything), and shelling out to
  `git` vs go-git for merges and `--force-with-lease`.

## Write it yourself
- What do you lose by leaving the `@actions/*` JavaScript toolkit?
- Why is one binary with subcommands better here than two binaries?
- How do kubectl/flux/helm structure many jobs in one CLI?

## Sources
- [Cobra](https://github.com/spf13/cobra), [go-githubactions](https://github.com/sethvargo/go-githubactions), [go-github](https://github.com/google/go-github)
- [autodev alternatives research](../research/autodev-action-alternatives.md)
