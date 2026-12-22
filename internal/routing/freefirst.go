// 9RouterX — source port and modifications by https://github.com/yanstd888/
package routing

import (
	"cmp"
	"sort"
	"time"
)

// FreeCandidate is one routing candidate as the free-family strategies weigh
// it: what a million tokens cost there and how long its quota window has left.
// Priced false means the gateway has no price for the model; HasWindow false
// means the provider reports no window. Ported from the subset of magpie's
// Seat that FreeFirst, FreeExpiring and FreeCheapest read.
type FreeCandidate struct {
	Priced    bool
	CostPer1M float64
	HasWindow bool
	ResetIn   time.Duration
}

// freeCandidate reports whether a candidate costs nothing. An unpriced
// candidate is not free: a missing price is not a zero one.
func freeCandidate(c FreeCandidate) bool { return c.Priced && c.CostPer1M == 0 }

// freeSplit partitions candidates into free and paid indices, each keeping
// the listed order.
func freeSplit(cands []FreeCandidate) (free, paid []int) {
	free = make([]int, 0, len(cands))
	paid = make([]int, 0, len(cands))
	for i, c := range cands {
		if freeCandidate(c) {
			free = append(free, i)
		} else {
			paid = append(paid, i)
		}
	}
	return free, paid
}

// freeExpiry is when a candidate's window is lost, to the hour like magpie's
// soonerLost. ok=false when the provider told no window.
func freeExpiry(c FreeCandidate) (time.Duration, bool) {
	if !c.HasWindow {
		return 0, false
	}
	d := c.ResetIn.Truncate(time.Hour)
	if d < 0 {
		d = 0
	}
	return d, true
}

// freeSooner compares two candidates by window: soonest first, one that tells
// no window after those that do, 0 when alike.
func freeSooner(a, b FreeCandidate) int {
	x, xok := freeExpiry(a)
	y, yok := freeExpiry(b)
	switch {
	case !xok && !yok:
		return 0
	case !xok:
		return 1
	case !yok:
		return -1
	}
	return cmp.Compare(x, y)
}

// freeSoonestFirst sorts indices by freeSooner, stably.
func freeSoonestFirst(cands []FreeCandidate, idx []int) {
	sort.SliceStable(idx, func(i, j int) bool {
		return freeSooner(cands[idx[i]], cands[idx[j]]) < 0
	})
}

// OrderFreeFirst spends what costs nothing before what spends a
// subscription's allowance: the free candidates in their listed order, then
// the paid ones in theirs. Ported from magpie's FreeFirst.
func OrderFreeFirst(cands []FreeCandidate) []int {
	free, paid := freeSplit(cands)
	return append(free, paid...)
}
