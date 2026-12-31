# AGENTS.md — spell_splitter

Pure-Go, stdlib-only splitter of glued domain/keyword "spells" into word forms.
`go.mod`: `module github.com/hzcht/word_splitter`, `go 1.21`, `toolchain go1.27.5`. `README.md`
(English) and `README.ru.md` (Russian) are the authoritative flag/format
references — read them before changing behavior.

## Verify

- `gofumpt -l .` (must print nothing; check output, exit code is always 0) ·
  `go build ./...` · `go vet ./...` · `go test ./... -count=1` ·
  `go test -race ./...`.
- Coverage: `go test -coverprofile=coverage.out ./...` and
  `go tool cover -func=coverage.out`; keep >=80 % for application packages and
  >=90 % for `internal/dict`.
- Lint and security: `golangci-lint run`, `govulncheck ./...`, `gosec ./...`,
  `go mod verify`. A finding blocks the merge; `#nosec` needs an inline reason.
- Output regression gate: `go test -run TestGoldenListFull .` (root package,
  hash constant in `run_test.go`). Uses the committed `testdata/list.full` and
  fails when the fixture or `dicts/` is absent. Rebaseline deliberately: compare
  `go run . run -in testdata/list.full -max_variants 20 -out out_new.tsv`
  against the old dump first, then change the SHA-256 and say why in the test comment.
  The gate uses `defaultRunConfig()` (max_variants 20), not the CLI default of 8.
- Benchmarks: `go test -bench Benchmark -benchmem -run '^$' .` (skip without
  `dicts/` + `testdata/list.full`).
- `go run . run -in -` reads stdin; `-in` is required. A leading `-` flag also
  dispatches to `run`.

## Where things live

- `main.go` CLI dispatch, usage, version; `run.go` flags/validation;
  `pipeline.go` worker pool, ordered writer, TSV rendering; `line.go` baseline,
  filtering, ranking, confidence; `dictcmd.go` `makedict`/`makebigrams`.
- `internal/text` (folding, rune classes, `Glue`) · `internal/dict`
  (`words.go`, `bigrams.go`, `parse.go`, `read.go`, `cache.go`) ·
  `internal/segment` (`options.go`, `candidate.go`, `edges.go`, `search.go`,
  `partial.go`, `combine.go`, `forms.go`, `segment.go`) · `internal/fileutil`
  (shared `ScanReader`, `ScanFile`, `WriteAtomic`).
- Output-quality changes: `internal/segment/`; vocabulary/scoring: `dicts/` and
  `internal/dict/`. `tools/fetchdicts` owns download/romanization/scaling.

## Traps

- `old/` is a gitignored local reference module from the earlier Linux/aspell
  prototype; it is not part of the repository and must not be staged or linked
  from README/docs. Do not run its scripts: they have destructive side effects.
- Changing dictionary parsing/folding/filtering or model layout requires bumping
  `cacheVersion` in `internal/dict/cache.go`; warm `.words.cache` / `.bigrams.cache`
  otherwise keep serving old semantics. Caches are gitignored and machine-local
  (fingerprints record mtimes); delete them to force a cold parse.
- Never feed the current `dicts/en.bigrams` back into `makebigrams` as a source:
  merging sums counts and would double every pair. `ParseWordCount` is word-first
  on `word<TAB>count` so numeric tokens keep their real counts.
- Only `[a-z0-9]` words are splittable; other scripts are dropped by the loader and
  must be romanized first (`tools/fetchdicts -romanize`). Diacritics fold to ASCII.
- `run` uses workers but writes in input order — output must stay deterministic.
  Unless `-no_asis` is set, every input line contributes one `asis` row; fewer
  means skipped lines (missing/blank `-col`), reported on stderr as `N lines
  skipped`.
- `tools/fetchdicts` writes into `dicts/`; use `-scale_total` so a new source does
  not swamp the English mass (all `*.txt` counts are summed into one total).
  Adding a source creates attribution duties — keep a NOTICE next to `dicts/`
  (see `SOURCES.md`).
