# AutoDev GitHub Action — Research Overview

Comparison of alternative approaches to the staffbase/autodev-action pattern.
Reference star count: staffbase/autodev-action has **9 ⭐**.

---

## Reference: staffbase/autodev-action (9 ⭐)

A TypeScript / Node.js GitHub Action that rebuilds a target integration branch
(`dev` by default) from scratch on every run by:

1. Fetching all open PRs tagged with a label (default: `dev`)
2. Merging each branch into a fresh checkout of the base branch
3. Squashing the result into one commit with grafted parents (preserving history)
4. Force-pushing with `--force-with-lease` using a start-of-run SHA snapshot

Key traits:
- **Destructive rebuild** — the dev branch is entirely replaced each run,
  never incrementally updated
- **Label-driven** — any PR with the trigger label is included automatically
- **Conflict-tolerant** — conflicting branches are skipped, not failed
- **Race-safe** — lease snapshot prevents concurrent runs from overwriting each other
- **Optional feedback** — PR comments and label updates are opt-in
- **No PR creation** — pushes directly to the target branch

---

## Repo 1 — `pascalgn/automerge-action` (919 ⭐)

**Source:** https://github.com/pascalgn/automerge-action
**Language:** JavaScript (Node.js)
**Scope:** Merges a single PR into its own base branch when ready

### What it does

Watches PRs with a configured label (default: `automerge`). When a PR satisfies
all conditions — required approvals, passing CI checks, up-to-date with base — it
merges the PR into its configured base branch and optionally deletes the feature branch.

### Key inputs

| Input | Purpose |
|---|---|
| `MERGE_LABELS` | Labels that trigger merge; prefix `!` to block |
| `MERGE_METHOD` | `merge`, `rebase`, or `squash` strategy |
| `UPDATE_METHOD` | How to sync PR with base (`merge` or `rebase`) |
| `MERGE_COMMIT_MESSAGE` | Template for the merge commit message |
| `MERGE_RETRIES` | Retry count while waiting for checks |
| `MERGE_DELETE_BRANCH` | Delete the source branch after merge |

### Main differences vs. staffbase/autodev-action

| Dimension | staffbase/autodev | pascalgn/automerge |
|---|---|---|
| Stars | 9 | 919 |
| Target branch | Dedicated integration branch (`dev`) | Each PR's own base branch |
| Trigger | Any run; scans all labeled PRs | Per-PR event (label added, check passed) |
| Conflict handling | Skip conflicting PRs, continue | Waits for PR to be updated |
| Branch protection | Bypassed (force-push) | Respected (uses merge API) |
| Result | Single squash commit on dev branch | Permanent merge into base |
| Concurrent PRs | Merged together in one commit | Merged independently, one at a time |
| Strategy | Batch (all labeled PRs together) | Individual (one PR at a time) |

### Design philosophy

Event-driven, single-PR focus. Rather than periodically rebuilding an integration
branch from all labeled PRs, this action reacts to individual PR readiness events.
It fits workflows where PRs are continuously merged to `main` and there is no
separate "dev" staging branch.

---

## Repo 2 — `github/combine-prs` (149 ⭐)

**Source:** https://github.com/github/combine-prs
**Language:** JavaScript (Node.js)
**Scope:** Combines multiple PRs into a single new combined PR

### What it does

On a schedule or manual trigger, finds all PRs matching a filter (branch prefix
or regex pattern, optional CI gate), merges their branches into a new combined branch,
and opens a single new PR targeting the base. Originally built by GitHub to batch
Dependabot updates.

### Key inputs

| Input | Default | Purpose |
|---|---|---|
| `branch_prefix` | `dependabot` | Filter PRs by branch name prefix |
| `branch_regex` | — | Regex alternative to prefix |
| `ci_required` | `true` | Only include PRs with passing CI |
| `min_combine_number` | `2` | Minimum PRs required to proceed |
| `autoclose` | `true` | Close constituent PRs on merge |

### Main differences vs. staffbase/autodev-action

| Dimension | staffbase/autodev | github/combine-prs |
|---|---|---|
| Stars | 9 | 149 |
| Trigger mechanism | PR label | Branch name prefix / regex |
| Output | Force-pushed dev branch | New combined PR opened for review |
| Review gate | None (auto-push) | Human review of the combined PR |
| CI gate | None | Configurable (skip PRs with failing CI) |
| Conflict handling | Skip, continue | Lists excluded PRs in PR body |
| Constituent PRs | Kept open | Optionally auto-closed |
| Use case | Integration testing across features | Batching dependency updates |

### Design philosophy

Combination-then-review. Rather than pushing directly to an integration branch,
this action creates a new PR so a human can review and approve before the combined
changes land. This adds a safety gate that staffbase's approach deliberately omits.

---

## Repo 3 — `hrvey/combine-prs-workflow` (305 ⭐)

**Source:** https://github.com/hrvey/combine-prs-workflow
**Language:** GitHub Actions YAML + `actions/github-script` (no compiled runtime)
**Scope:** Combines PRs by branch prefix into a single new PR

### What it does

A reusable GitHub Actions *workflow* (not a JavaScript action) that merges
branches from multiple PRs — matched by a configurable branch-name prefix — into
a new combined branch, then opens a PR for the result. Designed for Dependabot but
generic enough for any prefix-nameable branches.

### Key configurable parameters

| Parameter | Default | Purpose |
|---|---|---|
| Branch prefix | `dependabot/` | Which PRs to include |
| `mustBeGreen` | `true` | Require passing CI before including a PR |
| `nocombine` label | — | Exclude specific PRs from the batch |

### Main differences vs. staffbase/autodev-action

| Dimension | staffbase/autodev | hrvey/combine-prs-workflow |
|---|---|---|
| Stars | 9 | 305 |
| Runtime | TypeScript compiled action | Pure YAML workflow |
| Selection method | PR label | Branch name prefix |
| Output | Rebuilt integration branch | New combined PR |
| Conflict handling | Skip conflicting, continue | Lists excluded PRs in PR body |
| CI gate | None | `mustBeGreen` flag |
| Dist / build step | Yes (`dist/index.js`) | None — interpreted by GitHub Actions |
| Portability | Reusable action | Reusable workflow |

### Design philosophy

Zero-build, workflow-level composition. Because it is a reusable workflow rather
than a compiled action, it has no build step and no `dist/` to manage. The
tradeoff is reduced testability and less type safety. It also opts for PR-based
output (like `github/combine-prs`) rather than direct branch push.

---

## Summary Comparison Table

| Repo | Stars | Runtime | Selection | Output | Conflict | Review gate |
|---|---|---|---|---|---|---|
| staffbase/autodev-action | 9 | TypeScript | PR label | Force-push to dev branch | Skip PR | None |
| pascalgn/automerge-action | 919 | JavaScript | PR label | Merge into PR's base | Wait for update | Branch protection |
| github/combine-prs | 149 | JavaScript | Branch prefix/regex | New combined PR | Lists in PR body | Human PR review |
| hrvey/combine-prs-workflow | 305 | YAML workflow | Branch prefix | New combined PR | Lists in PR body | Human PR review |

---

## Key Takeaways for ekko-autodev-action

1. **The graft technique is unique.** No other repo surveyed uses
   `git replace --graft` to preserve parent relationships while squashing.
   It is worth documenting clearly — it is non-obvious and is the key to
   keeping git history clean without losing context.

2. **Direct push vs. PR output.** The two higher-starred alternatives
   (`github/combine-prs`, `hrvey`) both create a new PR rather than
   pushing directly. This introduces a human review gate. Consider adding
   a `create_pr` boolean input as an alternative mode to direct push.

3. **Label vs. branch-prefix selection.** Staffbase uses PR labels;
   the more-starred repos lean toward branch-name patterns. Labels are
   more explicit and human-readable but require discipline to apply.
   Branch patterns are automatic but require branch-naming conventions.

4. **No-compile workflow is the lowest-friction distribution.** The
   `hrvey` approach (reusable workflow) eliminates the `dist/` commit
   problem entirely. However, it sacrifices type safety and testability.
   For ekko, the TypeScript + `ncc` bundle approach is the right call
   given the complexity of the merge algorithm.

5. **`--force-with-lease` with a start-of-run snapshot is the
   correct concurrency pattern.** None of the alternatives implement
   this. It is a meaningful safety property worth calling out in docs
   and preserving exactly as staffbase implemented it.
