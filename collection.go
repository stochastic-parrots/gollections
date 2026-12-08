package gollections

import (
	"iter"
)

// Collection defines the basic operations for a generic data structure.
//
// Iterators returned by a Collection are lazy and observe the collection when
// iteration begins. Callers must not mutate the collection while an iterator is
// running unless the iterator explicitly documents destructive behavior.
type Collection[T any] interface {
	// IsEmpty returns true if the collection is empty.
	IsEmpty() bool

	// Len returns the number of elements in the collection.
	Len() int

	// All returns an iterator for the collection.
	//
	// Iteration order is defined by the concrete collection contract.
	// The collection must not be mutated while the iterator is running.
	All() iter.Seq[T]

	// Enumerate returns an iterator that yields both the zero-based iteration
	// position and the element.
	//
	// For ordered collections, values follow the order documented for All.
	// For unordered collections, the position applies only to the current
	// traversal, and separate traversals may yield different orders.
	// The collection must not be mutated while the iterator is running.
	Enumerate() iter.Seq2[int, T]
}
