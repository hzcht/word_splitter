// Package run holds the shared line-processing logic used by both the CLI
// (package main) and the public wordsplitter API. Keeping it here avoids an
// import cycle: main imports internal/run, and wordsplitter imports it too.
package run

import (
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hzcht/word_splitter/internal/segment"
	"github.com/hzcht/word_splitter/internal/text"
)

// Spell sources reported in the third output column.
const (
	SrcAsIs    = "asis"    // the line as it came in
	SrcSep     = "sep"     // separators normalized, nothing split
	SrcSplit   = "split"   // every word is in the dictionary
	SrcPartial = "partial" // at least one word is not in the dictionary
)

// Config holds the run-time knobs for processing one line.
type Config struct {
	// Col is the 1-based input column holding the spell.
	Col int
	// MaxForms is the max separator forms per input line.
	MaxForms int
	// MaxVariants is the max rows per input line.
	MaxVariants int
	// MinGain drops candidates below the best unsplit form by less than this.
	MinGain float64
	// Window keeps candidates within this score of the best candidate.
	Window float64
	// Score appends quality and confidence columns.
	Score bool
	// NoAsis omits the as-is row.
	NoAsis bool
	// Rank is the row order: asis|quality.
	Rank string
	// Format is the output format: tsv|json|jsonl.
	Format string
	// Quiet suppresses progress and summary on stderr.
	Quiet bool
}

// DefaultConfig returns the configuration used by the CLI run command.
func DefaultConfig() Config {
	return Config{
		Col:         1,
		MaxForms:    8,
		MaxVariants: 8,
		MinGain:     0,
		Window:      6.0,
		Score:       false,
		NoAsis:      false,
		Rank:        "asis",
		Format:      "tsv",
		Quiet:       true,
	}
}

// Row is one output row for a processed input line.
type Row struct {
	In         string
	Spell      string
	Src        string
	Quality    float64
	Confidence float64
}

// ProcessLine turns one input line into its spell rows. The boolean reports
// whether the line was skipped because it had no usable column.
func ProcessLine(raw string, seg *segment.Segmenter, cfg Config) ([]Row, bool) {
	key, ok := Column(raw, cfg.Col)
	if !ok {
		return nil, true
	}

	folded := text.Fold(key)

	base := seg.WholeScoreFolded(folded)
	if glued := text.Glue(key); glued != "" {
		if q := seg.WholeScoreFolded(text.Fold(glued)); q > base {
			base = q
		}
	}

	rows := make([]Row, 0, cfg.MaxVariants)
	if !cfg.NoAsis {
		rows = append(rows, Row{In: key, Spell: key, Src: SrcAsIs, Quality: base})
	}

	forms := segment.Forms(key, cfg.MaxForms)
	if len(forms) == 0 {
		forms = []string{key}
	}

	var pool []segment.Candidate
	for _, form := range forms {
		tokens := strings.Fields(text.Fold(form))
		if len(tokens) == 0 {
			continue
		}
		sets := make([][]segment.Candidate, 0, len(tokens))
		for _, tok := range tokens {
			sets = append(sets, seg.SegmentFolded(tok))
		}
		pool = append(pool, seg.Combine(sets, cfg.MaxVariants)...)
	}
	slices.SortFunc(pool, segment.Compare)

	best := math.Inf(-1)
	for _, cand := range pool {
		if cand.Score > best {
			best = cand.Score
		}
	}

	seen := make(map[string]bool, len(pool)+1)
	if !cfg.NoAsis {
		seen[key] = true
	}
	for _, cand := range pool {
		if len(rows) >= cfg.MaxVariants {
			break
		}
		if cand.Score < base+cfg.MinGain {
			continue
		}
		if best > math.Inf(-1) && cand.Score < best-cfg.Window {
			continue
		}
		spell := cand.String()
		if seen[spell] {
			continue
		}
		seen[spell] = true
		rows = append(rows, Row{
			In:      key,
			Spell:   spell,
			Src:     SourceOf(cand, seg),
			Quality: cand.Score,
		})
	}

	if cfg.Rank == "quality" {
		slices.SortStableFunc(rows, CompareRows)
	}
	AssignConfidence(rows)
	return rows, false
}

// Column returns the trimmed col-th tab-separated field of raw.
func Column(raw string, col int) (string, bool) {
	start := 0
	for i := 1; i < col; i++ {
		j := strings.IndexByte(raw[start:], '\t')
		if j < 0 {
			return "", false
		}
		start += j + 1
	}
	end := strings.IndexByte(raw[start:], '\t')
	if end >= 0 {
		raw = raw[start : start+end]
	} else {
		raw = raw[start:]
	}
	key := strings.TrimSpace(raw)
	return key, key != ""
}

// SourceOf labels how a candidate was produced.
func SourceOf(cand segment.Candidate, seg *segment.Segmenter) string {
	if !cand.Split {
		return SrcSep
	}
	for _, w := range cand.Words {
		if _, ok := seg.Uni.Lookup(w); !ok && !text.IsDigits(w) {
			return SrcPartial
		}
	}
	return SrcSplit
}

// CompareRows orders rows for -rank quality.
func CompareRows(a, b Row) int {
	if a.Quality > b.Quality {
		return -1
	}
	if a.Quality < b.Quality {
		return 1
	}
	aw, bw := len(strings.Fields(a.Spell)), len(strings.Fields(b.Spell))
	if aw != bw {
		return aw - bw
	}
	return strings.Compare(a.Spell, b.Spell)
}

// AssignConfidence turns the quality scores of one input line into a softmax
// confidence. The numbers are relative to the alternatives on that line, not
// calibrated probabilities.
func AssignConfidence(rows []Row) {
	if len(rows) == 0 {
		return
	}
	maxQ := rows[0].Quality
	for _, r := range rows[1:] {
		if r.Quality > maxQ {
			maxQ = r.Quality
		}
	}
	var sum float64
	for i := range rows {
		rows[i].Confidence = math.Exp(rows[i].Quality - maxQ)
		sum += rows[i].Confidence
	}
	if sum == 0 {
		return
	}
	for i := range rows {
		rows[i].Confidence /= sum
	}
}

// ResolveDictDir finds the shipped models when the default relative "dicts"
// directory is not under the current working directory. This lets an unpacked
// release archive work from any working directory: the models live next to
// the executable instead.
//
// When dir is the default "dicts" and it exists neither in the working
// directory nor next to the executable, the returned error tells the caller
// to pass -dicts explicitly (for example after `go install`, which does not
// ship the models).
func ResolveDictDir(dir string) (string, error) {
	if dir != "dicts" {
		return dir, nil
	}
	if st, err := os.Stat(dir); err == nil && st.IsDir() {
		return dir, nil
	}
	if exe, err := os.Executable(); err == nil {
		next := filepath.Join(filepath.Dir(exe), "dicts")
		if st, err := os.Stat(next); err == nil && st.IsDir() {
			return next, nil
		}
	}
	return "", fmt.Errorf("dictionaries not found: no %q directory in the working directory or next to the executable; pass -dicts /path/to/dicts", dir)
}

// SamePath reports whether a and b name the same file, including through
// symlinks or differently spelled relative paths.
func SamePath(a, b string) bool {
	aa, errA := filepath.Abs(a)
	bb, errB := filepath.Abs(b)
	if errA == nil && errB == nil && filepath.Clean(aa) == filepath.Clean(bb) {
		return true
	}
	ai, errA := os.Stat(a)
	bi, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(ai, bi)
}

// OpenIn opens path for reading, or stdin when path is "-".
func OpenIn(path string) (io.ReadCloser, error) {
	if path == "-" {
		return io.NopCloser(os.Stdin), nil
	}
	// #nosec G304 -- path is an explicit CLI input flag.
	return os.Open(path)
}

// OpenOut opens path for writing, or stdout when path is "-". The returned
// closer must be called by the caller.
func OpenOut(path string) (io.Writer, func() error, error) {
	if path == "-" {
		return os.Stdout, func() error { return nil }, nil
	}
	// #nosec G304 -- path is an explicit CLI output flag.
	f, err := os.Create(path)
	if err != nil {
		return nil, nil, err
	}
	return f, f.Close, nil
}
