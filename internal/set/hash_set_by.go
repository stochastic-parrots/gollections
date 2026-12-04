package set

import (
	"iter"
	"maps"

	"github.com/stochastic-parrots/gollections/internal/shared/collection"
)

// KeyedHashSet stores arbitrary values indexed by a comparable key derived
// from each value. The first value inserted for a key remains its
// representative.
type KeyedHashSet[T any, K comparable] struct {
	values map[K]T
	keyOf  func(T) K
}

// NewKeyedHashSet creates an empty keyed hash set with the requested initial
// capacity and identity function.
func NewKeyedHashSet[T any, K comparable](capacity int, keyOf func(T) K) *KeyedHashSet[T, K] {
	return &KeyedHashSet[T, K]{
		values: make(map[K]T, capacity),
		keyOf:  keyOf,
	}
}

// NewKeyedHashSetFromSlice creates a keyed hash set containing values from
// data. The first value for each derived key is preserved.
func NewKeyedHashSetFromSlice[T any, K comparable](data []T, keyOf func(T) K) *KeyedHashSet[T, K] {
	set := NewKeyedHashSet(len(data), keyOf)
	set.Add(data...)
	return set
}

// NewKeyedHashSetFromSeq collects values yielded by seq into a keyed hash set.
// The first value for each derived key is preserved.
func NewKeyedHashSetFromSeq[T any, K comparable](seq iter.Seq[T], keyOf func(T) K) *KeyedHashSet[T, K] {
	set := NewKeyedHashSet(0, keyOf)
	for value := range seq {
		set.Add(value)
	}
	return set
}

// NewKeyedHashSetFromMap uses values as the set's backing map without copying.
func NewKeyedHashSetFromMap[T any, K comparable](values map[K]T, keyOf func(T) K) *KeyedHashSet[T, K] {
	if values == nil {
		values = make(map[K]T)
	}
	return &KeyedHashSet[T, K]{values: values, keyOf: keyOf}
}

// NewKeyedHashSetCloneMap copies values into the set's backing map.
func NewKeyedHashSetCloneMap[T any, K comparable](values map[K]T, keyOf func(T) K) *KeyedHashSet[T, K] {
	return NewKeyedHashSetFromMap(maps.Clone(values), keyOf)
}

// Len returns the number of distinct keys in the set.
//
// Complexity: O(1).
func (set *KeyedHashSet[T, K]) Len() int {
	return len(set.values)
}

// IsEmpty returns true if the set contains no values.
//
// Complexity: O(1).
func (set *KeyedHashSet[T, K]) IsEmpty() bool {
	return len(set.values) == 0
}

// Contains returns true if the key derived from x belongs to the set.
//
// Complexity: O(1) on average plus the cost of the identity function.
func (set *KeyedHashSet[T, K]) Contains(x T) bool {
	_, ok := set.values[set.keyOf(x)]
	return ok
}

// Add inserts every value in xs whose derived key is not already present and
// returns the number of values added. Existing representatives are preserved.
// Empty input leaves the set unchanged.
//
// Complexity: O(len(xs)) on average plus the identity-function calls.
func (set *KeyedHashSet[T, K]) Add(xs ...T) (added int) {
	for _, x := range xs {
		key := set.keyOf(x)
		if _, ok := set.values[key]; ok {
			continue
		}
		if set.values == nil {
			set.values = make(map[K]T)
		}
		set.values[key] = x
		added++
	}
	return added
}

// Remove deletes every value in xs whose derived key is present and returns
// the number of values removed. Empty input leaves the set unchanged.
//
// Complexity: O(len(xs)) on average plus the identity-function calls.
func (set *KeyedHashSet[T, K]) Remove(xs ...T) (removed int) {
	for _, x := range xs {
		key := set.keyOf(x)
		if _, ok := set.values[key]; !ok {
			continue
		}
		delete(set.values, key)
		removed++
	}
	return removed
}

// Clone returns an independent keyed hash set containing the receiver's
// representative values and preserving its identity function.
//
// Complexity: O(C), where C is the number of allocated map slots.
func (set *KeyedHashSet[T, K]) Clone() *KeyedHashSet[T, K] {
	clone := NewKeyedHashSet(len(set.values), set.keyOf)
	maps.Copy(clone.values, set.values)
	return clone
}

// Union returns a new set containing identities present in the receiver or any
// other operand. The receiver's identity function applies to every operand.
//
// Complexity: O(N + sum of operand lengths) on average, plus keyOf calls.
func (set *KeyedHashSet[T, K]) Union(
	others ...*KeyedHashSet[T, K],
) *KeyedHashSet[T, K] {
	if len(others) == 1 && others[0] == set {
		return set.Clone()
	}

	// Reserve for the receiver and one largest source; summing overlaps can
	// allocate far more map storage than the union needs.
	capacity := len(set.values)
	largest := 0
	for _, other := range others {
		largest = max(largest, other.Len())
	}
	result := NewKeyedHashSet(capacity+largest, set.keyOf)
	maps.Copy(result.values, set.values)
	result.UnionWith(others...)
	return result
}

// Intersection returns a new set containing identities present in the receiver
// and every other operand. Receiver representatives are preserved.
//
// Complexity: O(N * len(others) + sum of operand lengths) on average, plus keyOf
// calls.
func (set *KeyedHashSet[T, K]) Intersection(
	others ...*KeyedHashSet[T, K],
) *KeyedHashSet[T, K] {
	if len(others) == 0 {
		return set.Clone()
	}
	if len(others) == 1 && others[0] == set {
		return set.Clone()
	}
	if len(set.values) == 0 {
		return NewKeyedHashSet(0, set.keyOf)
	}
	for _, other := range others {
		if other.Len() == 0 {
			return NewKeyedHashSet(0, set.keyOf)
		}
	}

	filterIdx := smallestSet(others)
	keys := set.matchingKeys(others[filterIdx])
	result := NewKeyedHashSet(len(keys), set.keyOf)
	for key := range keys {
		result.values[key] = set.values[key]
	}

	for idx, other := range others {
		if idx != filterIdx {
			result.intersectWith(other)
		}
		if len(result.values) == 0 {
			break
		}
	}
	return result
}

// Difference returns a new set containing receiver identities absent from
// every other operand. Receiver representatives are preserved.
//
// Complexity: O(N + sum of operand lengths) on average, plus keyOf calls.
func (set *KeyedHashSet[T, K]) Difference(
	others ...*KeyedHashSet[T, K],
) *KeyedHashSet[T, K] {
	if len(others) == 0 {
		return set.Clone()
	}

	excluded := make(map[K]struct{})
	for _, other := range others {
		if other == set {
			return NewKeyedHashSet(0, set.keyOf)
		}
		for _, value := range other.values {
			key := set.keyOf(value)
			if _, exists := set.values[key]; exists {
				excluded[key] = struct{}{}
			}
		}
		if len(excluded) == len(set.values) {
			return NewKeyedHashSet(0, set.keyOf)
		}
	}

	result := NewKeyedHashSet(len(set.values)-len(excluded), set.keyOf)
	for key, value := range set.values {
		if _, removed := excluded[key]; !removed {
			result.values[key] = value
		}
	}
	return result
}

// SymmetricDifference returns a new set containing identities present in an odd
// number of the receiver and other operands. A surviving identity uses the
// representative from the last operand that toggles it into the result.
//
// Complexity: O(C + len(others) + M + S) on average, plus keyOf calls.
// C is the number of allocated map slots in the receiver, M is the total
// allocated slots in the operands, and S sums the slots cleared in the
// scratch map, counting repeated clears of the same allocation.
func (set *KeyedHashSet[T, K]) SymmetricDifference(
	others ...*KeyedHashSet[T, K],
) *KeyedHashSet[T, K] {
	if len(others) == 1 && others[0] == set {
		return NewKeyedHashSet(0, set.keyOf)
	}
	result := set.Clone()
	var seen map[K]struct{}
	for _, other := range others {
		if seen == nil {
			seen = make(map[K]struct{}, other.Len())
		} else {
			clear(seen)
		}
		for _, value := range other.values {
			key := set.keyOf(value)
			if _, duplicate := seen[key]; duplicate {
				continue
			}
			seen[key] = struct{}{}
			if _, exists := result.values[key]; exists {
				delete(result.values, key)
			} else {
				result.values[key] = value
			}
		}
	}
	return result
}

// Equal returns true if the receiver and other contain the same derived keys.
//
// Complexity: O(N + other.Len()) on average, plus keyOf calls.
func (set *KeyedHashSet[T, K]) Equal(other *KeyedHashSet[T, K]) bool {
	if other == set {
		return true
	}
	if len(set.values) > other.Len() {
		return false
	}
	matched := make(map[K]struct{}, min(len(set.values), other.Len()))
	for _, value := range other.values {
		key := set.keyOf(value)
		if _, exists := set.values[key]; !exists {
			return false
		}
		matched[key] = struct{}{}
	}
	return len(matched) == len(set.values)
}

// IsSubset returns true if every receiver key is present in other.
//
// Complexity: O(N + other.Len()) on average, plus keyOf calls.
func (set *KeyedHashSet[T, K]) IsSubset(other *KeyedHashSet[T, K]) bool {
	if other == set {
		return true
	}
	if len(set.values) > other.Len() {
		return false
	}
	matched := make(map[K]struct{}, min(len(set.values), other.Len()))
	for _, value := range other.values {
		key := set.keyOf(value)
		if _, exists := set.values[key]; exists {
			matched[key] = struct{}{}
			if len(matched) == len(set.values) {
				return true
			}
		}
	}
	return len(matched) == len(set.values)
}

// IsProperSubset returns true if the receiver is a subset of other and the two
// operands are not equal.
//
// Complexity: O(N + other.Len()) on average, plus keyOf calls.
func (set *KeyedHashSet[T, K]) IsProperSubset(
	other *KeyedHashSet[T, K],
) bool {
	if len(set.values) >= other.Len() {
		return false
	}
	matched := make(map[K]struct{}, min(len(set.values), other.Len()))
	hasExtra := false
	for _, value := range other.values {
		key := set.keyOf(value)
		if _, exists := set.values[key]; exists {
			matched[key] = struct{}{}
		} else {
			hasExtra = true
		}
		if hasExtra && len(matched) == len(set.values) {
			return true
		}
	}
	return hasExtra && len(matched) == len(set.values)
}

// IsSuperset returns true if every identity in other is present in the
// receiver.
//
// Complexity: O(other.Len()) on average, plus keyOf calls.
func (set *KeyedHashSet[T, K]) IsSuperset(other *KeyedHashSet[T, K]) bool {
	if other == set {
		return true
	}
	for _, value := range other.values {
		if !set.Contains(value) {
			return false
		}
	}
	return true
}

// IsProperSuperset returns true if the receiver is a superset of other and the
// two operands are not equal.
//
// Complexity: O(N + other.Len()) on average, plus keyOf calls.
func (set *KeyedHashSet[T, K]) IsProperSuperset(
	other *KeyedHashSet[T, K],
) bool {
	if other == set {
		return false
	}
	matched := make(map[K]struct{}, min(len(set.values), other.Len()))
	for _, value := range other.values {
		key := set.keyOf(value)
		if _, exists := set.values[key]; !exists {
			return false
		}
		matched[key] = struct{}{}
		if len(matched) == len(set.values) {
			return false
		}
	}
	return len(matched) < len(set.values)
}

// IsDisjoint returns true if the receiver and other share no derived key.
//
// Complexity: O(other.Len()) on average, plus keyOf calls.
func (set *KeyedHashSet[T, K]) IsDisjoint(
	other *KeyedHashSet[T, K],
) bool {
	if other == set {
		return len(set.values) == 0
	}
	for _, value := range other.values {
		if set.Contains(value) {
			return false
		}
	}
	return true
}

// UnionWith adds identities from every operand and returns how many were added.
//
// Complexity: O(sum of operand lengths) on average, plus keyOf calls.
func (set *KeyedHashSet[T, K]) UnionWith(
	others ...*KeyedHashSet[T, K],
) (added int) {
	for _, other := range others {
		if other == set {
			continue
		}
		for _, value := range other.values {
			if set.Add(value) > 0 {
				added++
			}
		}
	}
	return added
}

// IntersectWith removes receiver identities absent from any operand and
// returns how many were removed.
//
// Complexity: O(N * len(others) + sum of operand lengths) on average, plus keyOf
// calls.
func (set *KeyedHashSet[T, K]) IntersectWith(
	others ...*KeyedHashSet[T, K],
) (removed int) {
	if len(set.values) == 0 || len(others) == 0 {
		return 0
	}

	first := smallestSet(others)
	if others[first].Len() == 0 {
		removed := len(set.values)
		clear(set.values)
		return removed
	}
	removed += set.intersectWith(others[first])
	for idx, other := range others {
		if idx != first {
			removed += set.intersectWith(other)
		}
		if len(set.values) == 0 {
			return removed
		}
	}
	return removed
}

// DifferenceWith removes identities present in any operand and returns how
// many were removed.
//
// Complexity: O(sum of operand lengths) on average, plus keyOf calls.
func (set *KeyedHashSet[T, K]) DifferenceWith(
	others ...*KeyedHashSet[T, K],
) (removed int) {
	if len(set.values) == 0 {
		return 0
	}
	for _, other := range others {
		if other == set {
			removed += set.Len()
			set.Clear()
			return removed
		}
		for _, value := range other.values {
			key := set.keyOf(value)
			if _, exists := set.values[key]; exists {
				delete(set.values, key)
				removed++
			}
		}
		if len(set.values) == 0 {
			return removed
		}
	}
	return removed
}

// SymmetricDifferenceWith toggles identities present in an odd number of
// operands and returns how many receiver memberships changed. An identity
// toggled into the receiver uses the representative from the last operand that
// makes it present.
//
// Complexity: O(len(others) + M + S) on average, plus keyOf calls.
// M is the total allocated map slots in the operands, and S sums the slots
// cleared in the scratch map, counting repeated clears of the same allocation.
func (set *KeyedHashSet[T, K]) SymmetricDifferenceWith(
	others ...*KeyedHashSet[T, K],
) int {
	if len(others) == 0 {
		return 0
	}
	if len(others) == 1 {
		other := others[0]
		if other == set {
			changed := set.Len()
			set.Clear()
			return changed
		}
		if set.values == nil && !other.IsEmpty() {
			set.values = make(map[K]T, other.Len())
		}
		seen := make(map[K]struct{}, other.Len())
		for _, value := range other.values {
			key := set.keyOf(value)
			if _, duplicate := seen[key]; duplicate {
				continue
			}
			seen[key] = struct{}{}
			if _, exists := set.values[key]; exists {
				delete(set.values, key)
			} else {
				set.values[key] = value
			}
		}
		return len(seen)
	}

	type toggleState struct {
		initialPresent bool
		present        bool
		value          T
	}

	states := make(map[K]toggleState)
	var seen map[K]struct{}
	for _, other := range others {
		if seen == nil {
			seen = make(map[K]struct{}, other.Len())
		} else {
			clear(seen)
		}

		for _, value := range other.values {
			key := set.keyOf(value)
			if _, duplicate := seen[key]; duplicate {
				continue
			}
			seen[key] = struct{}{}

			state, known := states[key]
			if !known {
				_, state.initialPresent = set.values[key]
				state.present = state.initialPresent
			}
			if state.present {
				state.present = false
			} else {
				state.present = true
				state.value = value
			}
			states[key] = state
		}
	}

	if set.values == nil {
		for _, state := range states {
			if state.present {
				set.values = make(map[K]T, len(states))
				break
			}
		}
	}

	changed := 0
	for key, state := range states {
		if state.present {
			set.values[key] = state.value
			if !state.initialPresent {
				changed++
			}
		} else if state.initialPresent {
			delete(set.values, key)
			changed++
		}
	}
	return changed
}

func (set *KeyedHashSet[T, K]) intersectWith(
	other *KeyedHashSet[T, K],
) (removed int) {
	if other == set {
		return 0
	}

	keys := set.matchingKeys(other)
	for key := range set.values {
		if _, exists := keys[key]; !exists {
			delete(set.values, key)
			removed++
		}
	}
	return removed
}

// All returns a lazy iterator over the representative values in unspecified
// order.
//
// Complexity: O(C), where C is the number of allocated map slots.
func (set *KeyedHashSet[T, K]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, value := range set.values {
			if !yield(value) {
				return
			}
		}
	}
}

// Enumerate returns a lazy iterator over iteration positions and representative
// values in unspecified order.
//
// Complexity: O(C), where C is the number of allocated map slots.
func (set *KeyedHashSet[T, K]) Enumerate() iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		idx := 0
		for _, value := range set.values {
			if !yield(idx, value) {
				return
			}
			idx++
		}
	}
}

// Clear removes all values while preserving the identity function and keeping
// the set initialized for reuse.
//
// Complexity: O(C), where C is the number of allocated map slots.
func (set *KeyedHashSet[T, K]) Clear() {
	clear(set.values)
}

// MarshalJSON encodes the representative values as a JSON array in unspecified
// iteration order.
//
// Complexity: O(C), where C is the number of allocated map slots.
func (set *KeyedHashSet[T, K]) MarshalJSON() ([]byte, error) {
	return collection.Marshal(set)
}

// matchingKeys projects the operand through the receiver's identity function.
func (set *KeyedHashSet[T, K]) matchingKeys(other *KeyedHashSet[T, K]) map[K]struct{} {
	matches := make(map[K]struct{}, min(set.Len(), other.Len()))
	for _, value := range other.values {
		key := set.keyOf(value)
		if _, exists := set.values[key]; exists {
			matches[key] = struct{}{}
		}
	}
	return matches
}
