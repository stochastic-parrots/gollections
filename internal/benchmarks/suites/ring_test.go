package suites

import (
	"fmt"
	"testing"
	"time"

	"github.com/stochastic-parrots/gollections/internal/benchmarks/algorithms"
	"github.com/stochastic-parrots/gollections/internal/benchmarks/datastructs"
	"github.com/stochastic-parrots/gollections/internal/benchmarks/models"
)

const (
	stdlibRingLibrary = "stdlib_container_ring"
	arrayRingLibrary  = "Gollections_ArrayRing"
	arrayDequeLibrary = "Gollections_ArrayDeque"
)

var benchmarkCapacities = [...]int{1, 10, 100, 1024}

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
