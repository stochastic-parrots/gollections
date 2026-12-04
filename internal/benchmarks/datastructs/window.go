package datastructs

import (
	"github.com/stochastic-parrots/gollections/internal/deque"
	"github.com/stochastic-parrots/gollections/internal/ring"
)

// WindowBuffer stores values up to a fixed limit and reports evictions on insertion.
type WindowBuffer[T any] interface {
	Push(T) (T, bool)
}

// BucketWindowBuffer adds the operations needed to rotate and update time buckets.
type BucketWindowBuffer[T any] interface {
	WindowBuffer[T]
	Clear()
	UpdateBack(update func(T) T)
}

// RingWindow adapts the array ring to the bucket update operation.
type RingWindow[T any] struct {
	*ring.ArrayRing[T]
}

// NewRingWindow creates a window buffer backed by an array ring.
func NewRingWindow[T any](capacity int) *RingWindow[T] {
	return &RingWindow[T]{ArrayRing: ring.NewArrayRing[T](capacity)}
}

// UpdateBack applies update to the newest value when present.
func (w *RingWindow[T]) UpdateBack(update func(T) T) {
	if value, ok := w.Newest(); ok {
		w.ReplaceNewest(update(value))
	}
}

// DequeWindow implements a bounded window using a preallocated array deque.
type DequeWindow[T any] struct {
	buffer   *deque.RingBufferDeque[T]
	capacity int
}

// NewDequeWindow creates an empty window buffer with a positive capacity.
func NewDequeWindow[T any](capacity int) *DequeWindow[T] {
	return &DequeWindow[T]{buffer: deque.NewRingBufferDeque[T](capacity), capacity: capacity}
}

// Push appends the value, evicting the oldest when the window is full.
func (w *DequeWindow[T]) Push(value T) (evicted T, overwritten bool) {
	if w.buffer.Len() == w.capacity {
		evicted, overwritten = w.buffer.Shift()
	}
	w.buffer.Append(value)
	return evicted, overwritten
}

// UpdateBack applies update to the newest value when present.
func (w *DequeWindow[T]) UpdateBack(update func(T) T) {
	if value, ok := w.buffer.Pop(); ok {
		w.buffer.Append(update(value))
	}
}

// Clear removes all values and retains the backing storage.
func (w *DequeWindow[T]) Clear() { w.buffer.Clear() }
