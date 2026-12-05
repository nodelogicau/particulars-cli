package query

import "sort"

// CapEntries implements DKF recall-entry-limit: it keeps n of entries,
// taken by tier — current, then unsynthesised, then (byQuery only) matched,
// then the rest — most recent first within a tier (descending timestamp,
// ties by descending id), and returns the kept entries in their original
// lineage order with the number removed. Marks are not recomputed: each
// kept entry carries the marks it had without the cap. n <= 0 keeps all.
func CapEntries(entries []Entry, n int, byQuery bool) ([]Entry, int) {
	if n <= 0 || len(entries) <= n {
		return entries, 0
	}
	tier := func(e Entry) int {
		switch {
		case e.Current:
			return 0
		case e.Unsynthesised:
			return 1
		case byQuery && e.Matched:
			return 2
		}
		return 3
	}
	idx := make([]int, len(entries))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(i, j int) bool {
		a, b := entries[idx[i]], entries[idx[j]]
		if ta, tb := tier(a), tier(b); ta != tb {
			return ta < tb
		}
		if !a.at.Equal(b.at) {
			return a.at.After(b.at)
		}
		return a.ID > b.ID
	})
	keep := make([]bool, len(entries))
	for _, i := range idx[:n] {
		keep[i] = true
	}
	kept := make([]Entry, 0, n)
	for i, e := range entries {
		if keep[i] {
			kept = append(kept, e)
		}
	}
	return kept, len(entries) - n
}
