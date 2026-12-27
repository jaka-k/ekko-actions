# ekko-actions

The `ekko` CLI and its installer action, for [jaka-k/ekko](https://github.com/jaka-k/ekko),
a FluxCD GitOps repo. App repos build images; `ekko` writes or proposes the
manifest change; Flux reconciles what ekko records in Git.

| Command | Runs in | Job |
|---|---|---|
| `ekko set-image` | app repos (marag) | set an image tag in an ekko overlay, push to ekko `master` |
| `ekko promote` | app repos, on release | retag the tested image as `vX.Y.Z`, open the prod PR |
| `ekko autodev` | ekko | rebuild `dev` from `master` + PRs labelled `dev` |

```yaml
- uses: jaka-k/ekko-actions@v0   # installs `ekko`
- run: ekko set-image --env dev --image ghcr.io/jaka-k/app:abc1234-dev
  env:
    GH_TOKEN: ${{ steps.app-token.outputs.token }}
```

Status: being rebuilt as a Cobra CLI released with GoReleaser. Plan in
[docs/planning/TODO.md](docs/planning/TODO.md), decisions in [docs/adr](docs/adr/),
background in [docs/research](docs/research/).

## License

[Ekko License (MIT + Fridge Clause)](LICENSE)
