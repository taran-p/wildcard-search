package set

// Set - uses map as set of strings.
type Set[T comparable] map[T]struct{}

// ToSlice - returns Set as string slice.
func (set Set[T]) ToSlice() []T {
	keys := make([]T, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	return keys
}

// IsEmpty - returns whether the set is empty or not.
func (set Set[T]) IsEmpty() bool {
	return len(set) == 0
}

// Add - adds string to the set.
func (set Set[T]) Add(ts ...T) {
	for _, t := range ts {
		set[t] = struct{}{}
	}
}

// Remove - removes string in the set.  It does nothing if string does not exist in the set.
func (set Set[T]) Remove(ts ...T) {
	for _, t := range ts {
		delete(set, t)
	}
}

// Contains - checks if string is in the set.
func (set Set[T]) Contains(t T) bool {
	_, ok := set[t]
	return ok
}

// FuncMatch - returns new set containing each value who passes match function.
// A 'matchFn' should accept element in a set as first argument and
// 'match' as second argument.  The function can do any logic to
// compare both the arguments and should return true to accept element in
// a set to include in output set else the element is ignored.
func (set Set[T]) FuncMatch(matchFn func(T, T) bool, match T) Set[T] {
	nset := NewSet[T]()
	for k := range set {
		if matchFn(k, match) {
			nset.Add(k)
		}
	}
	return nset
}

// ApplyFunc - returns new set containing each value processed by 'applyFn'.
// A 'applyFn' should accept element in a set as a argument and return
// a processed string.  The function can do any logic to return a processed
// string.
func (set Set[T]) ApplyFunc(applyFn func(T) T) Set[T] {
	nset := NewSet[T]()
	for k := range set {
		nset.Add(applyFn(k))
	}
	return nset
}

// Equals - checks whether given set is equal to current set or not.
func (set Set[T]) Equals(sset Set[T]) bool {
	// If length of set is not equal to length of given set, the
	// set is not equal to given set.
	if len(set) != len(sset) {
		return false
	}

	// As both sets are equal in length, check each elements are equal.
	for k := range set {
		if _, ok := sset[k]; !ok {
			return false
		}
	}

	return true
}

// Difference - returns the difference with given set as new set.
func (set Set[T]) Difference(sset Set[T]) Set[T] {
	nset := NewSet[T]()
	for k := range set {
		if _, ok := sset[k]; !ok {
			nset.Add(k)
		}
	}

	return nset
}

// Intersection - returns the intersection of the given sets
func Intersection[T comparable](sets ...Set[T]) Set[T] {
	nset := NewSet[T]()
	if len(sets) == 0 {
		return nset
	}
	for k := range sets[0] {
		inAll := true
		for _, set := range sets[1:] {
			if _, ok := set[k]; !ok {
				inAll = false
				break
			}
		}
		if inAll {
			nset.Add(k)
		}
	}

	return nset
}

// Union - returns the union of the given sets
func Union[T comparable](sets ...Set[T]) Set[T] {
	nset := NewSet[T]()
	for _, set := range sets {
		for k := range set {
			nset.Add(k)
		}
	}

	return nset
}

// NewSet - creates new string set.
func NewSet[T comparable]() Set[T] {
	return make(Set[T])
}

// CreateSet - creates new string set with given string values.
func CreateSet[T comparable](sl ...T) Set[T] {
	set := make(Set[T], len(sl))
	for _, k := range sl {
		set.Add(k)
	}
	return set
}

// CopySet - returns copy of given set.
func CopySet[T comparable](set Set[T]) Set[T] {
	nset := make(Set[T], len(set))
	for k, v := range set {
		nset[k] = v
	}
	return nset
}
