package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/hzcht/word_splitter/internal/dict"
	"github.com/hzcht/word_splitter/internal/run"
	"github.com/hzcht/word_splitter/internal/segment"
)

const runTestWords = `the 1000000
your 100000
bis 300000
new 200000
york 150000
ku 5000
ra 6000
or 300000
glass 50000
b 100
is 500
`

const runTestBigrams = "new\tyork\t100000\n"

func newTestSegmenter(t *testing.T) *segment.Segmenter {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "en.txt"), []byte(runTestWords), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "en.bigrams"), []byte(runTestBigrams), 0o644); err != nil {
		t.Fatal(err)
	}
	uni, err := dict.LoadWords(dir, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	bi, err := dict.LoadBigrams(dir, 1, 40)
	if err != nil {
		t.Fatal(err)
	}
	return segment.New(uni, bi, segment.DefaultOptions())
}

func spells(rows []run.Row) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.Spell
	}
	return out
}

func hasSpell(rows []run.Row, want string) bool {
	for _, r := range rows {
		if r.Spell == want {
			return true
		}
	}
	return false
}

func TestProcessLineGluedTokenHasSplits(t *testing.T) {
	seg := newTestSegmenter(t)
	rows, skipped := run.ProcessLine("newyork", seg, run.DefaultConfig())
	if skipped {
		t.Fatal("line should not be skipped")
	}
	if len(rows) == 0 || rows[0].Src != run.SrcAsIs || rows[0].Spell != "newyork" {
		t.Fatalf("first row must be the as-is spell, got %v", spells(rows))
	}
	if !hasSpell(rows, "new york") {
		t.Errorf("glued token produced no splits: %v", spells(rows))
	}
}

func TestProcessLineSeparators(t *testing.T) {
	seg := newTestSegmenter(t)
	rows, _ := run.ProcessLine("ku-ra", seg, run.DefaultConfig())
	if !hasSpell(rows, "kura") {
		t.Errorf("missing glued form %q in %v", "kura", spells(rows))
	}
	if !hasSpell(rows, "ku ra") {
		t.Errorf("missing exploded form %q in %v", "ku ra", spells(rows))
	}
}

func TestProcessLineColumn(t *testing.T) {
	seg := newTestSegmenter(t)
	cfg := run.DefaultConfig()
	cfg.Col = 2
	rows, skipped := run.ProcessLine("label\tnewyork", seg, cfg)
	if skipped {
		t.Fatal("line should not be skipped")
	}
	for _, r := range rows {
		if r.In != "newyork" {
			t.Errorf("input key = %q, want %q", r.In, "newyork")
		}
	}
}

func TestProcessLineSkips(t *testing.T) {
	seg := newTestSegmenter(t)
	if _, skipped := run.ProcessLine("   ", seg, run.DefaultConfig()); !skipped {
		t.Error("a blank line should be skipped")
	}
	cfg := run.DefaultConfig()
	cfg.Col = 3
	if _, skipped := run.ProcessLine("onlyone", seg, cfg); !skipped {
		t.Error("a line without the requested column should be skipped")
	}
}

func TestProcessLineMaxVariants(t *testing.T) {
	seg := newTestSegmenter(t)
	cfg := run.DefaultConfig()
	cfg.MaxVariants = 2
	rows, _ := run.ProcessLine("yourbis", seg, cfg)
	if len(rows) > 2 {
		t.Errorf("got %d rows, want at most 2", len(rows))
	}
}

func TestProcessLineSourceLabels(t *testing.T) {
	seg := newTestSegmenter(t)
	rows, _ := run.ProcessLine("newyork", seg, run.DefaultConfig())
	src := map[string]string{}
	for _, r := range rows {
		src[r.Spell] = r.Src
	}
	if src["newyork"] != run.SrcAsIs {
		t.Errorf("as-is row source = %q", src["newyork"])
	}
	if src["new york"] != run.SrcSplit {
		t.Errorf("all-known split source = %q, want %q", src["new york"], run.SrcSplit)
	}
}

func TestProcessLineDigitTokenCountsAsKnown(t *testing.T) {
	seg := newTestSegmenter(t)
	rows, _ := run.ProcessLine("0new", seg, run.DefaultConfig())
	for _, r := range rows {
		if r.Spell == "0 new" {
			if r.Src != run.SrcSplit {
				t.Errorf("0 new source = %q, want %q", r.Src, run.SrcSplit)
			}
			return
		}
	}
	t.Fatalf("0new produced no 0 new row: %v", spells(rows))
}

func TestRunPipelineOrderAndCounts(t *testing.T) {
	seg := newTestSegmenter(t)
	var buf strings.Builder
	c, err := runPipeline(strings.NewReader("aaa\nbbb\nccc\n"), &buf, seg, run.DefaultConfig(), 4)
	if err != nil {
		t.Fatal(err)
	}
	if c.lines != 3 {
		t.Errorf("lines = %d, want 3", c.lines)
	}
	got := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	want := []string{"aaa\taaa\tasis", "bbb\tbbb\tasis", "ccc\tccc\tasis"}
	if len(got) != len(want) {
		t.Fatalf("got %d output lines %v, want %d", len(got), got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestRunPipelineSkips(t *testing.T) {
	seg := newTestSegmenter(t)
	var buf strings.Builder
	cfg := run.DefaultConfig()
	cfg.Col = 2
	c, err := runPipeline(strings.NewReader("ok\tnewyork\nbad\n"), &buf, seg, cfg, 2)
	if err != nil {
		t.Fatal(err)
	}
	if c.skipped != 1 {
		t.Errorf("skipped = %d, want 1", c.skipped)
	}
}

func TestRunPipelineWriterError(t *testing.T) {
	seg := newTestSegmenter(t)
	_, err := runPipeline(strings.NewReader("newyork\n"), errWriter{}, seg, run.DefaultConfig(), 1)
	if err == nil {
		t.Fatal("expected the write error to propagate")
	}
}

type errWriter struct{}

func (errWriter) Write(p []byte) (int, error) { return 0, errors.New("boom") }

// TestGoldenListFull runs the whole pipeline over the canonical input list
// with the default flags and checks the SHA-256 of the output. It is the
// regression gate for every change that can affect output: loaders, scoring,
// search order, heap implementations. Update the constant deliberately (and
// say why) whenever an output change is intended.
//
// testdata/list.full is a committed copy of the canonical 80,047-line list;
// the test fails rather than skips when the fixture or shipped models are
// missing, so it also guards a fresh clone.
func TestGoldenListFull(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "list.full"))
	if err != nil {
		t.Fatalf("testdata/list.full: %v", err)
	}
	defer func() { _ = f.Close() }()

	uni, err := dict.LoadWords("dicts", 1, 1)
	if err != nil {
		t.Fatalf("dicts: %v", err)
	}
	bi, err := dict.LoadBigrams("dicts", 1, 40)
	if err != nil {
		t.Fatalf("bigrams: %v", err)
	}
	opts := segment.DefaultOptions()
	opts.MaxWordLen = 40 // mirrors the -max_len default of the run command
	seg := segment.New(uni, bi, opts)

	h := sha256.New()
	if _, err := runPipeline(f, h, seg, run.DefaultConfig(), runtime.NumCPU()); err != nil {
		t.Fatal(err)
	}
	// Re-baselined for the quality pass: unseen bigrams fall back to the
	// unigram probability, splits pay -word_penalty and -short_word_penalty,
	// and candidates use deterministic readability tie-breakers.
	const want = "39c64ec5ee17046f38dc949507183ce434ed1a5090273b6a71f0fc692dbd32df"
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		t.Errorf("golden output hash mismatch:\n got  %s\n want %s", got, want)
	}
}
