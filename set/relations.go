package set

// Equal reports whether first and every additional set contain the same
// values.
//
// Complexity: O(Q*N + M) on average, where Q is the number of additional sets,
// N is first.Len(), and M is the sum of their lengths.
func Equal[T comparable](first Readonly[T], others ...Readonly[T]) bool {
	for _, other := range others {
		if !equal(first, other) {
			return false
		}
	}
	return true
}

func equal[T comparable](left, right Readonly[T]) bool {
	if left.Len() != right.Len() {
		return false
	}
	if leftSet, ok := left.(*HashSet[T]); ok {
		if rightSet, ok := right.(*HashSet[T]); ok {
			return leftSet.Equal(rightSet)
		}
	}
	return equalIdentities(left, right, identity[T])
}

// IsSubset reports whether every value in subset is present in superset.
//
// Complexity: O(N + M) on average, where N = subset.Len() and M =
// superset.Len().
func IsSubset[T comparable](subset, superset Readonly[T]) bool {
	return isHashSubset(subset, superset, false)
}

// IsProperSubset reports whether subset is contained in superset and the two
// sets are not equal.
//
// Complexity: O(N + M) on average, where N = subset.Len() and M =
// superset.Len().
func IsProperSubset[T comparable](subset, superset Readonly[T]) bool {
	return isHashSubset(subset, superset, true)
}

// IsSuperset reports whether every value in subset is present in superset.
//
// Complexity: O(N + M) on average, where N = subset.Len() and M =
// superset.Len().
func IsSuperset[T comparable](superset, subset Readonly[T]) bool {
	return isHashSubset(subset, superset, false)
}

// IsProperSuperset reports whether superset contains subset and the two
// sets are not equal.
//
// Complexity: O(N + M) on average, where N = superset.Len() and M =
// subset.Len().
func IsProperSuperset[T comparable](superset, subset Readonly[T]) bool {
	return isHashSubset(subset, superset, true)
}

// IsDisjoint reports whether first and every additional set are pairwise
// disjoint.
//
// Complexity: O(M) on average, where M is the sum of all operand lengths.
func IsDisjoint[T comparable](first Readonly[T], others ...Readonly[T]) bool {
	if len(others) == 1 {
		if left, ok := first.(*HashSet[T]); ok {
			if right, ok := others[0].(*HashSet[T]); ok {
				return left.IsDisjoint(right)
			}
		}
	}
	return isDisjointBy(identity[T], first, others)
}

// EqualBy reports whether first and every additional set contain the same
// identities derived by keyOf. It panics if keyOf is nil.
//
// Complexity: O(Q*N + M) on average, where Q is the number of additional sets,
// N is first.Len(), and M is the sum of their lengths.
func EqualBy[T any, K comparable](
	keyOf func(T) K,
	first Readonly[T],
	others ...Readonly[T],
) bool {
	checkKeyOf(keyOf)
	for _, other := range others {
		if !equalIdentities(first, other, keyOf) {
			return false
		}
	}
	return true
}

// IsSubsetBy reports whether every identity derived from subset is present in
// superset. It panics if keyOf is nil.
//
// Complexity: O(N + M) on average, where N = subset.Len() and M =
// superset.Len().
func IsSubsetBy[T any, K comparable](subset, superset Readonly[T], keyOf func(T) K) bool {
	checkKeyOf(keyOf)
	return isSubsetBy(subset, superset, keyOf, false)
}

// IsProperSubsetBy reports whether subset is contained in superset and their
// derived identities are not equal. It panics if keyOf is nil.
//
// Complexity: O(N + M) on average, where N = subset.Len() and M =
// superset.Len().
func IsProperSubsetBy[T any, K comparable](subset, superset Readonly[T], keyOf func(T) K) bool {
	checkKeyOf(keyOf)
	return isSubsetBy(subset, superset, keyOf, true)
}

// IsSupersetBy reports whether every identity derived from subset is present
// in superset. It panics if keyOf is nil.
//
// Complexity: O(N + M) on average, where N = superset.Len() and M =
// subset.Len().
func IsSupersetBy[T any, K comparable](superset, subset Readonly[T], keyOf func(T) K) bool {
	return IsSubsetBy(subset, superset, keyOf)
}

// IsProperSupersetBy reports whether superset contains subset and their
// derived identities are not equal. It panics if keyOf is nil.
//
// Complexity: O(N + M) on average, where N = superset.Len() and M =
// subset.Len().
func IsProperSupersetBy[T any, K comparable](superset, subset Readonly[T], keyOf func(T) K) bool {
	return IsProperSubsetBy(subset, superset, keyOf)
}

// IsDisjointBy reports whether first and every additional set are pairwise
// disjoint under identities derived by keyOf. It panics if keyOf is nil.
//
// Complexity: O(M) on average, where M is the sum of all operand lengths.
func IsDisjointBy[T any, K comparable](
	keyOf func(T) K,
	first Readonly[T],
	others ...Readonly[T],
) bool {
	checkKeyOf(keyOf)
	return isDisjointBy(keyOf, first, others)
}

func equalIdentities[T any, K comparable](left, right Readonly[T], keyOf func(T) K) bool {
	if left.Len() > right.Len() {
		left, right = right, left
	}
	membership := collectMembership(left, keyOf)
	matched, contained := countContainedKeys(membership, right, keyOf)
	return contained && matched == len(membership)
}

func isHashSubset[T comparable](subset, superset Readonly[T], proper bool) bool {
	if subset.Len() > superset.Len() || proper && subset.Len() == superset.Len() {
		return false
	}
	if supersetSet, ok := superset.(*HashSet[T]); ok {
		if subsetSet, ok := subset.(*HashSet[T]); ok {
			return subsetSet.IsSubset(supersetSet)
		}
		for value := range subset.All() {
			if !supersetSet.Contains(value) {
				return false
			}
		}
		return true
	}
	return isSubsetBy(subset, superset, identity[T], proper)
}

func isSubsetBy[T any, K comparable](subset, superset Readonly[T], keyOf func(T) K, proper bool) bool {
	// Index the shorter operand. Len is only an upper bound on its number
	// of distinct keys under keyOf.
	if subset.Len() > superset.Len() {
		membership := collectMembership(superset, keyOf)
		if proper {
			matched, contained := countContainedKeys(membership, subset, keyOf)
			return contained && matched < len(membership)
		}
		for value := range subset.All() {
			if _, exists := membership[keyOf(value)]; !exists {
				return false
			}
		}
		return true
	}

	membership := collectMembership(subset, keyOf)
	remaining := len(membership)
	if remaining == 0 && !proper {
		return true
	}
	hasExtra := false
	for value := range superset.All() {
		key := keyOf(value)
		seen, exists := membership[key]
		if !exists {
			hasExtra = true
		} else if !seen {
			membership[key] = true
			remaining--
		}
		if remaining == 0 && (!proper || hasExtra) {
			return true
		}
	}
	return false
}

func collectMembership[T any, K comparable](values Readonly[T], keyOf func(T) K) map[K]bool {
	membership := make(map[K]bool, values.Len())
	for value := range values.All() {
		membership[keyOf(value)] = false
	}
	return membership
}

// countContainedKeys counts distinct matches and stops at the first missing key.
func countContainedKeys[T any, K comparable](membership map[K]bool, values Readonly[T], keyOf func(T) K) (int, bool) {
	matched := 0
	for value := range values.All() {
		key := keyOf(value)
		seen, exists := membership[key]
		if !exists {
			return 0, false
		}
		if !seen {
			membership[key] = true
			matched++
		}
	}
	return matched, true
}

func isDisjointBy[T any, K comparable](keyOf func(T) K, first Readonly[T], others []Readonly[T]) bool {
	if len(others) == 0 {
		return true
	}
	if len(others) == 1 {
		left, right := first, others[0]
		if left.Len() > right.Len() {
			left, right = right, left
		}
		keys := collectMembership(left, keyOf)
		for value := range right.All() {
			if _, exists := keys[keyOf(value)]; exists {
				return false
			}
		}
		return true
	}

	// A repeated key within one operand is harmless, even if keyOf merges
	// several of its values.
	owners := make(map[K]int, first.Len())
	for value := range first.All() {
		owners[keyOf(value)] = 0
	}
	for idx, other := range others {
		owner := idx + 1
		for value := range other.All() {
			key := keyOf(value)
			if previous, exists := owners[key]; exists && previous != owner {
				return false
			}
			owners[key] = owner
		}
	}
	return true
}

func identity[T any](value T) T {
	return value
}
