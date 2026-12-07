package set_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/stochastic-parrots/gollections/set"
	"github.com/stretchr/testify/assert"
)

func TestNewHashSet(t *testing.T) {
	assertSetBehavior(t, set.NewHashSet[int](2))
}

func TestHashSetFrom(t *testing.T) {
	data := []int{1, 2, 1}
	values := set.HashSetFrom(data)
	data[0] = 3

	assert.ElementsMatch(t, []int{1, 2}, slices.Collect(values.All()))
}

func TestHashSetFromSeq(t *testing.T) {
	values := set.HashSetFromSeq(slices.Values([]int{1, 2, 1}))

	assert.ElementsMatch(t, []int{1, 2}, slices.Collect(values.All()))
}

func TestHashSet_Union(t *testing.T) {
	left := set.HashSetFrom([]int{1, 1, 2})
	result := left.Union(set.HashSetFrom([]int{2, 3}))

	assert.ElementsMatch(t, []int{1, 2, 3}, slices.Collect(result.All()))
	assert.ElementsMatch(t, []int{1, 2}, slices.Collect(left.All()))
}

func TestHashSet_Intersection(t *testing.T) {
	left := set.HashSetFrom([]int{1, 2, 2, 3})
	result := left.Intersection(
		set.HashSetFrom([]int{2, 3, 4}),
		set.HashSetFrom([]int{3, 3}),
	)

	assert.Equal(t, []int{3}, slices.Collect(result.All()))
}

func TestHashSet_Difference(t *testing.T) {
	left := set.HashSetFrom([]int{1, 2, 2, 3})
	result := left.Difference(
		set.HashSetFrom([]int{2}),
		set.HashSetFrom([]int{4}),
	)

	assert.ElementsMatch(t, []int{1, 3}, slices.Collect(result.All()))
}

func TestHashSet_SymmetricDifference(t *testing.T) {
	left := set.HashSetFrom([]int{1, 1, 2})
	result := left.SymmetricDifference(
		set.HashSetFrom([]int{2, 3}),
		set.HashSetFrom([]int{3, 4}),
	)

	assert.ElementsMatch(t, []int{1, 4}, slices.Collect(result.All()))
}

func assertSetBehavior(t *testing.T, values set.Set[int]) {
	t.Helper()

	assert.True(t, values.IsEmpty())
	assert.Equal(t, 1, values.Add(1))
	assert.Equal(t, 1, values.Add(2, 1))

	assert.False(t, values.IsEmpty())
	assert.Equal(t, 2, values.Len())
	assert.True(t, values.Contains(1))
	assert.False(t, values.Contains(3))
	assert.ElementsMatch(t, []int{1, 2}, slices.Collect(values.All()))

	assert.Equal(t, 1, values.Remove(1))
	assert.Zero(t, values.Remove(1))
	assert.Equal(t, 2, values.Add(3, 4))
	assert.Equal(t, 2, values.Remove(2, 2, 4, 5))

	data, err := json.Marshal(values)
	assert.NoError(t, err)
	assert.JSONEq(t, `[3]`, string(data))

	values.Clear()
	assert.True(t, values.IsEmpty())

	assert.Equal(t, 1, values.Add(3))
	assert.True(t, values.Contains(3))
}
