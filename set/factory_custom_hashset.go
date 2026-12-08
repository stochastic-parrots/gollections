package set

import (
	"hash/maphash"
	"iter"

	"github.com/stochastic-parrots/gollections/internal/set"
)

// CustomHashSet stores arbitrary values using a maphash.Hasher to determine
// membership. The first value inserted for an identity remains its
// representative. Its zero value is invalid. Use NewHashSetWithHasher and share its
// pointer because an initialized CustomHashSet must not be copied.
type CustomHashSet[T any] = set.CustomHashSet[T]

var (
	_ Set[any]                                 = &CustomHashSet[any]{}
	_ Algebra[any, *CustomHashSet[any]]        = &CustomHashSet[any]{}
	_ InPlaceAlgebra[any, *CustomHashSet[any]] = &CustomHashSet[any]{}
)

func checkHasher[T any](hasher maphash.Hasher[T]) {
	if hasher == nil {
		panic("set: nil hasher")
	}
}

// NewHashSetWithHasher creates an empty set with the requested initial capacity.
// The hasher defines membership for any element type. It panics if hasher is
// nil. Equal values must produce identical hashes, and that identity must
// remain stable while a value belongs to the set.
//
// N is the number of values in the set and C is the number of allocated map
// slots. Bounds assume constant-time hashing and equality and bounded average
// collision buckets. JSON encoding costs depend on the values.
//
// Performance Summary (Time Complexity):
//
//	Operation          Time Complexity
//	----------------   --------------------------------------------
//	IsEmpty()          O(1)
//	Len()              O(1)
//	All()              O(C + N)
//	Enumerate()        O(C + N)
//	Contains(x)        O(1) on average
//	Add(xs... T)       O(len(xs)) on average
//	Remove(xs... T)    O(len(xs)) on average
//	Clear()            O(C)
//	MarshalJSON()      O(C + N)
//
// Complexity: O(capacity).
func NewHashSetWithHasher[T any](hasher maphash.Hasher[T], capacity int) *CustomHashSet[T] {
	checkHasher(hasher)
	return set.NewCustomHashSet(hasher, capacity)
}

// HashSetFromWithHasher copies values from data into independent buckets and keeps
// the first representative for each identity. It panics if hasher is nil.
//
// N is the number of values in the set and C is the number of allocated map
// slots. Bounds assume constant-time hashing and equality and bounded average
// collision buckets. JSON encoding costs depend on the values.
//
// Performance Summary (Time Complexity):
//
//	Operation          Time Complexity
//	----------------   --------------------------------------------
//	IsEmpty()          O(1)
//	Len()              O(1)
//	All()              O(C + N)
//	Enumerate()        O(C + N)
//	Contains(x)        O(1) on average
//	Add(xs... T)       O(len(xs)) on average
//	Remove(xs... T)    O(len(xs)) on average
//	Clear()            O(C)
//	MarshalJSON()      O(C + N)
//
// Complexity: O(len(data)) Amortized on average.
func HashSetFromWithHasher[T any](hasher maphash.Hasher[T], data []T) *CustomHashSet[T] {
	result := NewHashSetWithHasher(hasher, len(data))
	result.Add(data...)
	return result
}

// HashSetFromSeqWithHasher consumes seq once and keeps the first representative for
// each identity. It panics if hasher is nil.
//
// N is the number of values in the set and C is the number of allocated map
// slots. Bounds assume constant-time hashing and equality and bounded average
// collision buckets. JSON encoding costs depend on the values.
//
// Performance Summary (Time Complexity):
//
//	Operation          Time Complexity
//	----------------   --------------------------------------------
//	IsEmpty()          O(1)
//	Len()              O(1)
//	All()              O(C + N)
//	Enumerate()        O(C + N)
//	Contains(x)        O(1) on average
//	Add(xs... T)       O(len(xs)) on average
//	Remove(xs... T)    O(len(xs)) on average
//	Clear()            O(C)
//	MarshalJSON()      O(C + N)
//
// The bound excludes the cost of traversing seq.
//
// Complexity: O(number of yielded values) Amortized on average.
func HashSetFromSeqWithHasher[T any](hasher maphash.Hasher[T], seq iter.Seq[T]) *CustomHashSet[T] {
	checkHasher(hasher)
	return set.NewCustomHashSetFromSeq(hasher, 0, seq)
}
