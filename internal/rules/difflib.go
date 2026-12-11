package rules

import "sort"

// sequenceMatcher is a faithful port of Python's difflib.SequenceMatcher
// (isjunk=None, autojunk=True) operating on runes. thefuck's suggestions are
// ranked by it, so matching its exact scores and tie-breaking is what makes
// dafuq's candidate order identical to thefuck's.
type sequenceMatcher struct {
	a, b       []rune
	b2j        map[rune][]int
	fullbcount map[rune]int
	matching   int // cached sum of matching block sizes; -1 = unknown
}

func newMatcher() *sequenceMatcher { return &sequenceMatcher{matching: -1} }

func (s *sequenceMatcher) setSeq1(a string) { s.a = []rune(a); s.matching = -1 }

func (s *sequenceMatcher) setSeq2(b string) {
	s.b = []rune(b)
	s.matching = -1
	s.fullbcount = nil
	s.b2j = map[rune][]int{}
	for i, e := range s.b {
		s.b2j[e] = append(s.b2j[e], i)
	}
	n := len(s.b)
	if n >= 200 {
		ntest := n/100 + 1
		for e, idx := range s.b2j {
			if len(idx) > ntest {
				delete(s.b2j, e)
			}
		}
	}
}

func (s *sequenceMatcher) findLongestMatch(alo, ahi, blo, bhi int) (int, int, int) {
	besti, bestj, bestsize := alo, blo, 0
	j2len := map[int]int{}
	for i := alo; i < ahi; i++ {
		newj2len := map[int]int{}
		for _, j := range s.b2j[s.a[i]] {
			if j < blo {
				continue
			}
			if j >= bhi {
				break
			}
			k := j2len[j-1] + 1
			newj2len[j] = k
			if k > bestsize {
				besti, bestj, bestsize = i-k+1, j-k+1, k
			}
		}
		j2len = newj2len
	}
	// No junk (isjunk=None), but popular elements were dropped from b2j, so
	// extend the match over equal neighbours exactly like CPython does.
	for besti > alo && bestj > blo && s.a[besti-1] == s.b[bestj-1] {
		besti, bestj, bestsize = besti-1, bestj-1, bestsize+1
	}
	for besti+bestsize < ahi && bestj+bestsize < bhi && s.a[besti+bestsize] == s.b[bestj+bestsize] {
		bestsize++
	}
	return besti, bestj, bestsize
}

func (s *sequenceMatcher) matches() int {
	if s.matching >= 0 {
		return s.matching
	}
	type q struct{ alo, ahi, blo, bhi int }
	queue := []q{{0, len(s.a), 0, len(s.b)}}
	total := 0
	for len(queue) > 0 {
		x := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		i, j, k := s.findLongestMatch(x.alo, x.ahi, x.blo, x.bhi)
		if k > 0 {
			total += k
			if x.alo < i && x.blo < j {
				queue = append(queue, q{x.alo, i, x.blo, j})
			}
			if i+k < x.ahi && j+k < x.bhi {
				queue = append(queue, q{i + k, x.ahi, j + k, x.bhi})
			}
		}
	}
	s.matching = total
	return total
}

func calcRatio(matches, length int) float64 {
	if length == 0 {
		return 1.0
	}
	return 2.0 * float64(matches) / float64(length)
}

func (s *sequenceMatcher) ratio() float64 {
	return calcRatio(s.matches(), len(s.a)+len(s.b))
}

func (s *sequenceMatcher) quickRatio() float64 {
	if s.fullbcount == nil {
		s.fullbcount = map[rune]int{}
		for _, e := range s.b {
			s.fullbcount[e]++
		}
	}
	avail := map[rune]int{}
	matches := 0
	for _, e := range s.a {
		numb, ok := avail[e]
		if !ok {
			numb = s.fullbcount[e]
		}
		avail[e] = numb - 1
		if numb > 0 {
			matches++
		}
	}
	return calcRatio(matches, len(s.a)+len(s.b))
}

func (s *sequenceMatcher) realQuickRatio() float64 {
	la, lb := len(s.a), len(s.b)
	return calcRatio(min(la, lb), la+lb)
}

// SimilarityRatio returns difflib.SequenceMatcher(a=a, b=b).ratio().
func SimilarityRatio(a, b string) float64 {
	m := newMatcher()
	m.setSeq2(b)
	m.setSeq1(a)
	return m.ratio()
}

// DifflibCloseMatches is difflib.get_close_matches(word, possibilities, n, cutoff).
func DifflibCloseMatches(word string, possibilities []string, n int, cutoff float64) []string {
	if n <= 0 {
		return nil
	}
	type scored struct {
		score float64
		x     string
	}
	var res []scored
	m := newMatcher()
	m.setSeq2(word)
	for _, x := range possibilities {
		m.setSeq1(x)
		if m.realQuickRatio() >= cutoff && m.quickRatio() >= cutoff && m.ratio() >= cutoff {
			res = append(res, scored{m.ratio(), x})
		}
	}
	// heapq.nlargest(n, [(score, x)]) == sorted(desc)[:n]; ties compare x.
	sort.SliceStable(res, func(i, j int) bool {
		if res[i].score != res[j].score {
			return res[i].score > res[j].score
		}
		return res[i].x > res[j].x
	})
	if len(res) > n {
		res = res[:n]
	}
	out := make([]string, len(res))
	for i, r := range res {
		out[i] = r.x
	}
	return out
}
