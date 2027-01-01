package wordsplitter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testWords = `the 1000000
your 100000
bis 300000
new 200000
york 150000
`

const testBigrams = "new\tyork\t100000\n"

func writeTestDict(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "en.txt"), []byte(testWords), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "en.bigrams"), []byte(testBigrams), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestNewAndSplit(t *testing.T) {
	dir := writeTestDict(t)
	sp, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer sp.Close()

	results, err := sp.Split("newyork")
	if err != nil {
		t.Fatalf("Split: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("Split returned no results")
	}
	// First result should be the as-is row.
	if results[0].Spell != "newyork" || results[0].Source != "asis" {
		t.Errorf("first result = %+v, want as-is newyork", results[0])
	}
	// Should contain the split form.
	found := false
	for _, r := range results {
		if r.Spell == "new york" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("split form 'new york' missing from %+v", results)
	}
}

func TestSplitEmpty(t *testing.T) {
	dir := writeTestDict(t)
	sp, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	results, err := sp.Split("")
	if err != nil {
		t.Fatalf("Split empty: %v", err)
	}
	if results != nil {
		t.Errorf("Split empty = %v, want nil", results)
	}

	results, err = sp.Split("   ")
	if err != nil {
		t.Fatalf("Split whitespace: %v", err)
	}
	if results != nil {
		t.Errorf("Split whitespace = %v, want nil", results)
	}
}

func TestSplitColumn(t *testing.T) {
	dir := writeTestDict(t)
	sp, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	results, err := sp.SplitColumn("label\tnewyork", 2)
	if err != nil {
		t.Fatalf("SplitColumn: %v", err)
	}
	if len(results) == 0 || results[0].Input != "newyork" {
		t.Errorf("SplitColumn input = %+v, want newyork", results)
	}

	if _, err := sp.SplitColumn("onlyone", 2); err == nil {
		t.Error("SplitColumn missing column should fail")
	}
}

func TestSplitMissingDict(t *testing.T) {
	if _, err := New("/nonexistent/dicts"); err == nil {
		t.Error("New with missing dict dir should fail")
	}
}

func TestOptions(t *testing.T) {
	dir := writeTestDict(t)
	sp, err := New(dir, WithMaxVariants(1), WithWordPenalty(5.0))
	if err != nil {
		t.Fatalf("New with options: %v", err)
	}

	results, err := sp.Split("newyork")
	if err != nil {
		t.Fatalf("Split: %v", err)
	}
	if len(results) > 1 {
		t.Errorf("WithMaxVariants(1) returned %d results, want at most 1", len(results))
	}
}

func TestBigramBackoffInvalid(t *testing.T) {
	dir := writeTestDict(t)
	if _, err := New(dir, WithBigramBackoff("bogus")); err == nil {
		t.Error("WithBigramBackoff bogus should fail")
	}
}

func TestConcurrentSplit(t *testing.T) {
	dir := writeTestDict(t)
	sp, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			_, _ = sp.Split("newyork")
			done <- true
		}()
	}
	for i := 0; i < 10; i++ {
		<-done
	}
}

// spellNames returns the spells of results for concise error messages.
func spellNames(results []Result) []string {
	names := make([]string, len(results))
	for i, r := range results {
		names[i] = r.Spell
	}
	return names
}

var _ = strings.Join
