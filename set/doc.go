// Package set provides mutable generic collections of unique values.
//
// # Implementations
//
// [HashSet] stores comparable values directly as Go map keys. Choose it when Go
// equality defines value identity. Its zero value is ready for use. Select it
// with [NewHashSet].
//
// [CustomHashSet] stores arbitrary values and uses a [hash/maphash.Hasher] for hashing
// and equality. Choose it for slices or other non-comparable values, or when
// only part of a value defines membership. The first value inserted for an
// identity remains its representative. Collision slices are allocated when
// distinct identities share a hash. Its zero value is invalid. Construct it
// with [NewHashSetWithHasher].
//
// Equal values must produce the same hash, and the hasher's equality must be
// reflexive, symmetric, and transitive. Hash and equality must remain stable
// while a value belongs to the set. For example, when a hasher uses the
// contents of a byte slice, those bytes must stay unchanged until removal.
// Use the supplied hash only during the Hash call. The set reuses that state.
//
// Go floating-point NaN values are not equal to themselves, so they cannot be
// found after insertion into HashSet. Use CustomHashSet with a hasher that gives
// NaN values a reflexive identity when they need set membership.
// When HashSet uses an interface type, every dynamic value supplied as a key
// must be comparable, matching the requirements of a native Go map.
//
// # Construction
//
// [NewHashSet] and [NewHashSetWithHasher] create empty sets. [HashSetFrom] and
// [HashSetFromWithHasher] copy values into set storage without retaining the source
// slice. [HashSetFromSeq] and [HashSetFromSeqWithHasher] consume iterators once.
// Pass a collection's All() iterator to either FromSeq constructor.
// These constructors discard duplicates and preserve the first value
// encountered for each identity. These are shallow copies of the values.
//
// Add and Remove accept zero, one, or many values and return the number of
// membership changes. Repeated identities are counted only once, and empty
// input returns zero without changing the set.
//
// # Set Algebra
//
// HashSet and CustomHashSet implement [Algebra]. Clone, Union, Intersection,
// Difference, and SymmetricDifference return independent sets without modifying
// their receivers. Calling a receiver operation without additional operands
// returns a clone. Algebra methods accept operands of the same concrete type
// as the receiver, passed as pointers. Initialized set structs must not be
// copied. To use a slice, sequence, or collection as an operand, construct
// a set from its values first.
//
// CustomHashSet applies the receiver's hasher to an operand's values, even when
// the other set uses a different hasher.
// Equal values under that hasher count as one membership. Union preserves
// the first representative encountered. Intersection and Difference preserve
// representatives from the receiver. SymmetricDifference uses the
// representative from the last operand that toggles an identity into the
// result. When multiple values in that operand compare equal, the
// chosen representative is unspecified.
//
// [InPlaceAlgebra] provides UnionWith, IntersectWith, DifferenceWith, and
// SymmetricDifferenceWith when reusing an existing set is preferable to
// allocating an independent result. These methods are destructive, are safe
// when an operand aliases the receiver, and return the number of receiver
// memberships changed. With no operands they leave the receiver unchanged. If
// the expected final size of a union is known, creating an empty receiver with
// [NewHashSet] or [NewHashSetWithHasher] and that capacity before calling UnionWith
// avoids map growth.
//
// The package functions [Equal], [IsSubset], [IsProperSubset], [IsSuperset],
// [IsProperSuperset], and [IsDisjoint] use an explicit hasher for every
// operand. Equal compares each operand with the first. IsDisjoint checks
// every pair. The functions [Union], [Intersection], [Difference], and
// [SymmetricDifference] use the same policy and return a new [CustomHashSet].
// Both families accept [Readonly] operands, so a call can mix HashSet,
// CustomHashSet, and readonly views over the same element type. Each identity
// counts once per operand under the supplied hasher. CustomHashSet receiver
// methods use the receiver's hasher.
//
// # Complexity Assumptions
//
// Algebra and relation bounds assume constant-time hashing and equality,
// and bounded collision buckets and temporary index probes on average. The
// traversal cost depends on each operand's implementation. Adverse hash
// collisions or more expensive hashers can increase the cost.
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
// stable set indexes. Full traversal and JSON marshaling depend on both the
// number of values and the allocated map slots. Clear depends on allocated map
// slots. Iterators are lazy and callers must not mutate the set
// while iteration is running.
//
// HashSet and CustomHashSet marshal as JSON arrays in unspecified iteration
// order. The Set and Readonly interfaces do not require JSON methods.
// The concrete types do not implement json.Unmarshaler because a JSON array
// does not encode the selected identity policy. Decode into []T and pass the
// values to the same HashSetFrom or HashSetFromWithHasher constructor family.
//
// Sets are not safe for concurrent use. Callers must synchronize access when
// any goroutine may mutate a shared set.
package set
