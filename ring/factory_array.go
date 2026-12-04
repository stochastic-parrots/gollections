package ring

import "github.com/stochastic-parrots/gollections/internal/ring"

// ArrayRing is a fixed-capacity ring backed by a circular array. Its zero value
// is empty with capacity zero. Construct it with [NewArray] before calling Push.
type ArrayRing[T any] = ring.ArrayRing[T]

var _ Ring[int] = (*ArrayRing[int])(nil)

// NewArray creates an empty ring that retains up to capacity values.
// Use it for bounded histories where each insertion into a full ring returns
// the evicted value. It panics if capacity is not positive.
//
// N is the current number of values in the ring.
//
// Performance Summary (Time Complexity):
//
//	Operation              Time Complexity
//	--------------------   ---------------
//	IsEmpty()              O(1)
//	IsFull()               O(1)
//	Len()                  O(1)
//	All()                  O(N)
//	Enumerate()            O(N)
//	Cap()                  O(1)
//	Oldest()               O(1)
//	Newest()               O(1)
//	At(idx)                O(1)
//	Push(value)            O(1)
//	ReplaceNewest(value)   O(1)
//	Truncate(n)            O(N)
//	Clear()                O(N)
//	MarshalJSON()          O(N)
//	String()               O(1)
//
// Complexity: O(capacity).
func NewArray[T any](capacity int) *ArrayRing[T] { return ring.NewArrayRing[T](capacity) }
