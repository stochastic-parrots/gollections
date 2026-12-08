package prioritymap

import (
	"cmp"

	"github.com/stochastic-parrots/gollections/internal/prioritymap"
	"github.com/stochastic-parrots/gollections/internal/shared/ordering"
)

// BinaryHeapPriorityMap is an indexed, slice-backed binary heap. Its zero value is invalid;
// use NewBinaryHeapFunc or NewBinaryHeap.
// Keys must equal themselves; Set and Improve panic for non-reflexive keys.
type BinaryHeapPriorityMap[K comparable, P any] = prioritymap.BinaryPriorityMap[K, P]

var _ PriorityMap[int, any] = &prioritymap.BinaryPriorityMap[int, any]{}

// NewBinaryHeapFunc creates an indexed binary-heap priority map with a stable
// strict-weak-order predicate. hasPriority(a, b) returns true when a has
// higher priority than b. Choose it for predictable O(log N) updates.
// It panics for a nil predicate. Lookup and Peek are O(1); updates and Pop are O(log N).
//
// N is the current number of entries (Len()). C is the number of allocated
// key-index slots, which can exceed N after preallocation or removals.
//
// Inserting a new key with Set or Improve is O(log N) amortized. Growing the
// backing slice adds O(N) work to an individual insertion.
//
// Performance Summary (Time Complexity):
//
//	Operation                Time Complexity
//	----------------------   ---------------
//	Get(key)                 O(1)
//	Contains(key)            O(1)
//	Keys()                   O(C)
//	Values()                 O(C)
//	All()                    O(C)
//	IsEmpty()                O(1)
//	Len()                    O(1)
//	Peek()                   O(1)
//	Set(key, priority)       O(log N) Amortized
//	Update(key, priority)    O(log N)
//	Improve(key, priority)   O(log N) Amortized
//	Remove(key)              O(log N)
//	Pop()                    O(log N)
//	Drain()                  O(N log N)
//	Clear()                  O(C)
//
// Complexity: O(capacity).
func NewBinaryHeapFunc[K comparable, P any](hasPriority func(P, P) bool, capacity int) *BinaryHeapPriorityMap[K, P] {
	if hasPriority == nil {
		panic("prioritymap: nil priority comparator")
	}
	return prioritymap.NewBinaryPriorityMap[K](capacity, hasPriority)
}

// NewBinaryHeap creates an empty priority map using P's natural order.
//
// N is the current number of entries (Len()). C is the number of allocated
// key-index slots, which can exceed N after preallocation or removals.
//
// Inserting a new key with Set or Improve is O(log N) amortized. Growing the
// backing slice adds O(N) work to an individual insertion.
//
// Performance Summary (Time Complexity):
//
//	Operation                Time Complexity
//	----------------------   ---------------
//	Get(key)                 O(1)
//	Contains(key)            O(1)
//	Keys()                   O(C)
//	Values()                 O(C)
//	All()                    O(C)
//	IsEmpty()                O(1)
//	Len()                    O(1)
//	Peek()                   O(1)
//	Set(key, priority)       O(log N) Amortized
//	Update(key, priority)    O(log N)
//	Improve(key, priority)   O(log N) Amortized
//	Remove(key)              O(log N)
//	Pop()                    O(log N)
//	Drain()                  O(N log N)
//	Clear()                  O(C)
//
// Complexity: O(capacity).
func NewBinaryHeap[K comparable, P cmp.Ordered](order Order, capacity int) *BinaryHeapPriorityMap[K, P] {
	if order == Max {
		return NewBinaryHeapFunc[K](ordering.Max[P](), capacity)
	}
	return NewBinaryHeapFunc[K](ordering.Min[P](), capacity)
}
