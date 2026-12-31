// Package segment splits glued words (spells) back into their word forms
// using the dictionaries loaded by the dict package.
package segment

import (
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/hzcht/word_splitter/internal/dict"
	"github.com/hzcht/word_splitter/internal/text"
)

// Segmenter splits tokens into words.
type Segmenter struct {
	Uni *dict.Words
	Bi  *dict.Bigrams
	Opt Options
}

// New builds a segmenter. bi may be nil, in which case only unigram
// probabilities are used. Zero-valued options fall back to defaults.
func New(uni *dict.Words, bi *dict.Bigrams, opt Options) *Segmenter {
	return &Segmenter{Uni: uni, Bi: bi, Opt: opt.withDefaults()}
}

// unknownScore scores an unknown word of l runes.
func (s *Segmenter) unknownScore(l int) float64 {
	return s.Opt.UnknownPerRune * float64(l)
}

// wordLogProb returns the log probability of a word, known or not.
func (s *Segmenter) wordLogProb(word string) float64 {
	if p, ok := s.Uni.LogProb(word); ok {
		return p
	}
	return s.unknownScore(utf8.RuneCountInString(word))
}

// uniProb is the (linear) probability of a word, used to smooth bigrams.
func (s *Segmenter) uniProb(word string) float64 {
	return math.Exp(s.wordLogProb(word))
}

// score is the quality score of a whole sequence of words:
//
//	log P(w0) + sum_i log P(wi | w(i-1))
//	- WordPenalty * (len(words)-1)
//	- short-word penalties
//
// Missing bigrams fall back to the unigram probability of wi, and missing
// words to UnknownPerRune per rune, so every candidate is compared on the
// same scale. The penalties make a split pay for every extra boundary and
// for tiny fragments such as "b" or "y".
func (s *Segmenter) score(words []string) float64 {
	if len(words) == 0 {
		return 0
	}
	total := s.wordLogProb(words[0])
	for i := 1; i < len(words); i++ {
		if s.Opt.BigramBackoff == "legacy" {
			total += s.Bi.CondLegacy(words[i-1], words[i], s.uniProb)
		} else {
			total += s.Bi.Cond(words[i-1], words[i], s.uniProb)
		}
	}
	if len(words) > 1 {
		total -= s.Opt.WordPenalty * float64(len(words)-1)
		for _, w := range words {
			total -= s.shortPenalty(w)
		}
	}
	return total
}

// WholeScore scores tok as one unsplit word. It is the baseline against
// which split candidates are filtered.
func (s *Segmenter) WholeScore(tok string) float64 {
	return s.WholeScoreFolded(text.Fold(tok))
}

// WholeScoreFolded scores an already-folded token as one unsplit word.
func (s *Segmenter) WholeScoreFolded(tok string) float64 {
	if tok == "" {
		return 0
	}
	return s.score([]string{tok})
}

// shortPenalty charges non-numeric words shorter than ShortWordLen.
func (s *Segmenter) shortPenalty(w string) float64 {
	if s.Opt.ShortWordPenalty == 0 || len(w) >= s.Opt.ShortWordLen || text.IsDigits(w) {
		return 0
	}
	return float64(s.Opt.ShortWordLen-len(w)) * s.Opt.ShortWordPenalty
}

// Segment returns the best-first candidate spellings of tok.
func (s *Segmenter) Segment(tok string) []Candidate {
	return s.SegmentFolded(text.Fold(tok))
}

// SegmentFolded returns the best-first candidate spellings of an already-folded token.
func (s *Segmenter) SegmentFolded(tok string) []Candidate {
	if tok == "" {
		return nil
	}

	whole := Candidate{Words: []string{tok}, Score: s.wordLogProb(tok)}
	cands := []Candidate{whole}
	if !text.IsSplittable(tok) || utf8.RuneCountInString(tok) > s.Opt.MaxTokenLen {
		return s.finalize(cands)
	}

	var arena wordArena
	tab := s.buildEdges(tok)
	// Over-generate dictionary paths: the unigram bound used by enumDict is
	// not admissible once bigram scores replace unigram scores, so a path
	// pruned at k can win after finalize re-scores it.
	enumK := s.Opt.MaxCandidates
	if enumK <= 64 {
		enumK *= 4
	}
	splits := s.enumDict(tab, &arena, 0, len(tok), enumK, s.Opt.MaxNodes)
	for _, p := range splits {
		cands = append(cands, Candidate{Words: p.words, Split: len(p.words) > 1})
	}
	// Partial splits always rank below the dictionary ones, so only look
	// for them when dictionary splits cannot fill the candidate list.
	if len(splits) < enumK {
		cands = append(cands, s.partialPaths(tab, tok, enumK-len(splits))...)
	}
	return s.finalize(cands)
}

// finalize scores, deduplicates, sorts and caps candidates.
func (s *Segmenter) finalize(cands []Candidate) []Candidate {
	for i := range cands {
		cands[i].Score = s.score(cands[i].Words)
	}

	seen := make(map[string]int, len(cands))
	uniq := make([]Candidate, 0, len(cands))
	for _, c := range cands {
		if len(c.Words) > s.Opt.MaxWords {
			continue
		}
		key := strings.Join(c.Words, " ")
		c.setSpell(key)
		if i, ok := seen[key]; ok {
			if c.Score > uniq[i].Score {
				uniq[i].Score = c.Score
			}
			uniq[i].Split = uniq[i].Split || c.Split
			continue
		}
		seen[key] = len(uniq)
		uniq = append(uniq, c)
	}
	sort.SliceStable(uniq, func(i, j int) bool { return Compare(uniq[i], uniq[j]) < 0 })
	if len(uniq) > s.Opt.MaxCandidates {
		uniq = uniq[:s.Opt.MaxCandidates]
	}
	return uniq
}
