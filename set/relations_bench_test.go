package set_test

import (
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

	b.Run("HashSet", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = set.IsDisjoint(left, right)
		}
	})
	b.Run("Readonly", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = set.IsDisjoint(leftView, rightView)
		}
	})
}
