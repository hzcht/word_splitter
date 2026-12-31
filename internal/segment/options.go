package segment

import "math"

// Options tunes the segmentation search. Length and budget fields use the
// defaults when zero; scoring fields are used as given, so a zero penalty
// disables that term. Use DefaultOptions for the recommended model.
type Options struct {
	// MinWordLen is the shortest dictionary word considered.
	MinWordLen int
	// MaxWordLen is the longest dictionary word considered; 0 means "no
	// limit beyond the dictionary".
	MaxWordLen int
	// MaxTokenLen is the length beyond which a token is not split at all.
	MaxTokenLen int
	// MaxCandidates caps the number of candidates returned per token.
	MaxCandidates int
	// MaxNodes caps the search effort per token.
	MaxNodes int
	// MaxUnknownLen caps the length of an unknown run inside a token.
	MaxUnknownLen int
	// MaxWords caps the number of words in one candidate.
	MaxWords int
	// UnknownPerRune is the log probability of a single rune of a word
	// missing from the dictionary.
	UnknownPerRune float64
	// WordPenalty is subtracted once per word boundary of a multi-word
	// candidate. It is the prior against gratuitous splitting.
	WordPenalty float64
	// ShortWordPenalty is multiplied by the missing letters of every
	// non-numeric word shorter than ShortWordLen.
	ShortWordPenalty float64
	// ShortWordLen is the length below which ShortWordPenalty applies.
	ShortWordLen int
	// BigramBackoff selects the unseen-pair rule: "unigram" (default) or
	// "legacy".
	BigramBackoff string
}

// DefaultOptions returns the options used by the run command.
func DefaultOptions() Options {
	return Options{
		MinWordLen:       1,
		MaxWordLen:       0,
		MaxTokenLen:      64,
		MaxCandidates:    8,
		MaxNodes:         20000,
		MaxUnknownLen:    12,
		MaxWords:         6,
		UnknownPerRune:   math.Log(0.01),
		WordPenalty:      1.5,
		ShortWordPenalty: 2.0,
		ShortWordLen:     3,
		BigramBackoff:    "unigram",
	}
}

func (o Options) withDefaults() Options {
	def := DefaultOptions()
	if o.MinWordLen < 1 {
		o.MinWordLen = def.MinWordLen
	}
	if o.MaxTokenLen < 1 {
		o.MaxTokenLen = def.MaxTokenLen
	}
	if o.MaxCandidates < 1 {
		o.MaxCandidates = def.MaxCandidates
	}
	if o.MaxNodes < 1 {
		o.MaxNodes = def.MaxNodes
	}
	if o.MaxUnknownLen < 1 {
		o.MaxUnknownLen = def.MaxUnknownLen
	}
	if o.MaxWords < 1 {
		o.MaxWords = def.MaxWords
	}
	if o.ShortWordLen < 1 {
		o.ShortWordLen = def.ShortWordLen
	}
	if o.UnknownPerRune == 0 {
		o.UnknownPerRune = def.UnknownPerRune
	}
	if o.BigramBackoff == "" {
		o.BigramBackoff = def.BigramBackoff
	}
	return o
}
