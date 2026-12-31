package segment

import (
	"math"
	"sort"
)

type pathItem struct {
	words []string
	score float64
}

// enumDict enumerates up to k complete dictionary segmentations of t[lo:hi]
// from the token's prebuilt edge table, best first, spending at most budget
// search steps. Accepted paths copy their words into ar. It returns nil when
// k <= 0 or the range is empty.
func (s *Segmenter) enumDict(tab edgeTable, ar *wordArena, lo, hi, k, budget int) []pathItem {
	if k <= 0 || lo >= hi {
		return nil
	}
	n := hi - lo

	// best[i] bounds the score of any continuation from relative position i,
	// taking both dictionary words and one unknown word into account. The
	// unigram sum is only an optimistic heuristic once bigram scores replace
	// unigram scores: a seen bigram can be higher than its unigram. Callers
	// over-generate (see Segment) so a path pruned here can still be found.
	best := make([]float64, n+1)
	best[n] = 0
	for i := n - 1; i >= 0; i-- {
		p := lo + i
		v := math.Inf(-1)
		for ei := tab.starts[p]; ei < tab.starts[p+1]; ei++ {
			e := tab.edges[ei]
			if e.j > hi {
				break // edges are sorted by end position
			}
			if c := e.logp + best[e.j-lo]; c > v {
				v = c
			}
		}
		for j := i + 1; j <= n && j-i <= s.Opt.MaxUnknownLen; j++ {
			if c := s.unknownScore(j-i) + best[j]; c > v {
				v = c
			}
		}
		best[i] = v
	}

	res := &pathHeap{k: k}
	words := make([]string, 0, 16)
	stopped := false

	// rec walks dictionary edges; the pathHeap keeps the best k while the
	// threshold prunes branches that cannot reach it.
	var rec func(i int, score float64)
	rec = func(i int, score float64) {
		if stopped {
			return
		}
		if i == n {
			// Replicates pathHeap.add's acceptance test: a path that cannot
			// enter the heap never pays for copying its words.
			if len(res.items) < res.k || score > res.items[0].score {
				res.add(pathItem{words: ar.put(words), score: score})
			}
			return
		}
		if score+best[i] < res.threshold() {
			return
		}
		p := lo + i
		for ei := tab.starts[p]; ei < tab.starts[p+1]; ei++ {
			e := tab.edges[ei]
			if e.j > hi {
				break
			}
			if budget <= 0 {
				stopped = true
				return
			}
			budget--
			words = append(words, e.word)
			rec(e.j-lo, score+e.logp)
			words = words[:len(words)-1]
		}
	}
	rec(0, 0)
	return res.sorted()
}

// wordArena hands out copies of word sequences as sub-slices of chunked
// backing arrays. Accepted search paths share the chunks instead of each
// allocating their own words slice; chunks stay alive as long as any holder
// references them, and nothing ever writes through the handed-out slices
// (they are capped to their length for that reason).
type wordArena struct {
	chunks [][]string
	used   int
}

func (a *wordArena) put(words []string) []string {
	n := len(words)
	if len(a.chunks) == 0 || cap(a.chunks[len(a.chunks)-1])-a.used < n {
		size := 16
		if n > size {
			size = n
		}
		a.chunks = append(a.chunks, make([]string, size))
		a.used = 0
	}
	cur := a.chunks[len(a.chunks)-1]
	out := cur[a.used : a.used+n : a.used+n]
	copy(out, words)
	a.used += n
	return out
}

// pathHeap keeps the k best paths; the worst of them stays at the root.
//
// This is a hand-rolled binary min-heap (root = lowest score) rather than
// container/heap, which boxes every push/pop through `any` and dominates the
// per-token allocation count. The sift order matches container/heap exactly.
type pathHeap struct {
	items []pathItem
	k     int
}

func (h *pathHeap) push(p pathItem) {
	h.items = append(h.items, p)
	i := len(h.items) - 1
	for i > 0 {
		parent := (i - 1) / 2
		if h.items[i].score >= h.items[parent].score {
			break
		}
		h.items[i], h.items[parent] = h.items[parent], h.items[i]
		i = parent
	}
}

func (h *pathHeap) pop() pathItem {
	n := len(h.items) - 1
	h.items[0], h.items[n] = h.items[n], h.items[0]
	it := h.items[n]
	h.items = h.items[:n]
	h.down(0)
	return it
}

func (h *pathHeap) down(i int) {
	n := len(h.items)
	for {
		left, right := 2*i+1, 2*i+2
		small := i
		if left < n && h.items[left].score < h.items[small].score {
			small = left
		}
		if right < n && h.items[right].score < h.items[small].score {
			small = right
		}
		if small == i {
			return
		}
		h.items[i], h.items[small] = h.items[small], h.items[i]
		i = small
	}
}

func (h *pathHeap) add(p pathItem) {
	if h.k <= 0 {
		return
	}
	if len(h.items) < h.k {
		h.push(p)
		return
	}
	if p.score > h.items[0].score {
		h.pop()
		h.push(p)
	}
}

// threshold is the score of the worst kept path; -Inf while the heap is not
// full, which disables pruning.
func (h *pathHeap) threshold() float64 {
	if h.k <= 0 || len(h.items) < h.k {
		return math.Inf(-1)
	}
	return h.items[0].score
}

func (h *pathHeap) sorted() []pathItem {
	out := append([]pathItem(nil), h.items...)
	sort.Slice(out, func(i, j int) bool { return out[i].score > out[j].score })
	return out
}
