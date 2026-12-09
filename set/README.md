# set

Collections of unique values with configurable identity.

## Install

```sh
go get github.com/stochastic-parrots/gollections
```

Import `github.com/stochastic-parrots/gollections/set`.

## Usage

See the [executable examples](examples_test.go) for constructors and common operations.

## Choosing an implementation

- `HashSet`: use when values are comparable and Go equality defines membership.
- `CustomHashSet`: use for values such as slices, or when membership uses custom
  hashing and equality. Pass a `hash/maphash.Hasher[T]` to `NewHashSetWithHasher`.
  The first representative of each identity is preserved. Equal values
  must hash alike, and the identity must stay stable while a value is in the set.

Set identities must have reflexive equality. Use `CustomHashSet` with a hasher
that gives NaN a reflexive identity when NaN needs membership. When `HashSet`
uses an interface type, its dynamic values must also be comparable, matching
native Go map requirements.

`Add(xs ...T)` and `Remove(xs ...T)` return the number of values whose membership
changed. Both accept zero, one, or many values; empty input returns zero. Use
`Add(x) > 0` or `Remove(x) > 0` when a boolean is needed. Iteration and JSON
array order are unspecified.

Both implementations provide pure set algebra (`Clone`, `Union`,
`Intersection`, `Difference`, and `SymmetricDifference`) as receiver methods.
Algebra methods take operands of the receiver's concrete type. Use
`HashSetFrom` or `HashSetFromWithHasher` for slices and the `FromSeq` variants for
iterators. For a collection or readonly view, pass its `All()` iterator to a
`FromSeq` constructor. Generic callers specify the concrete set pointer as `S` in
`Algebra[T, S]` and `InPlaceAlgebra[T, S]`.

The package-level relations and algebra functions accept a `maphash.Hasher[T]`
followed by `Readonly[T]` operands. They apply the same identity policy to every
operand, including mixtures of `HashSet`, `CustomHashSet`, and readonly views.
`Union`, `Intersection`, `Difference`, and `SymmetricDifference` return a new
`CustomHashSet`. `Equal` compares each operand with the first, and `IsDisjoint`
checks every pair.

Pass `maphash.ComparableHasher[T]{}` to a package-level relation for Go equality.
`CustomHashSet` methods use the receiver's hasher.
Destructive `UnionWith`, `IntersectWith`,
`DifferenceWith`, and `SymmetricDifferenceWith` operations reuse the receiver
and report how many memberships changed. Keep and pass the pointers returned
by the constructors. Initialized set structs must not be copied.

## Contracts

Identity must be stable and reflexive. `HashSet` uses Go equality and requires comparable dynamic values; a custom hasher must give equal values equal hashes. Iteration and JSON order are unspecified. Initialized sets must not be copied. `Add` and `Remove` return membership-change counts.

Readonly views, where provided, observe the same underlying collection; they are not snapshots. Synchronize shared access when any goroutine may mutate the collection.

## Reference

- [Go API documentation](https://pkg.go.dev/github.com/stochastic-parrots/gollections/set)
- [Repository overview](../README.md)
