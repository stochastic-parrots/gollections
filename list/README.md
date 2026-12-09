# list

Mutable sequences with indexed access and forward and backward traversal.

## Install

```sh
go get github.com/stochastic-parrots/gollections
```

Import `github.com/stochastic-parrots/gollections/list`.

## Usage

See the [executable examples](examples_test.go) for constructors and common operations.

## Choosing an implementation

- `ArrayList`: use as the default indexed sequence when O(1) random access,
  O(1) indexed writes, append-heavy growth, and memory locality matter.
- `LinkedList`: use when boundary insertions/removals and O(1) reversal matter
  more than random indexed access.

Lists preserve explicit positional order. Use `sortedlist` when the collection
should stay ordered by value instead of by insertion position.

## Contracts

Both concrete zero values are usable. `ArrayFrom` transfers the input backing array; `ArrayClone` makes a shallow copy and `LinkedFrom` copies values into nodes. Traversal and JSON arrays follow logical list order. Concrete lists also decode JSON arrays.

Readonly views, where provided, observe the same underlying collection; they are not snapshots. Synchronize shared access when any goroutine may mutate the collection.

## Reference

- [Go API documentation](https://pkg.go.dev/github.com/stochastic-parrots/gollections/list)
- [Repository overview](../README.md)
