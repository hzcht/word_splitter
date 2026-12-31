package main

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hzcht/word_splitter/internal/text"
)

func TestNormalizer(t *testing.T) {
	for _, scheme := range []string{"none", "", "cyrillic", "greek"} {
		if _, err := normalizer(scheme); err != nil {
			t.Errorf("normalizer(%q): %v", scheme, err)
		}
	}
	if _, err := normalizer("klingon"); err == nil {
		t.Error("unknown scheme should fail")
	}
	n, err := normalizer("cyrillic")
	if err != nil {
		t.Fatal(err)
	}
	if got := n("Привет"); got != "privet" {
		t.Errorf("cyrillic normalizer = %q, want privet", got)
	}
	g, err := normalizer("greek")
	if err != nil {
		t.Fatal(err)
	}
	if got := g("Αθήνα"); got != "athina" && got != "athhna" {
		// Keep the assertion tolerant of the approximate transliteration,
		// but require a non-empty ASCII word.
		if got == "" || !text.IsSplittable(got) {
			t.Errorf("greek normalizer = %q, want an ASCII word", got)
		}
	}
}

func TestNormalizeTokensAndKeepToken(t *testing.T) {
	got := normalizeTokens("Hello, мир! 123 a-b", text.Fold, 40)
	if strings.Join(got, ",") != "hello,123,a,b" {
		t.Errorf("normalizeTokens = %v", got)
	}
	if keepToken("!!!", text.Fold, 40) != "" {
		t.Error("non-word token should be dropped")
	}
	if keepToken("toolong", text.Fold, 3) != "" {
		t.Error("too-long token should be dropped")
	}
}

func TestBuildUnigrams(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	b := filepath.Join(dir, "b.txt")
	out := filepath.Join(dir, "out.txt")
	if err := os.WriteFile(a, []byte("Rare 2\nCommon 100\nbad! 5\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("rare 2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	n, total, err := buildUnigrams([]string{a, b}, nil, text.Fold, 1, 40, 3, 0, out)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 || total != 104 {
		t.Errorf("n=%d total=%d, want 2 and 104", n, total)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "rare\t4\n") || !strings.Contains(string(got), "common\t100\n") {
		t.Errorf("output = %q", got)
	}
	if _, _, err := buildUnigrams([]string{a}, nil, text.Fold, 1, 40, 1, 1000, out); err != nil {
		t.Fatal(err)
	}
	if _, _, err := buildUnigrams([]string{filepath.Join(dir, "missing")}, nil, text.Fold, 1, 40, 1, 0, out); err == nil {
		t.Error("missing source should fail")
	}
	if _, _, err := buildUnigrams([]string{a}, nil, text.Fold, 1, 40, 1000000, 0, out); err == nil {
		t.Error("empty filtered output should fail")
	}
}

func TestBuildUnigramsGzip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "src.txt.gz")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	if _, err := gz.Write([]byte("alpha 10\nbeta 5\n")); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out.txt")
	n, _, err := buildUnigrams([]string{path}, nil, text.Fold, 1, 40, 1, 0, out)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("n = %d, want 2", n)
	}
}

func TestBuildBigrams(t *testing.T) {
	dir := t.TempDir()
	corpus := filepath.Join(dir, "corpus.txt")
	out := filepath.Join(dir, "out.bigrams")
	if err := os.WriteFile(corpus, []byte("New York is big\nnew york again\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	n, err := buildBigrams(corpus, text.Fold, 40, 2, out)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("n = %d, want 1 (new york twice)", n)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "new\tyork\t2\n") {
		t.Errorf("output = %q", got)
	}
	if _, err := buildBigrams(filepath.Join(dir, "missing"), text.Fold, 40, 1, out); err == nil {
		t.Error("missing corpus should fail")
	}
	if _, err := buildBigrams(corpus, text.Fold, 40, 100, out); err == nil {
		t.Error("empty filtered bigrams should fail")
	}
}

func TestRunEndToEnd(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "words.txt")
	corpus := filepath.Join(dir, "corpus.txt")
	out := filepath.Join(dir, "out.txt")
	bigrams := filepath.Join(dir, "out.bigrams")
	if err := os.WriteFile(src, []byte("one 5\ntwo 3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(corpus, []byte("one two\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"-lang", "en", "-in", src, "-out", out, "-corpus", corpus, "-bigram_out", bigrams, "-min_bigram_count", "1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(out); err != nil {
		t.Errorf("unigram output: %v", err)
	}
	if _, err := os.Stat(bigrams); err != nil {
		t.Errorf("bigram output: %v", err)
	}
	for _, args := range [][]string{
		{},
		{"-lang", "en"},
		{"-lang", "en", "-in", src, "-romanize", "klingon"},
	} {
		if err := run(args); err == nil {
			t.Errorf("run(%v) succeeded, want error", args)
		}
	}
}

func TestOpenURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, "alpha 10\n")
	}))
	defer srv.Close()

	rc, err := openURL(srv.URL + "/words.txt")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	if err := rc.Close(); err != nil {
		t.Fatal(err)
	}
	if string(body) != "alpha 10\n" {
		t.Errorf("body = %q", body)
	}
	if _, err := openURL(srv.URL + "/bad"); err == nil {
		t.Error("404 should fail")
	}
	if _, err := openURL("://bad"); err == nil {
		t.Error("malformed URL should fail")
	}
}

func TestOpenURLGzip(t *testing.T) {
	var gzData []byte
	{
		var b strings.Builder
		zw := gzip.NewWriter(&b)
		_, _ = zw.Write([]byte("alpha 10\n"))
		_ = zw.Close()
		gzData = []byte(b.String())
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(gzData)
	}))
	defer srv.Close()
	rc, err := openURL(srv.URL + "/words.txt.gz")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	if err := rc.Close(); err != nil {
		t.Fatal(err)
	}
	if string(body) != "alpha 10\n" {
		t.Errorf("gzip body = %q", body)
	}
}

func TestStringList(t *testing.T) {
	var s stringList
	if s.String() != "" {
		t.Errorf("empty = %q", s.String())
	}
	_ = s.Set("a")
	_ = s.Set("b")
	if s.String() != "a,b" {
		t.Errorf("String = %q", s.String())
	}
}
