package algorithms

import (
	"time"

	"github.com/stochastic-parrots/gollections/internal/benchmarks/datastructs"
	"github.com/stochastic-parrots/gollections/internal/benchmarks/models"
)

// WindowBySize retains the latest outcomes in an initially empty buffer.
func WindowBySize(outcomes []bool, buffer datastructs.WindowBuffer[bool]) models.WindowCounts {
	var totals models.WindowCounts
	for _, failed := range outcomes {
		evicted, overwritten := buffer.Push(failed)
		if overwritten {
			totals.Attempts--
			if evicted {
				totals.Failures--
			}
		}
		totals.Attempts++
		if failed {
			totals.Failures++
		}
	}
	return totals
}

// WindowByTimeBuckets records outcomes in timestamp order and expires whole buckets.
// The buffer must be empty and have the given capacity. Width must be positive.
func WindowByTimeBuckets(
	outcomes []models.TimedOutcome, width time.Duration, capacity int,
	buffer datastructs.BucketWindowBuffer[models.WindowCounts],
) models.WindowCounts {
	var totals models.WindowCounts
	if len(outcomes) == 0 {
		return totals
	}

	start := outcomes[0].At
	buffer.Push(models.WindowCounts{})
	for _, outcome := range outcomes {
		elapsed := outcome.At.Sub(start)
		steps := elapsed / width
		if steps >= time.Duration(capacity) {
			buffer.Clear()
			buffer.Push(models.WindowCounts{})
			totals = models.WindowCounts{}
		} else {
			for range int(steps) {
				if evicted, overwritten := buffer.Push(models.WindowCounts{}); overwritten {
					totals.Attempts -= evicted.Attempts
					totals.Failures -= evicted.Failures
				}
			}
		}
		if steps > 0 {
			start = outcome.At.Add(-(elapsed % width))
		}

		totals.Attempts++
		if outcome.Failed {
			totals.Failures++
			buffer.UpdateBack(recordWindowFailure)
		} else {
			buffer.UpdateBack(recordWindowSuccess)
		}
	}
	return totals
}

func recordWindowFailure(bucket models.WindowCounts) models.WindowCounts {
	bucket.Failures++
	bucket.Attempts++
	return bucket
}

func recordWindowSuccess(bucket models.WindowCounts) models.WindowCounts {
	bucket.Attempts++
	return bucket
}
