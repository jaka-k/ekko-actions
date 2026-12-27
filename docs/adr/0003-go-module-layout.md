# 0003: Go module at the repo root, flat `cmd/` and `internal/`

- **Status:** Draft (Claude's notes, to be written up)
- **Date:** 2026-12-27

## Context
- The Go code sat inside `gitops/` because the Node shim needed `action.yml`, launcher and
  binaries side by side. With ADR 0001 the action folder only holds the installer.
- One binary today (`ekko-gitops`); autodev may become Go later.

## Options
### A: Root module, flat `cmd/main.go` + `internal/` (chosen)
- + Short paths, one obvious place for the code.
- + `internal/` lets the compiler forbid imports from outside this module.
- − `go build ./cmd` names the binary `cmd` (GoReleaser sets `binary: ekko-gitops`).
- − A second binary later means moving to `cmd/<name>/`.
### B: Root module, `cmd/<binary>/` + `internal/<pkg>/` (go.dev "Organizing a Go module")
- + Scales to several binaries; what `kubectl`, `helm`, `flux` do.
- − Extra nesting for a single-binary repo.
### C: Module inside `gitops/`
- + Go and TypeScript fully separated.
- − Code lives in the action's public path folder; no reason left after ADR 0001.
### D: `src/` or `lib/`
- − Not Go idiom (`src/` is a GOPATH-era/Java habit).

## Decision
Module `github.com/jaka-k/ekko-actions` at the root; `cmd/` and `internal/`, no nesting.

## Consequences
- Package `lib` renamed to `internal`; imports `github.com/jaka-k/ekko-actions/internal`.
- Nest (`cmd/ekko-gitops/`, `cmd/ekko-autodev/`) when a second binary appears.

## Write it yourself
- What exactly does the Go toolchain enforce for `internal/`?
- When does flat stop being enough?
- Why do Go projects avoid `src/`?

## Sources
- [go.dev: Organizing a Go module](https://go.dev/doc/modules/layout)
- [Go spec/cmd docs on internal packages](https://pkg.go.dev/cmd/go#hdr-Internal_Directories)
