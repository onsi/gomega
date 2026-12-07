# Contributing to Gomega

Your contributions to Gomega are essential for its long-term maintenance and improvement.  To make a contribution:

- Please **open an issue first** - describe what problem you are trying to solve and give the community a forum for input and feedback ahead of investing time in writing code!
- Ensure adequate test coverage:
    - Make sure to add appropriate unit tests
    - Please run all tests locally (`ginkgo -r -p`) and make sure they go green before submitting the PR
    - Please run following linter locally `go vet ./...` and make sure output does not contain any warnings
- Update the documentation.  In addition to standard `godoc` comments Gomega has extensive documentation on the `gh-pages` branch.  If relevant, please submit a docs PR to that branch alongside your code PR.

## Maintaining dependencies

Gomega supports whichever Go releases Go itself supports (the stable releases listed at https://go.dev/dl/?mode=json - the newest two), and the `go` directive in `go.mod` is the oldest of them, as `go 1.N.0`.  `scripts/deps.sh`, wrapped by the Makefile, keeps that and every dependency current:

- `make deps-check` - read-only report; exits non-zero if a direct dependency has a newer release, the `go` directive is not the oldest supported Go, `govulncheck` finds something, or a GitHub Action in `.github/workflows` is behind its latest major.
- `make deps-update` - sets the `go` directive, runs `go get -u ./...`, `go get -u -t ./...` and `go mod tidy`, and bumps each action to its latest major.  It does not commit, test or push.
- `make deps` - `deps-update`, then `deps-check`, then the gates: `go vet`, `gofmt` on any Go file the run changed, `go mod tidy` is a no-op, the Ginkgo suite with `--race`, and `go test ./...`.
- `make vet` and `make test` run the vet and test gates on their own.

The weekly run: `make deps`, review the diff, commit (add a `### Maintenance` entry under `## Unreleased` in `CHANGELOG.md`), and push when green.

If you're a committer, check out RELEASING.md to learn how to cut a release.

Thanks for supporting Gomega!
