# disjointset

Package `disjointset` partitions a fixed inclusive range of integers into
initially separate groups. Union merges groups, and connectivity queries tell
whether two values belong to the same group.

## When to choose it

Use it for connectivity or component tracking when IDs form a dense integer
range known in advance, such as vertices in a graph. Individual values cannot
be added or removed and groups cannot be split; `Reset` restores all singleton
groups. For independent membership rather than connectivity, see [set](../set).
A sparse range still allocates space for every integer between its endpoints.

## Implementations

Both implementations use a parent slice and path compression, with O(N) space.

| Constructor | Union heuristic | Additional query |
| --- | --- | --- |
| `NewIntsRangeByRank` | Rank | `Rank`: a tree-height heuristic, not the group size |
| `NewIntsRangeBySize` | Size | `Size`: number of values in the group |

Choose by size when group sizes are needed; choose by rank when the rank
heuristic is useful. Both have the same asymptotic bounds.

## Usage

```go
package main

import (
    "fmt"

    "github.com/stochastic-parrots/gollections/disjointset"
)

func main() {
    groups := disjointset.NewIntsRangeBySize(1, 4)
    groups.Union(1, 2)
    groups.Union(2, 3)
    connected, ok := groups.Connected(1, 3)
    size, _ := groups.Size(1)
    fmt.Println(connected, ok, size) // true true 3
    groups.Reset()
    fmt.Println(groups.Disjoints()) // 4
}
```

For rank queries, construct with `disjointset.NewIntsRangeByRank(1, 4)` and
call `Rank(x)`. See the [executable examples](examples_test.go) for both
constructors and readonly views.

## Behavior and contracts

- The constructor owns its storage. It panics if the minimum exceeds the
  maximum or the range length cannot fit in an `int`; allocation can also fail
  for a range too large for available memory. Both concrete zero values are
  invalid; use a constructor.
- `Len` counts range values and stays constant; `Disjoints` counts groups.
  `IsEmpty` is false for constructed instances. `Union` returns false for an
  out-of-range value or an already connected pair. `Find`, `Rank`, and `Size`
  return zero and false for an out-of-range value; `Connected` returns false,
  false if either value is out of range. A representative can change after a
  union.
- `All` and `Enumerate` lazily traverse the range in increasing order,
  regardless of grouping; enumeration indexes start at zero. Do not mutate
  while iterating.
- `AsReadonly` is a live view, not a snapshot. Even `Find`, `Connected`,
  `Rank`, and `Size` can write parent links through path compression. Synchronize
  shared access whenever any goroutine may perform these queries or mutate the
  structure, including through a readonly view.
- The package provides no JSON representation of the partition.

## Performance

Let N be the number of integers in the range and α the inverse Ackermann
function. Amortized bounds apply across sequences between resets; an individual
path traversal can take O(log N).

| Operation | Time |
| --- | --- |
| Construction, `Reset` | O(N) |
| `Find`, `Connected`, `Union`, `Rank` or `Size` | O(α(N)) amortized |
| `Len`, `IsEmpty`, `Disjoints` | O(1) |
| Full `All` or `Enumerate` traversal | O(N) |

## Benchmarks

Measured 2026-12-10 at revision `366a6def6be3f5b5df5abf49e76e75d6b11e9d80`,
Go `go1.27.1-X:nodwarf5`, linux/amd64, AMD Ryzen 9 7900 12-Core Processor.
The table shows the median of three runs, in ns/op; all measurements reported
0 B/op and 0 allocs/op.

| Workload | Rank | Size |
| --- | ---: | ---: |
| Find, compressed paths | 3.911 | 3.928 |
| Connected, short path | 4.943 | 4.963 |
| Union, singleton pairs | 5.130 | 4.575 |

Find cycles through 256 previously compressed paths in a forest of 65,536
values. Connected queries a star of 4,096 values. Union merges singleton pairs
in a range of 4,096, resetting outside the timer. The timed loops include index
and branch overhead, and these small timings describe this environment and
workload, not a universal guarantee. Reproduce from the repository root:

```sh
go test ./internal/disjointset -run '^$' -bench 'BenchmarkFlatDisjointSetUnionBy(Rank|Size)_(FindCompressed|ConnectedShortPath|UnionSingletons)$' -benchmem -benchtime=100ms -count=3
```

## References

- [Go API documentation](https://pkg.go.dev/github.com/stochastic-parrots/gollections/disjointset)
- [Executable examples](examples_test.go)
- [Repository overview](../README.md)
