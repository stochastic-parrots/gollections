package heap_test

import (
	"cmp"
	"encoding/json"
	"slices"
	"testing"

	"github.com/stochastic-parrots/gollections/heap"
	"github.com/stretchr/testify/assert"
)

func TestConstructorsImplementHeap(t *testing.T) {
	assert.IsType(t, (*heap.BinaryHeap[int])(nil), heap.NewBinaryFunc(cmp.Less[int], 0))
	var _ heap.Heap[int] = heap.NewBinaryFunc(cmp.Less[int], 0)
	var _ heap.Heap[int] = heap.NewBinary[int](heap.Min, 0)
	var _ heap.Heap[int] = heap.NewBinary[int](heap.Max, 0)
	var _ heap.Heap[int] = heap.BinaryCloneFunc(cmp.Less[int], []int{1})
}

func TestBinaryConstructors_NilComparator(t *testing.T) {
	constructors := map[string]func(){
		"New":     func() { heap.NewBinaryFunc[int](nil, 0) },
		"From":    func() { heap.BinaryFromFunc[int](nil, nil) },
		"Clone":   func() { heap.BinaryCloneFunc[int](nil, nil) },
		"FromSeq": func() { heap.BinaryFromSeqFunc(nil, slices.Values([]int(nil))) },
	}
	for name, construct := range constructors {
		t.Run(name, func(t *testing.T) {
			assert.PanicsWithValue(t, "heap: nil priority comparator", construct)
		})
	}
}

func TestNewBinaryFunc(t *testing.T) {
	t.Run("Custom", func(t *testing.T) {
		assertHeapBehavior(t, heap.NewBinaryFunc(cmp.Less[int], 0), []int{1, 2, 3})
	})
	t.Run("Min", func(t *testing.T) {
		assertHeapBehavior(t, heap.NewBinary[int](heap.Min, 0), []int{1, 2, 3})
	})
	t.Run("Max", func(t *testing.T) {
		assertHeapBehavior(t, heap.NewBinary[int](heap.Max, 0), []int{3, 2, 1})
	})
}

func TestBinaryFromFunc(t *testing.T) {
	data := []int{3, 1, 2}
	h := heap.BinaryFromFunc(cmp.Less[int], data)

	assert.Equal(t, []int{1, 2, 3}, slices.Collect(func(yield func(int) bool) {
		for _, value := range h.Drain() {
			if !yield(value) {
				return
			}
		}
	}))
}

func TestBinaryCloneFunc(t *testing.T) {
	data := []int{3, 1, 2}
	h := heap.BinaryCloneFunc(cmp.Less[int], data)
	assert.Equal(t, []int{3, 1, 2}, data)
	data[0] = 9
	_, ok := h.Replace(0)
	assert.True(t, ok)
	assert.Equal(t, []int{9, 1, 2}, data)

	assert.Equal(t, []int{0, 2, 3}, slices.Collect(func(yield func(int) bool) {
		for _, value := range h.Drain() {
			if !yield(value) {
				return
			}
		}
	}))
}

func TestBinaryFromSeqFunc(t *testing.T) {
	calls := 0
	seq := func(yield func(int) bool) {
		calls++
		for _, value := range []int{3, 1, 2} {
			if !yield(value) {
				return
			}
		}
	}
	h := heap.BinaryFromSeqFunc(cmp.Less[int], seq)
	assert.Equal(t, 1, calls)
	assert.Equal(t, []int{1, 2, 3}, drain(h))
}

func TestBinaryFromSeq(t *testing.T) {
	minHeap := heap.BinaryFromSeq(heap.Min, slices.Values([]int{3, 1, 2}))
	maxHeap := heap.BinaryFromSeq(heap.Max, slices.Values([]int{3, 1, 2}))
	assert.Equal(t, []int{1, 2, 3}, drain(minHeap))
	assert.Equal(t, []int{3, 2, 1}, drain(maxHeap))
	assert.True(t, heap.BinaryFromSeq(heap.Min, slices.Values([]int(nil))).IsEmpty())
}

func TestEmptySliceConstructors(t *testing.T) {
	for name, construct := range map[string]func() heap.Heap[int]{
		"BinaryFromNil":    func() heap.Heap[int] { return heap.BinaryFromFunc(cmp.Less[int], []int(nil)) },
		"BinaryFromEmpty":  func() heap.Heap[int] { return heap.BinaryFromFunc(cmp.Less[int], make([]int, 0, 4)) },
		"BinaryCloneNil":   func() heap.Heap[int] { return heap.BinaryCloneFunc(cmp.Less[int], []int(nil)) },
		"BinaryCloneEmpty": func() heap.Heap[int] { return heap.BinaryCloneFunc(cmp.Less[int], make([]int, 0, 4)) },
	} {
		t.Run(name, func(t *testing.T) {
			values := construct()
			assert.True(t, values.IsEmpty())
			values.Push(1)
			top, ok := values.Peek()
			assert.True(t, ok)
			assert.Equal(t, 1, top)
		})
	}
}

func assertHeapBehavior(t *testing.T, h heap.Heap[int], expectedDrain []int) {
	t.Helper()

	_, unmarshals := any(h).(json.Unmarshaler)
	assert.False(t, unmarshals)
	assert.True(t, h.IsEmpty())

	h.Push(3)
	h.Push(1, 2)

	top, ok := h.Peek()
	assert.True(t, ok)
	assert.Equal(t, expectedDrain[0], top)
	assert.Equal(t, 3, h.Len())
	assert.Len(t, slices.Collect(h.All()), 3)

	old, ok := h.Replace(4)
	assert.True(t, ok)
	assert.Equal(t, expectedDrain[0], old)
	assert.Equal(t, 3, h.Len())

	data, err := json.Marshal(h)
	assert.NoError(t, err)

	var values []int
	err = json.Unmarshal(data, &values)
	assert.NoError(t, err)
	assert.Len(t, values, 3)

	h.Clear()
	assert.True(t, h.IsEmpty())

	h.Push(3, 1, 2)
	assert.Equal(t, expectedDrain, drain(h))
	assert.True(t, h.IsEmpty())
}

func drain(h heap.Heap[int]) []int {
	var values []int
	for _, value := range h.Drain() {
		values = append(values, value)
	}
	return values
}
