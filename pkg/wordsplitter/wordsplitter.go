// Package wordsplitter is the public API of spell_splitter: it turns glued
// domain/keyword "spells" into ranked, human-readable word forms.
//
// Use New to create a Splitter backed by the dictionaries in a directory,
// then Split one string at a time. The package is safe for concurrent use
// once constructed: Split does not mutate the Splitter.
package wordsplitter

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hzcht/word_splitter/internal/dict"
	"github.com/hzcht/word_splitter/internal/run"
	"github.com/hzcht/word_splitter/internal/segment"
)

// Result is one candidate spelling for an input spell.
type Result struct {
	// Input is the original input string.
	Input string
	// Spell is the candidate word form.
	Spell string
	// Source is how the spell was produced: asis, sep, split or partial.
	Source string
	// Quality is the model score (higher is better).
	Quality float64
	// Confidence is a softmax-normalised score relative to other results
	// for the same input.
	Confidence float64
}

// Option configures a Splitter.
type Option func(*splitter) error

// WithMinWordLen sets the shortest dictionary word considered.
func WithMinWordLen(n int) Option {
	return func(s *splitter) error {
		s.opts.MinWordLen = n
		return nil
	}
}

// WithMaxWordLen sets the longest dictionary word considered.
func WithMaxWordLen(n int) Option {
	return func(s *splitter) error {
		s.opts.MaxWordLen = n
		return nil
	}
}

// WithMaxTokenLen sets the length beyond which a token is not split.
func WithMaxTokenLen(n int) Option {
	return func(s *splitter) error {
		s.opts.MaxTokenLen = n
		return nil
	}
}

// WithMaxVariants sets the maximum number of results per input.
func WithMaxVariants(n int) Option {
	return func(s *splitter) error {
		s.cfg.MaxVariants = n
		return nil
	}
}

// WithWordPenalty sets the penalty per extra word boundary.
func WithWordPenalty(p float64) Option {
	return func(s *splitter) error {
		s.opts.WordPenalty = p
		return nil
	}
}

// WithShortWordPenalty sets the penalty per missing letter of a short word.
func WithShortWordPenalty(p float64) Option {
	return func(s *splitter) error {
		s.opts.ShortWordPenalty = p
		return nil
	}
}

// WithBigramBackoff selects the unseen-pair rule: "unigram" or "legacy".
func WithBigramBackoff(mode string) Option {
	return func(s *splitter) error {
		if mode != "unigram" && mode != "legacy" {
			return fmt.Errorf("bigram_backoff must be unigram or legacy, got %q", mode)
		}
		s.opts.BigramBackoff = mode
		return nil
	}
}

// splitter holds the loaded dictionaries and the segmenter.
type splitter struct {
	uni  *dict.Words
	bi   *dict.Bigrams
	seg  *segment.Segmenter
	opts segment.Options
	cfg  run.Config
}

// New creates a Splitter backed by the dictionaries in dir.
//
// dir is searched as-is; if it does not exist, New looks next to the
// executable (useful for unpacked release archives). Pass options to tune
// the segmentation model.
func New(dir string, opts ...Option) (*Splitter, error) {
	resolved, err := run.ResolveDictDir(dir)
	if err != nil {
		return nil, err
	}

	uni, err := dict.LoadWords(resolved, 1, 1)
	if err != nil {
		return nil, fmt.Errorf("loading words from %s: %w", resolved, err)
	}
	bi, err := dict.LoadBigrams(resolved, 1, 40)
	if err != nil {
		return nil, fmt.Errorf("loading bigrams from %s: %w", resolved, err)
	}

	options := segment.DefaultOptions()
	s := &splitter{
		uni:  uni,
		bi:   bi,
		opts: options,
		cfg:  run.DefaultConfig(),
	}
	for _, o := range opts {
		if err := o(s); err != nil {
			return nil, err
		}
	}
	s.seg = segment.New(uni, bi, s.opts)
	return &Splitter{s: s}, nil
}

// Splitter splits spells into ranked word forms.
type Splitter struct {
	s *splitter
}

// Split processes one input string and returns ranked results. An empty or
// whitespace-only input returns an empty slice with no error.
//
// Results are ordered: the as-is row first (unless disabled via options),
// then ranked candidates by score. Use WithMaxVariants to cap the count.
func (sp *Splitter) Split(text string) ([]Result, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, nil
	}

	rows, skipped := run.ProcessLine(text, sp.s.seg, sp.s.cfg)
	if skipped {
		return nil, nil
	}

	out := make([]Result, 0, len(rows))
	for _, r := range rows {
		out = append(out, Result{
			Input:      r.In,
			Spell:      r.Spell,
			Source:     r.Src,
			Quality:    r.Quality,
			Confidence: r.Confidence,
		})
	}
	return out, nil
}

// SplitColumn processes one tab-separated line, extracting the col-th field
// (1-based) as the spell. It returns an error if the column is missing or
// empty.
func (sp *Splitter) SplitColumn(line string, col int) ([]Result, error) {
	key, ok := run.Column(line, col)
	if !ok {
		return nil, errors.New("wordsplitter: column not found or empty")
	}
	return sp.Split(key)
}

// Example demonstrates the public API.
func ExampleNew() {
	sp, err := New("dicts")
	if err != nil {
		panic(err)
	}
	results, _ := sp.Split("newyork")
	for _, r := range results {
		println(r.Spell, r.Source)
	}
	_ = results
}

func (sp *Splitter) Close() error { return nil }
