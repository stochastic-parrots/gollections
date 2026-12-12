# ring

Package `ring` provides a generic fixed-capacity ring buffer. When a new value
arrives at capacity, the ring inserts it and returns the oldest value it evicted.

## When to choose it

Use a ring for recent event history, fixed-size sliding windows, and rolling
counts. The evicted value lets you update an aggregate without scanning the
window. For time-based windows, track bucket boundaries and expiration in your
application. Use a [deque](../deque/README.md) when you need insertion or removal
at both ends or a buffer that can grow.

## Implementations

`ArrayRing[T]` stores values in a contiguous circular array. `NewArray[T]`
allocates storage for the entire capacity up front. Once the ring fills, each
push reuses the oldest slot, so insertion takes constant time without growing
the array.

## Usage

Create a ring with a positive capacity. Check the second result of `Push` to
tell whether it returned an evicted value.

```go
package main

import (
	"fmt"

	"github.com/stochastic-parrots/gollections/ring"
)

func main() {
	recent := ring.NewArray[string](2)
	recent.Push("queued")
	recent.Push("running")
	evicted, overwritten := recent.Push("done")
	fmt.Println(evicted, overwritten)

	for idx, status := range recent.Enumerate() {
		fmt.Println(idx, status)
	}
}

// Output:
// queued true
// 0 running
// 1 done
```

Update the newest bucket in place, trim the history, and observe the changes
through a readonly view.

```go
package main

import (
	"fmt"
	"slices"

	"github.com/stochastic-parrots/gollections/ring"
)

func main() {
	buckets := ring.NewArray[int](3)
	view := ring.AsReadonly(buckets)
	for _, count := range []int{3, 5, 7} {
		buckets.Push(count)
	}

	if count, ok := buckets.Newest(); ok {
		buckets.Overwrite(count + 1)
	}
	buckets.Truncate(2)
	fmt.Println(slices.Collect(view.All()))
}

// Output:
// [5 8]
```

## Behavior and contracts

- **Capacity and zero value.** `NewArray` panics for a nonpositive capacity. A
  zero-value `ArrayRing` is empty, has capacity zero, and reports full because
  `Len() == Cap()`. It supports inspection, iteration, `Overwrite`,
  `Truncate`, and `Clear`. `Push` panics on a zero-value ring.
- **Ownership.** The ring owns its backing array. Pass an initialized ring by
  pointer to keep its storage and bookkeeping together. Values use Go assignment
  semantics, so pointers, maps, and slices can still refer to shared data.
- **Order and mutation.** `At(0)` is the oldest value. `At` on an invalid index
  and `Oldest` or `Newest` on an empty ring return the zero value and `false`.
  `Push` returns the zero value and `false` while spare capacity remains.
  `Overwrite` replaces the newest value in place and returns `false` when empty.
  `Truncate(n)` keeps up to `n` newest values in order and empties the ring if
  `n <= 0`. Both `Truncate` and `Clear` zero discarded slots and preserve
  capacity for reuse.
- **Iteration and concurrency.** `All` and `Enumerate` observe the ring when
  traversal begins and yield oldest to newest, with zero-based indexes from
  `Enumerate`. Mutate the ring only between traversals. `AsReadonly` provides a
  live view. Synchronize shared access whenever any goroutine can mutate the
  ring, including reads through that view.
- **JSON.** The concrete ring and its readonly view encode as an array from
  oldest to newest, including `[]` when empty. To load a JSON array, decode it
  into a slice, construct a ring with the desired capacity, and push the values
  in order.

## Performance

`N` is the number of live values before an operation. The table gives worst-case
time bounds. The ring reserves O(capacity) storage.

| Operation | Time |
| --- | --- |
| `NewArray(capacity)` | O(capacity) |
| `Len`, `Cap`, `IsEmpty`, `IsFull` | O(1) |
| `At`, `Oldest`, `Newest` | O(1) |
| `Push`, `Overwrite` | O(1) |
| `Truncate`, `Clear` | O(N) |
| `All`, `Enumerate` | O(N) |
| `MarshalJSON` | O(N) |

The iterator bounds are for a full traversal. `Truncate(n)` returns in O(1) if
`n >= N`. The JSON bound counts element visits. Encoding time also depends on
the values and the number of bytes written.

## Benchmarks

Measured on 2026-12-10 at revision
`09bebc66a3cae9fd6e3783c7b4b78a2deda50fb1` with Go
`go1.27.1-X:nodwarf5`, Linux/amd64, and an AMD Ryzen 9 7900 12-Core Processor.
Each cell is the median of five runs with a 500 ms target and
`GOMAXPROCS=1` (`-cpu=1`). These results describe the measured workloads on
that machine.

### ArrayRing operations

One operation is either a push into a full ring or a complete traversal of a
wrapped, full ring of `int` values. The push uses a `bool` or a bucket with
two `uint64` counters. Construction and prefilling are outside the timer.
The traversal loop discards each value. [Local benchmarks](../internal/ring/array_ring_bench_test.go)

| Operation | Capacity | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `Push` (`bool`) | 100 | 1.017 | 0 | 0 |
| `Push` (two counters) | 100 | 1.362 | 0 | 0 |
| `All` | 100 | 142.7 | 0 | 0 |
| `All` | 1024 | 1490 | 0 | 0 |

```sh
go test ./internal/ring -run '^$' -bench '^BenchmarkArrayRing_Push$/^(Bool|Bucket)$/^Cap=100$' \
  -benchmem -benchtime=500ms -count=5 -cpu=1
go test ./internal/ring -run '^$' -bench '^BenchmarkArrayRing_All$/^Cap=(100|1024)$' \
  -benchmem -benchtime=500ms -count=5 -cpu=1
```

### Rolling windows

For each workload, the implementations process the same deterministic sequence
with capacity 100. The count window processes 16,384 boolean outcomes and
maintains rolling attempt and failure totals. The time window processes 131,072
timestamped outcomes in one-second buckets, with either 1 or 64 outcomes per
bucket. It rotates buckets and updates the newest bucket's counters.

Timing includes the window algorithm, interface calls, and adapter operations.
Input generation, construction, and resets between iterations are outside the
timer. The deque adapter enforces the capacity by shifting before appending to
a full window. The standard-library adapter preallocates linked nodes and boxes
the two-counter bucket values in the nodes' `any` fields, which accounts for
its time-window allocations. Allocation columns are per full sequence.
[Rolling-window suite](../internal/benchmarks/suites/ring_test.go)

| Workload | Implementation | ns/outcome | B/op | allocs/op |
| --- | --- | ---: | ---: | ---: |
| Count window | `ArrayRing` | 2.191 | 0 | 0 |
| Count window | `ArrayDeque` adapter | 5.357 | 0 | 0 |
| Count window | `container/ring` adapter | 4.254 | 0 | 0 |
| Time window, 1 outcome/bucket | `ArrayRing` | 18.07 | 0 | 0 |
| Time window, 1 outcome/bucket | `ArrayDeque` adapter | 24.46 | 0 | 0 |
| Time window, 1 outcome/bucket | `container/ring` adapter | 49.60 | 4,194,304 | 262,144 |
| Time window, 64 outcomes/bucket | `ArrayRing` | 12.21 | 0 | 0 |
| Time window, 64 outcomes/bucket | `ArrayDeque` adapter | 13.75 | 0 | 0 |
| Time window, 64 outcomes/bucket | `container/ring` adapter | 31.18 | 2,129,920 | 133,120 |

Individual timings varied. For example, the deque adapter measured
21.71–59.63 ns/outcome for the time window with one outcome per bucket.

```sh
go test ./internal/benchmarks/suites -run '^$' -bench '^BenchmarkRing_BySize$/^Cap=100$' \
  -benchmem -benchtime=500ms -count=5 -cpu=1
go test ./internal/benchmarks/suites -run '^$' -bench '^BenchmarkRing_ByTimeBuckets$/^OutcomesPerBucket=(1|64)$/^Cap=100$' \
  -benchmem -benchtime=500ms -count=5 -cpu=1
```

## References

- [Go API documentation](https://pkg.go.dev/github.com/stochastic-parrots/gollections/ring)
- [Executable examples](examples_test.go)
- [Repository overview](../README.md)
