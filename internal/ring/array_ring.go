package ring

import (
	"fmt"
	"iter"
	"slices"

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

// IsFull reports whether the ring contains its capacity of values.
func (ring *ArrayRing[T]) IsFull() bool { return ring.count == len(ring.data) }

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

// Oldest returns the oldest value, or zero and false when empty.
func (ring *ArrayRing[T]) Oldest() (value T, ok bool) {
	if ring.count == 0 {
		return value, false
	}
	if ring.count == len(ring.data) {
		return ring.data[ring.next], true
	}
	return ring.data[0], true
}

// At returns the value at the logical position idx, or zero and false if invalid.
func (ring *ArrayRing[T]) At(idx int) (value T, ok bool) {
	if idx < 0 || idx >= ring.count {
		return value, false
	}
	if ring.count == len(ring.data) {
		remaining := len(ring.data) - ring.next
		if idx >= remaining {
			idx -= remaining
		} else {
			idx += ring.next
		}
	}
	return ring.data[idx], true
}

// Newest returns the newest value, or the zero value of T and false when empty.
func (ring *ArrayRing[T]) Newest() (value T, ok bool) {
	if ring.count == 0 {
		return value, false
	}
	return ring.data[ring.newestIndex()], true
}

// ReplaceNewest replaces the newest value and reports whether it existed.
func (ring *ArrayRing[T]) ReplaceNewest(value T) bool {
	if ring.count == 0 {
		return false
	}
	ring.data[ring.newestIndex()] = value
	return true
}

// newestIndex returns the slot before next in a nonempty ring.
func (ring *ArrayRing[T]) newestIndex() int {
	if ring.next == 0 {
		return len(ring.data) - 1
	}
	return ring.next - 1
}

// Truncate retains at most n newest values and clears discarded slots.
// Complexity: O(N).
func (ring *ArrayRing[T]) Truncate(n int) {
	if n >= ring.count {
		return
	}
	if n <= 0 {
		ring.Clear()
		return
	}
	if ring.count == len(ring.data) {
		slices.Reverse(ring.data[:ring.next])
		slices.Reverse(ring.data[ring.next:])
		slices.Reverse(ring.data)
	}
	copy(ring.data, ring.data[ring.count-n:ring.count])
	clear(ring.data[n:ring.count])
	ring.count = n
	ring.next = n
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
