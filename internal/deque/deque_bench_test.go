package deque

import "testing"

func BenchmarkDequeQueue(b *testing.B) {
	b.Run("Array", func(b *testing.B) {
		d := NewRingBufferDeque[int](1024)
		for i := range 1024 {
			d.Append(i)
		}
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			value, _ := d.Shift()
			d.Append(value)
		}
	})
	b.Run("Linked", func(b *testing.B) {
		d := NewDoubleLinkedDeque[int]()
		for i := range 1024 {
			d.Append(i)
		}
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			value, _ := d.Shift()
			d.Append(value)
		}
	})
}
