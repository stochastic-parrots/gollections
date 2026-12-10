# list

Package `list` provides mutable generic sequences with positional access and
forward and backward traversal.

## When to choose it

Use a list when position is meaningful and you need indexed reads or edits.
For values kept in sorted order, consider [sortedlist](../sortedlist/);
for operations primarily at both ends, consider [deque](../deque/README.md).

## Implementations

| Implementation | Strengths | Tradeoffs |
| --- | --- | --- |
| `ArrayList` | Constant-time indexed access, amortized append, contiguous storage | Middle insertions and removals shift values; reversal takes linear time. |
| `LinkedList` | Constant-time boundary insertion and removal and reversal | Indexed access traverses nodes; each element needs a node. |

## Usage

```go
package main

import (
    "fmt"
    "github.com/stochastic-parrots/gollections/list"
)

func main() {
    items := list.NewArray[int](4)
    items.Append(10, 20, 30)
    if err := items.Insert(1, 15); err != nil { panic(err) }
    value, err := items.Get(2)
    if err != nil { panic(err) }
    fmt.Println(value, items.ToSlice()) // 20 [10 15 20 30]
}
```

Use `ArrayFrom` to transfer a slice, or `ArrayClone` to preserve it. `LinkedFrom`
copies values into nodes. Both implementations also provide `FromSeq`
constructors. For example:

```go
package main

import (
    "fmt"
    "slices"
    "github.com/stochastic-parrots/gollections/list"
)

func main() {
    items := list.LinkedFromSeq(slices.Values([]string{"a", "b"}))
    items.Reverse()
    fmt.Println(items.ToSlice()) // [b a]
}
```

## Behavior and contracts

- Both concrete zero values are ready to use. Invalid indexes return an error;
  `Insert` accepts positions from zero through `Len`, inclusive.
- `ArrayFrom` takes ownership of the backing array: stop using the source and
  all its aliases. `ArrayClone`, `LinkedFrom`, and `ToSlice` make shallow copies;
  referenced objects remain shared. Sequence constructors consume their input once.
- `All` and `Enumerate` follow logical order, `Backward` follows the reverse,
  and `Reverse` changes logical order. Iterators are lazy; mutation during
  iteration is unsupported. `Find` returns the first matching index.
- `AsReadonly` is a live view, not a snapshot. Synchronize shared access if any
  goroutine may mutate the list.
- Concrete lists marshal and unmarshal JSON arrays in list order. Decoding
  replaces contents only after successful decoding. A readonly view supports
  marshaling, but not unmarshaling; JSON is not required by the list interfaces.

## Performance

For list length N, worst-case times are shown except where noted. A full
traversal means visiting all elements.

| Operation | ArrayList | LinkedList |
| --- | --- | --- |
| Get / Set | O(1) | O(N) |
| Append one | amortized O(1) | O(1) |
| Insert / Remove | O(N) | O(N); O(1) at either boundary |
| Reverse | O(N) | O(1) |
| Find / full traversal / ToSlice / Clear | O(N) | O(N) |

## Benchmarks

Full traversal of 1,024 integers, summing each value and checking the sum;
construction is outside the timed loop. Median of three runs, including the
same iteration and sum-check overhead for both implementations:

| Implementation | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| ArrayList | 1,628 | 0 | 0 |
| LinkedList | 1,583 | 0 | 0 |

Measured on 2026-12-10, Linux amd64, AMD Ryzen 9 7900, Go
`go1.27.1-X:nodwarf5`, at revision `f1c04ab3cb17ce5e6866857889a36d01baae5a9d`
with the added `internal/list/list_bench_test.go` benchmark. Results describe
this workload and environment, not a general performance guarantee. The array
runs varied substantially (1,621–2,629 ns/op).

```sh
go test ./internal/list -run '^$' -bench '^BenchmarkListTraversal$' -benchmem -count=3
```

## References

- [Go API documentation](https://pkg.go.dev/github.com/stochastic-parrots/gollections/list)
- [Executable examples](examples_test.go)
- [Repository overview](../README.md)
