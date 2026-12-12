# prioritymap

A priority map combines key-based lookup with a priority queue. It stores one
priority per key and supports changing or removing entries as well as extracting
the highest-priority entry.

## When to choose it

Use it for schedulers or graph searches that need to update priorities by key.
For a queue without key lookup, see [heap](../heap/README.md); for ordinary
membership without priorities, see [set](../set/README.md).

## Implementations

| Implementation | When to choose it |
| --- | --- |
| Binary heap | General-purpose choice with contiguous storage and logarithmic updates and removal. Slice growth can make an individual insertion linear. |
| Pairing heap | Frequent priority improvements perform constant immediate heap work; consolidation is deferred to later operations, which can individually visit many children. |
| Radix heap | Monotone minimum queues with non-negative integer priorities, such as Dijkstra with non-negative integer weights. The caller must maintain the lower bound described below. |

## Usage

```go
package main

import (
    "fmt"

    "github.com/stochastic-parrots/gollections/prioritymap"
)

func main() {
    tasks := prioritymap.NewBinaryHeap[string, int](prioritymap.Min, 8)
    tasks.Set("report", 5)
    tasks.Improve("report", 2)
    tasks.Set("urgent", 1)
    key, priority, ok := tasks.Pop()
    fmt.Println(key, priority, ok) // urgent 1 true
    view := prioritymap.AsReadonly(tasks)
    fmt.Println(view.Len()) // 1
}
```

`NewPairingHeap[string, int](prioritymap.Max, 8)` selects a max pairing
heap. `NewBinaryHeapFunc` and `NewPairingHeapFunc` accept a non-nil, stable
strict weak ordering predicate. `NewRadixHeap[string, uint64](8)` constructs a
monotone minimum queue. Capacity is a sizing hint; see the
[examples](examples_test.go) for more constructors and operations.

## Behavior and contracts

- `Set` inserts or replaces; `Update` changes an existing key; `Improve` inserts
  a missing key or changes it only for a better priority. Empty `Get`, `Peek`,
  and `Pop` report `false`.
- Keys must be comparable and equal to themselves. `Set` and `Improve` panic
  before mutation for non-reflexive keys such as NaN; interface keys must have
  comparable dynamic values.
- Ordered constructors use `Min` or `Max`. Equal-priority order is unspecified.
  Radix priorities must be at least the last popped priority, initially zero;
  this is not checked. `Peek` does not advance that bound; `Clear` resets it.
- `Keys`, `Values`, and `All` have no priority-order guarantee, and separate
  key and value iterations are not paired. `Drain` removes in priority order;
  stopping early leaves the rest. Iterators are lazy; do not mutate during
  iteration except through `Drain` itself.
- Concrete zero values are invalid: use a constructor. A readonly view shares
  the underlying map and is not a snapshot. Synchronize shared access when any
  goroutine may mutate it.
- Keys and priorities are stored as Go values; referenced data is not deep
  copied. The priority map API does not provide a JSON serialization contract.

## Performance

Let N be the number of entries, C the allocated key-index slots, and W the
priority bit width. Bounds assume constant-cost key hashing and comparison.
Iterator bounds cover complete consumption.

| Operation | Binary | Pairing | Radix |
| --- | --- | --- | --- |
| Get | O(1) | O(1) | O(1) |
| Peek | O(1) | O(1) | O(N) |
| Set / Improve | O(log N) amortized | O(log N) amortized | O(1) |
| Update / Remove | O(log N) | O(log N) amortized | O(1) |
| Pop | O(log N) | O(log N) amortized | O(W) amortized |
| All | O(C) | O(C) | O(C) |

Pairing heap bounds account for deferred consolidation across operations;
individual operations can take O(N). See constructor documentation for complete
bounds and details.

## Benchmarks

The existing Dijkstra benchmark runs shortest paths on a deterministic directed
1,000-node graph with density 0.8 and uint64 weights from 1 to 1,000. Each run
uses the same workload for all implementations, including `Set` and `Pop`;
graph construction and map clearing are outside the timer. Times include graph
traversal and distance allocation, not just priority-map operations. The map is
reused, so allocation counts reflect that workload. Results are medians of three
runs, including allocations, and are specific to this environment and workload.

| Implementation | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| Binary heap | 1,309,463 | 8,428 | 1 |
| Pairing heap | 832,149 | 8,452 | 1 |
| Radix heap | 576,812 | 8,389 | 1 |
| Go standard library baseline | 955,277 | 40,400 | 2,001 |

Measured 2026-12-10 at revision `b3a3126af231114bb1ed038e21afa971d68b76c4`,
Go `go1.27.1-X:nodwarf5`, linux/amd64, AMD Ryzen 9 7900 12-Core Processor.
The short runs show noticeable variation and are not universal performance
promises. Reproduce with:

```sh
go test ./internal/benchmarks/suites -run '^$' -bench '^BenchmarkPriorityMap_DijkstraUint$' -benchmem -benchtime=200ms -count=3
```

## References

- [Go API documentation](https://pkg.go.dev/github.com/stochastic-parrots/gollections/prioritymap)
- [Executable examples](examples_test.go)
- [Repository overview](../README.md)
