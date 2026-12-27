# TODO

One Go CLI, `ekko`, with three commands; one installer action at the repo root
(`uses: jaka-k/ekko-actions@v0`), workflows call commands in `run:` steps.
Full rollout: [ekko phase 4](../../../../k8s/ekko/TODO.md#4-promotion).
Decisions: [docs/adr](../adr/README.md). Background: [gitops](gitops.md),
[autodev](autodev.md) + [algorithm](autodev-plan.md).

| Command | Runs in | Job |
|---|---|---|
| `ekko set-image` | marag, push to `dev` | set `images[].newTag` in an ekko overlay, commit + push to ekko `master` |
| `ekko promote` | marag, release published | image exists in GHCR → retag `<sha7>` as `vX.Y.Z` → PR on `apps/prod` |
| `ekko autodev` | ekko | rebuild `dev` = `master` + open PRs labelled `dev` |

Not ours: tags come from `docker/metadata-action` (`type=sha,prefix=,suffix=-dev`),
builds from `docker/build-push-action`.

## Contract with ekko (decided)

| Event | Image tag | ekko change |
|---|---|---|
| marag push to `dev` | `<sha7>-dev` | `set-image` on `apps/dev` → ekko `master` |
| marag push to `master` | `<sha7>` | none, build only |
| marag GitHub Release published (`vX.Y.Z`) | `<sha7>` retagged → `vX.Y.Z`, no rebuild | `promote` opens PR on `apps/prod`; merging it is the promotion |
| ekko push to `master`, PR labelled/updated | — | `autodev` rebuilds `dev` |

- Write image tags to ekko `master`, never `dev`: autodev rebuilds `dev` from scratch.
- **No labelled PRs still means `dev` = `master`.** Never exit early without resetting.
- Patch the overlay's `images:` entry, not the Deployment. ekko keeps tags out of `base/`.
- One GitHub App (`ekko-github`) for every push, PR and release, passed as `GH_TOKEN`.
  `GITHUB_TOKEN` pushes and releases don't trigger other workflows (autodev, `on: release`).
- ekko's base branch is `master`. autodev's caller workflow needs a `concurrency`
  group; `--force-with-lease` stays as the safety net.

## CLI and release ([ADR 0001](../adr/0001-go-cli-with-installer-action.md), [0005](../adr/0005-three-commands-one-installer.md))

- [x] Cobra in `cmd/`: `set-image`, `promote`, `autodev` (flags, stubs), `version` (`-ldflags -X main.version/commit/date`), EKKO banner on root help + `version`, `::error::` annotation in Actions
- [ ] `internal/action.go` still reads `ghToken`/`ghcrToken`/`image` inputs: switch to `GH_TOKEN` env + flags when the commands get real code. Write results to `$GITHUB_OUTPUT` when set.
- [x] Remove `generate-images`, `verify-architecture`, `generate-preview` stub; registry helpers stay in `internal/` for `promote`
- [ ] `.goreleaser.yaml` at the root (`main: ./cmd`, `binary: ekko`): linux/darwin × amd64/arm64, archives, `checksums.txt`. Try `goreleaser release --snapshot --clean` first.
- [ ] Release workflow: tag `v*` → GoReleaser publishes the GitHub Release. Move `v0` only after it's published.
- [ ] Root `action.yml` → composite installer: install the pinned CLI version (bump it in the release commit before tagging, like `cosign-installer`), verify against `checksums.txt`, cache, add to `PATH`. No inputs besides an optional `version`.
- [x] Delete the Node shim release. Until the installer exists, `action.yml` on `master` is broken; marag's `@v0` still points at the old packaged commit.
- [ ] CI on PRs: `go vet`, golangci-lint, `go test`
- [ ] Later: cosign keyless-sign `checksums.txt` and verify it in the action (same-release checksum proves integrity, not origin).

## Next milestone: one frontend dev deployment (`set-image`)

- [ ] Local patch (`sigs.k8s.io/kustomize/kyaml`): change only `newTag` on the matching `images[].name` in `apps/dev/kustomization.yaml`. Fixture: the current frontend overlay. Comments and unrelated fields survive, unchanged tag is a no-op, unknown image is an error.
- [ ] Write-back: `--env`, `--image`, optional `--overlay` (default `apps/<env>/kustomization.yaml`). Clone ekko, commit and push to `master` with `GH_TOKEN`; skip a no-op. Token stays out of the remote URL and logs.
- [ ] marag frontend `dev` workflow: `metadata-action` → `build-push-action` → installer → `ekko set-image`. Verify the `<sha7>-dev` tag lands in ekko, Flux reconciles it, the frontend rolls out that tag. Dev Flux follows `master` in Git; confirm the live cluster matches.

## `promote`

- [ ] Source image for the release commit must exist in GHCR, else fail (proves a build was pushed, not that tests passed)
- [ ] Retag server-side (`crane.Copy` from the existing `retag-image` code), output the digest
- [ ] Open a PR on ekko changing `apps/prod/kustomization.yaml` (reuse `set-image`'s patch); no-op if already at that tag
- [ ] Optional: check the image's platforms include `linux/amd64` (both ekko nodes)
- [ ] marag release workflow; E2E for frontend + backend: publishing a release opens the prod PR

## `autodev` ([algorithm](autodev-plan.md))

Prove the frontend write-back with dev tracking `master` first.

- [ ] Merge labelled PRs oldest-first, skip conflicts, squash, graft parents, `--force-with-lease` push
- [ ] Edge cases: no labelled PRs (reset to `master`), `dev` missing (create), no diff (skip push), lease rejected (warn, exit 0)
- [ ] Tests against real throwaway repos in `t.TempDir()` (local bare remote), not mocked git
- [ ] ekko workflow: installer → `ekko autodev`, with a `concurrency` group
- [ ] PR comments and status labels (after the push works)
- [ ] E2E in ekko: two labelled PRs, one unlabelled, one that conflicts
- [ ] Switch dev Flux to `dev`: change `ref.branch` in `clusters/dev/flux-system/gotk-sync.yaml` **on `master`**

## Follow-up

- [x] One repo for all actions (`ekko-actions`, [ADR 0002](../adr/0002-one-repo-for-all-actions.md))
- [ ] Tests: move `NewTestRegistry` out of `internal/registry.go` into a `_test.go` file
- [ ] First `v0.x` release with GoReleaser; switch marag to `jaka-k/ekko-actions@v0`

## Later

- [ ] Preview environments per PR: `ekko preview` writing/deleting a per-PR overlay, or Flux Operator `ResourceSet` + `GitHubPullRequest` input provider (no CI writes). Decide first (ADR backlog).
- Blue-green / canary is **not** a CLI command: Flagger `Canary` in the ekko repo; `set-image`/`promote` stay unchanged.
