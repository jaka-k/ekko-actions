# Industry patterns for shared integration

This is the target for a shared dev environment. The action is still at the
design stage; [TODO.md](../planning/TODO.md) has the implementation order. A long-lived,
label-driven integration branch is one pattern, not an industry requirement.

## Why companies build a custom action

Some teams need to exercise several changes together before any is ready to
merge: for example, a frontend change, a companion API change, and the routing
configuration they depend on. A single shared dev environment also lets teams
reuse expensive infrastructure, test data, and external integrations. An
opt-in action gives developers and QA a common endpoint without hand-merging
branches or redeploying each change themselves. It also lets a platform team
standardize the inputs, conflict policy, and status reporting across repos.

The trade-off is interference: one change can break everybody's dev session,
and a passing shared build doesn't say whether any single PR is safe to merge.
Use a shared branch for combined testing, a merge queue for safe merges into
the protected default branch, and per-PR previews when isolation matters.

## What good looks like

| Capability | Expected behavior |
|---|---|
| Reconcile from current inputs | Rebuild from the current base SHA and a snapshot of eligible PR head SHAs, in a stable order with a tie-breaker. Refresh on base pushes and PR head, label, and lifecycle changes; include a way to rerun on demand. With no eligible PRs, the target should point to the base. |
| Make conflicts and failures visible | Skip a conflicting PR under an explicit policy and record why. Fail on unexpected Git or API errors instead of treating them as conflicts. Validate the combined result before making it the ref Flux watches; on validation failure, keep the last published ref and make clear that the environment is stale. |
| Publish safely | Give the bot ownership of the generated branch only. Serialize runs per target and publish with an explicit lease so stale runs cannot overwrite newer work. Check that the input snapshot is still current before publishing; if it changed or the lease was rejected, recompute or leave a clear superseded result. Never rewrite the default branch. |
| Separate write access from PR code | Decide which contributions may enter shared dev. Keep privileged branch publication on trusted workflow code and [never execute untrusted PR code with write credentials][secure-use]. Run validation separately with minimal permissions and no deployment secrets. Treat dev cluster credentials and data as a separate boundary. |
| Report what is actually running | Publish the base SHA, included PR head SHAs, skipped PRs and reasons, generated commit, validation result, and deployment link/status. Update one bot status per PR after publication rather than posting on every run. Distinguish “included in the candidate” from “live in dev.” |

## Public examples worth borrowing from

- **[GitHub merge queue][github-merge-queue]** tests a temporary merge group
  containing the current base and changes ahead in the queue. It merges to the
  base only after required checks pass. Borrow checks against the exact
  synthesized commit; use the native queue itself if the goal is merge safety.
- **[GitLab merge trains][gitlab-trains]** test A, A+B, and A+B+C against the
  target branch. If B fails, GitLab drops it and recomputes C's test without B.
  Borrow the idea that a result is valid only for the specific inputs tested;
  the train's purpose is still to land reviewed changes, not run a shared dev
  environment indefinitely.
- **[GitLab Review Apps][gitlab-previews]** give each merge request an isolated
  URL and support cleanup when a change is merged or an environment expires.
  The guide links to real configurations, including GitLab's documentation
  site. This is the better comparison when QA needs a stable URL for one PR
  and the team can afford separate environments.

## What to build for Ekko

After the first frontend rollout on `master`, make autodev reliably produce
`dev` from `master` plus opted-in GitOps PRs. Prioritize zero-PR reset, conflict
reporting, exact-SHA manifest validation, and safe publication before switching
Flux to `dev`. Prove that adding or removing a PR changes the shared
environment and leaves `master` untouched. The grafted squash in [PLAN.md](../planning/autodev-plan.md)
is a history-format choice; deterministic inputs and a trustworthy result
matter more. This repo combines GitOps configuration changes; combining app
code across repositories would also require building and selecting matching
images. The planned [promotion action](../planning/gitops.md)
would write those selected image references into Git.

[secure-use]: https://docs.github.com/en/actions/reference/security/secure-use
[github-merge-queue]: https://github.com/github/docs/blob/main/content/repositories/configuring-branches-and-merges-in-your-repository/configuring-pull-request-merges/managing-a-merge-queue.md
[gitlab-trains]: https://docs.gitlab.com/ci/pipelines/merge_trains/
[gitlab-previews]: https://docs.gitlab.com/ci/review_apps/
