package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hzcht/word_splitter/internal/dict"
	"github.com/hzcht/word_splitter/internal/segment"
)

// TestEvalCorpus measures top-1 and top-5 accuracy on the small hand-labelled
// corpus in testdata/eval.tsv. The corpus is intentionally tiny and stable:
// it documents the quality bar in CI and gives contributors a target to
// improve, rather than pretending to be a representative benchmark.
func TestEvalCorpus(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "eval.tsv"))
	if err != nil {
		t.Fatalf("testdata/eval.tsv: %v", err)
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
	opts.MaxWordLen = 40
	seg := segment.New(uni, bi, opts)
	cfg := defaultRunConfig()
	cfg.noAsis = true
	cfg.maxVariants = 8

	var total, top1, top5 int
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			t.Fatalf("bad eval row %q", line)
		}
		in, want := parts[0], parts[1]
		rows, skipped := processLine(in, seg, cfg)
		if skipped {
			t.Fatalf("eval input %q was skipped", in)
		}
		total++
		if len(rows) > 0 && rows[0].spell == want {
			top1++
		}
		for i, r := range rows {
			if i >= 5 {
				break
			}
			if r.spell == want {
				top5++
				break
			}
		}
		if len(rows) == 0 || rows[0].spell != want {
			t.Logf("miss: %s -> want %q, got %v", in, want, spells(rows))
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if total == 0 {
		t.Fatal("eval corpus is empty")
	}
	t.Logf("eval: top-1 %d/%d (%.1f%%), top-5 %d/%d (%.1f%%)",
		top1, total, 100*float64(top1)/float64(total),
		top5, total, 100*float64(top5)/float64(total))
	if top1*10 < total*9 {
		t.Errorf("top-1 accuracy %d/%d is below 90%%", top1, total)
	}
	if top5*10 < total*9 {
		t.Errorf("top-5 accuracy %d/%d is below 90%%", top5, total)
	}
}
