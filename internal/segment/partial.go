package segment

import (
	"sort"
	"strings"
)

// bestPrefixes computes up to k best dictionary-only covers of every prefix
// of the token, by unigram score, in one forward pass. The old implementation
// called enumDict once per prefix and spent O(n*MaxNodes) work; this is
// O(edges*k log k).
func (s *Segmenter) bestPrefixes(tab edgeTable, n, k int) [][]pathItem {
	pre := make([][]pathItem, n+1)
	pre[0] = []pathItem{{score: 0}}
	for i := 0; i < n; i++ {
		if len(pre[i]) == 0 {
			continue
		}
		for ei := tab.starts[i]; ei < tab.starts[i+1]; ei++ {
			e := tab.edges[ei]
			for _, p := range pre[i] {
				words := make([]string, len(p.words)+1)
				copy(words, p.words)
				words[len(p.words)] = e.word
				pre[e.j] = addPath(pre[e.j], pathItem{words: words, score: p.score + e.logp}, k)
			}
		}
	}
	return pre
}

// bestSuffixes is the backward counterpart of bestPrefixes.
func (s *Segmenter) bestSuffixes(tab edgeTable, n, k int) [][]pathItem {
	suf := make([][]pathItem, n+1)
	suf[n] = []pathItem{{score: 0}}
	for i := n - 1; i >= 0; i-- {
		for ei := tab.starts[i]; ei < tab.starts[i+1]; ei++ {
			e := tab.edges[ei]
			for _, q := range suf[e.j] {
				words := make([]string, len(q.words)+1)
				words[0] = e.word
				copy(words[1:], q.words)
				suf[i] = addPath(suf[i], pathItem{words: words, score: e.logp + q.score}, k)
			}
		}
	}
	return suf
}

// addPath inserts p into the best-k list, keeping it sorted best first.
func addPath(list []pathItem, p pathItem, k int) []pathItem {
	list = append(list, p)
	sort.SliceStable(list, func(i, j int) bool { return list[i].score > list[j].score })
	if len(list) > k {
		list = list[:k]
	}
	return list
}

// partialPaths enumerates up to k segmentations carrying exactly one unknown
// run; the text around the run is covered by dictionary words.
func (s *Segmenter) partialPaths(tab edgeTable, t string, k int) []Candidate {
	n := len(t)
	if n < 2 || k <= 0 {
		return nil
	}
	pre := s.bestPrefixes(tab, n, 2)
	suf := s.bestSuffixes(tab, n, 2)

	var out []Candidate
	for a := 0; a <= n; a++ {
		if len(pre[a]) == 0 {
			continue
		}
		for b := a + 1; b <= n && b-a <= s.Opt.MaxUnknownLen; b++ {
			if len(suf[b]) == 0 {
				continue
			}
			for _, p := range pre[a] {
				for _, q := range suf[b] {
					words := make([]string, 0, len(p.words)+len(q.words)+1)
					words = append(words, p.words...)
					words = append(words, t[a:b])
					words = append(words, q.words...)
					if len(words) > s.Opt.MaxWords {
						continue
					}
					spell := strings.Join(words, " ")
					out = append(out, Candidate{Words: words, Split: len(words) > 1, spell: spell})
				}
			}
		}
	}

	for i := range out {
		out[i].Score = s.score(out[i].Words)
	}
	sort.SliceStable(out, func(i, j int) bool { return Compare(out[i], out[j]) < 0 })
	if len(out) > k {
		out = out[:k]
	}
	return out
}
