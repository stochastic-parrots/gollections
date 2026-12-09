# sortedlist

Lists kept in comparator order, including duplicate values.

## Install

```sh
go get github.com/stochastic-parrots/gollections
```

Import `github.com/stochastic-parrots/gollections/sortedlist`.

## Usage

See the [executable examples](examples_test.go) for constructors and common operations.

## Choosing an implementation

`ArraySortedList` is the single slice-backed implementation. Choose its
ordering through one of two constructor families:

- `NewArray`, `ArrayFrom`, or `ArrayClone` when element values
  satisfy `cmp.Ordered` and natural order is enough.
- `NewArrayFunc`, `ArrayFromFunc`, or `ArrayCloneFunc` for custom ordering, such as sorting structs by one or more
  fields.

Both constructor families build `ArraySortedList` values, so they
have the same performance characteristics. Sorted lists are best for data that
is built once or updated occasionally and queried many times. Lookups and bounds
are O(log N), indexed access is O(1), and single-element insertion/removal
shifts O(N) values. Values that compare equal may appear in any relative order;
add a tie-breaker to the comparator when that order matters.

## Contracts

A comparator is required and the zero value is invalid. `ArrayFrom` and `ArrayFromFunc` sort and take ownership of their input backing array; clone variants make shallow copies. Traversal and JSON are in sorted order. Decode JSON into a slice and construct a sorted list to supply ordering.

Readonly views, where provided, observe the same underlying collection; they are not snapshots. Synchronize shared access when any goroutine may mutate the collection.

## Reference

- [Go API documentation](https://pkg.go.dev/github.com/stochastic-parrots/gollections/sortedlist)
- [Repository overview](../README.md)
