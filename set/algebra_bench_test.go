package set_test

import (
	"hash/maphash"
	"testing"

	"github.com/stochastic-parrots/gollections/set"
)

func BenchmarkIsDisjoint(b *testing.B) {
	const size = 8192
	left, right := set.NewHashSet[int](size), set.NewHashSet[int](size)
	for value := range size {
		left.Add(value)
		right.Add(size + value)
	}
	leftView, rightView := set.AsReadonly(left), set.AsReadonly(right)
	hasher := maphash.ComparableHasher[int]{}

	b.Run("HashSetMethod", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = left.IsDisjoint(right)
		}
	})
	b.Run("Readonly", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = set.IsDisjoint(hasher, leftView, rightView)
		}
	})
}
