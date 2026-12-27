# Architecture decisions

Claude drafts (facts, options, questions); I write them up. Status goes
`Draft` → `Written` → `Accepted`.

| ADR | Decision | Status |
|---|---|---|
| [0001](0001-go-cli-with-installer-action.md) | Go CLI + GoReleaser, actions as thin installers | Draft |
| [0002](0002-one-repo-for-all-actions.md) | One repo for all actions, one release tag | Draft |
| [0003](0003-go-module-layout.md) | Go module at the root, flat `cmd/` + `internal/` | Draft |
| [0004](0004-autodev-as-cli-command.md) | autodev as a command of the Go CLI, not a TypeScript action | Draft |

## To write

Trade-offs that came up but have no draft yet.

- [ ] Cross-repo auth: GitHub App token vs `GITHUB_TOKEN` vs PAT (why `GITHUB_TOKEN` pushes don't trigger workflows)
- [ ] Write-back: `git` clone/commit/push vs GitHub Contents/Git API (`go-github`)
- [ ] Editing the overlay: `images[].newTag` via kyaml vs patching the Deployment / yaml.v3 / shelling out to `kustomize edit set image`
- [ ] Prod promotion: retag the tested `<sha7>` image vs rebuild on release; `on: release` vs raw tag push
- [ ] Inputs: Cobra flags vs `INPUT_*` env, one config for both (manual mapping vs viper)
- [ ] Release verification: checksum vs cosign keyless signature
- [ ] autodev: squash-graft vs plain merge commits for the `dev` branch
- [ ] autodev: shell out to `git` vs a Go git library (go-git) for merges and `--force-with-lease`
- [ ] CLI name once it holds more than gitops: `ekko-gitops` vs `ekko`

Belong in the ekko repo (`~/Code/k8s/ekko/docs/adr/`):

- [ ] CI write-back vs Flux image automation
- [ ] Branch-based dev (`dev` built by autodev) vs folder-only promotion
