package ring_test

import (
	"encoding/json"
	"fmt"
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
	assert.True(t, buffer.IsFull())
	_, oldestOK := buffer.Oldest()
	assert.False(t, oldestOK)
	_, atOK := buffer.At(0)
	assert.False(t, atOK)
	buffer.Truncate(1)
	buffer.Truncate(0)

	value, ok := buffer.Newest()
	assert.Zero(t, value)
	assert.False(t, ok)
	assert.False(t, buffer.ReplaceNewest(1))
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
	assert.False(t, view.IsFull())
	assert.Equal(t, 2, view.Cap())

	buffer.Push(1)
	buffer.Push(2)
	buffer.Push(3)
	assert.Equal(t, 2, view.Len())
	assert.True(t, view.IsFull())
	oldest, ok := view.Oldest()
	assert.True(t, ok)
	assert.Equal(t, 2, oldest)
	indexed, ok := view.At(1)
	assert.True(t, ok)
	assert.Equal(t, 3, indexed)
	value, ok := view.Newest()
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

func TestArrayRing_FormattingAndJSON(t *testing.T) {
	buffer := ring.NewArray[int](3)
	view := ring.AsReadonly(buffer)
	for _, value := range []int{1, 2, 3, 4} {
		buffer.Push(value)
	}

	for _, value := range []any{buffer, view} {
		assert.Equal(t, "[2 3 4]", fmt.Sprint(value))
		data, err := json.Marshal(value)
		assert.NoError(t, err)
		assert.JSONEq(t, "[2,3,4]", string(data))
		_, canUnmarshal := value.(json.Unmarshaler)
		assert.False(t, canUnmarshal)
	}

	buffer.Clear()
	data, err := json.Marshal(view)
	assert.NoError(t, err)
	assert.JSONEq(t, "[]", string(data))
}

func TestArrayRing_MarshalJSONError(t *testing.T) {
	buffer := ring.NewArray[any](1)
	buffer.Push(make(chan int))
	_, err := json.Marshal(buffer)
	assert.Error(t, err)
	_, err = json.Marshal(ring.AsReadonly(buffer))
	assert.Error(t, err)
}
