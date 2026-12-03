package datastructs

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewStdLibRingWindow(t *testing.T) {
	window := NewStdLibRingWindow[int](3)
	assert.Equal(t, 3, window.next.Len())
	assert.Zero(t, window.count)
	assert.Panics(t, func() { NewStdLibRingWindow[int](0) })
}

func TestStdLibRingWindow_Push(t *testing.T) {
	window := NewStdLibRingWindow[any](2)
	evicted, overwritten := window.Push(nil)
	assert.Nil(t, evicted)
	assert.False(t, overwritten)

	evicted, overwritten = window.Push("second")
	assert.Nil(t, evicted)
	assert.False(t, overwritten)

	evicted, overwritten = window.Push("third")
	assert.Nil(t, evicted)
	assert.True(t, overwritten)

	evicted, overwritten = window.Push("fourth")
	assert.Equal(t, "second", evicted)
	assert.True(t, overwritten)
}

func TestStdLibRingWindow_UpdateBack(t *testing.T) {
	window := NewStdLibRingWindow[int](2)
	window.UpdateBack(func(value int) int {
		t.Error("update called on an empty window")
		return value
	})
	window.Push(1)
	window.Push(2)
	window.UpdateBack(func(value int) int { return value * 2 })

	evicted, overwritten := window.Push(3)
	assert.Equal(t, 1, evicted)
	assert.True(t, overwritten)
	evicted, overwritten = window.Push(5)
	assert.Equal(t, 4, evicted)
	assert.True(t, overwritten)
}

func TestStdLibRingWindow_Clear(t *testing.T) {
	const capacity = 3
	for _, test := range []struct {
		name  string
		count int
	}{
		{name: "Partial", count: 2},
		{name: "Wrapped", count: 5},
	} {
		t.Run(test.name, func(t *testing.T) {
			window := NewStdLibRingWindow[*int](capacity)
			for idx := range test.count {
				window.Push(&idx)
			}

			next := window.next
			window.Clear()
			assert.Same(t, next, window.next)
			next.Do(func(value any) { assert.Nil(t, value) })
			assert.Zero(t, window.count)

			_, overwritten := window.Push(new(int))
			assert.False(t, overwritten)
		})
	}
}
