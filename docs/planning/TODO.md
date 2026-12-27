# TODO

One Go CLI, one command per job; each action in the repo installs it and runs
a command. Full rollout: [ekko phase 4](../../../../k8s/ekko/TODO.md#4-promotion).
Decisions: [docs/adr](../adr/README.md). Command details: [gitops](gitops.md),
[autodev](autodev.md) + [algorithm](autodev-plan.md).

Baseline: `go test ./...` passes, but no package has test files.
Releasing this CLI is separate from promoting a consumer's image.

## Contract with ekko (decided)

| Consumer event | Image tag | ekko change |
|---|---|---|
| marag push to `dev` | `<sha7>-dev` | commit `images[].newTag` in `apps/dev/kustomization.yaml` to ekko `master` |
| marag push to `master` | `<sha7>` | none, build only |
| marag GitHub Release published (`vX.Y.Z`) | retag the release commit's image → `vX.Y.Z`, no rebuild | branch + PR changing `apps/prod/kustomization.yaml` |
| ekko push to `master`, PR labelled/updated | — | autodev rebuilds `dev` = `master` + open PRs labelled `dev` |

- Write image tags to ekko `master`, never `dev`: autodev rebuilds `dev` from scratch.
- **No labelled PRs still means `dev` = `master`.** Never exit early without resetting.
- Patch the overlay's `images:` entry, not the Deployment. ekko keeps tags out of `base/`.
- One GitHub App (`ekko-github`) for every push, PR and release. `GITHUB_TOKEN`
  pushes and releases don't trigger other workflows (autodev, `on: release`).
- ekko's base branch is `master`. autodev's caller workflow needs a `concurrency`
  group; `--force-with-lease` stays as the safety net.

## CLI and release ([ADR 0001](../adr/0001-go-cli-with-installer-action.md))

- [ ] Cobra in `cmd/`: one subcommand per command (`generate-images`, `update-manifest`, `retag-image`, `verify-architecture`, `autodev`). Flags fall back to `INPUT_*` env so local and CI share one config. `version` from `-ldflags -X`. Binary name: `ekko-gitops` or just `ekko`?
- [ ] `.goreleaser.yaml` at the root (`main: ./cmd`): linux/darwin × amd64/arm64, archives, `checksums.txt`. Try `goreleaser release --snapshot --clean` first.
- [ ] Release workflow: tag `v*` → GoReleaser publishes the GitHub Release. Move `v0` only after it's published.
- [ ] `gitops/action.yml` → composite: install the CLI version pinned in `action.yml` (bump it in the release commit before tagging, like `cosign-installer`), verify against `checksums.txt`, cache it, run the command.
- [x] Delete the Node shim release. Until the composite action exists, `action.yml` on `master` is broken; marag's `@v0` still points at the old packaged commit.
- [ ] CI on PRs: `go vet`, golangci-lint, `go test`
- [ ] Later: cosign keyless-sign `checksums.txt` and verify it in the action (same-release checksum proves integrity, not origin).

## Next milestone: one frontend dev deployment

- [ ] `update-manifest`, local patch (`sigs.k8s.io/kustomize/kyaml`): change only `newTag` on the matching `images[].name` in `apps/dev/kustomization.yaml`. Fixture: the current frontend overlay. Comments and unrelated fields survive, unchanged tag is a no-op, unknown image is an error.
- [ ] `update-manifest` in the action: `environment`, `image`, optional overlay path (default `apps/<env>/kustomization.yaml`). Clone ekko, commit and push to `master` with the App token; skip a no-op. Token stays out of the remote URL and logs.
- [ ] Wire up marag frontend's `dev` push. Verify the `<sha7>-dev` image is the tag in the ekko commit, Flux reconciles it, the frontend rolls out that tag. Dev Flux follows `master` in Git; confirm the live cluster matches.

## autodev ([algorithm](autodev-plan.md))

Prove the frontend write-back with dev tracking `master` first.

- [ ] `autodev` command: merge labelled PRs oldest-first, skip conflicts, squash, graft parents, `--force-with-lease` push
- [ ] Edge cases: no labelled PRs (reset to `master`), `dev` missing (create), no diff (skip push), lease rejected (warn, exit 0)
- [ ] Tests against real throwaway repos in `t.TempDir()` (local bare remote), not mocked git
- [ ] `autodev/action.yml`: composite, same installer as gitops
- [ ] PR comments and status labels (after the push works)
- [ ] E2E in ekko: two labelled PRs, one unlabelled, one that conflicts
- [ ] Switch dev Flux to `dev`: change `ref.branch` in `clusters/dev/flux-system/gotk-sync.yaml` **on `master`**

## Follow-up

- [x] One repo for all actions (`ekko-actions`, [ADR 0002](../adr/0002-one-repo-for-all-actions.md))
- [ ] Tests: table tests for `generate-images`; move `NewTestRegistry` out of `internal/registry.go` into a `_test.go` file
- [ ] `update-manifest` prod route: push a branch and open a PR against `master`
- [ ] `retag-image`: finish the server-side `crane.Copy`, output the digest
- [ ] Release path: fail if the release commit's source image isn't in GHCR (proves a build was pushed, not that tests passed)
- [ ] `verify-architecture`: expected-platforms input, fail on mismatch; default `linux/amd64` (both ekko nodes)
- [ ] `action.yml` inputs and outputs match the commands
- [ ] First `v0.x` release with GoReleaser; switch marag to `jaka-k/ekko-actions/gitops@v0`
- [ ] marag E2E for frontend + backend; publishing a release opens the prod PR

## Later

- [ ] `generate-preview`: preview environments per PR
