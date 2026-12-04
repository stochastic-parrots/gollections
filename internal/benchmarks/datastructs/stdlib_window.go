package datastructs

import "container/ring"

// StdLibRingWindow uses preallocated container/ring nodes as a bounded window.
type StdLibRingWindow[T any] struct {
	// The count distinguishes unused nodes from occupied nodes holding a nil value.
	next     *ring.Ring
	capacity int
	count    int
}

// NewStdLibRingWindow creates an empty window with the given positive capacity.
func NewStdLibRingWindow[T any](capacity int) *StdLibRingWindow[T] {
	if capacity <= 0 {
		panic("stdlib ring window: capacity must be positive")
	}
	return &StdLibRingWindow[T]{next: ring.New(capacity), capacity: capacity}
}

// Push writes to the next node, returning the oldest value when full.
func (w *StdLibRingWindow[T]) Push(value T) (evicted T, overwritten bool) {
	overwritten = w.count == w.capacity
	if overwritten {
		evicted, _ = w.next.Value.(T)
	} else {
		w.count++
	}
	w.next.Value = value
	w.next = w.next.Next()
	return evicted, overwritten
}

// UpdateBack applies update to the newest value when present.
func (w *StdLibRingWindow[T]) UpdateBack(update func(T) T) {
	if w.count == 0 {
		return
	}
	newest := w.next.Prev()
	value, _ := newest.Value.(T)
	newest.Value = update(value)
}

// Clear zeros occupied nodes for reuse.
func (w *StdLibRingWindow[T]) Clear() {
	node := w.next
	for range w.count {
		node = node.Prev()
		node.Value = nil
	}
	w.count = 0
}
