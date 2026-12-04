package ring

import (
	"fmt"
	"iter"

	"github.com/stochastic-parrots/gollections/internal/shared/collection"
)

// ArrayRing retains values in a fixed-capacity circular array.
type ArrayRing[T any] struct {
	// Live slots form a prefix until the ring fills. Once full, next is
	// both the next write position and the position of the oldest value.
	data  []T
	next  int
	count int
}

// NewArrayRing creates an empty ring and panics for a nonpositive capacity.
func NewArrayRing[T any](capacity int) *ArrayRing[T] {
	if capacity <= 0 {
		panic("ring: capacity must be positive")
	}
	return &ArrayRing[T]{data: make([]T, capacity)}
}

// Cap returns the fixed capacity.
func (ring *ArrayRing[T]) Cap() int { return len(ring.data) }

// IsEmpty reports whether the ring has no values.
func (ring *ArrayRing[T]) IsEmpty() bool { return ring.count == 0 }

// Len returns the number of live values.
func (ring *ArrayRing[T]) Len() int { return ring.count }

// Push inserts value and returns any evicted value. It panics at zero capacity.
func (ring *ArrayRing[T]) Push(value T) (evicted T, overwritten bool) {
	capacity := len(ring.data)
	idx := ring.next
	slot := &ring.data[idx]
	overwritten = ring.count == capacity
	if overwritten {
		evicted = *slot
	} else {
		ring.count++
	}
	*slot = value
	idx++
	if idx == capacity {
		idx = 0
	}
	ring.next = idx
	return evicted, overwritten
}

// Back returns the newest value, or the zero value of T and false when empty.
func (ring *ArrayRing[T]) Back() (value T, ok bool) {
	if ring.count == 0 {
		return value, false
	}
	return ring.data[ring.backIndex()], true
}

// ReplaceBack replaces the newest value and reports whether it existed.
func (ring *ArrayRing[T]) ReplaceBack(value T) bool {
	if ring.count == 0 {
		return false
	}
	ring.data[ring.backIndex()] = value
	return true
}

// backIndex returns the slot before next in a nonempty ring.
func (ring *ArrayRing[T]) backIndex() int {
	if ring.next == 0 {
		return len(ring.data) - 1
	}
	return ring.next - 1
}

// Clear zeros the live slots and resets the ring for reuse.
// Complexity: O(N).
func (ring *ArrayRing[T]) Clear() {
	clear(ring.data[:ring.count])
	ring.count = 0
	ring.next = 0
}

// All yields values from oldest to newest.
// Complexity: O(N) for a full traversal.
func (ring *ArrayRing[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		first, second := ring.runs()
		for _, value := range first {
			if !yield(value) {
				return
			}
		}
		for _, value := range second {
			if !yield(value) {
				return
			}
		}
	}
}

// Enumerate yields zero-based positions and values from oldest to newest.
// Complexity: O(N) for a full traversal.
func (ring *ArrayRing[T]) Enumerate() iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		first, second := ring.runs()
		for idx, value := range first {
			if !yield(idx, value) {
				return
			}
		}
		for idx, value := range second {
			if !yield(len(first)+idx, value) {
				return
			}
		}
	}
}

// runs returns the contiguous spans in traversal order.
func (ring *ArrayRing[T]) runs() (first, second []T) {
	if ring.count == len(ring.data) {
		return ring.data[ring.next:], ring.data[:ring.next]
	}
	return ring.data[:ring.count], nil
}

// Format formats values in insertion order, with a fixed display limit.\n//\n// Complexity: O(1).
func (ring *ArrayRing[T]) Format(state fmt.State, verb rune) {
	collection.Format(state, verb, ring, len(ring.data))
}

// String returns a formatted representation of the ring.
func (ring *ArrayRing[T]) String() string { return fmt.Sprint(ring) }

// MarshalJSON encodes the ring as an array from oldest to newest.
func (ring *ArrayRing[T]) MarshalJSON() ([]byte, error) { return collection.Marshal(ring) }
