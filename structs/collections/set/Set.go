package set

type Set[T comparable] interface {
	// Add adds item to the set.
	Add(val ...T) bool
	NewFromSet(val Set[T]) Set[T]
	// Has checks if item is already present.
	Contains(val T) bool
	// Del removes item, no-op if not present.
	Remove(val T) bool
	// Len returns current items count.
	Len() int
	// Clone returns shallow copy.
	Clone() Set[T]
	// Iter iterates items until callback returns false.
	Iter(yield func(T) bool)
	// Clear removes all items.
	Clear()
}

type HashSet[T comparable] map[T]struct{}

func NewSet[T comparable](items ...T) Set[T] {
	created := make(HashSet[T])

	for _, item := range items {
		created[item] = struct{}{}
	}

	return created
}

func (t HashSet[T]) Contains(val T) bool {
	_, ok := t[val]

	return ok
}

func (t HashSet[T]) NewFromSet(other Set[T]) (result Set[T]) {
	result = make(HashSet[T])
	for toAdd := range other.Iter {
		result.Add(toAdd)
	}

	return result
}

func (t HashSet[T]) Add(items ...T) bool {
	hashChanged := false
	for _, item := range items {
		if !t.Contains(item) {
			t[item] = struct{}{}

			hashChanged = true
		}
	}

	return hashChanged
}

func (t HashSet[T]) Remove(item T) bool {
	if !t.Contains(item) {
		return false
	}

	delete(t, item)
	return true
}

func (t HashSet[T]) Len() int {
	return len(t)
}

func (t HashSet[T]) Clone() (cloned Set[T]) {
	cloned = make(HashSet[T])

	t.Iter(func(v T) bool {
		cloned.Add(v)

		return true
	})

	return cloned
}

func (t HashSet[T]) Iter(yield func(T) bool) {
	for k := range t {
		if !yield(k) {
			return
		}
	}
}

func (t HashSet[T]) Clear() {
	for k := range t {
		delete(t, k)
	}
}
