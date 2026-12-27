# Industry patterns for image promotion

This is the production-grade target, not a list of features implemented today.
The current scope and order are in [TODO.md](../planning/TODO.md).

## Why companies build a custom action

A platform team can give every service the same way to hand a tested image to
deployment: a small, versioned step takes an image and a target, updates the
approved GitOps path, and returns a commit or PR. Teams keep their own build
and test commands. The platform team owns the environment mapping, repository
permissions, validation, and audit trail in one place instead of maintaining
slightly different deployment scripts in every service.

Use the action for logic that benefits from a testable interface, such as
resolving a digest or patching an overlay. Use a [reusable GitHub workflow][reuse]
when teams also need the same jobs, permissions, and approval policy. A custom
action earns its maintenance cost when it connects company-specific release
rules and repo layout. If the requirement is only “follow the latest allowed
image,” registry-driven automation may already cover it.

## What good looks like

| Capability | Expected behavior |
|---|---|
| Build once, promote the tested artifact | Consume the full source commit and the digest from the successful build. Validate required platforms on that artifact. Keep commit tags and release versions for humans; use the digest as the deployment identity. If adding a release tag, verify it resolves to the same digest and refuse to overwrite a different one. |
| Gate on evidence for that digest | Require successful checks for the exact artifact being promoted. A registry lookup proves the image exists, not that tests passed. Where policy calls for it, verify staging health and build provenance or attestations before promoting. |
| Write a small, reviewable change | Patch the intended image in the intended environment overlay; reject missing or ambiguous matches and validate the rendered result. Automate lower-risk environments where appropriate. Open or update a PR with required checks and owner review for production; Flux applies the merged desired state. The action needs no cluster write credentials. |
| Make retries and races safe | Return a no-op if the digest is already desired. Use a stable key for the same promotion so reruns don't open duplicate PRs. Serialize or safely retry competing writes to the same target, re-read before updating, and reject stale promotions unless explicitly requested. Provide a dry-run diff for onboarding and debugging. |
| Make the rollout traceable and reversible | Link the source commit, build run, image digest, environment and GitOps PR/commit. Report “proposed,” “merged,” and “reconciled/healthy” separately. Roll back by restoring a known-good digest in Git; retain the image and make sure automation won't immediately reapply the rejected version. |
| Limit credentials | Use a short-lived [GitHub App installation token][app-token] scoped to the target repo and required permissions. Separate registry access from Git write-back, and give the bot no more authority than it needs to propose or apply the permitted change. |

## Public examples worth borrowing from

- **[Flux's GitHub Actions promotion guide][flux-promotion]** shows the closest
  end-to-end handoff: a staging success event triggers a GitHub workflow that
  opens a production PR for the tested chart version or OCI digest. Flux rolls
  it out after merge. The artifact in that example is a Helm chart; the same
  separation applies to Ekko's container images.
- **[Kargo][kargo]** models promotion explicitly. A Warehouse discovers artifact
  revisions and groups them into Freight; Stages define where those revisions
  can go. The [quickstart][kargo-quickstart] uses a reusable promotion task to
  edit and render Kustomize, commit, and push. Borrow explicit artifact identity
  and stage boundaries; a dedicated promotion engine becomes attractive when
  many services and environments need them.
- **[Flux Image Automation][flux-images]** is the registry-driven alternative:
  scan tags, select one by policy, write to Git, and let Flux reconcile. It can
  push to a separate branch for a PR workflow to review. Ekko's CI-driven
  approach is useful when the input is a particular build or release, rather
  than whichever registry tag currently matches a policy.

## What to build for Ekko

Start with the frontend's dev tag write-back as planned. Then make the digest
and source build visible in outputs, validate the overlay, and automate the
production PR with a no-op retry path. The current design builds separately
on `dev` and `master`: a successful `-dev` rollout is not evidence that
the `master` release digest was tested. To add a genuine staging gate, deploy
and validate the **same release candidate digest** before requesting promotion.

## Releasing the Go action

> **Decided:** a Cobra CLI released with GoReleaser, installed by a composite
> action. See [ADR 0001](../adr/0001-go-cli-with-installer-action.md). The
> options below are the background.

This repo ships a Go **CLI**, not a long-running service. The build already
cross-compiles Linux and macOS binaries for amd64 and arm64. The dependency-free
Node launcher selects one, forwards the command, and exits with its status.
GitHub Actions has no native-executable `runs.using` mode, so building the binary
doesn't by itself make it a `uses:` entry point. The packaging choices are:

| Packaging | When it makes sense |
|---|---|
| Bundled binaries + Node launcher (current) | Keeps the `uses:` interface, needs no separate runtime download, and receives action inputs as environment variables. A good fit while the launcher stays this small. |
| Bundled binaries + composite action | Removes JavaScript. A shell step runs the binary from the action directory, selecting the runner OS and architecture when needed. Map composite inputs explicitly to the Go CLI's environment and map step outputs back to action outputs. Test this interface from a caller workflow. |
| Release assets + installer or workflow step | Keep large or numerous binaries out of the action checkout, or distribute the CLI independently. Download an exact version for the runner platform and verify it before execution. A `uses:` wrapper still needs to perform the download; a caller's `run:` step can invoke the CLI without any custom action wrapper. |

**Fix release ordering before changing the launcher.** Today the release workflow
starts from a public source-only version tag, then force-moves that same tag to
the packaging commit. A caller can resolve the tag before the binaries exist,
and the same version can point at two different commits. Build and smoke-test
the final package first, then create `vX.Y.Z` once on the commit consumers should
use. Use [immutable releases][immutable-releases] where practical. Advance only
the optional floating major tag (`v0`) after validation; callers that want a
fixed revision should pin the full **packaged commit** SHA.

- **Support the runners you test.** A compile matrix shows the binary builds;
  a runner smoke test shows it actually starts, accepts action inputs, writes
  outputs, and propagates failures. Linux amd64 is enough to start if that's the
  only consumer. Keep other platforms when there's a use case and a way to test
  them. Runner architecture is independent of the container image platforms
  this action validates.
- **Keep packaging simple.** Stable binary names such as `ekko-gitops-linux-amd64`
  can replace the launcher rewrite: the action checkout already selects the
  version. Embed the version and full source commit in the CLI for debugging.
  Keep the packaging commit separate from the source branch if generated
  binaries would otherwise clutter everyday development.
- **Treat standalone downloads as release artifacts.** Publish checksums and
  verify them against a trusted expected value or a signed manifest; a checksum
  downloaded from the same untrusted location is not proof of authenticity.
  [GoReleaser][goreleaser] is useful once you want archives, checksum manifests,
  and signing for the standalone CLI. The existing build script is enough for
  the bundled action today.

## Repository layout: one repo for both actions

Consolidate GitOps and autodev into an `ekko-actions` repository, with each
action in its own directory. Keep the Go CLI and the planned TypeScript
autodev implementation separate. Share CI and release tooling, and test the
handoff between a dev overlay update and the generated integration branch.

```text
ekko-actions/
  gitops/action.yml
  autodev/action.yml
  .github/workflows/
```

Callers can reference `jaka-k/ekko-actions/gitops@v0` or
`jaka-k/ekko-actions/autodev@v0` using [action subdirectory references][uses].
The tag points to a repository-wide snapshot, so a shared release ships both
actions even if only one changed. That is a simpler starting point than
independent release tracks; preserve separate tracks only if consumers need
independent upgrade schedules.

Keep `marag` and the `ekko` Flux manifests in their own repos. An action
release changes tooling, while merging a change to `ekko` changes deployment
intent. The boundary stays visible: marag builds the image, the tooling writes
or proposes the manifest change, and Flux reconciles what Ekko records in Git.

Done: this repo is `ekko-actions`, with the Go action in `gitops/` and the
autodev design in `autodev/`. Test both actions from caller workflows against the
first shared packaging commit, including the bundled Go binaries, before
creating the version tag and moving the optional `v0` alias.

[reuse]: https://docs.github.com/en/actions/concepts/workflows-and-actions/reusing-workflow-configurations
[app-token]: https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app
[flux-promotion]: https://fluxcd.io/flux/use-cases/gh-actions-helm-promotion/
[kargo]: https://docs.kargo.io/user-guide/core-concepts/
[kargo-quickstart]: https://docs.kargo.io/quickstart/
[flux-images]: https://fluxcd.io/flux/guides/image-update/
[immutable-releases]: https://docs.github.com/en/actions/how-tos/create-and-publish-actions/using-immutable-releases-and-tags-to-manage-your-actions-releases
[goreleaser]: https://goreleaser.com/customization/sign/sign/
[uses]: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#jobsjob_idstepsuses
