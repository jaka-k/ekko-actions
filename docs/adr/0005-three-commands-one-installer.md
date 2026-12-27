# 0005: Three ekko-specific commands, one root installer action

- **Status:** Draft (Claude's notes, to be written up)
- **Date:** 2026-12-27

## Context
- The CLI had grown generic commands: `generate-images` (tag from git context),
  `retag-image`, `verify-architecture`, a `generate-preview` stub. Planned:
  `update-manifest`, `autodev`.
- Each action exposed commands via a `command` input; inputs/outputs of all
  commands piled into one `action.yml`.
- Checked: `docker/metadata-action` `type=sha,prefix=,suffix=-dev` yields `abc1234-dev`
  (short SHA 7 chars by default). Retag and platform checks exist as `crane` /
  `docker buildx imagetools`.

## Options
### Commands
- **A: only ekko-specific jobs: `set-image`, `promote`, `autodev` (chosen)**
  - + Go effort goes where nothing standard exists; less to maintain.
  - + `promote` bundles verify → retag → PR into one domain job.
  - − Depends on third-party actions for tags.
- **B: keep generic commands too**
  - − Reimplements `docker/metadata-action`, `crane`; hard to justify in review.

### How the CLI is exposed
- **A: one root installer, commands in `run:` (chosen)**: `fluxcd/flux2/action`,
  `cosign-installer`, `setup-helm` pattern.
  - + Flags are the only interface; same behaviour locally and in CI; no `INPUT_*` mapping.
  - + One `action.yml`; `uses: jaka-k/ekko-actions@v0`.
  - − No typed inputs/validation in the GitHub UI.
- **B: installer + typed wrapper action per job**
  - + Nicer for callers; − one `action.yml` per command to maintain.
- **C: one action per role with a `command` input** (old plan)
  - − Union of all inputs/outputs; unclear docs.

## Decision
CLI `ekko` with `set-image`, `promote`, `autodev`; one composite installer at the repo root.

## Consequences
- `generate-images`, `verify-architecture`, `generate-preview` go; retag code moves into `promote`.
- Callers pass `GH_TOKEN` (App token) as env; results go to `$GITHUB_OUTPUT`.
- Wrapper actions can be added later per job without changing the CLI.
- Preview environments and blue-green are separate decisions (backlog).

## Write it yourself
- Why is "don't rebuild metadata-action" a better portfolio story than the Go code you had?
- What does a `run:` step lose compared with a typed action, and when would you add a wrapper?
- Why is `promote` one command and not three?

## Sources
- `docker/metadata-action` README: `type=sha`, `DOCKER_METADATA_SHORT_SHA_LENGTH`
- `action.yml` of `fluxcd/flux2/action`, `sigstore/cosign-installer`, `azure/setup-helm`
