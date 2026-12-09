# prioritymap

Maps with key lookup and priority queue operations.

## Install

```sh
go get github.com/stochastic-parrots/gollections
```

Import `github.com/stochastic-parrots/gollections/prioritymap`.

## Usage

See the [executable examples](examples_test.go) for constructors and common operations.

## Choosing an implementation

- `BinaryHeapPriorityMap`: predictable O(log N) updates with compact,
  contiguous storage.
- `PairingHeapPriorityMap`: useful when priority improvements are frequent; each
  improvement does constant immediate heap-link work. Pop consolidates children
  later; use the conservative O(log N) amortized bound for mixed workloads.
- `RadixHeapPriorityMap`: optimized for non-negative integer priorities that
  are popped in nondecreasing order, as in Dijkstra with non-negative integer
  edge weights. After `Pop` returns `p`, insertions and updates must use a
  priority of at least `p`. The heap leaves enforcement to the caller.

## Contracts

Concrete zero values are invalid. `Keys`, `Values`, and `All` do not guarantee priority order; `Drain` removes entries in priority order. Radix heaps require every insertion or update after a pop to have priority at least as large as the last popped priority; the caller must enforce this.

Readonly views, where provided, observe the same underlying collection; they are not snapshots. Synchronize shared access when any goroutine may mutate the collection.

## Reference

- [Go API documentation](https://pkg.go.dev/github.com/stochastic-parrots/gollections/prioritymap)
- [Repository overview](../README.md)
