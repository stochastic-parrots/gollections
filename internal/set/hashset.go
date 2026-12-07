package set

import (
	"iter"
	"maps"
	"slices"

	"github.com/stochastic-parrots/gollections/internal/shared/collection"
)

// HashSet stores unique comparable values as keys in a Go map.
type HashSet[T comparable] struct {
	values map[T]struct{}
}

// NewHashSet creates an empty hash set with the requested initial capacity.
func NewHashSet[T comparable](capacity int) *HashSet[T] {
	return &HashSet[T]{values: make(map[T]struct{}, capacity)}
}

// NewHashSetFromSlice creates a hash set containing the unique values in data.
func NewHashSetFromSlice[T comparable](data []T) *HashSet[T] {
	set := NewHashSet[T](len(data))
	set.Add(data...)
	return set
}

// NewHashSetFromSeq collects the unique values yielded by seq into a hash set.
func NewHashSetFromSeq[T comparable](seq iter.Seq[T]) *HashSet[T] {
	set := NewHashSet[T](0)
	for value := range seq {
		set.Add(value)
	}
	return set
}

// Len returns the number of values in the set.
//
// Complexity: O(1).
func (set *HashSet[T]) Len() int {
	return len(set.values)
}

// IsEmpty returns true if the set contains no values.
//
// Complexity: O(1).
func (set *HashSet[T]) IsEmpty() bool {
	return len(set.values) == 0
}

// Contains returns true if x belongs to the set.
//
// Complexity: O(1) on average.
func (set *HashSet[T]) Contains(x T) bool {
	_, ok := set.values[x]
	return ok
}

// Add inserts every value in xs that is not already present and returns the
// number of values added. Empty input leaves the set unchanged.
//
// Complexity: O(len(xs)) on average.
func (set *HashSet[T]) Add(xs ...T) (added int) {
	for _, x := range xs {
		if _, ok := set.values[x]; ok {
			continue
		}
		if set.values == nil {
			set.values = make(map[T]struct{})
		}
		set.values[x] = struct{}{}
		added++
	}
	return added
}

// Remove deletes every value in xs that is present and returns the number of
// values removed. Empty input leaves the set unchanged.
//
// Complexity: O(len(xs)) on average.
func (set *HashSet[T]) Remove(xs ...T) (removed int) {
	for _, x := range xs {
		if _, ok := set.values[x]; !ok {
			continue
		}
		delete(set.values, x)
		removed++
	}
	return removed
}

// Clone returns an independent hash set containing the receiver's values.
//
// Complexity: O(C), where C is the number of allocated map slots.
func (set *HashSet[T]) Clone() *HashSet[T] {
	clone := NewHashSet[T](len(set.values))
	maps.Copy(clone.values, set.values)
	return clone
}

// Union returns a new set containing values present in the receiver or any
// other operand. The receiver is not modified.
//
// Complexity: O(C + len(others)) on average, where C is the total map capacity
// traversed or cleared during the call, counting repeated traversals.
func (set *HashSet[T]) Union(others ...*HashSet[T]) *HashSet[T] {
	if len(others) == 1 && others[0] == set {
		return set.Clone()
	}

	// Reserve for the receiver and the largest operand. Overlapping operands
	// can make the sum of all lengths much larger than the union.
	largest := 0
	for _, other := range others {
		largest = max(largest, other.Len())
	}
	result := NewHashSet[T](set.Len() + largest)
	maps.Copy(result.values, set.values)
	result.UnionWith(others...)
	return result
}

// Intersection returns a new set containing values present in the receiver and
// every other operand. The receiver is not modified.
//
// Complexity: O(C + len(others) + N*len(others)) on average, where C is the total map capacity
// traversed or cleared during the call, counting repeated traversals. N is the
// receiver's initial size.
func (set *HashSet[T]) Intersection(others ...*HashSet[T]) *HashSet[T] {
	if len(others) == 0 || len(others) == 1 && others[0] == set {
		return set.Clone()
	}
	if set.IsEmpty() {
		return NewHashSet[T](0)
	}

	candidate := set
	for _, other := range others {
		if other.IsEmpty() {
			return NewHashSet[T](0)
		}
		if other.Len() < candidate.Len() {
			candidate = other
		}
	}
	contains := func(value T) bool {
		if candidate != set && !set.Contains(value) {
			return false
		}
		for _, other := range others {
			if other != candidate && !other.Contains(value) {
				return false
			}
		}
		return true
	}
	// Count first to size the result even when overlap is small.
	matches := 0
	for value := range candidate.values {
		if contains(value) {
			matches++
		}
	}
	result := NewHashSet[T](matches)
	for value := range candidate.values {
		if contains(value) {
			result.values[value] = struct{}{}
		}
	}
	return result
}

// Difference returns a new set containing receiver values absent from every
// other operand. The receiver is not modified.
//
// Complexity: O(C + len(others) + N*len(others)) on average, where C is the total map capacity
// traversed or cleared during the call, counting repeated traversals. N is the
// receiver's initial size.
func (set *HashSet[T]) Difference(others ...*HashSet[T]) *HashSet[T] {
	if len(others) == 0 {
		return set.Clone()
	}
	if slices.Contains(others, set) {
		return NewHashSet[T](0)
	}

	excluded := func(value T) bool {
		for _, other := range others {
			if other.Contains(value) {
				return true
			}
		}
		return false
	}
	// Size the result by the number of survivors.
	survivors := 0
	for value := range set.values {
		if !excluded(value) {
			survivors++
		}
	}
	result := NewHashSet[T](survivors)
	for value := range set.values {
		if !excluded(value) {
			result.values[value] = struct{}{}
		}
	}
	return result
}

// SymmetricDifference returns a new set containing values present in an odd
// number of the receiver and other operands. The receiver is not modified.
//
// Complexity: O(C + len(others)) on average, where C is the total map capacity
// traversed or cleared during the call, counting repeated traversals.
func (set *HashSet[T]) SymmetricDifference(others ...*HashSet[T]) *HashSet[T] {
	if len(others) == 1 && others[0] == set {
		return NewHashSet[T](0)
	}
	result := set.Clone()
	for _, other := range others {
		result.SymmetricDifferenceWith(other)
	}
	return result
}

// Equal returns true if the receiver and other contain the same values.
//
// Complexity: O(C) on average, where C is the total map capacity
// traversed or cleared during the call, counting repeated traversals.
func (set *HashSet[T]) Equal(other *HashSet[T]) bool {
	return set == other || set.Len() == other.Len() && containsAll(set.values, other.values)
}

// IsSubset returns true if every receiver value is present in other.
//
// Complexity: O(C) on average, where C is the total map capacity
// traversed or cleared during the call, counting repeated traversals.
func (set *HashSet[T]) IsSubset(other *HashSet[T]) bool {
	return set == other || set.Len() <= other.Len() && containsAll(set.values, other.values)
}

// IsProperSubset returns true if the receiver is a subset of other and the two
// operands are not equal.
//
// Complexity: O(C) on average, where C is the total map capacity
// traversed or cleared during the call, counting repeated traversals.
func (set *HashSet[T]) IsProperSubset(other *HashSet[T]) bool {
	return set.Len() < other.Len() && containsAll(set.values, other.values)
}

// IsSuperset returns true if every identity in other is present in the
// receiver.
//
// Complexity: O(C) on average, where C is the total map capacity
// traversed or cleared during the call, counting repeated traversals.
func (set *HashSet[T]) IsSuperset(other *HashSet[T]) bool {
	return set == other || set.Len() >= other.Len() && containsAll(other.values, set.values)
}

// IsProperSuperset returns true if the receiver is a superset of other and the
// two operands are not equal.
//
// Complexity: O(C) on average, where C is the total map capacity
// traversed or cleared during the call, counting repeated traversals.
func (set *HashSet[T]) IsProperSuperset(other *HashSet[T]) bool {
	return set.Len() > other.Len() && containsAll(other.values, set.values)
}

// IsDisjoint returns true if the receiver and other share no value.
//
// Complexity: O(C) on average, where C is the total map capacity
// traversed or cleared during the call, counting repeated traversals.
func (set *HashSet[T]) IsDisjoint(other *HashSet[T]) bool {
	if set == other {
		return set.IsEmpty()
	}
	if set.Len() > other.Len() {
		set, other = other, set
	}
	for value := range set.values {
		if other.Contains(value) {
			return false
		}
	}
	return true
}

// UnionWith adds identities from every operand and returns how many were added.
//
// Complexity: O(C + len(others)) on average, where C is the total map capacity
// traversed or cleared during the call, counting repeated traversals.
func (set *HashSet[T]) UnionWith(others ...*HashSet[T]) (added int) {
	for _, other := range others {
		if other == set || other.IsEmpty() {
			continue
		}
		if set.IsEmpty() {
			if set.values == nil {
				set.values = make(map[T]struct{}, other.Len())
			}
			maps.Copy(set.values, other.values)
			added += other.Len()
			continue
		}
		for value := range other.values {
			added += set.Add(value)
		}
	}
	return added
}

// IntersectWith removes receiver identities absent from any operand and
// returns how many were removed.
//
// Complexity: O(C + len(others) + N*len(others)) on average, where C is the total map capacity
// traversed or cleared during the call, counting repeated traversals. N is the
// receiver's initial size.
func (set *HashSet[T]) IntersectWith(others ...*HashSet[T]) int {
	initial := set.Len()
	if initial == 0 || len(others) == 0 {
		return 0
	}

	first := smallestSet(others)
	if others[first].IsEmpty() {
		set.Clear()
		return initial
	}
	// Filter with the smallest operand first to reduce later scans.
	if other := others[first]; other != set {
		for value := range set.values {
			if !other.Contains(value) {
				delete(set.values, value)
			}
		}
	}
	for idx, other := range others {
		if set.IsEmpty() {
			break
		}
		if idx == first || other == set {
			continue
		}
		for value := range set.values {
			if !other.Contains(value) {
				delete(set.values, value)
			}
		}
	}
	return initial - set.Len()
}

// DifferenceWith removes identities present in any operand and returns how
// many were removed.
//
// Complexity: O(C + len(others)) on average, where C is the total map capacity
// traversed or cleared during the call, counting repeated traversals.
func (set *HashSet[T]) DifferenceWith(others ...*HashSet[T]) int {
	initial := set.Len()
	for _, other := range others {
		if set.IsEmpty() {
			break
		}
		if other == set {
			set.Clear()
			break
		}
		for value := range other.values {
			delete(set.values, value)
		}
	}
	return initial - set.Len()
}

// SymmetricDifferenceWith toggles identities present in an odd number of
// operands and returns how many receiver memberships changed.
//
// Complexity: O(C + len(others)) on average, where C is the total map capacity
// traversed or cleared during the call, counting repeated traversals.
func (set *HashSet[T]) SymmetricDifferenceWith(others ...*HashSet[T]) int {
	if len(others) == 0 {
		return 0
	}
	if len(others) == 1 && others[0] == set {
		changed := set.Len()
		set.Clear()
		return changed
	}

	toggles := others[0].values
	if len(others) > 1 {
		// Collect operand parity before changing the receiver, which may also
		// appear among the operands.
		toggles = make(map[T]struct{}, others[0].Len())
		maps.Copy(toggles, others[0].values)
		for _, other := range others[1:] {
			for value := range other.values {
				if _, exists := toggles[value]; exists {
					delete(toggles, value)
				} else {
					toggles[value] = struct{}{}
				}
			}
		}
	}
	if set.values == nil && len(toggles) > 0 {
		set.values = make(map[T]struct{}, len(toggles))
	}
	for value := range toggles {
		if set.Contains(value) {
			delete(set.values, value)
		} else {
			set.values[value] = struct{}{}
		}
	}
	return len(toggles)
}

// All returns a lazy iterator over the set in unspecified order.
//
// Complexity: O(C), where C is the number of allocated map slots.
func (set *HashSet[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for value := range set.values {
			if !yield(value) {
				return
			}
		}
	}
}

// Enumerate returns a lazy iterator over iteration positions and values in
// unspecified order.
//
// Complexity: O(C), where C is the number of allocated map slots.
func (set *HashSet[T]) Enumerate() iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		idx := 0
		for value := range set.values {
			if !yield(idx, value) {
				return
			}
			idx++
		}
	}
}

// Clear removes all values while keeping the set initialized for reuse.
//
// Complexity: O(C), where C is the number of allocated map slots.
func (set *HashSet[T]) Clear() {
	clear(set.values)
}

// MarshalJSON encodes the set as a JSON array in unspecified iteration order.
//
// Complexity: O(C), where C is the number of allocated map slots.
func (set *HashSet[T]) MarshalJSON() ([]byte, error) {
	return collection.Marshal(set)
}

func smallestSet[S interface{ Len() int }](sets []S) int {
	smallest := 0
	for idx := 1; idx < len(sets); idx++ {
		if sets[idx].Len() < sets[smallest].Len() {
			smallest = idx
		}
	}
	return smallest
}

func containsAll[T comparable](subset, superset map[T]struct{}) bool {
	for value := range subset {
		if _, ok := superset[value]; !ok {
			return false
		}
	}
	return true
}
