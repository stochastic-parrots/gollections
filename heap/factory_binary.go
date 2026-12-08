package heap

import (
	"cmp"
	"iter"
	"slices"

	"github.com/stochastic-parrots/gollections/internal/heap"
	"github.com/stochastic-parrots/gollections/internal/shared/ordering"
)

// BinaryHeap is a comparator-backed binary Heap. Its zero value is invalid;
// use NewBinaryFunc or NewBinary.
type BinaryHeap[T any] = heap.BinaryHeap[T]

var _ Heap[int] = &heap.BinaryHeap[int]{}

func checkPriority[T any](hasPriority func(T, T) bool) {
	if hasPriority == nil {
		panic("heap: nil priority comparator")
	}
}

func orderedPriority[T cmp.Ordered](order Order) func(T, T) bool {
	if order == Max {
		return ordering.Max[T]()
	}
	return ordering.Min[T]()
}

// NewBinaryFunc creates an empty binary heap with a stable strict-weak-order priority
// predicate. Choose it for O(1) Peek and O(log N) Pop or Replace.
// The predicate must remain stable for the heap's lifetime.
//
// Push uses the O(N + len(xs)) heapify path when the heap is empty or when
// len(xs) exceeds both N and 64. It uses
// O(len(xs) log (N + len(xs))) Amortized insertion otherwise. Growing the
// backing slice adds O(N + len(xs)) work to an individual call.
//
// Performance Summary (Time Complexity):
//
//	Operation         Time Complexity
//	---------------   ---------------
//	IsEmpty()         O(1)
//	Len()             O(1)
//	All()             O(N)
//	Enumerate()       O(N)
//	Push(xs... T)     O(len(xs) log (N + len(xs))) Amortized or O(N + len(xs))
//	Pop()             O(log N)
//	Peek()            O(1)
//	Drain()           O(N log N)
//	Replace(x)        O(log N)
//	Clear()           O(N)
//	MarshalJSON()     O(N)
//	String()          O(1)
//
// Complexity: O(capacity).
func NewBinaryFunc[T any](hasPriority func(T, T) bool, capacity int) *BinaryHeap[T] {
	checkPriority(hasPriority)
	return heap.NewBinaryHeap(capacity, hasPriority)
}

// BinaryFromFunc heapifies data in place and transfers its backing array.
// The caller must stop using data and every alias afterward. Use BinaryCloneFunc to preserve it.
// The predicate must be non-nil and define a stable strict weak ordering.
//
// Push uses the O(N + len(xs)) heapify path when the heap is empty or when
// len(xs) exceeds both N and 64. It uses
// O(len(xs) log (N + len(xs))) Amortized insertion otherwise. Growing the
// backing slice adds O(N + len(xs)) work to an individual call.
//
// Performance Summary (Time Complexity):
//
//	Operation         Time Complexity
//	---------------   ---------------
//	IsEmpty()         O(1)
//	Len()             O(1)
//	All()             O(N)
//	Enumerate()       O(N)
//	Push(xs... T)     O(len(xs) log (N + len(xs))) Amortized or O(N + len(xs))
//	Pop()             O(log N)
//	Peek()            O(1)
//	Drain()           O(N log N)
//	Replace(x)        O(log N)
//	Clear()           O(N)
//	MarshalJSON()     O(N)
//	String()          O(1)
//
// Complexity: O(len(data)).
func BinaryFromFunc[T any](hasPriority func(T, T) bool, data []T) *BinaryHeap[T] {
	checkPriority(hasPriority)
	return heap.NewBinaryHeapFromSlice(data, hasPriority)
}

// BinaryCloneFunc heapifies an independent shallow copy of data.
// It does not modify or retain data's backing array. The predicate must be non-nil
// and define a stable strict weak ordering.
//
// Push uses the O(N + len(xs)) heapify path when the heap is empty or when
// len(xs) exceeds both N and 64. It uses
// O(len(xs) log (N + len(xs))) Amortized insertion otherwise. Growing the
// backing slice adds O(N + len(xs)) work to an individual call.
//
// Performance Summary (Time Complexity):
//
//	Operation         Time Complexity
//	---------------   ---------------
//	IsEmpty()         O(1)
//	Len()             O(1)
//	All()             O(N)
//	Enumerate()       O(N)
//	Push(xs... T)     O(len(xs) log (N + len(xs))) Amortized or O(N + len(xs))
//	Pop()             O(log N)
//	Peek()            O(1)
//	Drain()           O(N log N)
//	Replace(x)        O(log N)
//	Clear()           O(N)
//	MarshalJSON()     O(N)
//	String()          O(1)
//
// Complexity: O(len(data)).
func BinaryCloneFunc[T any](hasPriority func(T, T) bool, data []T) *BinaryHeap[T] {
	checkPriority(hasPriority)
	return heap.NewBinaryHeapCloneSlice(data, hasPriority)
}

// BinaryFromSeqFunc consumes seq once into new storage and heapifies the collected values.
// The predicate must be non-nil and define a stable strict weak ordering.
//
// Push uses the O(N + len(xs)) heapify path when the heap is empty or when
// len(xs) exceeds both N and 64. It uses
// O(len(xs) log (N + len(xs))) Amortized insertion otherwise. Growing the
// backing slice adds O(N + len(xs)) work to an individual call.
//
// Performance Summary (Time Complexity):
//
//	Operation         Time Complexity
//	---------------   ---------------
//	IsEmpty()         O(1)
//	Len()             O(1)
//	All()             O(N)
//	Enumerate()       O(N)
//	Push(xs... T)     O(len(xs) log (N + len(xs))) Amortized or O(N + len(xs))
//	Pop()             O(log N)
//	Peek()            O(1)
//	Drain()           O(N log N)
//	Replace(x)        O(log N)
//	Clear()           O(N)
//	MarshalJSON()     O(N)
//	String()          O(1)
//
// Complexity: O(N), where N is the number of values yielded by seq.
func BinaryFromSeqFunc[T any](hasPriority func(T, T) bool, seq iter.Seq[T]) *BinaryHeap[T] {
	checkPriority(hasPriority)
	return heap.NewBinaryHeapFromSlice(slices.Collect(seq), hasPriority)
}

// NewBinary creates an empty heap using T's natural order in the selected direction.
//
// Push uses the O(N + len(xs)) heapify path when the heap is empty or when
// len(xs) exceeds both N and 64. It uses
// O(len(xs) log (N + len(xs))) Amortized insertion otherwise. Growing the
// backing slice adds O(N + len(xs)) work to an individual call.
//
// Performance Summary (Time Complexity):
//
//	Operation         Time Complexity
//	---------------   ---------------
//	IsEmpty()         O(1)
//	Len()             O(1)
//	All()             O(N)
//	Enumerate()       O(N)
//	Push(xs... T)     O(len(xs) log (N + len(xs))) Amortized or O(N + len(xs))
//	Pop()             O(log N)
//	Peek()            O(1)
//	Drain()           O(N log N)
//	Replace(x)        O(log N)
//	Clear()           O(N)
//	MarshalJSON()     O(N)
//	String()          O(1)
//
// Complexity: O(capacity).
func NewBinary[T cmp.Ordered](order Order, capacity int) *BinaryHeap[T] {
	return NewBinaryFunc(orderedPriority[T](order), capacity)
}

// BinaryFrom heapifies data in place using T's natural order and transfers its backing array.
// The caller must stop using data and every alias afterward. Use BinaryClone to preserve it.
//
// Push uses the O(N + len(xs)) heapify path when the heap is empty or when
// len(xs) exceeds both N and 64. It uses
// O(len(xs) log (N + len(xs))) Amortized insertion otherwise. Growing the
// backing slice adds O(N + len(xs)) work to an individual call.
//
// Performance Summary (Time Complexity):
//
//	Operation         Time Complexity
//	---------------   ---------------
//	IsEmpty()         O(1)
//	Len()             O(1)
//	All()             O(N)
//	Enumerate()       O(N)
//	Push(xs... T)     O(len(xs) log (N + len(xs))) Amortized or O(N + len(xs))
//	Pop()             O(log N)
//	Peek()            O(1)
//	Drain()           O(N log N)
//	Replace(x)        O(log N)
//	Clear()           O(N)
//	MarshalJSON()     O(N)
//	String()          O(1)
//
// Complexity: O(len(data)).
func BinaryFrom[T cmp.Ordered](order Order, data []T) *BinaryHeap[T] {
	return BinaryFromFunc(orderedPriority[T](order), data)
}

// BinaryClone heapifies an independent shallow copy of data using T's natural order.
//
// Push uses the O(N + len(xs)) heapify path when the heap is empty or when
// len(xs) exceeds both N and 64. It uses
// O(len(xs) log (N + len(xs))) Amortized insertion otherwise. Growing the
// backing slice adds O(N + len(xs)) work to an individual call.
//
// Performance Summary (Time Complexity):
//
//	Operation         Time Complexity
//	---------------   ---------------
//	IsEmpty()         O(1)
//	Len()             O(1)
//	All()             O(N)
//	Enumerate()       O(N)
//	Push(xs... T)     O(len(xs) log (N + len(xs))) Amortized or O(N + len(xs))
//	Pop()             O(log N)
//	Peek()            O(1)
//	Drain()           O(N log N)
//	Replace(x)        O(log N)
//	Clear()           O(N)
//	MarshalJSON()     O(N)
//	String()          O(1)
//
// Complexity: O(len(data)).
func BinaryClone[T cmp.Ordered](order Order, data []T) *BinaryHeap[T] {
	return BinaryCloneFunc(orderedPriority[T](order), data)
}

// BinaryFromSeq consumes seq once into new storage and heapifies the collected values.
//
// Push uses the O(N + len(xs)) heapify path when the heap is empty or when
// len(xs) exceeds both N and 64. It uses
// O(len(xs) log (N + len(xs))) Amortized insertion otherwise. Growing the
// backing slice adds O(N + len(xs)) work to an individual call.
//
// Performance Summary (Time Complexity):
//
//	Operation         Time Complexity
//	---------------   ---------------
//	IsEmpty()         O(1)
//	Len()             O(1)
//	All()             O(N)
//	Enumerate()       O(N)
//	Push(xs... T)     O(len(xs) log (N + len(xs))) Amortized or O(N + len(xs))
//	Pop()             O(log N)
//	Peek()            O(1)
//	Drain()           O(N log N)
//	Replace(x)        O(log N)
//	Clear()           O(N)
//	MarshalJSON()     O(N)
//	String()          O(1)
//
// Complexity: O(N), where N is the number of values yielded by seq.
func BinaryFromSeq[T cmp.Ordered](order Order, seq iter.Seq[T]) *BinaryHeap[T] {
	return BinaryFromSeqFunc(orderedPriority[T](order), seq)
}
