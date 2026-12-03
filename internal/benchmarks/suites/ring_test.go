package suites

import (
	"fmt"
	"testing"
	"time"

	"github.com/stochastic-parrots/gollections/internal/benchmarks/algorithms"
	"github.com/stochastic-parrots/gollections/internal/benchmarks/datastructs"
	"github.com/stochastic-parrots/gollections/internal/benchmarks/models"
	"github.com/stochastic-parrots/gollections/internal/deque"
	"github.com/stochastic-parrots/gollections/internal/ring"
)

const (
	stdlibRingLibrary = "stdlib_container_ring"
	arrayRingLibrary  = "Gollections_ArrayRing"
	arrayDequeLibrary = "Gollections_ArrayDeque"
)

var benchmarkCapacities = [...]int{1, 10, 100, 1024}

func BenchmarkRing_FullPush(b *testing.B) {
	for _, capacity := range benchmarkCapacities {
		b.Run(fmt.Sprintf("Bool/Cap=%d", capacity), func(b *testing.B) {
			benchmarkFullPush(b, capacity, [2]bool{true, false})
		})
		b.Run(fmt.Sprintf("Bucket/Cap=%d", capacity), func(b *testing.B) {
			benchmarkFullPush(b, capacity, [2]models.WindowCounts{{Failures: 1, Attempts: 2}, {Failures: 3, Attempts: 5}})
		})
	}
}

func benchmarkFullPush[T any](b *testing.B, capacity int, inputs [2]T) {
	b.Run("Library="+stdlibRingLibrary, func(b *testing.B) {
		buffer := datastructs.NewStdLibRingWindow[T](capacity)
		for idx := range capacity {
			buffer.Push(inputs[idx&1])
		}
		idx := 0
		b.ReportAllocs()
		for b.Loop() {
			_, _ = buffer.Push(inputs[idx])
			idx ^= 1
		}
	})

	b.Run("Library="+arrayRingLibrary, func(b *testing.B) {
		buffer := ring.NewArrayRing[T](capacity)
		for idx := range capacity {
			buffer.Push(inputs[idx&1])
		}
		idx := 0
		b.ReportAllocs()
		for b.Loop() {
			_, _ = buffer.Push(inputs[idx])
			idx ^= 1
		}
	})

	b.Run("Library="+arrayDequeLibrary, func(b *testing.B) {
		buffer := deque.NewRingBufferDeque[T](capacity)
		for idx := range capacity {
			buffer.Append(inputs[idx&1])
		}
		idx := 0
		b.ReportAllocs()
		for b.Loop() {
			if buffer.Len() == capacity {
				_, _ = buffer.Shift()
			}
			buffer.Append(inputs[idx])
			idx ^= 1
		}
	})
}

func BenchmarkRing_UpdateBucket(b *testing.B) {
	const capacity = 100
	values := models.NewWindowBuckets(capacity)

	b.Run("Library="+stdlibRingLibrary, func(b *testing.B) {
		buffer := datastructs.NewStdLibRingWindow[models.WindowCounts](capacity)
		for _, value := range values {
			buffer.Push(value)
		}
		b.ReportAllocs()
		for b.Loop() {
			buffer.UpdateBack(func(value models.WindowCounts) models.WindowCounts {
				value.Attempts++
				return value
			})
		}
	})

	b.Run("Library="+arrayRingLibrary, func(b *testing.B) {
		buffer := ring.NewArrayRing[models.WindowCounts](capacity)
		for _, value := range values {
			buffer.Push(value)
		}
		b.ReportAllocs()
		for b.Loop() {
			value, _ := buffer.Back()
			value.Attempts++
			_ = buffer.ReplaceBack(value)
		}
	})

	b.Run("Library="+arrayDequeLibrary, func(b *testing.B) {
		buffer := deque.NewRingBufferDeque[models.WindowCounts](capacity)
		buffer.Append(values...)
		b.ReportAllocs()
		for b.Loop() {
			value, _ := buffer.Pop()
			value.Attempts++
			buffer.Append(value)
		}
	})
}

func BenchmarkRing_PartialBucketPush(b *testing.B) {
	for _, capacity := range benchmarkCapacities {
		size := capacity / 2
		b.Run(fmt.Sprintf("Cap=%d/StartingLen=%d", capacity, size), func(b *testing.B) {
			benchmarkBuckets(b, capacity, size, capacity-size,
				func(buffers []*datastructs.StdLibRingWindow[models.WindowCounts], count int) {
					for _, buffer := range buffers {
						for range count {
							_, _ = buffer.Push(models.WindowCounts{})
						}
					}
				},
				func(buffers []*ring.ArrayRing[models.WindowCounts], count int) {
					for _, buffer := range buffers {
						for range count {
							_, _ = buffer.Push(models.WindowCounts{})
						}
					}
				},
				func(buffers []*deque.RingBufferDeque[models.WindowCounts], count int) {
					for _, buffer := range buffers {
						for range count {
							if buffer.Len() == capacity {
								_, _ = buffer.Shift()
							}
							buffer.Append(models.WindowCounts{})
						}
					}
				},
			)
		})
	}
}

func BenchmarkRing_Clear(b *testing.B) {
	for _, capacity := range benchmarkCapacities {
		for _, size := range []int{capacity / 2, capacity} {
			b.Run(fmt.Sprintf("Cap=%d/Len=%d", capacity, size), func(b *testing.B) {
				benchmarkBuckets(b, capacity, size, 1,
					func(buffers []*datastructs.StdLibRingWindow[models.WindowCounts], _ int) {
						for _, buffer := range buffers {
							buffer.Clear()
						}
					},
					func(buffers []*ring.ArrayRing[models.WindowCounts], _ int) {
						for _, buffer := range buffers {
							buffer.Clear()
						}
					},
					func(buffers []*deque.RingBufferDeque[models.WindowCounts], _ int) {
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
	b *testing.B, capacity, size, operationsPerBuffer int,
	runStdLib func([]*datastructs.StdLibRingWindow[models.WindowCounts], int),
	runRing func([]*ring.ArrayRing[models.WindowCounts], int),
	runDeque func([]*deque.RingBufferDeque[models.WindowCounts], int),
) {
	values := models.NewWindowBuckets(size)

	b.Run("Library="+stdlibRingLibrary, func(b *testing.B) {
		benchmarkPreparedBatch(b, operationsPerBuffer,
			func() *datastructs.StdLibRingWindow[models.WindowCounts] {
				return datastructs.NewStdLibRingWindow[models.WindowCounts](capacity)
			},
			func(buffer *datastructs.StdLibRingWindow[models.WindowCounts]) {
				buffer.Clear()
				for _, value := range values {
					buffer.Push(value)
				}
			},
			runStdLib,
		)
	})

	b.Run("Library="+arrayRingLibrary, func(b *testing.B) {
		benchmarkPreparedBatch(b, operationsPerBuffer,
			func() *ring.ArrayRing[models.WindowCounts] {
				return ring.NewArrayRing[models.WindowCounts](capacity)
			},
			func(buffer *ring.ArrayRing[models.WindowCounts]) {
				buffer.Clear()
				for _, value := range values {
					buffer.Push(value)
				}
			},
			runRing,
		)
	})
	b.Run("Library="+arrayDequeLibrary, func(b *testing.B) {
		benchmarkPreparedBatch(b, operationsPerBuffer,
			func() *deque.RingBufferDeque[models.WindowCounts] {
				return deque.NewRingBufferDeque[models.WindowCounts](capacity)
			},
			func(buffer *deque.RingBufferDeque[models.WindowCounts]) {
				buffer.Clear()
				buffer.Append(values...)
			},
			runDeque,
		)
	})
}

// benchmarkPreparedBatch restores the starting occupancy outside the timer.
// Partial insertion can measure multiple inserts per buffer before it fills.
func benchmarkPreparedBatch[C any](
	b *testing.B, operationsPerBuffer int,
	newBuffer func() C, prepare func(C), run func([]C, int),
) {
	b.StopTimer()
	b.ReportAllocs()
	const operationsPerBatch = 256
	bufferCount := min(max(1, operationsPerBatch/operationsPerBuffer), max(1, b.N/operationsPerBuffer))
	buffers := make([]C, bufferCount)
	for idx := range buffers {
		buffers[idx] = newBuffer()
	}
	for remaining := b.N; remaining > 0; {
		count := min(remaining, operationsPerBuffer)
		batch := buffers[:min(remaining/count, len(buffers))]
		for _, buffer := range batch {
			prepare(buffer)
		}
		b.StartTimer()
		run(batch, count)
		b.StopTimer()
		remaining -= len(batch) * count
	}
}

func getRingSuite[T any](capacity int) datastructs.Implementations[datastructs.BucketWindowBuffer[T]] {
	return datastructs.Implementations[datastructs.BucketWindowBuffer[T]]{
		{
			Name: stdlibRingLibrary,
			Factory: func() datastructs.BucketWindowBuffer[T] {
				return datastructs.NewStdLibRingWindow[T](capacity)
			},
		},
		{
			Name: arrayRingLibrary,
			Factory: func() datastructs.BucketWindowBuffer[T] {
				return datastructs.NewRingWindow[T](capacity)
			},
		},
		{
			Name: arrayDequeLibrary,
			Factory: func() datastructs.BucketWindowBuffer[T] {
				return datastructs.NewDequeWindow[T](capacity)
			},
		},
	}
}

func BenchmarkRing_BySize(b *testing.B) {
	outcomes := models.NewWindowOutcomes(16_384)
	for _, capacity := range benchmarkCapacities {
		b.Run(fmt.Sprintf("Cap=%d", capacity), func(b *testing.B) {
			for _, implementation := range getRingSuite[bool](capacity) {
				b.Run("Library="+implementation.Name, func(b *testing.B) {
					b.StopTimer()
					buffer := implementation.Factory()
					b.ReportAllocs()
					for range b.N {
						buffer.Clear()
						b.StartTimer()
						_ = algorithms.WindowBySize(outcomes, buffer)
						b.StopTimer()
					}
					b.ReportMetric(float64(b.Elapsed().Nanoseconds())/(float64(b.N)*float64(len(outcomes))), "ns/outcome")
				})
			}
		})
	}
}

func BenchmarkRing_ByTimeBuckets(b *testing.B) {
	const width = time.Second
	for _, outcomesPerBucket := range []int{1, 64} {
		outcomes := models.NewTimedWindowOutcomes(131_072, outcomesPerBucket, width)
		b.Run(fmt.Sprintf("OutcomesPerBucket=%d", outcomesPerBucket), func(b *testing.B) {
			for _, capacity := range benchmarkCapacities {
				b.Run(fmt.Sprintf("Cap=%d", capacity), func(b *testing.B) {
					for _, implementation := range getRingSuite[models.WindowCounts](capacity) {
						b.Run("Library="+implementation.Name, func(b *testing.B) {
							b.StopTimer()
							buffer := implementation.Factory()
							b.ReportAllocs()
							for range b.N {
								buffer.Clear()
								b.StartTimer()
								_ = algorithms.WindowByTimeBuckets(outcomes, width, capacity, buffer)
								b.StopTimer()
							}
							b.ReportMetric(float64(b.Elapsed().Nanoseconds())/(float64(b.N)*float64(len(outcomes))), "ns/outcome")
						})
					}
				})
			}
		})
	}
}
