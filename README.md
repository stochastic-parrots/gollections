# gollections

[![CI](https://github.com/stochastic-parrots/gollections/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/stochastic-parrots/gollections/actions/workflows/ci.yml)
[![Coverage](https://codecov.io/gh/stochastic-parrots/gollections/branch/main/graph/badge.svg)](https://app.codecov.io/gh/stochastic-parrots/gollections)

Generic collection data structures for Go, built around type safety, predictable
APIs, and idiomatic iteration with `iter.Seq`.

`gollections` provides focused implementations for common data-structure needs
that are either missing from the standard library or awkward to use with
generics, such as lists, deques, sets, heaps, and priority maps.

## Install

```bash
go get github.com/stochastic-parrots/gollections
```

The module uses Go's standard iterator APIs and requires Go 1.27 or later.

## Collections

| Package       | Structures                                                                | Use when you need                                                |
|---------------|---------------------------------------------------------------------------|------------------------------------------------------------------|
| `list`        | `ArrayList`, `LinkedList`                                                 | Indexed, ordered sequences with forward/backward traversal       |
| `sortedlist`  | `ArraySortedList`                                                         | Sorted sequences that allow duplicate values                     |
| `deque`       | `ArrayDeque`, `LinkedDeque`                                               | Fast insertion and removal at both ends                          |
| `ring`        | `ArrayRing`                                                               | Fixed-size sliding windows with oldest-value eviction            |
| `set`         | `HashSet`, `CustomHashSet`                                                | Unique values using Go equality or custom hashing and equality   |
| `heap`        | `BinaryHeap`                                                              | Priority queue behavior with min, max, or custom ordering        |
| `prioritymap` | `BinaryHeapPriorityMap`, `PairingHeapPriorityMap`, `RadixHeapPriorityMap` | Keyed priority queues, including monotone integer workloads      |
| `disjointset` | `IntsRangeByRank`, `IntsRangeBySize`                                      | Track connectivity among all integers in a fixed inclusive range |

Package-level examples live alongside each public package and are rendered by
Go documentation tools.

## Design

- Generic APIs: no `interface{}` casting for stored values.
- Read-only root interfaces: `gollections.Collection` and `gollections.Map` are
  observation contracts. They expose inspection and iteration, while mutating
  operations live in structure-specific interfaces such as
  `list.List`, `sortedlist.SortedList`, `deque.Deque`, `ring.Ring`, `set.Set`, `heap.Heap`,
  `prioritymap.PriorityMap`, and `disjointset.DisjointSet`.
- Go iterators: collections expose `All` and `Enumerate` for `range` loops.
- Reusable clearing: `Clear` removes stored references, preserves construction
  configuration, and leaves the structure ready for reuse. It does not guarantee
  storage shrinkage or return memory to the Go runtime. Slice-backed structures
  retain capacity where practical, freelists retain at most their construction
  limit, and linked structures without a freelist may release their nodes.
  Fixed-range disjoint sets use `Reset` to restore singleton sets instead.
- Internal implementations: public packages expose direct constructors and concrete aliases while
  concrete internals live under `internal`.
- Read-only views: packages such as `list`, `sortedlist`, `deque`, `ring`, `set`,
  `prioritymap`, and `disjointset` expose wrappers for sharing observation without
  allowing type assertion back to the mutable interface. These wrappers are
  capability restrictions, not snapshots or concurrency synchronization.
- Concurrency: collections are not safe for concurrent use unless explicitly
  documented otherwise. Callers must synchronize shared access when any
  goroutine may mutate the collection.
- JSON support: concrete lists, deques, sorted lists, heaps, and sets marshal as
  arrays without external construction input, using each package's traversal
  order. Concrete lists and deques also unmarshal because array order completely
  defines their logical state. Structural interfaces do not require JSON or
  formatting capabilities.
  Sorted lists, heaps, and sets require slice decoding followed by the matching
  constructor so ordering, priority, and set identity remain explicit.
  Disjoint sets have no JSON representation because an array of elements does
  not encode the partition.

## Package guides

- [Lists](list/README.md)
- [Sorted lists](sortedlist/README.md)
- [Deques](deque/README.md)
- [Rings](ring/README.md)
- [Sets](set/README.md)
- [Heaps](heap/README.md)
- [Priority maps](prioritymap/README.md)
- [Disjoint sets](disjointset/README.md)

The [collection guide](docs/collection-guide.md) covers construction, migration,
mutations, formatting, and JSON behavior across packages.

## Development

Run the full test suite:

```bash
go test ./...
```

Run tests with the race detector:

```bash
go test -race ./...
```

The project aims for complete coverage on internal data-structure
implementations. To inspect coverage for a package:

```bash
go test -cover ./internal/list
go test -cover ./internal/sortedlist
go test -cover ./internal/heap
go test -cover ./internal/prioritymap
go test -cover ./internal/deque
go test -cover ./internal/set
go test -cover ./internal/disjointset
```

CI builds and tests every package with the minimum supported Go release and the
latest stable release. The published coverage report measures library packages;
the cross-implementation benchmark harness under `internal/benchmarks` remains
part of the build and test suite but is excluded from the coverage percentage.
Codecov requires at least 95% project coverage and 100% coverage for changed
lines.

## Status

The available packages are `list`, `sortedlist`, `deque`, `ring`, `set`,
`heap`, and `prioritymap`, plus `disjointset` for fixed integer ranges.
`queue` and `stack` families are planned as focused APIs on top of the same
collection foundations.
