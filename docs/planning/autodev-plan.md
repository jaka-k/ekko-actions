# PLAN: autodev

> Written for a TypeScript action. Now an `autodev` command of the Go CLI
> ([ADR 0004](../adr/0004-autodev-as-cli-command.md)); the algorithm below still
> applies, the TypeScript tooling and layout don't.

## Overview

A GitHub Action that automatically merges all open pull requests carrying a
designated label (default: `dev`) into a target integration branch (default:
`dev`). Modeled on [staffbase/autodev-action](https://github.com/staffbase/autodev-action).

All git commits are authored by `ekko-github-bot[bot]`.

---

## What the Action Does

1. Fetches all open PRs from the repository, sorted by creation date (oldest first).
2. Filters to those carrying the trigger label.
3. Starting from the base branch (default: `main`), attempts a `git merge` of
   each labeled PR's branch in order. Conflicting branches are skipped (not
   failed — the run continues).
4. Collapses the multi-merge result into a **single squash commit** via
   `git reset origin/<base> && git add -A && git commit`, then rewrites parent
   history with `git replace --graft` so the commit properly records all merged
   branches as parents.
5. Force-pushes to the target branch using `--force-with-lease` against a SHA
   snapshot taken at the **start** of the run — this safely aborts if a
   concurrent run has already advanced the branch.
6. After a successful push, optionally posts a success/failure comment and/or
   applies a status label to each PR.

---

## Architecture

### Runtime

**TypeScript** compiled to `dist/index.js`, executed by Node.js 24.
Uses the `@actions/core` and `@actions/exec` SDKs plus Octokit for GitHub API
calls. Built with `pnpm`.

### File Structure

```
ekko-autodev-action/
├── action.yml                  # Action definition (Node 24 runtime)
├── package.json
├── pnpm-lock.yaml
├── tsconfig.json
├── eslint.config.mjs
├── .prettierrc.json
├── .nvmrc                      # Pin Node version
├── .npmrc
├── .gitattributes
├── .gitignore
├── src/
│   ├── index.ts                # Entry point — calls autodev(), catches & fails
│   ├── autodev.ts              # Core logic (merge loop, push, feedback)
│   ├── utils.ts                # Octokit helpers, PR fetch, comment/label writers
│   └── autodev.test.ts         # Vitest unit tests
├── dist/                       # Compiled output (committed)
│   └── index.js
└── .github/
    └── workflows/
        ├── ci.yml              # Lint + test + build on every PR
        └── release.yml         # Tag-triggered: build dist, move major tag
```

---

## action.yml Design

### Inputs

| Input | Required | Default | Description |
|---|---|---|---|
| `token` | yes | — | GitHub PAT with contents + PR + issues write access |
| `base` | no | `main` | Branch used as the merge base |
| `branch` | no | `dev` | Target integration branch to rebuild |
| `label` | no | `dev` | PR label that opts a PR into the merge |
| `user` | no | `ekko-github-bot[bot]` | Git committer name |
| `email` | no | `ekko-github-bot[bot]@users.noreply.github.com` | Git committer email |
| `comments` | no | `false` | Post success/failure comments on each PR |
| `success_comment` | no | `""` | Custom text appended to success comments |
| `failure_comment` | no | `""` | Custom text appended to failure comments |
| `labels` | no | `false` | Apply status labels to each PR |
| `success_label` | no | `successful` | Label applied after a successful merge |
| `failure_label` | no | `failed` | Label applied when a PR conflicts |

### Outputs

None. Status is communicated via PR comments and labels.

### Required Permissions

```yaml
permissions:
  contents: write      # push to the target branch
  pull-requests: write # comment + label
  issues: write        # comment (issues API used for PR comments)
  metadata: read
```

---

## Core Algorithm (autodev.ts)

```
1.  octokit.paginate(pulls.list) → filter by label → sort by created_at asc
2.  git fetch
3.  git config user.email / user.name
4.  commitDate = git show -s --format='%ci' origin/<base>   (freeze author date)
5.  initialRemoteSha = git ls-remote --heads origin <branch>  (lease snapshot)
6.  git checkout <base>
7.  For each pull:
      try:   git merge origin/<pull.branch>  → success list
      catch: git merge --abort               → failed list
8.  git reset origin/<base>
    git add -A
    git commit -m "AutoDev Merge\n\n<bullet list of success + fail>"
         (GIT_COMMITTER_DATE=commitDate GIT_AUTHOR_DATE=commitDate)
9.  git replace --graft HEAD origin/<base> [origin/<branch> for each success]
10. rev = git rev-parse HEAD
    git checkout replace/<rev>
11. git fetch
12. if hasDiff(HEAD, origin/<branch>):
      git push --force-with-lease=refs/heads/<branch>:<initialRemoteSha>
         -u origin refs/heads/<branch>
      on lease-rejected stderr → warning (not failure), return
      on other non-zero exit   → setFailed, return
13. updateComments(successPulls)
14. updateLabels(successPulls)
```

Key invariant: comments and labels are only written **after** a successful push.
A lease-rejected run (concurrent race) produces a warning and exits green.

---

## utils.ts Design

- `getRepoString()` — reads `GITHUB_REPOSITORY` env var
- `createOctokit(token)` — returns authenticated Octokit instance
- `fetchPulls(octokit, owner, repo)` — paginates `pulls.list`, sorted `created asc`
- `createComments(...)` — upserts a single auto-generated comment per PR using a
  magic-string identifier; marks each PR as success or failure with context
- `updateLabels(...)` — removes stale success/failure labels, applies current status

---

## CI / Release Workflows

### `ci.yml` (on pull_request + push to main)
1. `pnpm install`
2. `pnpm lint` (eslint)
3. `pnpm test` (vitest)
4. `pnpm build` — assert `dist/index.js` is up-to-date (fail if diff)

### `release.yml` (on push to tags `v*`)
1. `pnpm install && pnpm build`
2. Commit updated `dist/` if needed
3. Create GitHub Release
4. Move the major version tag (e.g. `v1`) to HEAD

---

## Usage Example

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
          fetch-depth: 0
      - uses: jaka-k/ekko-actions/autodev@v0
        with:
          token: ${{ secrets.EKKO_BOT_TOKEN }}
          comments: 'true'
          labels: 'true'
```

---

## Out of Scope (for now)

- Support for multiple target branches (one label → one branch only)
- Dry-run mode (simulate merge without pushing)
- Slack / webhook notifications on conflict
- GitHub App auth (uses PAT only)
