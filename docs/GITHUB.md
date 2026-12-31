# GitHub repository metadata

## Description

> Pure-Go spell splitter: turn glued domains and keywords like `newyork` into
> ranked, human-readable word forms. Zero dependencies, bigram scoring, CLI.

Shorter variant for the 160-character GitHub description field:

```text
Pure-Go spell splitter for glued domains and keywords: ranked, readable word forms with a zero-dependency CLI and bigram model.
```

## Topics

Set these in **Settings → General → Topics**:

```text
go
golang
spell-splitter
word-segmentation
word-split
domain-names
domain-tools
keyword-research
seo-tools
text-processing
nlp
bigrams
n-grams
command-line-tool
cli
```

## awesome-go submission

Suggested category: **Text Processing**.

Entry format (link text must be the repository name, description must end with
a period and stay non-promotional):

```markdown
- [word_splitter](https://github.com/hzcht/word_splitter) - Split glued domain names and keywords into ranked words with a pure-Go bigram model.
```

Useful links for the PR body:

- Forge: <https://github.com/hzcht/word_splitter>
- pkg.go.dev: <https://pkg.go.dev/github.com/hzcht/word_splitter>
- CI and coverage artifact: <https://github.com/hzcht/word_splitter/actions/workflows/ci.yml>
- Coverage: run `go test -coverprofile=coverage.out ./...` and attach the
  generated report, or upload it to Codecov/Coveralls from the CI workflow.

Checklist from the project side:

- [x] Open source license (`LICENSE`, MIT).
- [x] `go.mod` at the repository root.
- [x] Semantic version tags and GitHub Releases.
- [x] English README and English Go doc comments.
- [x] Russian README (`README.ru.md`).
- [x] Tests at or above 80 % (90 % for `internal/dict`).
- [x] CI workflow.
- [ ] Add the Codecov or Coveralls badge once a coverage service is connected.
- [ ] PR to awesome-go adding one entry in alphabetical order.
