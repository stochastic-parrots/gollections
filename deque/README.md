# deque

Double-ended queues for inserting and removing values at either end.

## Install

```sh
go get github.com/stochastic-parrots/gollections
```

Import `github.com/stochastic-parrots/gollections/deque`.

## Usage

See the [executable examples](examples_test.go) for constructors and common operations.

## Choosing an implementation

- `ArrayDeque`: use as the default double-ended queue when amortized O(1)
  operations at both ends and cache-friendly traversal are useful.
- `LinkedDeque`: use when growth is unpredictable or when avoiding backing
  array reallocations matters more than memory locality.

Deques support queue, stack, worklist, and scheduling-buffer patterns. Their
insertion and removal methods operate at both ends, and array deques grow as
needed.

## Contracts

Both concrete zero values are usable. `ArrayFrom` transfers the input backing array; `ArrayClone` copies it, and `LinkedFrom` copies values into nodes. Traversal and JSON arrays run front to back. Concrete deques also decode JSON arrays.

Readonly views, where provided, observe the same underlying collection; they are not snapshots. Synchronize shared access when any goroutine may mutate the collection.

## Reference

- [Go API documentation](https://pkg.go.dev/github.com/stochastic-parrots/gollections/deque)
- [Repository overview](../README.md)
