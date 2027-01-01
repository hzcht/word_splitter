package segment

import "strings"

// Candidate is one way of spelling out a token (or a whole line).
type Candidate struct {
	Words []string
	Score float64
	// spell caches the rendered "words joined by space" form to avoid
	// repeated strings.Join calls when the same candidate is inspected
	// multiple times (dedup, output rendering, confidence).
	spell string
	// Split reports whether the token was actually broken into several
	// words, as opposed to being kept whole.
	Split bool
}

// String renders the candidate as a spell. When the candidate was built by
// finalize, Combine or partialPaths, c.spell already holds the rendered form
// and is reused; hand-built candidates fall back to strings.Join.
func (c Candidate) String() string {
	if c.spell != "" {
		return c.spell
	}
	return strings.Join(c.Words, " ")
}

// setSpell stores the rendered spell form for reuse.
func (c *Candidate) setSpell(s string) {
	c.spell = s
}

// Compare orders candidates from best to worst: higher score first, then
// fewer words, then a longer shortest word, then lexicographic order. The
// tie-breakers make the output deterministic and prefer the more readable
// spelling when the probabilistic model cannot separate two candidates.
func Compare(a, b Candidate) int {
	if a.Score > b.Score {
		return -1
	}
	if a.Score < b.Score {
		return 1
	}
	if len(a.Words) != len(b.Words) {
		return len(a.Words) - len(b.Words)
	}
	as, bs := shortestWord(a.Words), shortestWord(b.Words)
	if as != bs {
		return bs - as
	}
	for i := 0; i < len(a.Words) && i < len(b.Words); i++ {
		if a.Words[i] < b.Words[i] {
			return -1
		}
		if a.Words[i] > b.Words[i] {
			return 1
		}
	}
	return 0
}

func shortestWord(words []string) int {
	best := 0
	for _, w := range words {
		if best == 0 || len(w) < best {
			best = len(w)
		}
	}
	return best
}
