package ring

import "testing"

func BenchmarkArrayRing_Push(b *testing.B) {
	const capacity = 100
	buffer := NewArrayRing[bool](capacity)
	for idx := range capacity {
		buffer.Push(idx%2 == 0)
	}

	b.ReportAllocs()
	for b.Loop() {
		_, _ = buffer.Push(true)
	}
}

func BenchmarkArrayRing_Back(b *testing.B) {
	buffer := NewArrayRing[int](100)
	buffer.Push(1)

	b.ReportAllocs()
	for b.Loop() {
		_, _ = buffer.Back()
	}
}

func BenchmarkArrayRing_ReplaceBack(b *testing.B) {
	buffer := NewArrayRing[int](100)
	buffer.Push(1)

	b.ReportAllocs()
	for b.Loop() {
		_ = buffer.ReplaceBack(2)
	}
}
