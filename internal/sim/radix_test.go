package sim

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"testing"
)

// The radix sort gives the same order as the standard library's stable sort,
// for few and many, near and far keys.
func TestSortedIsStable(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	var s sorter
	for _, n := range []int{0, 1, 2, 47, 48, 49, 1000, 10000} {
		for _, spread := range []uint64{1, 3, 300, 1 << 20, 1 << 63} {
			s.list = s.list[:0]
			for i := range n {
				s.list = append(s.list, keyed{key: 1<<40 + r.Uint64N(spread), i: int32(i)})
			}
			want := slices.Clone(s.list)
			slices.SortStableFunc(want, func(a, b keyed) int { return cmp.Compare(a.key, b.key) })
			if got := s.sorted(); !slices.Equal(got, want) {
				t.Fatalf("%d keys over %d: wrong order", n, spread)
			}
		}
	}
}
