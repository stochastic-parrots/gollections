# sortedlist

Package `sortedlist` maintains values in comparator order, including duplicates,
while supporting indexed access, binary searches and ordered ranges.

## When to choose it

Choose a sorted list for data built once or updated occasionally and queried
frequently by value or index. Use [list](../list/README.md) for arbitrary
positional mutation, or [heap](../heap/README.md) or
[prioritymap](../prioritymap/README.md) for priority-oriented workloads.

## Implementations

`ArraySortedList` is the only implementation. Its slice provides constant-time
indexing and logarithmic searches, but inserting or removing one value can shift
many elements. Natural-order constructors accept `Asc` or `Desc`; the `Func`
variants accept a comparator. Both use the same implementation.

## Usage

```go
package main

import (
    "fmt"
    "slices"

    "github.com/stochastic-parrots/gollections/sortedlist"
)

func main() {
    items := sortedlist.NewArray[int](sortedlist.Asc, 0)
    items.Add(3, 1, 2, 2)
    start, end := items.EqualRange(2)
    fmt.Println(start, end) // 1 3
    fmt.Println(slices.Collect(items.Range(2, 4))) // [2 2 3]
    items.Remove(2) // removes the first equivalent value
}
```

For custom order, use a comparator; cloning preserves the input slice:

```go
package main

import (
    "cmp"
    "fmt"

    "github.com/stochastic-parrots/gollections/sortedlist"
)

func main() {
    source := []int{3, 1, 2}
    items := sortedlist.ArrayCloneFunc(cmp.Compare[int], source)
    fmt.Println(items.ToSlice(), source) // [1 2 3] [3 1 2]
}
```

Use `ArrayFrom` or `ArrayFromFunc` to transfer a slice, or `ArrayFromSeq`
/ `ArrayFromSeqFunc` to consume an iterator once. See the
[executable examples](examples_test.go) for descending order, navigation,
readonly views and JSON.

## Behavior and contracts

- The comparator must be non-nil, stable and define a `cmp.Compare`-compatible
  ordering. Equivalent values are allowed, but their relative order is
  unspecified. Add a tie-breaker if needed. The zero value of `ArraySortedList`
  is invalid; construct it with a constructor.
- `ArrayFrom` and `ArrayFromFunc` sort the supplied slice in place and take
  ownership of its backing array: stop using the slice and all aliases. Clone
  constructors make an independent shallow copy. `ToSlice` also returns a
  shallow copy; referenced elements are still shared.
- `All` and `Enumerate` traverse in list order; `Backward` reverses it.
  `Range(from, to)` yields the half-open interval `[from, to)` in list order,
  including for descending lists. Iterators observe the list when iteration
  begins; mutation during iteration is unsupported.
- `Replace` rejects invalid indices and replacements that violate ordering.
  `Get` reports invalid indices; `First` and `Last` return `false` when empty.
  `Clear` preserves the comparator and makes the list reusable.
- `AsReadonly` restricts mutation through the view but observes the same list;
  it is neither a snapshot nor synchronization. Synchronize shared access when
  any goroutine may mutate the list.
- Concrete lists marshal as JSON arrays in sorted order. They do not implement
  JSON unmarshalling: decode into a slice and construct a list with the desired
  ordering. The readonly wrapper delegates JSON marshaling to the wrapped value.

## Performance

Let N be the current size, M the number of values passed to `Add`, and K the
number yielded by `Range`. Bounds assume constant-time comparisons and describe
worst-case work; complete traversals are shown.

| Operation | Time |
| --- | --- |
| `Len`, `Get`, `First`, `Last`, `Replace` | O(1) |
| `Find`, `Contains`, bounds, `Count`, navigation | O(log N) |
| `Range` | O(log N + K) |
| `All`, `Backward`, `ToSlice`, `Clear` | O(N) |
| `Add` one value, `Remove` | O(N) |
| `Add` M > 1 values | O((N + M) log (N + M)) |
| Construct from a slice of N values | O(N log N) |

## Benchmarks

Measured on 2026-12-10 at revision `c8787c72be18388fc5a7efec60041683cb734dbe`,
Go `go1.27.1-X:nodwarf5`, linux/amd64, AMD Ryzen 9 7900 12-Core Processor
(virtualized). Values are medians of three runs; each reported 0 B/op and
0 allocs/op. Results apply to this environment and workload, not a universal
performance guarantee.

| Benchmark | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| Add | 4385 | 0 | 0 |
| Find | 43.53 | 0 | 0 |
| Remove | 9288 | 0 | 0 |

Each starts with 100,000 distinct integers. `Add` inserts a middle value into
preallocated storage and removes it outside the timer. `Find` cycles through
queries, including one missing value per cycle. `Remove` removes a middle value;
cloning and sorting the input are outside the timer. These are separate operation
workloads; timer control and cache effects can influence results.

```sh
go test ./internal/sortedlist -run '^$' -bench '^BenchmarkArraySortedList_(Add|Find|Remove)$' -benchmem -benchtime=100ms -count=3
```

## References

- [Go API documentation](https://pkg.go.dev/github.com/stochastic-parrots/gollections/sortedlist) (published versions may differ from this branch)
- [Package documentation on this branch](doc.go)
- [Executable examples](examples_test.go)
- [Repository overview](../README.md)
