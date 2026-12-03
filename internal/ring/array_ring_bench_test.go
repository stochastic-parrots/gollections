package ring

import (
	"fmt"
	"testing"

	"github.com/stochastic-parrots/gollections/internal/deque"
)

type bucket struct {
	failures uint64
	attempts uint64
}

var (
	benchmarkCapacities = [...]int{1, 10, 100, 1024}
	evictedBool         bool
	evictedBucket       bucket
	didEvict            bool
	currentBucket       bucket
)

func BenchmarkFullPush(b *testing.B) {
	for _, capacity := range benchmarkCapacities {
		b.Run(fmt.Sprintf("Bool/Cap=%d", capacity), func(b *testing.B) {
			benchmarkFullPush(b, capacity, [2]bool{true, false}, &evictedBool)
		})
		b.Run(fmt.Sprintf("Bucket/Cap=%d", capacity), func(b *testing.B) {
			benchmarkFullPush(b, capacity, [2]bucket{{1, 2}, {3, 5}}, &evictedBucket)
		})
	}
}

func benchmarkFullPush[T any](b *testing.B, capacity int, inputs [2]T, sink *T) {
	b.Run("Library=Ring", func(b *testing.B) {
		buffer := NewArrayRing[T](capacity)
		for idx := range capacity {
			buffer.Push(inputs[idx&1])
		}
		var evicted T
		var overwritten bool
		idx := 0
		b.ReportAllocs()
		for b.Loop() {
			evicted, overwritten = buffer.Push(inputs[idx])
			idx ^= 1
		}
		*sink, didEvict = evicted, overwritten
	})

	b.Run("Library=Deque", func(b *testing.B) {
		buffer := deque.NewRingBufferDeque[T](capacity)
		for idx := range capacity {
			buffer.Append(inputs[idx&1])
		}
		var evicted T
		var overwritten bool
		idx := 0
		b.ReportAllocs()
		for b.Loop() {
			if buffer.Len() == capacity {
				evicted, overwritten = buffer.Shift()
			}
			buffer.Append(inputs[idx])
			idx ^= 1
		}
		*sink, didEvict = evicted, overwritten
	})
}

func BenchmarkUpdateBucket(b *testing.B) {
	const capacity = 100
	values := make([]bucket, capacity)

	b.Run("Library=Ring", func(b *testing.B) {
		buffer := NewArrayRing[bucket](capacity)
		for _, value := range values {
			buffer.Push(value)
		}
		var updated bucket
		b.ReportAllocs()
		for b.Loop() {
			value, _ := buffer.Back()
			value.attempts++
			buffer.ReplaceBack(value)
			updated = value
		}
		currentBucket = updated
	})

	b.Run("Library=Deque", func(b *testing.B) {
		buffer := deque.NewRingBufferDeque[bucket](capacity)
		buffer.Append(values...)
		var updated bucket
		b.ReportAllocs()
		for b.Loop() {
			value, _ := buffer.Pop()
			value.attempts++
			buffer.Append(value)
			updated = value
		}
		currentBucket = updated
	})
}

func BenchmarkPartialBucketPush(b *testing.B) {
	for _, capacity := range benchmarkCapacities {
		b.Run(fmt.Sprintf("Cap=%d", capacity), func(b *testing.B) {
			benchmarkBuckets(b, capacity, capacity/2, pushRingBuckets,
				func(buffers []*deque.RingBufferDeque[bucket]) {
					pushDequeBuckets(buffers, capacity)
				},
			)
		})
	}
}

func pushRingBuckets(buffers []*ArrayRing[bucket]) {
	var evicted bucket
	var overwritten bool
	for _, buffer := range buffers {
		evicted, overwritten = buffer.Push(bucket{})
	}
	evictedBucket, didEvict = evicted, overwritten
}

func pushDequeBuckets(buffers []*deque.RingBufferDeque[bucket], capacity int) {
	var evicted bucket
	var overwritten bool
	for _, buffer := range buffers {
		if buffer.Len() == capacity {
			evicted, overwritten = buffer.Shift()
		}
		buffer.Append(bucket{})
	}
	evictedBucket, didEvict = evicted, overwritten
}

func BenchmarkClear(b *testing.B) {
	for _, capacity := range benchmarkCapacities {
		for _, size := range []int{capacity / 2, capacity} {
			b.Run(fmt.Sprintf("Cap=%d/Len=%d", capacity, size), func(b *testing.B) {
				benchmarkBuckets(b, capacity, size,
					func(buffers []*ArrayRing[bucket]) {
						for _, buffer := range buffers {
							buffer.Clear()
						}
					},
					func(buffers []*deque.RingBufferDeque[bucket]) {
						for _, buffer := range buffers {
							buffer.Clear()
						}
					},
				)
			})
		}
	}
}

func benchmarkBuckets(
	b *testing.B, capacity, size int,
	runRing func([]*ArrayRing[bucket]), runDeque func([]*deque.RingBufferDeque[bucket]),
) {
	values := make([]bucket, size)
	for idx := range values {
		values[idx] = bucket{attempts: uint64(idx + 1)}
	}

	b.Run("Library=Ring", func(b *testing.B) {
		benchmarkPreparedBatch(b,
			func() *ArrayRing[bucket] { return NewArrayRing[bucket](capacity) },
			func(buffer *ArrayRing[bucket]) {
				buffer.Clear()
				for _, value := range values {
					buffer.Push(value)
				}
			},
			runRing,
		)
	})
	b.Run("Library=Deque", func(b *testing.B) {
		benchmarkPreparedBatch(b,
			func() *deque.RingBufferDeque[bucket] { return deque.NewRingBufferDeque[bucket](capacity) },
			func(buffer *deque.RingBufferDeque[bucket]) {
				buffer.Clear()
				buffer.Append(values...)
			},
			runDeque,
		)
	})
}

// Batching keeps timer overhead out of each operation while restoring the
// requested occupancy before every measured insertion or clear.
func benchmarkPreparedBatch[C any](b *testing.B, newBuffer func() C, prepare func(C), run func([]C)) {
	b.StopTimer()
	b.ReportAllocs()
	buffers := make([]C, min(256, b.N))
	for idx := range buffers {
		buffers[idx] = newBuffer()
	}
	for remaining := b.N; remaining > 0; remaining -= len(buffers) {
		batch := buffers[:min(remaining, len(buffers))]
		for _, buffer := range batch {
			prepare(buffer)
		}
		b.StartTimer()
		run(batch)
		b.StopTimer()
	}
}
