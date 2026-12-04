package algorithms

import (
	"testing"
	"time"

	"github.com/stochastic-parrots/gollections/internal/benchmarks/datastructs"
	"github.com/stochastic-parrots/gollections/internal/benchmarks/models"
	"github.com/stretchr/testify/assert"
)

func TestWindowBySize(t *testing.T) {
	const capacity = 3
	outcomes := []bool{true, false, true, false, false}
	want := models.WindowCounts{Failures: 1, Attempts: 3}
	assert.Equal(t, want, WindowBySize(outcomes, datastructs.NewRingWindow[bool](capacity)))
	assert.Equal(t, want, WindowBySize(outcomes, datastructs.NewDequeWindow[bool](capacity)))
	assert.Equal(t, want, WindowBySize(outcomes, datastructs.NewStdLibRingWindow[bool](capacity)))
}

func TestWindowByTimeBuckets(t *testing.T) {
	start := time.Unix(0, 0)
	outcomes := []models.TimedOutcome{
		{At: start, Failed: true},
		{At: start.Add(500 * time.Millisecond)},
		{At: start.Add(time.Second), Failed: true},
		{At: start.Add(3 * time.Second)},
		{At: start.Add(7 * time.Second), Failed: true},
	}

	for _, test := range []struct {
		name     string
		capacity int
		size     int
		want     models.WindowCounts
	}{
		{name: "Empty", capacity: 3},
		{name: "Rotate", capacity: 3, size: 4, want: models.WindowCounts{Failures: 1, Attempts: 2}},
		{name: "Reset", capacity: 3, size: 5, want: models.WindowCounts{Failures: 1, Attempts: 1}},
		{name: "SingleBucket", capacity: 1, size: 2, want: models.WindowCounts{Failures: 1, Attempts: 2}},
	} {
		t.Run(test.name, func(t *testing.T) {
			trace := outcomes[:test.size]
			ring := datastructs.NewRingWindow[models.WindowCounts](test.capacity)
			deque := datastructs.NewDequeWindow[models.WindowCounts](test.capacity)
			assert.Equal(t, test.want, WindowByTimeBuckets(trace, time.Second, test.capacity, ring))
			assert.Equal(t, test.want, WindowByTimeBuckets(trace, time.Second, test.capacity, deque))
			stdlib := datastructs.NewStdLibRingWindow[models.WindowCounts](test.capacity)
			assert.Equal(t, test.want, WindowByTimeBuckets(trace, time.Second, test.capacity, stdlib))
		})
	}
}
