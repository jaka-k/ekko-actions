# 0002: One repo for all ekko actions, one release tag

- **Status:** Draft (Claude's notes, to be written up)
- **Date:** 2026-12-27

## Context
- Three repos existed: `ekko-gitops-action` (Go), `ekko-autodev-action` (design only),
  `ekko-github-action` (empty).
- The two actions share auth (one GitHub App, `ekko-github`), release tooling and a
  handoff: gitops commits a tag to ekko `master` → autodev rebuilds `dev`.
- Renamed to `ekko-actions`; `ekko-gitops` rejected because `ekko` already is the GitOps
  repo, and `jaka-k/ekko-gitops/gitops@v0` stutters.

## Options
### A: One repo, one directory per action, one repo-wide tag (chosen)
- + Shared CI, release, docs; handoff testable in one place.
- + Callers use subdirectory refs: `jaka-k/ekko-actions/gitops@v0`.
- − A release ships both actions even if only one changed.
### B: One repo, per-action tags (`gitops/v1.2.0`)
- + Independent versions.
- − More release machinery; GoReleaser monorepo prefixes are Pro-only.
### C: Separate repo per action
- + Simplest versioning; standard for single-purpose Marketplace actions.
- − Duplicated CI/release; cross-repo changes for one feature.

## Decision
One `ekko-actions` repo, one tag for the whole repo. (Originally one folder per
action; [0005](0005-three-commands-one-installer.md) replaced that with one root installer.)

## Consequences
- Action folder name = public `uses:` path; name it for what it does.
- Tooling repo stays separate from `marag` (builds images) and `ekko` (deployment intent).
- Old `jaka-k/ekko-gitops-action@v0` keeps working via GitHub's rename redirect until marag
  switches; old `ekko-autodev-action` repo can be archived.

## Write it yourself
- When would you split back into per-action tags or repos?
- Why keep the actions out of the `ekko` repo itself?
- What does a caller pin to, and what changes for them when either action changes?

## Sources
- [Workflow syntax: `uses` with a subdirectory](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#jobsjob_idstepsuses)
- [Image promotion patterns](../research/image-promotion-patterns.md#repository-layout-one-repo-for-both-actions) → "Repository layout"
