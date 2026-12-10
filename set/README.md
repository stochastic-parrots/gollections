# set

Package `set` stores unique values according to an identity policy. Use it for
membership tests, deduplication, and set algebra.

## When to choose it

Choose a set when membership matters more than position or traversal order.
Use a [list](../list/README.md) when positions and sequence order matter, or a
Go map when you also need an associated value.

## Implementations

| Implementation | Identity | Tradeoffs |
| --- | --- | --- |
| `HashSet[T]` | Go equality; `T` must be comparable | Direct map keys; the zero value is usable. |
| `CustomHashSet[T]` | A `maphash.Hasher[T]` | Supports non-comparable values and custom identity; hashing, equality and collision buckets add work. Requires a constructor. |

## Usage

```go
package main

import (
    "fmt"
    "slices"

    "github.com/stochastic-parrots/gollections/set"
)

func main() {
    a := set.HashSetFrom([]int{1, 2, 2})
    b := set.NewHashSet[int](2)
    b.Add(2, 3)
    fmt.Println(a.Contains(1), a.Remove(1))
    fmt.Println(slices.Sorted(a.Union(b).All())) // [2 3]
    fmt.Println(a.IntersectWith(b))              // 0 removed
}
```

For custom identity, supply a hasher:

```go
package main

import (
    "bytes"
    "fmt"
    "hash/maphash"

    "github.com/stochastic-parrots/gollections/set"
)

type bytesHasher struct{}
func (bytesHasher) Hash(h *maphash.Hash, v []byte) { _, _ = h.Write(v) }
func (bytesHasher) Equal(a, b []byte) bool { return bytes.Equal(a, b) }

func main() {
    values := set.NewHashSetWithHasher(bytesHasher{}, 2)
    values.Add([]byte("go"), []byte("go"))
    fmt.Println(values.Contains([]byte("go")), values.Len()) // true 1
}
```

`HashSetFromWithHasher` constructs from a slice; `HashSetFromSeq` and
`HashSetFromSeqWithHasher` consume an iterator once. Pure receiver algebra
returns independent sets. In-place methods reuse the receiver and return the
number of memberships changed. Receiver operands must have the same concrete
type and use the receiver's identity policy. Package-level algebra and relation
functions accept an explicit hasher and can mix readonly operands of either
implementation. See the [examples](examples_test.go).

## Behavior and contracts

- Slice constructors copy values into set storage without retaining the slice;
  copies are shallow. The first representative of an identity is retained.
  Pass initialized sets by pointer; do not copy their structs.
- A custom hasher must give equal values equal hashes and define reflexive,
  symmetric, transitive equality. Identity must remain stable while stored;
  do not retain the supplied hash state beyond `Hash`. A nil hasher panics.
  `HashSet` cannot find NaN after insertion; interface keys must have comparable
  dynamic values.
- `Add` and `Remove` return membership changes, counting duplicate inputs once.
  `Clear` preserves the identity policy. In-place algebra supports an operand
  aliasing the receiver. With no operands, pure algebra clones the receiver and
  in-place algebra does nothing.
- Iteration order is unspecified. `Enumerate` indexes only that traversal.
  Iterators are lazy; do not mutate while iterating. `AsReadonly` is a live
  view, not a snapshot or synchronization mechanism.
- Synchronize shared access if any goroutine may mutate a set. Concrete sets
  marshal as JSON arrays in unspecified order. They do not unmarshal JSON:
  decode to a slice, then construct with the desired identity policy.

## Performance

Let N be the number of values, C the allocated map slots, and k the number of
input values. Bounds assume constant-time hashing and equality and bounded
collision buckets on average; expensive hashers or collisions increase costs.
JSON bounds exclude value encoding costs.

| Operation | HashSet | CustomHashSet |
| --- | --- | --- |
| Len, IsEmpty | O(1) | O(1) |
| Contains | O(1) average | O(1) average |
| Add or Remove k values | O(k) average | O(k) average |
| Full iteration or JSON | O(C) | O(C + N) |
| Clear | O(C) | O(C) |

See the API documentation for algebra and constructor bounds, including
amortized costs and operand traversal.

## Benchmarks

Measured on 2026-12-10 at revision `dffd35d3916e3388b151a125942980b0b1d75d15`,
Go `go1.27.1-X:nodwarf5`, linux/amd64, AMD Ryzen 9 7900 12-Core Processor.
The table reports the median of three runs for each metric, including allocations.
The local benchmarks use 10,000 distinct identities: batch insertion into a
preallocated empty set, a successful lookup, and union of two sets with 5,000
identities in common. Setup is excluded except for the result of union.
HashSet uses integers; CustomHashSet uses records with an integer ID and a custom
hasher. Consequently these results include different value and hashing costs and
are not a controlled comparison of implementations. Pooling and timer control
may influence allocation counts. Results apply to this workload and environment.

| Benchmark | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| HashSet AddBatch | 154039 | 8 | 0 |
| CustomHashSet AddBatch | 550805 | 1109 | 0 |
| HashSet Contains | 4.220 | 0 | 0 |
| CustomHashSet Contains | 31.04 | 0 | 0 |
| HashSet Union | 490601 | 591168 | 67 |
| CustomHashSet Union | 1650033 | 2230986 | 98 |

```sh
go test ./internal/set -run '^$' -bench 'Benchmark(HashSet|CustomHashSet)_(Contains|AddBatch|Union)$' -benchmem -benchtime=100ms -count=3
```

## References

- [Go API documentation](https://pkg.go.dev/github.com/stochastic-parrots/gollections/set)
- [Executable examples](examples_test.go)
- [Repository overview](../README.md)
