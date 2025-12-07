package structs

import "cmp"

type Range[T cmp.Ordered] struct {
	From, To T
}

func (r *Range[T]) Compare(other *Range[T]) int {
	if c := cmp.Compare(r.From, other.From); c != 0 {
		return c
	}
	return cmp.Compare(r.To, other.To)
}

func (r *Range[T]) Less(other *Range[T]) bool {
	return r.Compare(other) < 0
}

func (r *Range[T]) Contains(item T) bool {
	return r.From <= item && r.To >= item
}

func (r *Range[T]) Overlaps(other *Range[T]) bool {
	return other.Contains(r.From) || other.Contains(r.To) || r.Contains(other.From)
}

func (r *Range[T]) ExtendIfOverlaps(other *Range[T]) (Range[T], bool) {
	if r.Overlaps(other) {
		return Range[T]{From: min(r.From, other.From), To: max(r.To, other.To)}, true
	}

	return *r, false
}
