package prioritymap

import (
	"cmp"

	"github.com/stochastic-parrots/gollections/internal/prioritymap"
	"github.com/stochastic-parrots/gollections/internal/shared/ordering"
)

// PairingHeapPriorityMap is an indexed, pointer-based pairing heap. Its zero value is invalid;
// use NewPairingHeapFunc or NewPairingHeap.
// Keys must equal themselves; Set and Improve panic for non-reflexive keys.
type PairingHeapPriorityMap[K comparable, P any] = prioritymap.PairingPriorityMap[K, P]

var _ PriorityMap[int, any] = &prioritymap.PairingPriorityMap[int, any]{}

// NewPairingHeapFunc creates an indexed pairing-heap priority map with a stable
// strict-weak-order predicate. hasPriority(a, b) returns true when a has
// higher priority than b. Choose it when priority improvements are frequent.
// It panics for a nil predicate. The freelist retains at most capacity nodes;
// zero capacity disables freelist retention.
// An improvement performs a lookup, at most one cut, and one heap link, so its
// immediate heap work is O(1). Pop later consolidates children in two passes.
// The amortized rows account for this deferred work across mixed operations,
// using a conservative O(log N) bound for Improve.
// N is the current number of entries (Len()). C is the number of allocated
// key-index slots, which may differ from the constructor's capacity argument.
// Preallocation or growth followed by removals can leave C much larger than N.
// The O(C) iterator rows describe full traversal: iteration examines index
// slots, including empty ones. Clear scans the index and visits N heap nodes.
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
//	Update(key, priority)    O(log N) Amortized
//	Improve(key, priority)   O(log N) Amortized
//	Remove(key)              O(log N) Amortized
//	Pop()                    O(log N) Amortized
//	Drain()                  O(N log N) Amortized
//	Clear()                  O(C)
//
// Complexity: O(capacity).
func NewPairingHeapFunc[K comparable, P any](hasPriority func(P, P) bool, capacity int) *PairingHeapPriorityMap[K, P] {
	if hasPriority == nil {
		panic("prioritymap: nil priority comparator")
	}
	return prioritymap.NewPairingPriorityMapWithCapacity[K](capacity, hasPriority)
}

// NewPairingHeap creates an empty priority map using P's natural order.
// An improvement performs a lookup, at most one cut, and one heap link, so its
// immediate heap work is O(1). Pop later consolidates children in two passes.
// The amortized rows account for this deferred work across mixed operations,
// using a conservative O(log N) bound for Improve.
// N is the current number of entries (Len()). C is the number of allocated
// key-index slots, which may differ from the constructor's capacity argument.
// Preallocation or growth followed by removals can leave C much larger than N.
// The O(C) iterator rows describe full traversal: iteration examines index
// slots, including empty ones. Clear scans the index and visits N heap nodes.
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
//	Update(key, priority)    O(log N) Amortized
//	Improve(key, priority)   O(log N) Amortized
//	Remove(key)              O(log N) Amortized
//	Pop()                    O(log N) Amortized
//	Drain()                  O(N log N) Amortized
//	Clear()                  O(C)
//
// Complexity: O(capacity).
func NewPairingHeap[K comparable, P cmp.Ordered](order Order, capacity int) *PairingHeapPriorityMap[K, P] {
	if order == Max {
		return NewPairingHeapFunc[K](ordering.Max[P](), capacity)
	}
	return NewPairingHeapFunc[K](ordering.Min[P](), capacity)
}
