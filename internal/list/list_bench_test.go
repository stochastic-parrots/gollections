package list

import "testing"

func BenchmarkListTraversal(b *testing.B) {
	values := make([]int, 1024)
	for i := range values {
		values[i] = i
	}
	b.Run("Array", func(b *testing.B) {
		l := NewArrayListCloneSlice(values)
		b.ReportAllocs()
		for b.Loop() {
			sum := 0
			for x := range l.All() {
				sum += x
			}
			if sum != 523776 {
				b.Fatal(sum)
			}
		}
	})
	b.Run("Linked", func(b *testing.B) {
		l := NewDoubleLinkedListFromSlice(values)
		b.ReportAllocs()
		for b.Loop() {
			sum := 0
			for x := range l.All() {
				sum += x
			}
			if sum != 523776 {
				b.Fatal(sum)
			}
		}
	})
}
