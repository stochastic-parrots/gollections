package ring_test

import (
	"fmt"
	"slices"

	"github.com/stochastic-parrots/gollections/ring"
)

func ExampleArrayRing_Push() {
	recent := ring.NewArray[bool](2)
	failures := 0
	for _, failed := range []bool{true, false, false} {
		evicted, overwritten := recent.Push(failed)
		if overwritten && evicted {
			failures--
		}
		if failed {
			failures++
		}
		fmt.Println(failures)
	}
	// Output:
	// 1
	// 1
	// 0
}

func ExampleArrayRing_ReplaceNewest() {
	type bucket struct {
		failures uint64
		attempts uint64
	}

	buckets := ring.NewArray[bucket](2)
	buckets.Push(bucket{failures: 1, attempts: 3})
	buckets.Push(bucket{})

	if current, ok := buckets.Newest(); ok {
		current.attempts++
		buckets.ReplaceNewest(current)
	}

	fmt.Println(slices.Collect(buckets.All()))
	// Output: [{1 3} {0 1}]
}

func ExampleArrayRing_Truncate() {
	recent := ring.NewArray[int](4)
	for _, value := range []int{1, 2, 3, 4, 5} {
		recent.Push(value)
	}
	recent.Truncate(2)
	fmt.Println(slices.Collect(recent.All()))
	// Output: [4 5]
}
