package ring

import (
	"fmt"
	"testing"
)

type benchmarkBucket struct {
	failures uint64
	attempts uint64
}

func BenchmarkArrayRing_Push(b *testing.B) {
	for _, capacity := range []int{1, 10, 100, 1024} {
		b.Run(fmt.Sprintf("Bool/Cap=%d", capacity), func(b *testing.B) {
			buffer := NewArrayRing[bool](capacity)
			for range capacity {
				buffer.Push(false)
			}
			b.ReportAllocs()
			for b.Loop() {
				_, _ = buffer.Push(true)
			}
		})
		b.Run(fmt.Sprintf("Bucket/Cap=%d", capacity), func(b *testing.B) {
			buffer := NewArrayRing[benchmarkBucket](capacity)
			for range capacity {
				buffer.Push(benchmarkBucket{})
			}
			b.ReportAllocs()
			for b.Loop() {
				_, _ = buffer.Push(benchmarkBucket{failures: 1, attempts: 1})
			}
		})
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

func BenchmarkArrayRing_All(b *testing.B) {
	for _, capacity := range []int{1, 10, 100, 1024} {
		b.Run(fmt.Sprintf("Cap=%d", capacity), func(b *testing.B) {
			buffer := NewArrayRing[int](capacity)
			for idx := range capacity + capacity/2 {
				buffer.Push(idx)
			}
			b.ReportAllocs()
			for b.Loop() {
				for value := range buffer.All() {
					_ = value
				}
			}
		})
	}
}

func BenchmarkArrayRing_Clear(b *testing.B) {
	for _, capacity := range []int{1, 10, 100, 1024} {
		for _, size := range []int{capacity / 2, capacity} {
			b.Run(fmt.Sprintf("Cap=%d/Len=%d", capacity, size), func(b *testing.B) {
				b.StopTimer()
				buffer := NewArrayRing[*int](capacity)
				value := 1
				b.ReportAllocs()
				for range b.N {
					for range size {
						buffer.Push(&value)
					}
					b.StartTimer()
					buffer.Clear()
					b.StopTimer()
				}
			})
		}
	}
}
