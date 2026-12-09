# heap

Binary heaps for priority queue operations with natural or custom ordering.

## Install

```sh
go get github.com/stochastic-parrots/gollections
```

Import `github.com/stochastic-parrots/gollections/heap`.

## Usage

See the [executable examples](examples_test.go) for constructors and common operations.

## Choosing an implementation

`BinaryHeap` uses a binary heap. Use natural-order constructors for `Min` or `Max`, or the `Func` constructors for a stable custom priority predicate.

## Contracts

A comparator is required and the zero value is invalid. `BinaryFrom` and `BinaryFromFunc` transfer the input backing array; clone variants make shallow copies. `All` and JSON use heap representation order; `Drain` removes values in priority order. Decode JSON into a slice and construct a heap to supply its ordering.

Readonly views, where provided, observe the same underlying collection; they are not snapshots. Synchronize shared access when any goroutine may mutate the collection.

## Reference

- [Go API documentation](https://pkg.go.dev/github.com/stochastic-parrots/gollections/heap)
- [Repository overview](../README.md)
