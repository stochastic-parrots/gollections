package set

import (
	"encoding/json"
	"iter"
	"slices"

	"github.com/stochastic-parrots/gollections"
)

// Source defines sized iteration over values for constructing sets.
// Len reports the number of values yielded by All.
type Source[T any] interface {
	All() iter.Seq[T]
	Len() int
}

// SourceFromSlice wraps values as a sized [Source] without copying the slice.
// Element updates made before iteration begins are visible to the source.
// Callers must not mutate the slice while it is being iterated.
//
// Performance Summary (Time Complexity):
//
//	Operation          Time Complexity
//	----------------   ---------------
//	All()              O(N)
//	Len()              O(1)
//
// Complexity: O(1).
func SourceFromSlice[T any](values []T) *SliceSource[T] {
	return &SliceSource[T]{values: values}
}

// SliceSource iterates over a slice as a [Source] without copying it. Its zero
// value represents an empty source; use [SourceFromSlice] to wrap a slice.
type SliceSource[T any] struct {
	values []T
}

// All returns a lazy iterator over the wrapped slice.
func (source *SliceSource[T]) All() iter.Seq[T] {
	return slices.Values(source.values)
}

// Len returns the number of values in the wrapped slice.
func (source *SliceSource[T]) Len() int {
	return len(source.values)
}

var _ Source[any] = (*SliceSource[any])(nil)

// Readonly defines a non-mutable view of a set.
type Readonly[T any] interface {
	gollections.Collection[T]

	// Contains returns true if the set contains a value with the same identity
	// as x according to the concrete implementation.
	Contains(x T) bool
}

// Set defines a mutable collection of values that are unique according to its
// concrete implementation's identity policy.
type Set[T any] interface {
	Readonly[T]

	// Add inserts every value in xs that does not already exist in the set.
	// Existing values are preserved.
	// When multiple values have the same identity, the first one is preserved.
	// It returns the number of values added, or zero when xs is empty.
	Add(xs ...T) (added int)

	// Remove deletes every value in xs whose identity belongs to the set.
	// It returns the number of values removed, or zero when xs is empty.
	// Repeated identities and absent values do not increase the count.
	Remove(xs ...T) (removed int)

	// Clear removes all values and leaves the set ready for reuse with the same
	// identity policy.
	Clear()
}

// Algebra defines pure set operations whose results preserve a concrete set
// type and its identity policy. Implementations do not mutate their operands.
//
// Operands and results have type S. Keyed sets apply the receiver's identity
// function to the values in each operand. Relations can be directional when
// sets use different identity functions.
type Algebra[T any, S Readonly[T]] interface {
	// Clone returns an independent set containing the receiver's values and
	// preserving its identity policy.
	Clone() S

	// Union returns a new set containing identities present in the receiver or
	// any other operand.
	Union(others ...S) S

	// Intersection returns a new set containing identities present in the
	// receiver and every other operand.
	Intersection(others ...S) S

	// Difference returns a new set containing receiver identities absent from
	// every other operand.
	Difference(others ...S) S

	// SymmetricDifference returns a new set containing identities present in an
	// odd number of the receiver and other operands.
	SymmetricDifference(others ...S) S

	// Equal returns true if the receiver and other contain the same identities.
	Equal(other S) bool

	// IsSubset returns true if every receiver identity is present in other.
	IsSubset(other S) bool

	// IsProperSubset returns true if the receiver is a subset of other and the
	// two operands are not equal.
	IsProperSubset(other S) bool

	// IsSuperset returns true if every identity in other is present in the
	// receiver.
	IsSuperset(other S) bool

	// IsProperSuperset returns true if the receiver is a superset of other and
	// the two operands are not equal.
	IsProperSuperset(other S) bool

	// IsDisjoint returns true if the receiver and other share no identity.
	IsDisjoint(other S) bool
}

// InPlaceAlgebra defines destructive set operations. Every operand is
// interpreted under the receiver's identity policy. Calling a method without
// operands leaves the receiver unchanged, and an operand may alias the
// receiver. Operands have type S.
type InPlaceAlgebra[T any, S Readonly[T]] interface {
	// UnionWith adds identities from every operand and returns how many were
	// added.
	UnionWith(others ...S) int

	// IntersectWith removes receiver identities absent from any operand and
	// returns how many were removed.
	IntersectWith(others ...S) int

	// DifferenceWith removes identities present in any operand and returns how
	// many were removed.
	DifferenceWith(others ...S) int

	// SymmetricDifferenceWith toggles identities present in an odd number of
	// operands and returns how many receiver memberships changed.
	SymmetricDifferenceWith(others ...S) int
}

// AsReadonly returns a [Readonly] view of the provided [Set].
//
// The returned view observes the same underlying set while preventing type
// assertion back to the mutable interface. It is not a snapshot and does not
// provide synchronization.
//
// The wrapper implements json.Marshaler through json.Marshal on the wrapped
// set, including the standard package's JSON validation and error wrapping.
func AsReadonly[T any](s Set[T]) *readonly[T] {
	if s == nil {
		return nil
	}
	return &readonly[T]{inner: s}
}

type readonly[T any] struct {
	inner Set[T]
}

func (w readonly[T]) Contains(x T) bool { return w.inner.Contains(x) }

func (w readonly[T]) All() iter.Seq[T] { return w.inner.All() }

func (w readonly[T]) Enumerate() iter.Seq2[int, T] { return w.inner.Enumerate() }

func (w readonly[T]) IsEmpty() bool { return w.inner.IsEmpty() }

func (w readonly[T]) Len() int { return w.inner.Len() }

func (w readonly[T]) MarshalJSON() ([]byte, error) { return json.Marshal(w.inner) }

var _ Readonly[any] = (*readonly[any])(nil)
