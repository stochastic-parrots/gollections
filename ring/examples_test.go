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

func ExampleArrayRing_ReplaceBack() {
	type bucket struct {
		failures uint64
		attempts uint64
	}

	buckets := ring.NewArray[bucket](2)
	buckets.Push(bucket{failures: 1, attempts: 3})
	buckets.Push(bucket{})

	if current, ok := buckets.Back(); ok {
		current.attempts++
		buckets.ReplaceBack(current)
	}

	fmt.Println(slices.Collect(buckets.All()))
	// Output: [{1 3} {0 1}]
}
