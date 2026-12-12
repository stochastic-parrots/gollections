# heap

Package heap provides a generic priority queue backed by a binary heap. The highest-priority value is available at the root.

## When to choose it

Use a heap when values arrive over time and you repeatedly need the next priority value. For indexed priorities that can be updated by key, consider [prioritymap](../prioritymap/doc.go); for sorted traversal without removal, consider [sortedlist](../sortedlist/doc.go).

## Implementations

`BinaryHeap` is the only implementation. Its contiguous slice supports constant-time access to the root and logarithmic removal. Natural-order constructors select `Min` or `Max`; `Func` variants accept a custom priority predicate.

## Usage

```go
package main

import (
    "fmt"
    "github.com/stochastic-parrots/gollections/heap"
)

func main() {
    h := heap.NewBinary[int](heap.Min, 0)
    h.Push(10, 5, 1)
    top, _ := h.Peek()
    fmt.Println(top) // 1
    for _, value := range h.Drain() {
        fmt.Println(value) // 1, then 5, then 10
    }
}
```

`BinaryFrom` heapifies and takes ownership of a slice; use `BinaryClone` to preserve it. `BinaryFromSeq` consumes an iterator once. The corresponding `Func` constructors accept custom priority functions:

```go
package main

import (
    "fmt"
    "github.com/stochastic-parrots/gollections/heap"
)

func main() {
    h := heap.BinaryCloneFunc(func(a, b string) bool { return len(a) < len(b) }, []string{"long", "a"})
    value, _ := h.Pop()
    fmt.Println(value) // a
}
```

## Behavior and contracts

- A custom predicate must be non-nil and define a stable strict weak ordering. The `BinaryHeap` zero value is invalid; use a constructor.
- `BinaryFrom` and `BinaryFromFunc` transfer the input backing array: stop using the slice and all its aliases. Clone variants make independent shallow copies.
- `Peek`, `Pop`, and `Replace` return the zero value and false when empty; `Replace` does not insert into an empty heap. `Clear` retains the comparator for reuse.
- `All` and `Enumerate` yield internal heap order, which is not necessarily priority order. `Drain` removes values in priority order; stopping early removes only yielded values. Iterators are lazy; do not mutate the heap while an iterator runs.
- Synchronize shared access when any goroutine may mutate the heap.
- JSON marshaling produces an array in heap order. Decode into a slice and construct a heap with the desired comparator; the heap does not implement JSON unmarshaling.

## Performance

Let N be the current heap size and K the number of pushed values. Bounds exclude the cost of the caller's comparator.

| Operation | Time |
| --- | --- |
| Peek, Len | O(1) |
| Pop, Replace | O(log N) |
| Push one | O(log N) amortized |
| Push K | O(N + K) when empty or K exceeds both N and 64; otherwise O(K log(N + K)) amortized |
| Build from slice or sequence | O(N) |
| All, Enumerate, Clear | O(N) |
| Drain (complete) | O(N log N) |

A single push that grows storage can incur O(N + K) work.

## Benchmarks

The local push benchmark inserts descending integers into a preallocated min-heap of capacity 100,000, clearing it outside the timed section when full. The median of three runs was **34.48 ns/op, 0 B/op, 0 allocs/op**. This measures this specific workload and environment; it is not a general performance guarantee.

```sh
go test ./internal/heap -run '^$' -bench '^BenchmarkBinaryHeap_Push$' -benchmem -benchtime=100ms -count=3
```

Measured 2026-12-10 at revision `981024ec28c9c675521cf1ae9712991d24873427`, Go `go1.27.1-X:nodwarf5`, Linux amd64, AMD Ryzen 9 7900 12-Core Processor.

## References

- [Go API documentation](https://pkg.go.dev/github.com/stochastic-parrots/gollections/heap)
- [Executable examples](examples_test.go)
- [Repository overview](../README.md)
