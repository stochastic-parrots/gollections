package ring

import (
	"encoding/json"
	"fmt"
	"iter"

	"github.com/stochastic-parrots/gollections"
)

// Readonly defines observation of a fixed-capacity ring.
type Readonly[T any] interface {
	gollections.Collection[T]

	// Cap returns the maximum number of values the ring can retain.
	Cap() int

	// IsFull reports whether Len equals Cap, including at zero capacity.
	IsFull() bool

	// Oldest returns the oldest value, or zero and false when empty.
	Oldest() (T, bool)

	// At returns the value at the logical position idx, or zero and false
	// when idx is outside [0, Len). Position zero is the oldest value.
	At(idx int) (T, bool)

	// Newest returns the newest value, or the zero value of T and false when empty.
	Newest() (T, bool)
}

// Ring defines a fixed-capacity buffer that retains values in insertion order.
type Ring[T any] interface {
	Readonly[T]

	// Push inserts a new value. When full, it returns the oldest value and true.
	// With spare capacity it returns the zero value of T and false.
	// Push panics when the ring has zero capacity.
	Push(value T) (evicted T, overwritten bool)

	// ReplaceNewest replaces the newest value without changing order or length.
	// It returns false if the ring is empty.
	ReplaceNewest(value T) bool

	// Truncate retains at most n newest values. If n is nonpositive,
	// it removes all values.
	Truncate(n int)

	// Clear removes all values and preserves capacity for reuse.
	Clear()
}

// AsReadonly returns a live view of the provided [Ring] that exposes only
// observation. Shared access follows the ring's synchronization requirements.
// Nil input returns nil. The wrapper uses fmt.Sprint and json.Marshal on the
// wrapped ring for formatting and JSON encoding.
func AsReadonly[T any](buffer Ring[T]) *readonly[T] {
	if buffer == nil {
		return nil
	}
	return &readonly[T]{inner: buffer}
}

type readonly[T any] struct {
	inner Ring[T]
}

func (w readonly[T]) IsFull() bool { return w.inner.IsFull() }

func (w readonly[T]) Oldest() (T, bool) { return w.inner.Oldest() }

func (w readonly[T]) At(idx int) (T, bool) { return w.inner.At(idx) }

func (w readonly[T]) Cap() int { return w.inner.Cap() }

func (w readonly[T]) Newest() (T, bool) { return w.inner.Newest() }

func (w readonly[T]) IsEmpty() bool { return w.inner.IsEmpty() }

func (w readonly[T]) Len() int { return w.inner.Len() }

func (w readonly[T]) All() iter.Seq[T] { return w.inner.All() }

func (w readonly[T]) Enumerate() iter.Seq2[int, T] { return w.inner.Enumerate() }

func (w readonly[T]) String() string { return fmt.Sprint(w.inner) }

func (w readonly[T]) MarshalJSON() ([]byte, error) { return json.Marshal(w.inner) }

var _ Readonly[int] = (*readonly[int])(nil)
