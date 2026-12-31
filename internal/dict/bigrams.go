package dict

import (
	"math"
	"path/filepath"
	"sort"

	"github.com/hzcht/word_splitter/internal/text"
)

type pairRec struct {
	w1, w2 string
	c      int64
}

// bpair is one (right word, count) entry inside a group.
type bpair struct {
	w2 string
	c  int64
}

// Bigrams is a case-folded bigram word model.
//
// Pairs are kept in one flat slice, grouped by left word and sorted by right
// word inside each group; a small map points from the left word to its group.
// Only one map is built (one entry per distinct left word, ~50k for the
// shipped model) instead of a map per left word, which makes loading several
// times cheaper while Cond stays one hash lookup plus a short binary search.
type Bigrams struct {
	index map[string]int32 // left word -> group id
	start []int32          // first pair of group g
	end   []int32          // one past the last pair of group g
	total []int64          // summed count of the left word
	pairs []bpair          // all groups concatenated
}

// LoadBigrams reads every "*.bigrams" file in dir as a
// "w1<TAB>w2<TAB>count" list. It returns nil when the directory holds no
// bigram file or when nothing survives minCount.
func LoadBigrams(dir string, minCount int, maxLen int) (*Bigrams, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.bigrams"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, nil
	}
	sort.Strings(files)

	fp := fingerprint(files)
	if body, ok := readCache(dir, bigramsCacheFile); ok {
		if b, ok := readBigramsCache(body, minCount, maxLen, fp); ok {
			return b, nil
		}
	}

	var recs []pairRec
	for _, f := range files {
		if err := readFile(f, func(line string) {
			w1, w2, count, ok := ParseBigram(line)
			if !ok {
				return
			}
			w1, w2 = text.Fold(w1), text.Fold(w2)
			if len(w1) > maxLen || len(w2) > maxLen || !text.IsSplittable(w1) || !text.IsSplittable(w2) {
				return
			}
			recs = append(recs, pairRec{w1: w1, w2: w2, c: int64(count)})
		}); err != nil {
			return nil, err
		}
	}

	// Merge duplicates and group: sort by (w1, w2), then fold each run of
	// equal pairs into one entry. The count filter runs on the merged count,
	// which is the same rule the word model applies.
	sort.Slice(recs, func(i, j int) bool {
		if recs[i].w1 != recs[j].w1 {
			return recs[i].w1 < recs[j].w1
		}
		return recs[i].w2 < recs[j].w2
	})

	b := &Bigrams{index: make(map[string]int32, len(recs)/4)}
	for i := 0; i < len(recs); {
		w1 := recs[i].w1
		group := i32of(len(b.start))
		first := i32of(len(b.pairs))
		var sum int64
		for i < len(recs) && recs[i].w1 == w1 {
			w2 := recs[i].w2
			var merged int64
			for i < len(recs) && recs[i].w1 == w1 && recs[i].w2 == w2 {
				merged += recs[i].c
				i++
			}
			if merged < int64(minCount) {
				continue
			}
			b.pairs = append(b.pairs, bpair{w2: w2, c: merged})
			sum += merged
		}
		if len(b.pairs) == int(first) {
			// Every continuation of w1 was filtered out.
			continue
		}
		b.index[w1] = group
		b.start = append(b.start, first)
		b.end = append(b.end, i32of(len(b.pairs)))
		b.total = append(b.total, sum)
	}
	if len(b.pairs) == 0 {
		saveCache(dir, bigramsCacheFile, bigramsCache(nil, minCount, maxLen, fp))
		return nil, nil
	}
	saveCache(dir, bigramsCacheFile, bigramsCache(b, minCount, maxLen, fp))
	return b, nil
}

// Cond returns log P(w2|w1) smoothed towards the unigram distribution.
// uni must return the unigram probability of a known word. A pair that is
// absent from the model falls back to that unigram probability: the model has
// nothing to say about the pair, so it must not charge a large unseen-pair
// penalty just because w1 is frequent.
func (b *Bigrams) Cond(w1, w2 string, uni func(string) float64) float64 {
	c, left, ok := b.lookup(w1, w2)
	if !ok || c == 0 {
		return math.Log(uni(w2))
	}
	// Interpolated: (c(w1,w2) + K*p(w2)) / (c(w1) + K)
	const k = 5.0
	return math.Log((float64(c) + k*uni(w2)) / (float64(left) + k))
}

// CondLegacy is the pre-backoff-fix conditional probability, kept behind
// -bigram_backoff legacy for comparison. It interpolates every pair, including
// unseen ones, towards the unigram distribution with a fixed K.
func (b *Bigrams) CondLegacy(w1, w2 string, uni func(string) float64) float64 {
	c, left, _ := b.lookup(w1, w2)
	const k = 5.0
	return math.Log((float64(c) + k*uni(w2)) / (float64(left) + k))
}

// lookup finds the count of the pair and the total count of its left word.
// ok reports whether the left word has a group at all; c is zero for a
// missing pair inside an existing group.
func (b *Bigrams) lookup(w1, w2 string) (c, left int64, ok bool) {
	if b == nil {
		return 0, 0, false
	}
	g, ok := b.index[w1]
	if !ok {
		return 0, 0, false
	}
	lo, hi := int(b.start[g]), int(b.end[g])
	left = b.total[g]
	// Binary search the right word inside the group.
	for lo < hi {
		m := int(uint(lo+hi) >> 1)
		if b.pairs[m].w2 < w2 {
			lo = m + 1
		} else {
			hi = m
		}
	}
	if lo < int(b.end[g]) && b.pairs[lo].w2 == w2 {
		c = b.pairs[lo].c
	}
	return c, left, true
}

// Len is the number of distinct bigrams.
func (b *Bigrams) Len() int { return len(b.pairs) }
