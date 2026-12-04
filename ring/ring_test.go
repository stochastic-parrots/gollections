package ring_test

import (
	"slices"
	"testing"

	"github.com/stochastic-parrots/gollections/ring"
	"github.com/stretchr/testify/assert"
)

func TestNewArray(t *testing.T) {
	buffer := ring.NewArray[int](10)
	assert.Equal(t, 10, buffer.Cap())
	assert.Empty(t, slices.Collect(buffer.All()))
	assert.Panics(t, func() { ring.NewArray[int](0) })
	assert.Panics(t, func() { ring.NewArray[int](-1) })
}

func TestArrayRing_ZeroValue(t *testing.T) {
	var buffer ring.ArrayRing[int]
	assert.Zero(t, buffer.Cap())
	assert.Zero(t, buffer.Len())
	assert.True(t, buffer.IsEmpty())

	value, ok := buffer.Back()
	assert.Zero(t, value)
	assert.False(t, ok)
	assert.False(t, buffer.ReplaceBack(1))
	assert.Empty(t, slices.Collect(buffer.All()))
	buffer.Enumerate()(func(int, int) bool {
		t.Error("Enumerate yielded a value from a zero-value ring")
		return false
	})

	buffer.Clear()
	assert.True(t, buffer.IsEmpty())
	assert.Panics(t, func() { buffer.Push(1) })
}

func TestAsReadonly(t *testing.T) {
	assert.Nil(t, ring.AsReadonly[int](nil))
	buffer := ring.NewArray[int](2)
	var view ring.Readonly[int] = ring.AsReadonly(buffer)
	_, mutable := view.(ring.Ring[int])
	assert.False(t, mutable)
	assert.True(t, view.IsEmpty())
	assert.Equal(t, 2, view.Cap())

	buffer.Push(1)
	buffer.Push(2)
	buffer.Push(3)
	assert.Equal(t, 2, view.Len())
	value, ok := view.Back()
	assert.Equal(t, 3, value)
	assert.True(t, ok)
	assert.Equal(t, []int{2, 3}, slices.Collect(view.All()))

	count := 0
	for idx, value := range view.Enumerate() {
		assert.Equal(t, count, idx)
		assert.Equal(t, 2+count, value)
		count++
	}
	assert.Equal(t, 2, count)
}
