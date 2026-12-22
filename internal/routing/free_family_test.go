// 9RouterX — source port and modifications by https://github.com/yanstd888/
package routing

import (
	"slices"
	"testing"
	"time"
)

// The vectors below are borrowed from magpie's own free-family tests
// (internal/routes/freefirst_test.go, freeexpiring_test.go and
// freecheapest_test.go at the pinned commit). Magpie's Seat carries fields the
// FreeCandidate contract does not (Used, Spent, Credits, FreePlan, CacheCost),
// so a case is dropped when its order depends on one of those, and kept as-is
// otherwise. Mapping: a seat magpie calls free (Free or FreePlan) is a
// candidate priced at zero; a paid seat keeps its Cost; Expires becomes
// ResetIn, with HasWindow set whenever magpie told an expiry.
func freeHours(h int) time.Duration { return time.Duration(h) * time.Hour }

func TestOrderFreeFirst(t *testing.T) {
	cases := []struct {
		name  string
		cands []FreeCandidate
		want  []int
	}{
		{
			// b and d cost nothing: they go first, each where it stood
			name: "free among paid",
			cands: []FreeCandidate{
				{Priced: true, CostPer1M: 5}, {Priced: true}, {Priced: true, CostPer1M: 2}, {Priced: true},
			},
			want: []int{1, 3, 0, 2},
		},
		{
			name:  "all free",
			cands: []FreeCandidate{{Priced: true}, {Priced: true}},
			want:  []int{0, 1},
		},
		{
			name:  "none free",
			cands: []FreeCandidate{{Priced: true, CostPer1M: 3}, {Priced: true, CostPer1M: 1}, {Priced: true, CostPer1M: 2}},
			want:  []int{0, 1, 2},
		},
		{
			name:  "the last alone free",
			cands: []FreeCandidate{{Priced: true, CostPer1M: 1}, {Priced: true, CostPer1M: 2}, {Priced: true}},
			want:  []int{2, 0, 1},
		},
		{
			// a missing price is not a zero one
			name:  "unpriced is not free",
			cands: []FreeCandidate{{}, {Priced: true}},
			want:  []int{1, 0},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := OrderFreeFirst(c.cands); !slices.Equal(got, c.want) {
				t.Fatalf("order = %v, want %v", got, c.want)
			}
		})
	}
}

func TestOrderFreeExpiring(t *testing.T) {
	cases := []struct {
		name  string
		cands []FreeCandidate
		want  []int
	}{
		{
			// the paid one listed first, renewing soonest of all: it still
			// waits behind every free one, and the free go by when theirs is
			// lost. Magpie's paid order is Smart's; this contract has no Smart
			// inputs, so paid keeps its listed order (here it is alone).
			name: "free by expiry, paid last",
			cands: []FreeCandidate{
				{Priced: true, CostPer1M: 5, HasWindow: true, ResetIn: freeHours(1)},
				{Priced: true, HasWindow: true, ResetIn: freeHours(72)},
				{Priced: true, HasWindow: true, ResetIn: freeHours(20)},
				{Priced: true, HasWindow: true, ResetIn: freeHours(48)},
			},
			want: []int{2, 3, 1, 0},
		},
		{
			// a free one that tells no expiry after those that do; those
			// expiring in the same hour keep their listed order
			name: "unknown expiry and ties",
			cands: []FreeCandidate{
				{Priced: true},
				{Priced: true, HasWindow: true, ResetIn: freeHours(5) + 10*time.Minute},
				{Priced: true, HasWindow: true, ResetIn: freeHours(5)},
			},
			want: []int{1, 2, 0},
		},
		{
			// no free one: Magpie's paid order is Smart's, which this
			// contract cannot express, so the listed order is kept.
			name: "none free keeps listed order",
			cands: []FreeCandidate{
				{Priced: true, CostPer1M: 1, HasWindow: true, ResetIn: freeHours(100)},
				{Priced: true, CostPer1M: 9, HasWindow: true, ResetIn: freeHours(10)},
				{Priced: true, CostPer1M: 2, HasWindow: true, ResetIn: freeHours(1)},
			},
			want: []int{0, 1, 2},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := OrderFreeExpiring(c.cands); !slices.Equal(got, c.want) {
				t.Fatalf("order = %v, want %v", got, c.want)
			}
		})
	}
}

func TestOrderFreeCheapest(t *testing.T) {
	// Magpie's vector minus free-spent and paid-spent: the contract carries no
	// used-up signal. The rest maps as described above.
	cands := []FreeCandidate{
		{Priced: true, CostPer1M: 15, HasWindow: true, ResetIn: freeHours(1)},        // dear
		{Priced: true, CostPer1M: 3, HasWindow: true, ResetIn: freeHours(90)},        // same-late
		{Priced: true, HasWindow: true, ResetIn: freeHours(72)},                      // free-late
		{HasWindow: true, ResetIn: freeHours(2)},                                     // unpriced
		{Priced: true, CostPer1M: 3 + 1e-9, HasWindow: true, ResetIn: freeHours(20)}, // same-soon
		{Priced: true, HasWindow: true, ResetIn: freeHours(20)},                      // free-soon
		{Priced: true, CostPer1M: 3},                                                 // same-untold
		{Priced: true, CostPer1M: 0.6},                                               // cheapest
	}
	want := []int{5, 2, 7, 4, 1, 6, 0, 3}
	if got := OrderFreeCheapest(cands); !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}

	// A hair of a price difference is the same price; the window breaks the tie.
	tie := []FreeCandidate{
		{Priced: true, CostPer1M: 3, HasWindow: true, ResetIn: freeHours(90)},
		{Priced: true, CostPer1M: 3 + 1e-9, HasWindow: true, ResetIn: freeHours(1)},
	}
	if got := OrderFreeCheapest(tie); !slices.Equal(got, []int{1, 0}) {
		t.Fatalf("tie order = %v, want [1 0]", got)
	}
}
