package segment

import (
	"sort"
	"strconv"
	"strings"
)

// Combine enumerates combinations of per-token candidates, best first, and
// returns at most k. Every element of sets must be sorted best first.
//
// The combinations are walked in the order of their additive (per-token)
// scores; a pool of the best ones is then re-scored as whole lines so that
// bigrams spanning token boundaries are taken into account, and the top k of
// that pool is returned.
func (s *Segmenter) Combine(sets [][]Candidate, k int) []Candidate {
	if len(sets) == 0 || k <= 0 {
		return nil
	}
	for _, set := range sets {
		if len(set) == 0 {
			return nil
		}
	}

	idx := make([]int, len(sets))
	score := 0.0
	for _, set := range sets {
		score += set[0].Score
	}

	pool := 4096
	if k < 256 {
		pool = k * len(sets) * 16
	}
	if pool < 512 {
		pool = 512
	}
	if size := productSize(sets); size < pool {
		pool = size
	}

	h := &comboHeap{}
	var keyBuf []byte
	seen := map[string]bool{keyOf(idx, &keyBuf): true}
	h.push(comboItem{idx: idx, score: score})

	running := make([]Candidate, 0, min(pool, 256))
	for len(h.items) > 0 && len(running) < pool {
		it := h.pop()
		words := make([]string, 0, len(sets)+2)
		for i, ci := range it.idx {
			words = append(words, sets[i][ci].Words...)
		}
		if len(words) <= s.Opt.MaxWords {
			// Recompute Split from the selected candidates. Inheriting it
			// from the parent combination marks a whole glued token as
			// split whenever any earlier combination was split.
			split := false
			for i, ci := range it.idx {
				if sets[i][ci].Split {
					split = true
					break
				}
			}
			spell := strings.Join(words, " ")
			running = append(running, Candidate{Words: words, Split: split, spell: spell})
		}
		for i := range sets {
			if it.idx[i]+1 >= len(sets[i]) {
				continue
			}
			next := append([]int(nil), it.idx...)
			next[i]++
			key := keyOf(next, &keyBuf)
			if seen[key] {
				continue
			}
			seen[key] = true
			h.push(comboItem{
				idx:   next,
				score: it.score - sets[i][it.idx[i]].Score + sets[i][next[i]].Score,
			})
		}
	}

	for i := range running {
		running[i].Score = s.score(running[i].Words)
	}
	sort.SliceStable(running, func(i, j int) bool { return Compare(running[i], running[j]) < 0 })

	// Two different index paths always produce different Words: the number
	// of words each token contributes is fixed by the path, so equal Words
	// would force equal paths. No string-level dedup is needed here;
	// processLine dedups across forms by the rendered spell.
	out := make([]Candidate, 0, min(k, len(running)))
	for _, c := range running {
		out = append(out, c)
		if len(out) >= k {
			break
		}
	}
	return out
}

// productSize is the number of combinations in sets, saturating at 1<<31.
func productSize(sets [][]Candidate) int {
	n := 1
	for _, set := range sets {
		if len(set) == 0 {
			return 0
		}
		n *= len(set)
		if n >= 1<<31 {
			return 1 << 31
		}
	}
	return n
}

func keyOf(idx []int, buf *[]byte) string {
	*buf = (*buf)[:0]
	for _, v := range idx {
		*buf = strconv.AppendInt(*buf, int64(v), 10)
		*buf = append(*buf, ',')
	}
	return string(*buf)
}

type comboItem struct {
	idx   []int
	score float64
}

// comboHeap is a hand-rolled binary max-heap (root = highest score). It
// replaces container/heap, which boxes every push/pop in `any`; the sift
// order matches container/heap exactly.
type comboHeap struct{ items []comboItem }

func (h *comboHeap) push(c comboItem) {
	h.items = append(h.items, c)
	i := len(h.items) - 1
	for i > 0 {
		parent := (i - 1) / 2
		if h.items[i].score <= h.items[parent].score {
			break
		}
		h.items[i], h.items[parent] = h.items[parent], h.items[i]
		i = parent
	}
}

func (h *comboHeap) pop() comboItem {
	n := len(h.items) - 1
	h.items[0], h.items[n] = h.items[n], h.items[0]
	it := h.items[n]
	h.items = h.items[:n]
	h.down(0)
	return it
}

func (h *comboHeap) down(i int) {
	n := len(h.items)
	for {
		left, right := 2*i+1, 2*i+2
		best := i
		if left < n && h.items[left].score > h.items[best].score {
			best = left
		}
		if right < n && h.items[right].score > h.items[best].score {
			best = right
		}
		if best == i {
			return
		}
		h.items[i], h.items[best] = h.items[best], h.items[i]
		i = best
	}
}
