# deque

Package deque provides generic double-ended queues: insert and remove values at
both the front and back.

## When to choose it

Use a deque for a queue, stack, worklist, or sliding window. For a fixed-size
window that returns the oldest value on eviction, use [ring](../ring/).
For indexed operations, consider [list](../list/).

## Implementations

| Type | Tradeoffs |
| --- | --- |
| `ArrayDeque` | Circular array with good locality and amortized constant-time end insertion; growth allocates and moves values. Capacity can be reserved. |
| `LinkedDeque` | Doubly linked nodes give constant-time single-value end operations without moving existing values; each insertion allocates a node and traversal follows pointers. |

## Usage

```go
package main

import (
    "fmt"
    "slices"

    "github.com/stochastic-parrots/gollections/deque"
)

func main() {
    queue := deque.NewArray[int](2)
    queue.Append(2, 3)
    queue.Prepend(0, 1)
    front, _ := queue.Shift()
    back, _ := queue.Pop()
    fmt.Println(front, back, slices.Collect(queue.All())) // 0 3 [1 2]
}
```

Use `deque.NewLinked[int]()` for a linked deque. `ArrayFrom` transfers a
slice, while `ArrayClone` copies it; `LinkedFrom` copies values into nodes.
`ArrayFromSeq` and `LinkedFromSeq` consume an iterator once. See the
[executable examples](examples_test.go) for these constructors and readonly views.

## Behavior and contracts

- `Append` and `Prepend` preserve input order; `All`, `Enumerate`, `ToSlice`,
  and JSON follow front-to-back order. `Enumerate` starts at index zero.
- `Front`, `Back`, `Shift`, and `Pop` return the zero value and `false` when
  empty. Both concrete types have usable zero values. `Clear` empties the
  deque for reuse; the array retains its storage.
- After `ArrayFrom`, stop using the source slice and all aliases of its backing
  array. `ArrayClone`, `LinkedFrom`, and `ToSlice` copy values shallowly;
  referenced objects are still shared.
- Iterators observe state when iteration starts. Mutation during iteration is
  unsupported. `AsReadonly` is a live view, not a snapshot or synchronization.
  Synchronize shared access when any goroutine may mutate the deque.
- Concrete deques marshal and unmarshal as JSON arrays. Unmarshal replaces
  contents only after successful decoding. The interfaces do not require JSON;
  the readonly wrapper supports marshaling, not unmarshaling.

## Performance

Let N be the number of elements, C the array's retained capacity, and K the
number of inserted values. Traversal bounds assume full consumption.

| Operation | ArrayDeque | LinkedDeque |
| --- | --- | --- |
| `Front`, `Back`, `Shift`, `Pop`, `Len` | O(1) | O(1) |
| `Append`, `Prepend` K values | O(K) amortized | O(K) |
| `All`, `Enumerate`, `ToSlice` | O(N) | O(N) |
| `Clear` | O(C) | O(N) |

## Benchmarks

A steady-state FIFO workload starts with 1,024 integers, then each operation
shifts one value and appends it. Setup is excluded; the array is preallocated,
so this does not measure growth. Results are medians of three runs, each
reporting time and allocations per shift-and-append pair:

| Implementation | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| ArrayDeque | 3.499 | 0 | 0 |
| LinkedDeque | 14.72 | 24 | 1 |

Measured 2026-12-10 on Linux/amd64, AMD Ryzen 9 7900, Go
`go1.27.1-X:nodwarf5`, revision `17205a342efaae279eb98559c577c40769ffd765`
plus the benchmark added in this change. Results describe this environment and
workload, not a universal performance guarantee.

```sh
go test ./internal/deque -run '^$' -bench '^BenchmarkDequeQueue$' -benchmem -count=3
```

## References

- [Go API documentation](https://pkg.go.dev/github.com/stochastic-parrots/gollections/deque)
- [Executable examples](examples_test.go)
- [Repository overview](../README.md)
