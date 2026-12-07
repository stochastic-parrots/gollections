package set

import (
	"hash/maphash"
	"iter"

	"github.com/stochastic-parrots/gollections/internal/set"
)

// Union returns an independent set containing the identities in any operand
// under hasher. It preserves the first value encountered for each identity.
// It panics if hasher is nil.
//
// Complexity: O(C + len(others)) Amortized on average, where C is the total
// cost of traversing the operands. See the package
// documentation for the complexity assumptions.
func Union[T any](hasher maphash.Hasher[T], first Readonly[T], others ...Readonly[T]) *CustomHashSet[T] {
	checkHasher(hasher)
	if len(others) == 0 {
		return indexWithHasher(hasher, first)
	}
	sequences := make([]iter.Seq[T], 1+len(others))
	sequences[0] = first.All()
	for idx, other := range others {
		sequences[idx+1] = other.All()
	}
	return set.NewCustomHashSetFromSeq(hasher, first.Len(), sequences...)
}

// Intersection returns an independent set containing the identities common to
// all operands under hasher. Representatives come from first. It panics if
// hasher is nil.
//
// Complexity: O(C + len(others) + N*len(others)) Amortized on average, where C is the total
// cost of traversing the operands and N is first.Len(). See the package
// documentation for the complexity assumptions.
func Intersection[T any](hasher maphash.Hasher[T], first Readonly[T], others ...Readonly[T]) *CustomHashSet[T] {
	checkHasher(hasher)
	result := indexWithHasher(hasher, first)
	var hash maphash.Hash
	for _, other := range others {
		if result.IsEmpty() {
			break
		}
		set.IntersectCustomHashSetSeq(result, &hash, other.Len(), other.All())
	}
	return result
}

// Difference returns an independent set containing the identities from first
// that are absent from all other operands under hasher. It panics if hasher is nil.
//
// Complexity: O(C + len(others)) Amortized on average, where C is the total
// cost of traversing the operands. See the package
// documentation for the complexity assumptions.
func Difference[T any](hasher maphash.Hasher[T], first Readonly[T], others ...Readonly[T]) *CustomHashSet[T] {
	checkHasher(hasher)
	result := indexWithHasher(hasher, first)
	var hash maphash.Hash
	for _, other := range others {
		if result.IsEmpty() {
			break
		}
		set.RemoveCustomHashSetSeq(result, &hash, other.All())
	}
	return result
}

// SymmetricDifference returns an independent set containing the identities
// present in an odd number of operands under hasher. Each operand contributes
// an identity at most once. The last operand to toggle an identity into the
// result supplies its representative. It panics if hasher is nil.
//
// Complexity: O(C + len(others)) Amortized on average, where C is the total
// cost of traversing the operands. See the package
// documentation for the complexity assumptions.
func SymmetricDifference[T any](hasher maphash.Hasher[T], first Readonly[T], others ...Readonly[T]) *CustomHashSet[T] {
	checkHasher(hasher)
	result := indexWithHasher(hasher, first)
	for _, other := range others {
		set.ToggleCustomHashSetSeq(result, other.Len(), other.All(), nil)
	}
	return result
}

// Equal reports whether first and every additional operand contain the same
// identities under hasher. It panics if hasher is nil.
//
// Complexity: O(C + len(others)) Amortized on average, where C is the total
// cost of traversing the operands. See the package
// documentation for the complexity assumptions.
func Equal[T any](hasher maphash.Hasher[T], first Readonly[T], others ...Readonly[T]) bool {
	checkHasher(hasher)
	if len(others) == 0 {
		return true
	}

	expected := indexWithHasher(hasher, first)
	for _, other := range others {
		if !set.CustomHashSetEqualsSeq(expected, other.Len(), other.All()) {
			return false
		}
	}
	return true
}

// IsSubset reports whether each identity in subset is also present in superset
// under hasher. It panics if hasher is nil.
//
// Complexity: O(C) Amortized on average, where C is the total
// cost of traversing the operands. See the package
// documentation for the complexity assumptions.
func IsSubset[T any](hasher maphash.Hasher[T], subset, superset Readonly[T]) bool {
	checkHasher(hasher)
	if subset.IsEmpty() {
		return true
	}
	if subset.Len() < superset.Len() {
		index := indexWithHasher(hasher, subset)
		return set.CustomHashSetMatchesAll(index, superset.Len(), superset.All())
	}
	index := indexWithHasher(hasher, superset)
	return set.CustomHashSetContainsAll(index, subset.All())
}

// IsProperSubset reports whether superset contains every identity in subset
// and at least one additional identity under hasher. It panics if hasher is nil.
//
// Complexity: O(C) Amortized on average, where C is the total
// cost of traversing the operands. See the package
// documentation for the complexity assumptions.
func IsProperSubset[T any](hasher maphash.Hasher[T], subset, superset Readonly[T]) bool {
	checkHasher(hasher)
	return set.CustomHashSetProperSubsetSeq(indexWithHasher(hasher, subset), superset.Len(), superset.All())
}

// IsSuperset reports whether superset contains every identity in subset
// under hasher. It panics if hasher is nil.
//
// Complexity: O(C) Amortized on average, where C is the total
// cost of traversing the operands. See the package
// documentation for the complexity assumptions.
func IsSuperset[T any](hasher maphash.Hasher[T], superset, subset Readonly[T]) bool {
	return IsSubset(hasher, subset, superset)
}

// IsProperSuperset reports whether superset contains every identity in subset
// and at least one additional identity under hasher. It panics if hasher is nil.
//
// Complexity: O(C) Amortized on average, where C is the total
// cost of traversing the operands. See the package
// documentation for the complexity assumptions.
func IsProperSuperset[T any](hasher maphash.Hasher[T], superset, subset Readonly[T]) bool {
	return IsProperSubset(hasher, subset, superset)
}

// IsDisjoint reports whether first and every additional operand are pairwise
// disjoint under hasher. Repeated identities within one operand are allowed.
// It panics if hasher is nil.
//
// Complexity: O(C + len(others)) Amortized on average, where C is the total
// cost of traversing the operands. See the package
// documentation for the complexity assumptions.
func IsDisjoint[T any](hasher maphash.Hasher[T], first Readonly[T], others ...Readonly[T]) bool {
	checkHasher(hasher)
	if len(others) == 0 {
		return true
	}
	if len(others) == 1 {
		left, right := first, others[0]
		if left.Len() > right.Len() {
			left, right = right, left
		}
		return set.CustomHashSetDisjoint(indexWithHasher(hasher, left), right.All())
	}

	seen := indexWithHasher(hasher, first)
	for _, other := range others {
		index := indexWithHasher(hasher, other)
		if !seen.IsDisjoint(index) {
			return false
		}
		seen.UnionWith(index)
	}
	return true
}

func indexWithHasher[T any](hasher maphash.Hasher[T], values Readonly[T]) *CustomHashSet[T] {
	return set.NewCustomHashSetFromSeq(hasher, values.Len(), values.All())
}
