package dict

import (
	"fmt"
	"math"
	"path/filepath"
	"sort"

	"github.com/hzcht/word_splitter/internal/text"
)

type Words struct {
	count  map[string]wordStat
	total  int64
	maxLen int
}

// wordStat keeps a word's corpus count and its log probability in one map
// entry, so a lookup is a single hash instead of two.
type wordStat struct {
	count int64
	logp  float64
}

// LoadWords reads every "*.txt" file in dir as a "word [count]" list and
// merges them into a single vocabulary. The merge happens first: a word
// spread over several files with a small count survives minCount when its
// merged count does. The vocabulary deliberately mixes languages, so a spell
// may combine words from different files.
//
// Counts are streamed straight into the model and the minCount filter runs on
// the merged totals, so no second "raw" map is needed.
func LoadWords(dir string, minWord, minCount int) (*Words, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.txt"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("no *.txt dictionaries in %s", dir)
	}

	fp := fingerprint(files)
	if body, ok := readCache(dir, wordsCacheFile); ok {
		if w, ok := readWordsCache(body, minWord, minCount, fp); ok {
			return w, nil
		}
	}

	w := &Words{count: make(map[string]wordStat, sizeHint(files, 12))}
	for _, f := range files {
		if err := readFile(f, func(line string) {
			word, count := ParseWordCount(line)
			if word == "" {
				return
			}
			word = text.Fold(word)
			if len(word) < minWord || !text.IsSplittable(word) {
				return
			}
			st := w.count[word]
			st.count += int64(count)
			w.count[word] = st
		}); err != nil {
			return nil, err
		}
	}

	for word, st := range w.count {
		if st.count < int64(minCount) {
			delete(w.count, word)
			continue
		}
		w.total += st.count
		if len(word) > w.maxLen {
			w.maxLen = len(word)
		}
	}
	if w.total == 0 {
		return nil, fmt.Errorf("no words loaded from %s", dir)
	}
	total := float64(w.total + 1)
	for word, st := range w.count {
		st.logp = logProb(st.count, total)
		w.count[word] = st
	}
	saveCache(dir, wordsCacheFile, wordsCache(w, minWord, minCount, fp))
	return w, nil
}

// logProb is the smoothed log probability of a word with the given count
// over the summed corpus total. The text load path and the cache path share
// it so both produce bit-identical values.
func logProb(count int64, total float64) float64 {
	return math.Log(float64(count+1) / total)
}

// Lookup returns the corpus count of word.
func (w *Words) Lookup(word string) (int64, bool) {
	st, ok := w.count[word]
	return st.count, ok
}

// LogProb returns the smoothed log probability of word.
func (w *Words) LogProb(word string) (float64, bool) {
	st, ok := w.count[word]
	return st.logp, ok
}

// MaxLen is the length of the longest known word.
func (w *Words) MaxLen() int { return w.maxLen }

// Len is the number of distinct words.
func (w *Words) Len() int { return len(w.count) }

// Total is the sum of all corpus counts.
func (w *Words) Total() int { return int(w.total) }
