# ekko-actions

GitHub Actions for [jaka-k/ekko](https://github.com/jaka-k/ekko), a FluxCD
GitOps repo. App repos build images; these actions write or propose the
manifest change; Flux reconciles what ekko records in Git.

| Action | Runs in | What it does | Status |
|---|---|---|---|
| [`gitops`](docs/planning/gitops.md) | app repos (marag) | Image tags, GHCR retag, ekko overlay write-back | Go, partly implemented |
| [`autodev`](docs/planning/autodev.md) | ekko | Rebuilds `dev` from `master` + PRs labelled `dev` | Design only, becomes a CLI command |

```yaml
- uses: jaka-k/ekko-actions/gitops@v0
- uses: jaka-k/ekko-actions/autodev@v0
```

Decisions are in [docs/adr](docs/adr/), background reading in [docs/research](docs/research/). One repo-wide release tag ships both actions
([why](docs/research/image-promotion-patterns.md#repository-layout-one-repo-for-both-actions)).

## License

[Ekko License (MIT + Fridge Clause)](LICENSE)
