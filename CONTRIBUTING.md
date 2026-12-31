# Contributing

Thanks for considering a contribution. The project is a small, standard-library
Go CLI; the fastest way to keep it healthy is a focused change with a test.

## Before opening a PR

1. Read `README.md` (or `README.ru.md`) and `AGENTS.md`.
2. Run the verification gate:

   ```sh
   gofumpt -l .
   go vet ./...
   go test ./... -count=1
   go test -race ./...
   go test -coverprofile=coverage.out ./...
   go tool cover -func=coverage.out
   golangci-lint run
   govulncheck ./...
   gosec ./...
   go mod verify
   ```

3. If you change scoring, search, ordering or output, run the golden gate and
   update the hash only for an intended output change:

   ```sh
   go test -run TestGoldenListFull .
   ```

   Explain the reason in the test comment and in `CHANGELOG.md`.

## Commit and release conventions

- Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/):
  `feat(segment): ...`, `fix(pipeline): ...`, `docs: ...`, `test: ...`,
  `refactor: ...`, `ci: ...`, `chore: ...`.
- Versions follow [Semantic Versioning](https://semver.org/). A release is a tag
  `vX.Y.Z`, a matching `CHANGELOG.md` section and GitHub Release assets built
  with `-ldflags "-s -w -X main.version=vX.Y.Z"`.
- Keep unrelated changes in separate commits so the history stays reviewable.

## Adding a new language pack

Use `tools/fetchdicts` as described in the README. Scale counts with
`-scale_total` so the new source does not swamp the existing total, and document
the dataset and license in `SOURCES.md` (and a `NOTICE` next to `dicts/` when
redistribution requires it).

## Reporting problems

Include the input line, the flag set, the expected split and the actual output.
If a ranking is wrong, `-score -rank quality` output is enough to reproduce it.
Please do not include secrets or private customer data in an issue.
