# 0001: Go CLI released with GoReleaser, actions as thin installers

- **Status:** Draft (Claude's notes, to be written up)
- **Date:** 2026-12-27

## Context
- GitHub Actions can't run a native binary: `runs.using` is only `node*`, `docker` or `composite`.
- Old setup (Blend pattern): Go binaries committed into release-tag commits, a Node shim
  (`invoke-binary.js`) picks one per OS/arch and execs it.
- What hurt:
  - Release force-moves `vX.Y.Z` onto a packaging commit → a tag can exist before its
    binaries; one version can point at two commits.
  - `build.sh` rewrites the shim's `VERSION`; local binaries drift out of sync.
  - The Go code only runs inside Actions.
  - `spawnSync` blocks Node, so cancel signals never reach Go's `signal.NotifyContext`.
- Go chosen as focus language and the Kubernetes ecosystem language.

## Options
### A: Cobra CLI + GoReleaser + composite installer action (chosen)
- + What Go/k8s tools do (see Sources): the product is a CLI, the action just installs it.
- + Runs locally, in any CI, in a container; testable without pushing.
- + Tags created once, never moved; artifacts exist before an action references them.
- + Checksums, signing, SBOMs come from GoReleaser config.
- − Every run downloads the binary (cacheable).
- − Action version and CLI version must stay in step.
### B: Node shim + committed binaries (old)
- + Fast, no download, cross-platform.
- − Fragile release; niche pattern; JS glue to maintain.
### C: Docker action, prebuilt GHCR image
- + No install step; signals handled by Docker.
- − Linux runners only; image is a second artifact to pin per action tag.
### D: `go run` in a composite action
- + No release artifacts at all.
- − Every caller compiles on every run (~20–40 s).

## Decision
Cobra CLI `ekko-gitops`, released with GoReleaser; `gitops/action.yml` is a composite
action that installs the pinned version and runs it.

## Consequences
- One repo-wide tag `vX.Y.Z` = action version = CLI version. `v0` moves only after publish.
- Action verifies the download against `checksums.txt` (integrity); cosign later (origin).
- CLI takes flags locally and `INPUT_*` env in Actions; both map onto one config.
- `invoke-binary.js`, `bin/`, `scripts/build.sh`, old `release.yml` removed (2026-12-27).
- GoReleaser OSS has no monorepo tag prefixes; fine with one tag for the repo.

## Write it yourself
- Why can't an action just run a binary? What does each `runs.using` give you?
- What exactly breaks for a caller when a tag is force-moved?
- Why does the big-tool pattern put the logic in a CLI and not in the action?
- What does a checksum from the same release prove, and what doesn't it?
- How does the action know which CLI version to install, and when do you bump it?

## Sources
- Checked `action.yml` of: `fluxcd/flux2/action`, `sigstore/cosign-installer`,
  `kyverno/action-install-cli` (composite); `golangci/golangci-lint-action`,
  `goreleaser/goreleaser-action`, `azure/setup-helm`, `hashicorp/setup-terraform` (node).
  All download a released CLI; none commit binaries or use Docker.
- [GoReleaser](https://goreleaser.com), [Cobra](https://github.com/spf13/cobra)
- [Blend: How we write GitHub Actions in Go](https://full-stack.blend.com/how-we-write-github-actions-in-go.html)
- [Go GitHub Actions research](../research/go-github-actions.md), [image promotion patterns](../research/image-promotion-patterns.md)
