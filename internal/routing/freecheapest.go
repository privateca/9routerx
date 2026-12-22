// 9RouterX — source port and modifications by https://github.com/yanstd888/
package routing

import "sort"

// freeSameCost reports whether two prices are the same up to a rate's
// rounding, as magpie's sameCost does.
func freeSameCost(a, b float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= 1e-6 || d <= 1e-6*max(a, b)
}

// freeCheaper compares two candidates by price: a priced one first, the
// cheapest first, prices a hair apart alike.
func freeCheaper(a, b FreeCandidate) int {
	switch {
	case a.Priced != b.Priced:
		if a.Priced {
			return -1
		}
		return 1
	case !a.Priced:
		return 0
	case !freeSameCost(a.CostPer1M, b.CostPer1M):
		if a.CostPer1M < b.CostPer1M {
			return -1
		}
		return 1
	}
	return 0
}

// OrderFreeCheapest is OrderFreeExpiring with the paid candidates by price:
// the free first, the soonest lost first, then the cheapest paid, and of those
// that cost the same the one whose window is lost soonest. Ported from
// magpie's FreeCheapest.
func OrderFreeCheapest(cands []FreeCandidate) []int {
	free, paid := freeSplit(cands)
	freeSoonestFirst(cands, free)
	sort.SliceStable(paid, func(i, j int) bool {
		a, b := cands[paid[i]], cands[paid[j]]
		if c := freeCheaper(a, b); c != 0 {
			return c < 0
		}
		return freeSooner(a, b) < 0
	})
	return append(free, paid...)
}
