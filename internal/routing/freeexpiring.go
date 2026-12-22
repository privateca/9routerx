// 9RouterX — source port and modifications by https://github.com/yanstd888/
package routing

// OrderFreeExpiring spends free quota before paid, and of the free, what is
// lost soonest first; one that tells no window goes after those that do, and
// candidates alike in their listed order. Ported from magpie's FreeExpiring;
// the paid tier keeps its listed order because magpie orders it with Smart,
// whose inputs (used share, credits, cache cost) are not part of this contract.
func OrderFreeExpiring(cands []FreeCandidate) []int {
	free, paid := freeSplit(cands)
	freeSoonestFirst(cands, free)
	return append(free, paid...)
}
