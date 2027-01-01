# spell_splitter

**English** | [Русский](README.ru.md)

[![CI](https://github.com/hzcht/word_splitter/actions/workflows/ci.yml/badge.svg)](https://github.com/hzcht/word_splitter/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/hzcht/word_splitter.svg)](https://pkg.go.dev/github.com/hzcht/word_splitter)
[![Go Report Card](https://goreportcard.com/badge/github.com/hzcht/word_splitter)](https://goreportcard.com/report/github.com/hzcht/word_splitter)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/hzcht/word_splitter.svg)](https://github.com/hzcht/word_splitter/releases)
[![Codecov](https://codecov.io/gh/hzcht/word_splitter/branch/main/graph/badge.svg)](https://codecov.io/gh/hzcht/word_splitter)

**Pure-Go spell splitter that turns `newyork`, `ku-ra` and `0-apr-credit-card`
into ranked, human-readable word forms.**

It is built for domain names, keyword lists, log columns and any other place
where separators were dropped or replaced. No cgo, no external services and no
runtime dependencies: one static binary plus a compact word/bigram model.

## Why spell_splitter

- **Readable output, not every possible cut.** A unigram + bigram model is
  combined with a word-boundary penalty and a short-word penalty, so
  `newyork` ranks `new york` first and `yourbis` prefers `your bis` over
  `your b is`.
- **Separator-aware.** `0-apr-credit-card` is tried both glued and exploded;
  `ku-ra` yields `kura` and `ku ra` as separate candidates.
- **Partial splits for unknown domains.** When a token is not fully covered by
  the dictionary, one unknown run is allowed around known words
  (`zumglass` → `zum glass`).
- **Deterministic and inspectable.** `-score` emits a quality score and a
  per-line softmax confidence; `-rank quality` orders alternatives best first.
- **Fast enough for lists.** A worker pool keeps input order, and a binary
  cache avoids re-parsing the shipped models on every start.
- **Ships its toolchain.** `makedict` and `makebigrams` merge and filter
  counts; `tools/fetchdicts` downloads, romanizes and scales new languages.

## Install

### Prebuilt binary

Download the archive for your platform from
[Releases](https://github.com/hzcht/word_splitter/releases), extract it and
put `spell_splitter` on your `PATH`. Archives are published for Windows,
Linux and macOS on amd64 and arm64 and include the `dicts/` directory. If
`dicts/` is not in the current directory, `run` looks for it next to the
executable.

### Build from source

Requires Go 1.21 or newer; release builds use the patched Go 1.27.5 toolchain
(declared by `toolchain` in `go.mod`).

```sh
go build -trimpath -o spell_splitter .
```

`go install` works too, but names the binary after the module directory:

```sh
go install github.com/hzcht/word_splitter@latest   # installs as word_splitter
```

The shipped models in `dicts/` are loaded relative to the working directory by
default; pass `-dicts /path/to/dicts` when the binary lives elsewhere.

### Go library

The same engine is available as a Go package via [`pkg.go.dev`](https://pkg.go.dev/github.com/hzcht/word_splitter/pkg/wordsplitter):

```sh
go get github.com/hzcht/word_splitter/pkg/wordsplitter
```

```go
import "github.com/hzcht/word_splitter/pkg/wordsplitter"

sp, err := wordsplitter.New("dicts")
if err != nil {
    log.Fatal(err)
}
results, _ := sp.Split("newyork")
for _, r := range results {
    fmt.Printf("%-16s %-8s q=%.3f c=%.3f\n",
        r.Spell, r.Source, r.Quality, r.Confidence)
}
```

Options tune the model (`WithMaxVariants`, `WithWordPenalty`,
`WithShortWordPenalty`, `WithBigramBackoff`, …). `SplitColumn` extracts a
tab-separated field before splitting. The package is safe for concurrent use
once constructed.

## Quick start

```sh
printf 'newyork\nku-ra\n0-apr-credit-card\nyourbis\n' > spells.txt
spell_splitter run -in spells.txt -out spells.tsv \
  -max_variants 4 -score -rank quality
```

Real output from the shipped model:

```text
newyork            new york             split  -11.618  0.8996
newyork            newyork              asis   -13.810  0.1004
ku-ra              ku-ra                asis   -15.327  0.5000
ku-ra              kura                 sep    -15.327  0.5000
0-apr-credit-card  0 apr credit card    split  -18.847  1.0000
0-apr-credit-card  0-apr-credit-card    asis   -64.472  0.0000
yourbis            your bis             split  -19.293  0.8956
yourbis            you rbis             split  -21.481  0.1005
yourbis            your b is            split  -24.718  0.0039
yourbis            yourbis              asis   -32.236  0.0000
```

Run it from stdin without a file:

```sh
printf 'irisprint\ndubai-tour\n' | spell_splitter run -in -
```

## Commands

| Command | Purpose |
| --- | --- |
| `run` | split spells into word forms (default when the first argument is a flag) |
| `makedict` | merge `word [count]` word lists into one dictionary |
| `makebigrams` | merge `w1 w2 count` pair lists into one bigram model |
| `version` | print the build version (`spell_splitter version`) |
| `help` | print the command summary |

### `run`

```sh
spell_splitter run -in spells.txt -out spells.tsv
```

`-in` is required (`-` reads stdin). Output goes to stdout unless `-out` is
given.

| Flag | Default | Meaning |
| --- | --- | --- |
| `-in` | – | input file with spells (`-` for stdin, required) |
| `-out` | stdout | output file |
| `-dicts` | `dicts` | dictionary directory |
| `-col` | `1` | 1-based input column holding the spell |
| `-max_variants` | `8` | max rows per input line, including the `asis` row |
| `-max_forms` | `8` | max separator forms per input line |
| `-max_token` | `8` | max candidate splits per token |
| `-max_nodes` | `20000` | max search steps per token |
| `-max_unknown` | `12` | max runes in an unknown run inside a token |
| `-max_token_len` | `64` | tokens longer than this are never split |
| `-max_words` | `6` | max words in one candidate |
| `-word_penalty` | `1.5` | score penalty per extra word boundary |
| `-short_word_penalty` | `2.0` | penalty per missing letter of a non-numeric word shorter than 3 |
| `-min_gain` | `0` | drop candidates below the best unsplit form plus this |
| `-window` | `6.0` | drop candidates more than this below the best candidate |
| `-bigram_backoff` | `unigram` | unseen bigrams: `unigram` or `legacy` |
| `-score` | `false` | append `quality` and `confidence` fields/columns |
| `-rank` | `asis` | row order: `asis` (input order) or `quality` (best first) |
| `-no_asis` | `false` | omit the `asis` row |
| `-format` | `tsv` | output format: `tsv`, `json` or `jsonl` (JSON Lines) |
| `-quiet` | `false` | suppress progress and summary on stderr |
| `-min_word` | `1` | shortest dictionary word considered |
| `-max_len` | `40` | longest dictionary word considered |
| `-min_count` | `1` | drop dictionary words rarer than this |
| `-workers` | `NumCPU` | parallel workers |

`-max_variants` includes the `asis` row; with `-no_asis` all slots are
available to split candidates. `-min_gain` is measured against the best
unsplit reading of the input (the line itself or its glued form).
`-window` is measured against the best surviving candidate.

### Output format

Tab-separated, one row per candidate spelling:

```text
input<TAB>spell<TAB>source
```

With `-score`:

```text
input<TAB>spell<TAB>source<TAB>quality<TAB>confidence
```

| `source` | Meaning |
| --- | --- |
| `asis` | the input as it came in |
| `sep` | separators normalized only; no token was split |
| `split` | tokens were split and every resulting word is in the dictionary |
| `partial` | tokens were split and at least one resulting word is unknown |

Digit-only tokens are treated as known for source labeling, so `0 apr credit
card` is reported as `split` even if `0` is not a dictionary word.

Every input line contributes one `asis` row unless `-no_asis` is set. A line
is skipped and reported on stderr when `-col` does not exist or that column
is blank. The `asis` row is normally first; `-rank quality` sorts every row
of a line by descending `quality`, then by fewer words, a longer shortest word
and lexicographic order.

`quality` is the model score (3 decimals). `confidence` is a softmax over the
qualities of the rows emitted for that input line (4 decimals). It is relative
to the alternatives on that line, not a calibrated probability. For the
`asis` row the quality is the best unsplit baseline, not a penalty for the
literal separator characters.

With `-format json` or `-format jsonl`, every row is one JSON object per line:

```json
{"input":"newyork","spell":"new york","source":"split","quality":-11.618,"confidence":0.8996}
```

The `quality` and `confidence` fields appear only with `-score`; without it the
object has `input`, `spell` and `source`.

### Dictionary commands

```sh
spell_splitter makedict   -out dicts/en.txt     -src words.txt -src more.txt
spell_splitter makebigrams -out dicts/en.bigrams -src pairs.txt -min_count 3
```

Both commands merge counts **before** filtering, sort their output and write
through a unique temporary file that is renamed into place only on success.
They refuse to write an empty result. Run `spell_splitter help` for the
short usage.

## Dictionaries

Models live in one directory (`dicts/` by default):

| Pattern | Format |
| --- | --- |
| `*.txt` | `word [count]`, one per line; count defaults to `1`; `count word` is accepted when the first field is numeric and the second is not; with two numeric fields the first is the word (`1<TAB>70533` is the digit token `1` with count `70533`) |
| `*.bigrams` | `w1<TAB>w2<TAB>count`; also accepts `w1 w2 count`, `count w1 w2` and `w1 w2` (count `1`) |

Loading rules:

- Words are folded to lowercase and Latin diacritics are mapped to ASCII
  (`Zürich` → `zurich`, `naïve` → `naive`). Non-Latin scripts are kept in the
  input but are never splittable.
- Only `[a-z0-9]` words take part in splitting; everything else is dropped.
- All `*.txt` files are merged before `-min_count` filtering, so a word
  spread over several sources survives when its summed count does.
- All `*.bigrams` files are merged the same way, then filtered by
  `-min_count` and `-max_len`.
- If a directory has no `*.bigrams` file, scoring falls back to unigrams.

### Shipped models

| File | Contents |
| --- | --- |
| `dicts/en.txt` | 559,936 Latin-script words (English plus other Latin-script languages), folded to ASCII |
| `dicts/en.bigrams` | 1,105,638 word pairs |

The vocabulary deliberately mixes languages. A spell may combine words from
different sources; that is a feature for international domain data, but it
means a candidate can be grammatical in one language and odd in another.

### Warm cache

The loaders write `.words.cache` and `.bigrams.cache` next to the sources.
A warm start reads them instead of parsing the text files. The cache records
a fingerprint of every source file (name, size, mtime), the loader parameters
and a CRC32 of the payload; a changed source, changed flag, corrupted file or
format version falls back to the text parse and rewrites the cache. Writes are
best-effort: a read-only directory simply never gets a cache. Delete both
files to force a cold rebuild.

### Adding a language

`tools/fetchdicts` downloads public frequency lists, romanizes non-Latin
scripts and calibrates counts:

```sh
go run ./tools/fetchdicts -lang ru -romanize cyrillic \
  -url https://raw.githubusercontent.com/hermitdave/FrequencyWords/master/content/2018/ru/ru_50k.txt \
  -min_count 2 -scale_total 12000000 -out dicts/ru.txt

go run ./tools/fetchdicts -lang ru -romanize cyrillic \
  -corpus ru.sentences.txt -min_bigram_count 3
```

`-scale_total` matters: every `*.txt` count is summed into one total, so an
unscaled source with large raw counts would drown the existing model. For a
Latin-script language omit `-romanize`; diacritics are folded automatically.
Dataset suggestions, transliteration tools and licenses are catalogued in
[SOURCES.md](SOURCES.md).

### Rebuilding the shipped models

The original frequency lists used to build the shipped models are not
redistributed with the repository; only the merged `dicts/en.txt` and
`dicts/en.bigrams` are shipped. To rebuild from your own lists, pass every
source with `-src`; counts are summed before filtering. Do not feed the current
`dicts/en.bigrams` back as a source — counts are summed, so every pair would
double.

## How it works

For every input line:

1. **Select the column.** The line is split on tabs and the `-col`-th field is
   trimmed.
2. **Normalize separators.** A separator run is any maximal run of runes that
   is not a letter, digit or combining mark. Every run is replaced by a space
   or dropped. Up to four runs use the full cross-product; more use the fully
   exploded form, the glued form and single-removal forms, capped by
   `-max_forms`.
3. **Segment each token.** A token is folded and searched for dictionary
   words. A whole-token candidate is always kept. The search enumerates the
   best dictionary-only paths with a unigram bound, over-generates four times
   the requested candidates (the bound is not admissible once bigram scores
   re-rank paths), and adds partial paths with one unknown run when needed.
4. **Combine and re-score.** Per-token candidates are combined best-first,
   then every combination is re-scored as a whole line so bigrams across
   token boundaries count. The `split` flag is recomputed from the selected
   candidates, not inherited from a heap parent.
5. **Filter and rank.** Candidates must beat the best unsplit baseline plus
   `-min_gain` and stay within `-window` of the best candidate. Duplicates are
   removed, the result is capped by `-max_variants` and ordered by `-rank`.

### Scoring

```text
quality(w0..wn) = log P(w0) + Σ log P(wi | wi-1)
                  - word_penalty * (n - 1)
                  - Σ short_penalty(wi)
```

- `P(w) = (c(w) + 1) / (N + 1)`, where `c(w)` is the corpus count and `N` is
  the sum of all counts.
- For a pair present in the model,
  `P(wi | wi-1) = (c(wi-1, wi) + K·P(wi)) / (c(wi-1) + K)` with `K = 5`.
  An absent pair falls back to `P(wi)` under the default
  `-bigram_backoff unigram`. The `legacy` mode interpolates unseen pairs too,
  which heavily penalizes frequent left words and is kept only for comparison.
- A word missing from the dictionary scores `UnknownPerRune * runes`, with
  `UnknownPerRune = ln(0.01)`.
- `short_penalty(w) = (3 - len(w)) * short_word_penalty` for non-numeric words
  shorter than 3; digit tokens are exempt.

### Guardrails

| Limit | Flag | Purpose |
| --- | --- | --- |
| token length | `-max_token_len` | prevents exponential search on long glued strings |
| candidates per token | `-max_token` | bounds the per-token candidate list |
| search steps per token | `-max_nodes` | hard budget for dictionary search |
| unknown run length | `-max_unknown` | bounds the unknown run in partial paths |
| words per candidate | `-max_words` | bounds candidate word count |
| forms per line | `-max_forms` | bounds the separator cross-product |
| score gap | `-window`, `-min_gain` | drops weak alternatives before the cap |
| rows per line | `-max_variants` | bounds the output |

`run` streams input through a worker pool but writes output in input order,
so the TSV is deterministic for a given input, dictionary and flag set.

## Performance

Measured on an Intel Xeon E5-2630 @ 2.30 GHz, Windows, Go 1.27.5, with the
shipped `dicts/` and `testdata/list.full` (2000-line benchmark sample):

| Workload | Result |
| --- | --- |
| warm startup on an empty input | ~0.48 s |
| 40,000 lines with default flags → 93,354 rows | ~2.5 s (warm cache) |
| `BenchmarkProcessLine` | ~151 µs/line, ~46.9 KB/line, ~354 allocs/line |
| `BenchmarkSegmentOnly` | ~39 µs/line, ~12.6 KB/line, ~101 allocs/line |

The quality pass deliberately spends more time on candidate generation and
re-scoring than a unigram-only splitter. `-max_variants`, `-max_forms` and
`-max_token` are the cheapest knobs when throughput matters. Reproduce with:

```sh
go test -bench Benchmark -benchmem -run '^$' .
```

## Development

```sh
gofumpt -l .              # must print nothing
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

Coverage is kept at or above 80 % for application packages and at or above
90 % for the dictionary-data package; the CI workflow runs formatting, vet,
race tests, coverage, `govulncheck` and `gosec`, and uploads `coverage.out`.
Quality is tracked by a small hand-labelled corpus:

```sh
go test -run TestEvalCorpus -v .
```

On the shipped model it currently reports **top-1 29/31 (93.5 %)** and
**top-5 29/31 (93.5 %)**. The two known misses are `socialmedia` (the known
whole word wins over `social media`) and `24hours` (needs an optional
digit-letter boundary rule). The test fails if either metric drops below 90 %.

The golden regression gate is:

```sh
go test -run TestGoldenListFull .
```

It runs the whole pipeline over `testdata/list.full` with `defaultRunConfig()`
(`-max_variants 20`, not the CLI default of 8) and compares the SHA-256 of the
TSV. An output-affecting change must update the hash deliberately and explain
why in the test comment. When dictionary parsing, folding or filtering
changes, bump `cacheVersion` in `internal/dict/cache.go`; warm caches otherwise
keep the old semantics.

The repository uses [Conventional Commits](https://www.conventionalcommits.org/)
and [Semantic Versioning](https://semver.org/). Releases are tagged `vX.Y.Z`
and their binaries are built with:

```sh
go build -trimpath -ldflags "-s -w -X main.version=vX.Y.Z" -o spell_splitter .
```

### Layout

```text
main.go                 CLI dispatch, usage, version
run.go                  `run` flags and validation
pipeline.go             worker pool, ordered writer, TSV rendering
line.go                 per-line baseline, filtering, ranking, confidence
dictcmd.go              makedict / makebigrams
internal/text           folding, rune classes, Glue
internal/dict           unigram/bigram models, parsers, cache
internal/segment        options, candidate ranking, search, combined output
internal/fileutil       shared line scanning and atomic writes
tools/fetchdicts        download / transliterate / scale external sources
dicts/                  shipped word and bigram models
SOURCES.md              external dataset catalogue and licenses
```

An earlier Linux/aspell prototype is not part of this repository and is not
needed to build or run `spell_splitter`.

## Contributing

Issues and pull requests are welcome. Keep changes focused, add or update a
test for every behavior change, and run the development commands above before
opening a PR. By contributing you agree that your changes are licensed under
the MIT license.

If you use the project and want to support its development, star the
repository and share the domains or spell patterns where the ranking can be
improved.

## License and attribution

The code is released under the [MIT License](LICENSE). The shipped word and
bigram models are derived from external frequency data; see
[SOURCES.md](SOURCES.md) for datasets, attribution requirements and the
CC-BY-SA obligations that apply when a derived `dicts/` is redistributed.
Keep a `NOTICE` file next to `dicts/` when you add a source.
