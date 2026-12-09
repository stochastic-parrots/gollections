# ring

Fixed-capacity buffers for recent history and sliding windows.

## Install

```sh
go get github.com/stochastic-parrots/gollections
```

Import `github.com/stochastic-parrots/gollections/ring`.

## Usage

See the [executable examples](examples_test.go) for constructors and common operations.

## Choosing an implementation

Use `ring.ArrayRing` for a fixed-size sliding window or recent history when
each insertion into a full window should return the oldest value. `Overwrite`
updates the newest value in place, and `Truncate` retains the newest values.
Use a deque when the workload needs insertion and removal at both ends or a
window that can grow.

## Contracts

Construct with `NewArray` before calling `Push`; the zero value has zero capacity and `Push` panics. Traversal and JSON run from oldest to newest. A full ring returns the oldest value when a new value is pushed.

Readonly views, where provided, observe the same underlying collection; they are not snapshots. Synchronize shared access when any goroutine may mutate the collection.

## Reference

- [Go API documentation](https://pkg.go.dev/github.com/stochastic-parrots/gollections/ring)
- [Repository overview](../README.md)
