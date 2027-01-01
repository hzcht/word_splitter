package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hzcht/word_splitter/internal/run"
)

func writeTestDict(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "en.txt"), []byte(runTestWords), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "en.bigrams"), []byte(runTestBigrams), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestDispatch(t *testing.T) {
	if err := dispatch([]string{"help"}); err != nil {
		t.Errorf("help: %v", err)
	}
	if err := dispatch([]string{"version"}); err != nil {
		t.Errorf("version: %v", err)
	}
	if err := dispatch(nil); err == nil {
		t.Error("no command should fail")
	}
	if err := dispatch([]string{"bogus"}); err == nil {
		t.Error("unknown command should fail")
	}
	if err := dispatch([]string{"makedict"}); err == nil {
		t.Error("makedict without flags should fail")
	}
}

func TestUsageContainsFlags(t *testing.T) {
	var buf bytes.Buffer
	usage(&buf)
	text := buf.String()
	for _, flag := range []string{
		"-in", "-out", "-dicts", "-col", "-max_variants", "-max_forms",
		"-max_token", "-max_nodes", "-max_unknown", "-max_token_len",
		"-max_words", "-word_penalty", "-short_word_penalty", "-min_gain",
		"-window", "-bigram_backoff", "-score", "-rank", "-no_asis",
		"-format", "-quiet", "-min_word", "-max_len", "-min_count",
		"-workers",
	} {
		if !strings.Contains(text, flag) {
			t.Errorf("usage() missing flag %q", flag)
		}
	}
}

func TestCmdRunEndToEnd(t *testing.T) {
	dictDir := writeTestDict(t)
	dir := t.TempDir()
	inPath := filepath.Join(dir, "in.txt")
	outPath := filepath.Join(dir, "out.tsv")
	if err := os.WriteFile(inPath, []byte("newyork\n\nku-ra\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cmdRun([]string{
		"-in", inPath, "-out", outPath, "-dicts", dictDir,
		"-workers", "2", "-score", "-rank", "quality",
	}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	if !strings.Contains(text, "newyork\tnew york\t") {
		t.Errorf("output missing split row:\n%s", text)
	}
	if strings.Contains(text, "newyork\tnewyork\tasis\t") == false {
		t.Errorf("output missing as-is row with score columns:\n%s", text)
	}
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if n := len(strings.Split(line, "\t")); n != 5 {
			t.Fatalf("row has %d columns, want 5: %q", n, line)
		}
	}
}

func TestCmdRunValidation(t *testing.T) {
	dictDir := writeTestDict(t)
	inPath := filepath.Join(t.TempDir(), "in.txt")
	if err := os.WriteFile(inPath, []byte("newyork\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := [][]string{
		{},
		{"-in", inPath, "-dicts", dictDir, "-max_variants", "0"},
		{"-in", inPath, "-dicts", dictDir, "-max_words", "0"},
		{"-in", inPath, "-dicts", dictDir, "-word_penalty", "-1"},
		{"-in", inPath, "-dicts", dictDir, "-short_word_penalty", "-1"},
		{"-in", inPath, "-dicts", dictDir, "-window", "-1"},
		{"-in", inPath, "-dicts", dictDir, "-rank", "nope"},
		{"-in", inPath, "-dicts", dictDir, "-bigram_backoff", "nope"},
		{"-in", inPath, "-dicts", dictDir, "-format", "xml"},
	}
	for _, args := range cases {
		if err := cmdRun(args); err == nil {
			t.Errorf("cmdRun(%v) succeeded, want an error", args)
		}
	}
	if err := cmdRun([]string{"-in", filepath.Join(t.TempDir(), "missing"), "-dicts", dictDir}); err == nil {
		t.Error("missing input should fail")
	}
	if err := cmdRun([]string{"-in", inPath, "-out", inPath, "-dicts", dictDir}); err == nil {
		t.Error("the same input and output path must not truncate the input")
	}
}

func TestOpenInOut(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f.txt")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	in, err := run.OpenIn(path)
	if err != nil {
		t.Fatal(err)
	}
	_ = in.Close()
	if _, err := run.OpenIn(filepath.Join(dir, "missing")); err == nil {
		t.Error("missing input should fail")
	}
	if _, err := run.OpenIn("-"); err != nil {
		t.Errorf("stdin open: %v", err)
	}
	out, closeOut, err := run.OpenOut(filepath.Join(dir, "out.txt"))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = out.Write([]byte("x"))
	if err := closeOut(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := run.OpenOut(filepath.Join(dir, "missing", "out.txt")); err == nil {
		t.Error("output in a missing directory should fail")
	}
	if out, closeOut, err := run.OpenOut("-"); err != nil || out == nil || closeOut() != nil {
		t.Errorf("stdout open: out=%v err=%v", out, err)
	}
}

func TestAppendRow(t *testing.T) {
	r := run.Row{In: "a", Spell: "b c", Src: run.SrcSplit, Quality: -1.2345, Confidence: 0.5}
	plain := string(appendRow(nil, r, false))
	if plain != "a\tb c\tsplit\n" {
		t.Fatalf("plain row = %q", plain)
	}
	scored := string(appendRow(nil, r, true))
	if strings.Count(scored, "\t") != 4 || !strings.Contains(scored, "-1.234") || !strings.Contains(scored, "0.5000") {
		t.Fatalf("scored row = %q", scored)
	}
}

func TestAppendJSONRow(t *testing.T) {
	r := run.Row{In: "a", Spell: "b c", Src: run.SrcSplit, Quality: -1.2345, Confidence: 0.5}
	plain := string(appendJSONRow(nil, r, false))
	if plain != "{\"input\":\"a\",\"spell\":\"b c\",\"source\":\"split\"}\n" {
		t.Fatalf("plain JSON row = %q", plain)
	}
	scored := string(appendJSONRow(nil, r, true))
	if !json.Valid([]byte(strings.TrimSpace(scored))) || !strings.Contains(scored, "\"quality\":-1.2345") {
		t.Fatalf("scored JSON row = %q", scored)
	}
}

func TestCmdRunJSONFormat(t *testing.T) {
	dictDir := writeTestDict(t)
	dir := t.TempDir()
	inPath := filepath.Join(dir, "in.txt")
	outPath := filepath.Join(dir, "out.jsonl")
	if err := os.WriteFile(inPath, []byte("newyork\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cmdRun([]string{"-in", inPath, "-out", outPath, "-dicts", dictDir, "-format", "json", "-score", "-quiet"}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(got)), "\n")
	if len(lines) == 0 {
		t.Fatal("empty JSONL output")
	}
	for _, line := range lines {
		if !json.Valid([]byte(line)) {
			t.Errorf("invalid JSONL line: %q", line)
		}
	}
	if !strings.Contains(string(got), `"spell":"new york"`) {
		t.Errorf("JSONL output missing split: %s", got)
	}
}

func TestCompareRowsAndConfidence(t *testing.T) {
	rows := []run.Row{
		{Spell: "b", Quality: -1},
		{Spell: "a", Quality: -1},
	}
	rows[0], rows[1] = rows[1], rows[0]
	if run.CompareRows(run.Row{Quality: 1}, run.Row{Quality: 0}) >= 0 {
		t.Error("higher quality must sort first")
	}
	if run.CompareRows(run.Row{Spell: "a b", Quality: 1}, run.Row{Spell: "c", Quality: 1}) <= 0 {
		t.Error("fewer words must sort first on a tie")
	}
	if run.CompareRows(run.Row{Spell: "b", Quality: 1}, run.Row{Spell: "a", Quality: 1}) <= 0 {
		t.Error("lexicographic tie-break failed")
	}
	run.AssignConfidence(nil)
	run.AssignConfidence(rows)
	if rows[0].Confidence <= 0 || rows[1].Confidence <= 0 {
		t.Errorf("confidence not positive: %+v", rows)
	}
}

func TestProcessLineRankAndNoAsis(t *testing.T) {
	seg := newTestSegmenter(t)
	cfg := run.DefaultConfig()
	cfg.Rank = "quality"
	rows, _ := run.ProcessLine("newyork", seg, cfg)
	if len(rows) == 0 || rows[0].Spell != "new york" {
		t.Fatalf("rank quality first = %v", spells(rows))
	}
	cfg.NoAsis = true
	rows, _ = run.ProcessLine("newyork", seg, cfg)
	for _, r := range rows {
		if r.Src == run.SrcAsIs || r.Spell == "newyork" {
			t.Errorf("no_asis emitted %+v", r)
		}
	}
}

func TestCmdMakeDict(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	b := filepath.Join(dir, "b.txt")
	out := filepath.Join(dir, "out.txt")
	if err := os.WriteFile(a, []byte("rare\t2\ncommon\t100\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("rare\t2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cmdMakeDict([]string{"-out", out, "-src", a, "-src", b, "-min_count", "3"}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	if !strings.Contains(text, "rare\t4\n") || !strings.Contains(text, "common\t100\n") {
		t.Fatalf("makedict output = %q", text)
	}
	if err := cmdMakeDict(nil); err == nil {
		t.Error("makedict without flags should fail")
	}
	if err := cmdMakeDict([]string{"-out", out, "-src", filepath.Join(dir, "missing")}); err == nil {
		t.Error("missing source should fail")
	}
	empty := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(empty, []byte("x\t1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cmdMakeDict([]string{"-out", out, "-src", empty, "-min_count", "5"}); err == nil {
		t.Error("empty filtered result should fail")
	}
}

func TestCmdMakeBigrams(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	b := filepath.Join(dir, "b.txt")
	out := filepath.Join(dir, "out.bigrams")
	if err := os.WriteFile(a, []byte("new york 2\nnew york 3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("credit card 4\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cmdMakeBigrams([]string{"-out", out, "-src", a, "-src", b, "-min_count", "3"}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	if !strings.Contains(text, "new\tyork\t5\n") || !strings.Contains(text, "credit\tcard\t4\n") {
		t.Fatalf("makebigrams output = %q", text)
	}
	if err := cmdMakeBigrams(nil); err == nil {
		t.Error("makebigrams without flags should fail")
	}
	if err := cmdMakeBigrams([]string{"-out", out, "-src", filepath.Join(dir, "missing")}); err == nil {
		t.Error("missing source should fail")
	}
	empty := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(empty, []byte("new york 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cmdMakeBigrams([]string{"-out", out, "-src", empty, "-min_count", "5"}); err == nil {
		t.Error("empty filtered result should fail")
	}
}

func TestStringList(t *testing.T) {
	var s stringList
	if s.String() != "" {
		t.Errorf("empty String = %q", s.String())
	}
	if err := s.Set("a"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("b"); err != nil {
		t.Fatal(err)
	}
	if s.String() != "a,b" {
		t.Errorf("String = %q", s.String())
	}
}
