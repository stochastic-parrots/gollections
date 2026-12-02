// Package set provides mutable generic collections of unique values.
//
// # Implementations
//
// [HashSet] stores comparable values directly as Go map keys. Choose it when Go
// equality defines value identity. Its zero value is ready for use. Select it
// with [NewHashSet].
//
// [KeyedHashSet] stores arbitrary values and derives a comparable identity key
// through a caller-provided function. Choose it for values that are not
// comparable, or when only part of a value defines membership. The first value
// inserted for a key remains its representative. Its zero value is invalid;
// construct it with [NewKeyedHashSet].
//
// A KeyedHashSet identity must remain stable while a value belongs to the set. For
// example, when pointers are stored and the identity function reads a field,
// callers must not mutate that field until the value is removed.
//
// Hash identity must also be reflexive. Go floating-point NaN values are not
// equal to themselves, so they cannot be found after insertion into HashSet and
// must not be returned directly as KeyedHashSet keys. Use NewKeyedHashSet with a
// canonical comparable representation when NaN values need set membership.
// When HashSet uses an interface type, every dynamic value supplied as a key
// must be comparable, matching the requirements of a native Go map.
//
// # Construction
//
// [NewHashSet] and [NewKeyedHashSet] create empty sets. [HashSetFrom] and
// [KeyedHashSetFrom] copy values into map storage without retaining the source
// slice. [HashSetFromSeq] and [KeyedHashSetFromSeq] consume iterators once.
// From and FromSeq discard duplicates while preserving the first value
// encountered for each identity. [KeyedHashSetFromMap] shares its input map;
// [KeyedHashSetCloneMap] copies it. Both require every map key to match the
// identity of its value.
//
// Add and Remove accept zero, one, or many values and return the number of
// membership changes. Repeated identities are counted only once, and empty
// input returns zero without changing the set.
//
// # Set Algebra
//
// HashSet and KeyedHashSet implement [Algebra]. Clone, Union, Intersection,
// Difference, and SymmetricDifference return independent sets without modifying
// their receivers. Calling a receiver operation without additional operands
// returns a clone. Algebra methods accept operands of the same concrete type
// as the receiver, passed as pointers. Initialized set structs must not be
// copied. Use [HashSetFromSource] or [KeyedHashSetFromSource] to turn a sized
// collection into a set before applying algebra.
// [SourceFromSlice] wraps a slice without copying it, and [HashSetFrom] or
// [KeyedHashSetFrom] can build a set directly from a slice.
//
// For keyed sets, an operand's values are projected through the receiver's
// identity function, even when the other set has a different function.
// Values that project to the same key count as one membership. Union preserves
// the first representative encountered. Intersection and Difference preserve
// representatives from the receiver. SymmetricDifference uses the
// representative from the last operand that toggles an identity into the
// result. When multiple values in that operand project to the same key, the
// chosen representative is unspecified.
//
// [InPlaceAlgebra] provides UnionWith, IntersectWith, DifferenceWith, and
// SymmetricDifferenceWith when reusing an existing set is preferable to
// allocating an independent result. These methods are destructive, are safe
// when an operand aliases the receiver, and return the number of receiver
// memberships changed. With no operands they leave the receiver unchanged. If
// the expected final size of a union is known, creating an empty receiver with
// [NewHashSet] or [NewKeyedHashSet] and that capacity before calling UnionWith
// avoids map growth.
//
// Equal, IsSubset, IsProperSubset, IsSuperset, IsProperSuperset, and IsDisjoint
// are package functions over [Readonly] sets that use direct Go equality.
// Values that compare equal in Go count as one identity, even if an operand
// stores them under different keys. The By counterparts accept an identity
// function and apply it to all operands. Equality functions compare each
// operand with the first; disjointness functions require every pair to be
// disjoint. KeyedHashSet also exposes relations as methods that use the
// receiver's identity function. Receiver relations are directional when
// comparing sets constructed with different identity policies. The By
// functions require a non-nil keyOf that returns reflexive comparable keys.
//
// # Views, Iteration, And JSON
//
// [Set] exposes mutation, while [Readonly] contains observation and traversal
// operations. [AsReadonly] prevents callers from recovering the mutable set
// through a type assertion. The view observes the same underlying set; it is
// not a snapshot and does not make concurrent mutation safe.
//
// All and Enumerate iterate in unspecified order. Enumerate assigns consecutive
// positions starting at zero for that traversal only; those positions are not
// stable set indexes. Full traversal, Clear, and JSON marshaling depend on
// allocated map slots (C), which can exceed Len() after preallocation or
// removals. Iterators are lazy and callers must not mutate the set
// while iteration is running.
//
// HashSet and KeyedHashSet marshal as JSON arrays in unspecified iteration
// order. The Set and Readonly interfaces do not require JSON methods.
// The concrete types do not implement json.Unmarshaler because a JSON array
// does not encode the selected identity policy. Decode into []T and pass the
// values to the same HashSetFrom or KeyedHashSetFrom constructor family.
//
// Sets are not safe for concurrent use. Callers must synchronize access when
// any goroutine may mutate a shared set.
package set
