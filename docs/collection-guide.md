# Collection guide

## Formatting and JSON capabilities

Collection interfaces describe structural operations. Concrete types retain
their optional formatting and JSON methods, and standard `fmt` and
`encoding/json` calls discover those methods on the underlying concrete value.

This is a breaking change for direct optional method calls and assignments
through structural interfaces:

| Structural interface                                                  | Capability no longer required                            |
|-----------------------------------------------------------------------|----------------------------------------------------------|
| `list.Readonly`, `deque.Readonly`, `sortedlist.Readonly`, `heap.Heap` | `fmt.Stringer`, `json.Marshaler`                         |
| `set.Readonly`                                                        | `json.Marshaler`                                         |
| `list.List`, `deque.Deque`                                            | `json.Unmarshaler`, plus inherited readonly capabilities |

Constructors return concrete types, so direct calls such as `items.String()`
remain available. For built-in collections stored behind a structural interface,
use standard formatting and JSON functions without type assertions:

```go
var items list.List[int] = list.ArrayFrom([]int{1, 2})
fmt.Println(items)
data, err := json.Marshal(items)
if err != nil {
    return err
}
fmt.Println(string(data))
```

Use a checked capability assertion when you need to call an optional method
directly through a structural interface or pass it to a function that requires
that capability.

Readonly wrappers keep their formatting and JSON methods by calling `fmt.Sprint`
and `json.Marshal` on the wrapped collection. Built-in collections retain their
five-element string display limit and JSON arrays, including `[]` when empty.
External implementations follow the standard packages' behavior; their elements
are not rendered automatically through collection iteration. `json.Marshal`
validates and compacts custom JSON, escapes HTML characters, and wraps errors
returned by `MarshalJSON` in `json.MarshalerError`. Views remain live and do not
expose mutation or `json.Unmarshaler`.

## Construction

Public packages expose direct constructors returning concrete collection pointers:

```go
items := list.NewArray[string](16)
queue := deque.LinkedFrom([]int{1, 2, 3})
scores := sortedlist.ArrayClone(sortedlist.Asc, []int{3, 1, 2})
pending := prioritymap.NewBinaryHeap[string, int](prioritymap.Min, 32)
visited := set.NewHashSet[string](32)
groups := disjointset.NewIntsRangeBySize(0, 99)
```

Sorted lists, heaps, and sets do not implement `json.Unmarshaler`. Decode
into a slice and use a constructor that establishes the collection invariant:

```go
var values []int
if err := json.Unmarshal(data, &values); err != nil {
    return err
}
scores := sortedlist.ArrayFromFunc(cmp.Compare[int], values)
```

Array-backed `From` functions transfer ownership of the provided slice and may
reorder it. Stop using the slice and all aliases of its backing array after
construction. `Clone` functions make independent shallow copies of slice
storage. Linked `From` functions copy values into nodes. Set `From` functions
copy values into map storage. `FromSeq` functions consume an iterator once.

### Migration from factories

| Package       | Previous factory calls                          | Direct constructors                                                                                                                   |
|---------------|-------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------|
| `list`        | `Array[T]().New/Clone/From/FromSeq`             | `NewArray[T]` / `ArrayClone` / `ArrayFrom` / `ArrayFromSeq`                                                                           |
| `list`        | `Linked[T]().New/From/FromSeq`                  | `NewLinked[T]` / `LinkedFrom` / `LinkedFromSeq`                                                                                       |
| `deque`       | `Array[T]().New/Clone/From/FromSeq`             | `NewArray[T]` / `ArrayClone` / `ArrayFrom` / `ArrayFromSeq`                                                                           |
| `deque`       | `Linked[T]().New/From/FromSeq`                  | `NewLinked[T]` / `LinkedFrom` / `LinkedFromSeq`                                                                                       |
| `sortedlist`  | `Array(cmp).New/Clone/From/FromSeq`             | `NewArrayFunc(cmp, cap)` / `ArrayCloneFunc(cmp, xs)` / `ArrayFromFunc(cmp, xs)` / `ArrayFromSeqFunc(cmp, seq)`                                        |
| `sortedlist`  | `OrderedArray[T](order).New/Clone/From/FromSeq` | `NewArray[T](order, cap)` / `ArrayClone(order, xs)` / `ArrayFrom(order, xs)` / `ArrayFromSeq(order, seq)` |
| `heap`        | `Binary(hasPriority).New/Clone/From`            | `NewBinaryFunc(hasPriority, cap)` / `BinaryCloneFunc(hasPriority, xs)` / `BinaryFromFunc(hasPriority, xs)`                                        |
| `heap`        | `OrderedBinary[T](order).New/Clone/From`        | `NewBinary[T](order, cap)` / `BinaryClone(order, xs)` / `BinaryFrom(order, xs)`                                  |
| `prioritymap` | `BinaryHeap[K, P](hasPriority).New`             | `NewBinaryHeapFunc[K, P](hasPriority, cap)`                                                                                               |
| `prioritymap` | `OrderedBinaryHeap[K, P](order).New`            | `NewBinaryHeap[K, P](order, cap)`                                                                                              |
| `prioritymap` | `PairingHeap[K, P](hasPriority).New`            | `NewPairingHeapFunc[K, P](hasPriority, cap)`                                                                                              |
| `prioritymap` | `OrderedPairingHeap[K, P](order).New`           | `NewPairingHeap[K, P](order, cap)`                                                                                             |
| `prioritymap` | `RadixHeap[K, P]().New`                         | `NewRadixHeap[K, P](cap)`                                                                                                             |
| `set`         | `HashSetOf[T]().New/From/FromSeq`               | `NewHashSet[T]` / `HashSetFrom` / `HashSetFromSeq`                                                                                    |

`heap.BinaryFromSeqFunc(hasPriority, seq)` and
`heap.BinaryFromSeq(order, seq)` are new O(N) constructors.

## Mutations

`Append`, `Prepend`, `Push`, and `Add` accept zero, one, or many values through
one variadic method. Calling them without values leaves the collection unchanged:

```go
items.Append()
items.Append("one")
items.Append("two", "three")
xs := []string{"four", "five"}
items.Append(xs...)
```

Batch calls use the same singular name as single-value calls. Custom interfaces
and method values must use the variadic signature. Set `Add` and `Remove` return
counts; use `> 0` when a caller needs a boolean.

Variadic calls through collection interfaces can allocate a temporary argument
slice, even for one value. Calling the concrete type directly avoids interface
dispatch overhead. Benchmark the call form used by your workload; reusing an
argument slice can avoid repeated temporary allocations.

## Choosing a list

- `ArrayList`: use as the default indexed sequence when O(1) random access,
  O(1) indexed writes, append-heavy growth, and memory locality matter.
- `LinkedList`: use when boundary insertions/removals and O(1) reversal matter
  more than random indexed access.

Lists preserve explicit positional order. Use `sortedlist` when the collection
should stay ordered by value instead of by insertion position.

## Choosing a sorted list

`ArraySortedList` is the single slice-backed implementation. Choose its
ordering through one of two constructor families:

- `NewArray`, `ArrayFrom`, or `ArrayClone` when element values
  satisfy `cmp.Ordered` and natural order is enough.
- `NewArrayFunc`, `ArrayFromFunc`, or `ArrayCloneFunc` for custom ordering, such as sorting structs by one or more
  fields.

Both constructor families build `ArraySortedList` values, so they
have the same performance characteristics. Sorted lists are best for data that
is built once or updated occasionally and queried many times. Lookups and bounds
are O(log N), indexed access is O(1), and single-element insertion/removal
shifts O(N) values. Values that compare equal may appear in any relative order;
add a tie-breaker to the comparator when that order matters.

## Choosing a deque

- `ArrayDeque`: use as the default double-ended queue when amortized O(1)
  operations at both ends and cache-friendly traversal are useful.
- `LinkedDeque`: use when growth is unpredictable or when avoiding backing
  array reallocations matters more than memory locality.

Deques support queue, stack, worklist, and scheduling-buffer patterns. Their
insertion and removal methods operate at both ends, and array deques grow as
needed.

## Choosing a ring

Use `ring.ArrayRing` for a fixed-size sliding window or recent history when
each insertion into a full window should return the oldest value. `Overwrite`
updates the newest value in place, and `Truncate` retains the newest values.
Use a deque when the workload needs insertion and removal at both ends or a
window that can grow.

## Choosing a set

- `HashSet`: use when values are comparable and Go equality defines membership.
- `CustomHashSet`: use for values such as slices, or when membership uses custom
  hashing and equality. Pass a `hash/maphash.Hasher[T]` to `NewHashSetWithHasher`.
  The first representative of each identity is preserved. Equal values
  must hash alike, and the identity must stay stable while a value is in the set.

Set identities must have reflexive equality. Use `CustomHashSet` with a hasher
that gives NaN a reflexive identity when NaN needs membership. When `HashSet`
uses an interface type, its dynamic values must also be comparable, matching
native Go map requirements.

`Add(xs ...T)` and `Remove(xs ...T)` return the number of values whose membership
changed. Both accept zero, one, or many values; empty input returns zero. Use
`Add(x) > 0` or `Remove(x) > 0` when a boolean is needed. Iteration and JSON
array order are unspecified.

Both implementations provide pure set algebra (`Clone`, `Union`,
`Intersection`, `Difference`, and `SymmetricDifference`) as receiver methods.
Algebra methods take operands of the receiver's concrete type. Use
`HashSetFrom` or `HashSetFromWithHasher` for slices and the `FromSeq` variants for
iterators. For a collection or readonly view, pass its `All()` iterator to a
`FromSeq` constructor. Generic callers specify the concrete set pointer as `S` in
`Algebra[T, S]` and `InPlaceAlgebra[T, S]`.

The package-level relations and algebra functions accept a `maphash.Hasher[T]`
followed by `Readonly[T]` operands. They apply the same identity policy to every
operand, including mixtures of `HashSet`, `CustomHashSet`, and readonly views.
`Union`, `Intersection`, `Difference`, and `SymmetricDifference` return a new
`CustomHashSet`. `Equal` compares each operand with the first, and `IsDisjoint`
checks every pair.

Pass `maphash.ComparableHasher[T]{}` to a package-level relation for Go equality.
`CustomHashSet` methods use the receiver's hasher.
Destructive `UnionWith`, `IntersectWith`,
`DifferenceWith`, and `SymmetricDifferenceWith` operations reuse the receiver
and report how many memberships changed. Keep and pass the pointers returned
by the constructors. Initialized set structs must not be copied.

## Choosing a disjoint set

Use `disjointset` when every integer in an inclusive range is known up front,
and you need to merge groups or test connectivity, such as components of a
graph whose vertices have contiguous integer IDs. `IntsRangeByRank` exposes
the rank heuristic; `IntsRangeBySize` reports how many integers belong to a
group. Both keep the range fixed, so `Reset` restores singleton groups rather
than removing elements.

With path compression and union by rank or size, `Find`, `Connected`, `Union`,
and the corresponding `Rank` or `Size` query take O(α(N)) amortized time, where
N is the number of integers and α is the inverse Ackermann function. A single
operation can take O(log N) time; `Reset` takes O(N).

## Choosing a priority map

- `BinaryHeapPriorityMap`: predictable O(log N) updates with compact,
  contiguous storage.
- `PairingHeapPriorityMap`: useful when priority improvements are frequent; each
  improvement does constant immediate heap-link work. Pop consolidates children
  later; use the conservative O(log N) amortized bound for mixed workloads.
- `RadixHeapPriorityMap`: optimized for non-negative integer priorities that
  are popped in nondecreasing order, as in Dijkstra with non-negative integer
  edge weights. After `Pop` returns `p`, insertions and updates must use a
  priority of at least `p`. The heap leaves enforcement to the caller.
