# CI/CD

GitHub Actions (`.github/workflows/ci.yml`) builds and tests on every push to master, every tag `vX.Y.Z` and every pull request; it does not deploy.

| Jobs | What |
|---|---|
| `go`, `govulncheck`, `funcdoc`, `helm`, `web-check`, `web` | gofmt, vet, staticcheck and tests with PostgreSQL; known vulnerabilities in called code (does not block images); every function has a doc comment; chart lint; svelte-check and frontend unit tests; build of the SPA (`binary` waits only for this one) |
| `binary` | the server binary (built once, with `git describe` as version) |
| `e2e` | Playwright against the binary, with PostgreSQL and Mailpit as services; the spec files are split over three runners |
| `contract` | the newest release of the print agent against the binary; an incompatible change of the protocol stays red until a matching agent is released |
| `docker-image` | pushes and tags the image on ghcr.io (master and tags only) |
| `chart`, `release` | tags only, after `docker-image`, so nothing is published when a test fails: the chart as OCI artifact to `oci://ghcr.io/standblatt/charts`, a GitHub release with the changelog section (the print agent has its own releases) |

## Deployments

| Trigger | Image tags | App |
|---|---|---|
| push to master | `<sha>`, `bleeding_edge` | app.staging.standblatt.ch |
| tag `vX.Y.Z` | `latest`, `vX.Y.Z` | app.standblatt.ch |

`docker-image` pushes the image once the tests, `e2e` and `contract` passed. Flux in the cluster's GitOps repo installs the chart that `chart` pushes on every tag (an `OCIRepository` following new chart versions, a HelmRelease per environment); Keel polls the moving image tag (staging every minute, production every five minutes) and rolls out a new digest. A chart change goes live with the next tag. Image and chart are public, so neither the workflow nor the cluster needs credentials beyond `GITHUB_TOKEN`.

The image version is `git describe --tags --always` (e.g. `v0.3.0` or `v0.3.0-2-g1a2b3c4`); the sidebar of the app shows it.

## Notes

- `docker-image` does not compile anything: it packs the binary from the job `binary`, the same one `e2e` and `contract` tested, into a distroless image (`docker/ci.Dockerfile`). A tag run builds its own image, because the binary carries the version, and leaves the image of the SHA tag alone; a repeated master run does not replace it either, because new asset names would break pages of running pods. `docker/Dockerfile` builds everything from source (`docker build -f docker/Dockerfile .`).
- Go and npm downloads are cached by `actions/setup-go` and `actions/setup-node`.
- Every run finishes; a newer push does not cancel the running one. Only the run of the branch's newest commit moves `:bleeding_edge`.
- CodeQL runs as GitHub's *default setup* (no workflow file) for Go, JavaScript/TypeScript and the workflows; findings are under *Security → Code scanning*. Dependabot security alerts are on.
- Dependabot (`.github/dependabot.yml`) proposes weekly updates for Go modules, both npm projects, the workflow actions and the Docker images; Go 1.28, Node 27, PostgreSQL 19, TypeScript 7 and everything newer are ignored there until we move on purpose.
