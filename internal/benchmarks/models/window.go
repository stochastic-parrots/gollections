package models

import (
	"math/rand/v2"
	"time"
)

// TimedOutcome is a completion and its timestamp in a window benchmark.
type TimedOutcome struct {
	At     time.Time
	Failed bool
}

// WindowCounts holds totals for a window or one of its time buckets.
type WindowCounts struct {
	Failures uint64
	Attempts uint64
}

// NewWindowBuckets creates a sequence of nonempty buckets for buffer benchmarks.
func NewWindowBuckets(size int) []WindowCounts {
	buckets := make([]WindowCounts, size)
	for idx := range buckets {
		buckets[idx].Attempts = uint64(idx + 1)
	}
	return buckets
}

// NewWindowOutcomes generates a reproducible sequence of failure flags.
func NewWindowOutcomes(size int) []bool {
	random := rand.New(rand.NewPCG(1, 2))
	outcomes := make([]bool, size)
	for idx := range outcomes {
		outcomes[idx] = random.IntN(8) == 0
	}
	return outcomes
}

// NewTimedWindowOutcomes places a fixed number of completions in each bucket.
// Outcomes per bucket and width must be positive.
func NewTimedWindowOutcomes(size, outcomesPerBucket int, width time.Duration) []TimedOutcome {
	start := time.Unix(0, 0)
	outcomes := make([]TimedOutcome, size)
	for idx, failed := range NewWindowOutcomes(size) {
		bucketStart := time.Duration(idx/outcomesPerBucket) * width
		offset := time.Duration(idx%outcomesPerBucket) * width / time.Duration(outcomesPerBucket)
		outcomes[idx] = TimedOutcome{At: start.Add(bucketStart + offset), Failed: failed}
	}
	return outcomes
}
