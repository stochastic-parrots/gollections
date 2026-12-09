# disjointset

Disjoint-set unions over a fixed inclusive range of integers.

## Install

```sh
go get github.com/stochastic-parrots/gollections
```

Import `github.com/stochastic-parrots/gollections/disjointset`.

## Usage

See the [executable examples](examples_test.go) for constructors and common operations.

## Choosing an implementation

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

## Contracts

The range is fixed at construction; `Reset` restores singleton groups. Zero values are invalid. Even readonly queries may compress paths, so synchronize shared access when queries or mutations can run concurrently. The partition has no JSON representation.

## Reference

- [Go API documentation](https://pkg.go.dev/github.com/stochastic-parrots/gollections/disjointset)
- [Repository overview](../README.md)
