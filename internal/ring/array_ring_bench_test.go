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

func BenchmarkArrayRing_Newest(b *testing.B) {
	buffer := NewArrayRing[int](100)
	buffer.Push(1)

	b.ReportAllocs()
	for b.Loop() {
		_, _ = buffer.Newest()
	}
}

func BenchmarkArrayRing_ReplaceNewest(b *testing.B) {
	buffer := NewArrayRing[int](100)
	buffer.Push(1)

	b.ReportAllocs()
	for b.Loop() {
		_ = buffer.ReplaceNewest(2)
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
				const batchSize = 1024
				buffers := make([]*ArrayRing[*int], min(batchSize, b.N))
				value := 1
				for idx := range buffers {
					buffers[idx] = NewArrayRing[*int](capacity)
				}
				b.ReportAllocs()
				for remaining := b.N; remaining > 0; {
					batch := buffers[:min(remaining, len(buffers))]
					for _, buffer := range batch {
						for range size {
							buffer.Push(&value)
						}
					}
					b.StartTimer()
					for _, buffer := range batch {
						buffer.Clear()
					}
					b.StopTimer()
					remaining -= len(batch)
				}
			})
		}
	}
}
