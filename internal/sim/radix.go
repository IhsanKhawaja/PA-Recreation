package sim

import (
	"cmp"
	"slices"
)

// keyed is one thing to sort: its key, and where it is in its own list.
type keyed struct {
	key uint64
	i   int32
}

// sorter is reusable scratch for sortKeyed.
type sorter struct{ list, swap []keyed }

// sorted puts s.list in the order of its keys, those with the same key in the order
// they had, and returns it. The grids sort every unit several times a tick
// by keys that differ in a few bytes only, so it deals them out by one byte after
// the other (a radix sort) instead of comparing them: with 10,000 that is over ten
// times faster than a stable sort by comparison.
func (s *sorter) sorted() []keyed {
	a := s.list
	if len(a) < 48 {
		slices.SortStableFunc(a, func(x, y keyed) int { return cmp.Compare(x.key, y.key) })
		return a
	}
	differ := uint64(0)
	for i := range a {
		differ |= a[i].key ^ a[0].key
	}
	b := slices.Grow(s.swap[:0], len(a))[:len(a)]
	for shift := 0; shift < 64; shift += 8 {
		if differ>>shift&0xFF == 0 {
			continue
		}
		var at [256]int32 // where the next one with this byte goes
		for i := range a {
			at[uint8(a[i].key>>shift)]++
		}
		sum := int32(0)
		for d := range at {
			at[d], sum = sum, sum+at[d]
		}
		for i := range a {
			d := uint8(a[i].key >> shift)
			b[at[d]] = a[i]
			at[d]++
		}
		a, b = b, a
	}
	s.list, s.swap = a, b
	return a
}
