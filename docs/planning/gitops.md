# gitops

Part of [ekko-actions](../../README.md).


A specialized GitOps action that generates image tags, retags container images in
GHCR, and updates the manifests in [jaka-k/ekko](https://github.com/jaka-k/ekko)
(FluxCD). Written in Go, shipped as prebuilt binaries behind a Node launcher —
running it needs no Go toolchain or container build on the consumer's runner.

The caller builds and pushes images with `docker/build-push-action`. The action
generates the image reference; the target design adds platform checks, GitOps
write-back, and release promotion. See [TODO.md](TODO.md) for what to build next.
See [Industry patterns for image promotion](../research/image-promotion-patterns.md) for the
production-grade target and public reference implementations.

```
generate-images → docker/build-push-action → verify-architecture → update-manifest → Flux reconciles
```

## Commands

One action, multiple subcommands, selected via the `command` input. Each
invocation is one step (one row) in the job.

| Command | Status | What it does |
|---|---|---|
| `generate-images` | Implemented | Derives the image tag and full reference from the GitHub context |
| `update-manifest` | Planned | Update the matching `images[].newTag` in the Ekko overlay |
| `generate-preview` | Stub | Initializes a GitHub client; makes no manifest changes. Preview environments are a later milestone |
| `retag-image` | Partial | Resolves the source digest; does not create a destination tag yet |
| `verify-architecture` | Partial | Lists the image platforms; does not enforce an expected set yet |

## Inputs

| Input | Required | Default | Purpose |
|---|---|---|---|
| `command` | no | `generate-images` | Subcommand to run |
| `service` | no | `''` | Service name in a monorepo (see naming below) |
| `image` | no | `''` | Explicit image reference for `retag-image` / `verify-architecture` |
| `ghToken` | yes | — | Token with write access to the GitOps repo (use a GitHub App installation token) |
| `ghcrToken` | no | `${{ github.token }}` | Registry auth; the workflow's `GITHUB_TOKEN` works with `packages: write` |
| `ekkoRepository` | no | `https://github.com/jaka-k/ekko` | GitOps repository to update |

## Outputs

| Output | Example |
|---|---|
| `docker-tag` | `1667813-dev` |
| `docker-image` | `ghcr.io/jaka-k/my-app/backend:1667813` |

## Image naming

The scheme is *package-per-service*: in a monorepo every service gets its own
GHCR package under the repo path, so tags stay clean and each package has its
own access control and retention.

| Repo layout | Branch | Resulting image |
|---|---|---|
| single image | any | `ghcr.io/<owner>/<repo>:<repo>-<sha7>` |
| single image | `dev` | `ghcr.io/<owner>/<repo>:<sha7>-dev` |
| monorepo (`service: backend`) | any | `ghcr.io/<owner>/<repo>/backend:<sha7>` |
| monorepo (`service: backend`) | `dev` | `ghcr.io/<owner>/<repo>/backend:<sha7>-dev` |

## Usage

These examples build and push an image and report its platforms. They don't
enforce a platform check or deploy to Ekko yet.

### Standard repo (one image)

```yaml
name: Deploy to Ekko

on:
  push:
    branches: ["**"]

jobs:
  deploy:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      packages: write   # lets the default ghcrToken (GITHUB_TOKEN) push to GHCR

    steps:
      - uses: actions/checkout@v7

      # Mint a short-lived installation token for the GitOps repo.
      # GITHUB_TOKEN cannot cross repo boundaries, an app token can.
      - name: Get ekko app token
        id: app-token
        uses: actions/create-github-app-token@v2
        with:
          app-id: ${{ vars.EKKO_APP_ID }}
          private-key: ${{ secrets.EKKO_APP_PRIVATE_KEY }}
          owner: jaka-k
          repositories: ekko

      - name: Generate image tags
        id: tags
        uses: jaka-k/ekko-actions/gitops@v0
        with:
          command: generate-images
          ghToken: ${{ steps.app-token.outputs.token }}

      # Build & push with buildx — the action's output feeds the build.
      - uses: docker/login-action@v3
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - uses: docker/setup-buildx-action@v3

      - uses: docker/build-push-action@v6
        with:
          context: .
          push: true
          tags: ${{ steps.tags.outputs.docker-image }}
          platforms: linux/amd64,linux/arm64
          cache-from: type=gha
          cache-to: type=gha,mode=max

      - name: Inspect image platforms
        uses: jaka-k/ekko-actions/gitops@v0
        with:
          command: verify-architecture
          image: ${{ steps.tags.outputs.docker-image }}
```

### Monorepo (matrix over changed services)

A cheap `changes` job detects which service paths were touched and feeds only
those into the matrix — an untouched service is neither rebuilt nor redeployed.
The filter names double as the `service` input values.

```yaml
name: Deploy to Ekko

on:
  push:
    branches: ["**"]

jobs:
  changes:
    runs-on: ubuntu-latest
    outputs:
      services: ${{ steps.filter.outputs.changes }}   # JSON array of matched filters
    steps:
      - uses: actions/checkout@v7
      - uses: dorny/paths-filter@v3
        id: filter
        with:
          filters: |
            backend:
              - 'backend/**'
            frontend:
              - 'frontend/**'
              - 'shared/**'

  deploy:
    needs: changes
    if: needs.changes.outputs.services != '[]'
    runs-on: ubuntu-latest
    permissions:
      contents: read
      packages: write
    strategy:
      matrix:
        service: ${{ fromJSON(needs.changes.outputs.services) }}

    steps:
      - uses: actions/checkout@v7

      - name: Get ekko app token
        id: app-token
        uses: actions/create-github-app-token@v2
        with:
          app-id: ${{ vars.EKKO_APP_ID }}
          private-key: ${{ secrets.EKKO_APP_PRIVATE_KEY }}
          owner: jaka-k
          repositories: ekko

      - name: Generate image tags
        id: tags
        uses: jaka-k/ekko-actions/gitops@v0
        with:
          command: generate-images
          service: ${{ matrix.service }}
          ghToken: ${{ steps.app-token.outputs.token }}

      - uses: docker/login-action@v3
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - uses: docker/setup-buildx-action@v3

      - uses: docker/build-push-action@v6
        with:
          context: ./${{ matrix.service }}      # each service builds from its own directory
          push: true
          tags: ${{ steps.tags.outputs.docker-image }}
          platforms: linux/amd64,linux/arm64
          cache-from: type=gha,scope=${{ matrix.service }}
          cache-to: type=gha,mode=max,scope=${{ matrix.service }}

      - name: Inspect image platforms
        uses: jaka-k/ekko-actions/gitops@v0
        with:
          command: verify-architecture
          image: ${{ steps.tags.outputs.docker-image }}
```

A commit touching both services runs two parallel jobs, each building from its
own directory and tagging its own package with the same `<sha7>`.

## Tokens

Two credentials, only one of which you create:

- **`ghcrToken`** — defaults to the workflow's `GITHUB_TOKEN`; just grant the
  job `packages: write`. Note that a GHCR package's ACL is bound to the repo
  whose token first pushed it — pushing the same package from another repo's
  workflow needs an explicit grant in the package settings.
- **`ghToken`** — must reach across repos into the GitOps repo, which
  `GITHUB_TOKEN` never can. Use the `ekko-github` GitHub App: store the app id
  as an `EKKO_APP_ID` variable and the PEM as an `EKKO_APP_PRIVATE_KEY` secret
  in the consuming repo, and mint a token per run with
  `actions/create-github-app-token` (see examples). Tokens live one hour,
  commits show up verified as `ekko-github[bot]`, and the installation is
  scoped to the `ekko` repo only.

## Development

From the repo root (Go code lives in `cmd/` and `internal/`):

```bash
go run ./cmd <command>            # run any command locally; GITHUB_*/INPUT_* env vars stand in for the runner
```

Inputs arrive as `INPUT_*` env vars, results leave via `$GITHUB_OUTPUT` — see
`../cmd/main.go`.

## Releasing

Being rebuilt: a Cobra CLI released with GoReleaser, installed by a composite
`action.yml` ([ADR 0001](../adr/0001-go-cli-with-installer-action.md),
[TODO](TODO.md#cli-and-release-adr-0001)). Until then `action.yml` on `master`
doesn't run; `@v0` still points at the last Node-shim release.
