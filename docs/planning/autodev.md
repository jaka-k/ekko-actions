# autodev

Part of [ekko-actions](../../README.md).

> Automatically rebuild an integration branch from all open pull requests carrying a label.

**Status: design only**, to become an `autodev` command of the Go CLI
([ADR 0004](../adr/0004-autodev-as-cli-command.md)). See [TODO.md](TODO.md) for implementation progress and
[Industry patterns for shared integration](../research/shared-integration-patterns.md) for how this
design compares with merge queues and per-PR previews.

[![CI](https://github.com/jaka-k/ekko-actions/actions/workflows/ci.yml/badge.svg)](https://github.com/jaka-k/ekko-actions/actions/workflows/ci.yml)
[![License: Ekko](https://img.shields.io/badge/license-Ekko%20(MIT%2BFridge)-blue)](#license)

---

## What it does

On every run, autodev rebuilds a target integration branch (`dev` by
default) from scratch:

1. Fetches all open pull requests carrying a trigger label (default: `dev`), sorted oldest-first.
2. Starting from the base branch (`main` by default), merges each labeled branch in order. Branches that conflict are skipped — the run continues rather than failing.
3. Squashes the entire result into a **single commit** using `git reset` + `git add -A` + `git commit`, then rewrites the commit's parents with `git replace --graft` so the grafted commit correctly records every successfully merged branch as a parent. This keeps `git log --graph` readable without a pile of merge commits.
4. Force-pushes to the target branch using `--force-with-lease` against a SHA snapshot taken at the **start** of the run. If a concurrent run has already advanced the branch, the push is rejected cleanly — a warning is emitted and the run exits green.
5. Optionally posts a comment and/or applies a status label to each PR after a successful push.

The branch is fully rebuilt on every run. There is no incremental state.

---

## Inputs

| Input | Required | Default | Description |
|---|---|---|---|
| `token` | yes | — | GitHub PAT or App token with `contents`, `pull-requests`, and `issues` write access |
| `base` | no | `main` | Branch used as the merge base |
| `branch` | no | `dev` | Target integration branch to rebuild |
| `label` | no | `dev` | PR label that opts a PR into the merge |
| `user` | no | `ekko-github-bot[bot]` | Git committer name |
| `email` | no | `ekko-github-bot[bot]@users.noreply.github.com` | Git committer email |
| `comments` | no | `false` | Post success/failure comments on each PR |
| `success_comment` | no | `""` | Text appended to success comments |
| `failure_comment` | no | `""` | Text appended to failure comments |
| `labels` | no | `false` | Apply status labels to each PR |
| `success_label` | no | `successful` | Label applied after a successful merge |
| `failure_label` | no | `failed` | Label applied when a PR conflicts |

---

## Usage

```yaml
name: AutoDev

on:
  push:
    branches-ignore: [dev]
  pull_request:
    types: [labeled, unlabeled, closed]

jobs:
  autodev:
    runs-on: ubuntu-latest
    permissions:
      contents: write
      pull-requests: write
      issues: write
    steps:
      - uses: actions/checkout@v4
        with:
          token: ${{ secrets.EKKO_BOT_TOKEN }}
          fetch-depth: 0          # required — the action needs full history
      - uses: jaka-k/ekko-actions/autodev@v0
        with:
          token: ${{ secrets.EKKO_BOT_TOKEN }}
          comments: 'true'
          labels: 'true'
```

Label any PR `dev` and it will be included in the next run. Remove the label
or close the PR to drop it from the integration branch.

---

## Concurrent-run safety

At startup, the action snapshots the current remote SHA of the target branch.
The final push uses `--force-with-lease=refs/heads/<branch>:<snapshot>`. If
two runs fire simultaneously, the second push is rejected by Git — the action
logs a warning and exits green. No manual cleanup needed.

---

## Local development

```sh
pnpm install
pnpm test      # vitest
pnpm lint      # eslint
pnpm build     # tsc + ncc → dist/index.js
```

The compiled `dist/index.js` is committed to the repository. CI will fail if
it is out of date with the source.

---

## Inspiration

This action is an independent implementation inspired by the approach taken in
[staffbase/autodev-action](https://github.com/staffbase/autodev-action). No
code was copied. The graft-based squash strategy and `--force-with-lease`
concurrency pattern are ideas first observed there and re-implemented from
scratch in this project.

---

## License

[Ekko License (MIT + Fridge Clause)](../../LICENSE) — you can do anything with this
software. Anything at all. Except come to the author's house and take food
from their refrigerator. The hummus is spoken for.
