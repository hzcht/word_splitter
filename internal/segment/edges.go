package segment

type edge struct {
	j    int
	logp float64
	word string
}

// edgeTable holds every dictionary edge of one token in a single flat slice
// grouped by start position: starts[p]..starts[p+1] are the edges leaving
// position p, sorted by end position. Building it once per token replaces the
// per-position (and per-prefix/suffix) allocations of edgesAt.
type edgeTable struct {
	starts []int
	edges  []edge
}

// buildEdges collects the dictionary edges of t. The vocabulary is a hash map
// rather than a prebuilt trie: a trie over the 559k shipped words costs more
// memory and startup time than the per-token map probes it replaces.
func (s *Segmenter) buildEdges(t string) edgeTable {
	n := len(t)
	maxLen := s.Opt.MaxWordLen
	if maxLen <= 0 || maxLen > s.Uni.MaxLen() {
		maxLen = s.Uni.MaxLen()
	}
	tab := edgeTable{starts: make([]int, n+1), edges: make([]edge, 0, n*4)}
	for i := 0; i < n; i++ {
		tab.starts[i] = len(tab.edges)
		m := maxLen
		if m > n-i {
			m = n - i
		}
		for l := s.Opt.MinWordLen; l <= m; l++ {
			word := t[i : i+l]
			if p, ok := s.Uni.LogProb(word); ok {
				tab.edges = append(tab.edges, edge{j: i + l, logp: p, word: word})
			}
		}
	}
	tab.starts[n] = len(tab.edges)
	return tab
}
