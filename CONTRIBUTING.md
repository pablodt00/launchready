# Contributing

1. Open or pick an issue before starting non-trivial work.
2. Build and test: `go build ./... && go test -race ./...`
3. Lint: `golangci-lint run`
4. Use [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:`, `chore:`). Releases follow [SemVer](https://semver.org/).
5. A change that reverses a decision in `docs/adr/` needs a new ADR that supersedes the old one.

By contributing you agree your work is licensed under Apache-2.0.
