package set

import (
	"iter"

	"github.com/stochastic-parrots/gollections"
	"github.com/stochastic-parrots/gollections/internal/set"
)

// HashSet is a map-backed [Set] using Go equality for value identity. Values
// must have reflexive equality; in particular, floating-point NaN values cannot
// be found after insertion. When T is an interface, every dynamic key must
// also be comparable. Its zero value is ready for use. A HashSet value must
// not be copied after first use; share its pointer instead.
type HashSet[T comparable] = set.HashSet[T]

var (
	_ Set[int]                           = &set.HashSet[int]{}
	_ Algebra[int, *HashSet[int]]        = &set.HashSet[int]{}
	_ InPlaceAlgebra[int, *HashSet[int]] = &set.HashSet[int]{}
)

// NewHashSet creates an empty hash set. Choose it when Go equality defines
// value identity; use [NewKeyedHashSet] when identity needs a derived key.
//
// N is the current number of values (Len()). C is the number of allocated
// map slots, which can exceed N after preallocation or removals.
//
// Performance Summary (Time Complexity):
//
//	Operation          Time Complexity
//	----------------   ---------------
//	IsEmpty()          O(1)
//	Len()              O(1)
//	All()              O(C)
//	Enumerate()        O(C)
//	Contains(x)        O(1) on average
//	Add(xs... T)       O(len(xs)) on average
//	Remove(xs... T)    O(len(xs)) on average
//	Clear()            O(C)
//	MarshalJSON()      O(C)
//
// Complexity: O(capacity).
func NewHashSet[T comparable](capacity int) *HashSet[T] { return set.NewHashSet[T](capacity) }

// HashSetFrom copies values from data into new map storage without retaining the source slice.
//
// N is the current number of values (Len()). C is the number of allocated
// map slots, which can exceed N after preallocation or removals.
//
// Performance Summary (Time Complexity):
//
//	Operation          Time Complexity
//	----------------   ---------------
//	IsEmpty()          O(1)
//	Len()              O(1)
//	All()              O(C)
//	Enumerate()        O(C)
//	Contains(x)        O(1) on average
//	Add(xs... T)       O(len(xs)) on average
//	Remove(xs... T)    O(len(xs)) on average
//	Clear()            O(C)
//	MarshalJSON()      O(C)
//
// Complexity: O(len(data)) on average.
func HashSetFrom[T comparable](data []T) *HashSet[T] { return set.NewHashSetFromSlice(data) }

// HashSetFromSeq consumes seq once, inserts unique values into map storage, and does not guarantee iteration order.
//
// N is the current number of values (Len()). C is the number of allocated
// map slots, which can exceed N after preallocation or removals.
//
// Performance Summary (Time Complexity):
//
//	Operation          Time Complexity
//	----------------   ---------------
//	IsEmpty()          O(1)
//	Len()              O(1)
//	All()              O(C)
//	Enumerate()        O(C)
//	Contains(x)        O(1) on average
//	Add(xs... T)       O(len(xs)) on average
//	Remove(xs... T)    O(len(xs)) on average
//	Clear()            O(C)
//	MarshalJSON()      O(C)
//
// Complexity: O(N) on average, where N is the number of values yielded by seq.
func HashSetFromSeq[T comparable](seq iter.Seq[T]) *HashSet[T] { return set.NewHashSetFromSeq(seq) }

// HashSetFromCollection uses values.Len() as the initial capacity and
// consumes values.All() once into independent map storage.
//
// C is the number of allocated slots in the result's map. For construction,
// N is values.Len(), L is the cost of computing it, and A is the cost of a
// full traversal of values.All(). A map-backed collection can have more
// allocated slots than the number of values it yields.
//
// Performance Summary (Time Complexity):
//
//	Operation          Time Complexity
//	----------------   ---------------
//	IsEmpty()          O(1)
//	Len()              O(1)
//	All()              O(C)
//	Enumerate()        O(C)
//	Contains(x)        O(1) on average
//	Add(xs... T)       O(len(xs)) on average
//	Remove(xs... T)    O(len(xs)) on average
//	Clear()            O(C)
//	MarshalJSON()      O(C)
//
// Complexity: O(N) on average plus L and A.
func HashSetFromCollection[T comparable](values gollections.Collection[T]) *HashSet[T] {
	result := NewHashSet[T](values.Len())
	for value := range values.All() {
		result.Add(value)
	}
	return result
}
