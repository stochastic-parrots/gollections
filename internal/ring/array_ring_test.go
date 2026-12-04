package ring

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewArrayRing(t *testing.T) {
	buffer := NewArrayRing[int](3)
	assert.Len(t, buffer.data, 3)
	assert.Equal(t, 3, cap(buffer.data))
	assert.Panics(t, func() { NewArrayRing[int](0) })
}

func TestArrayRing_Cap(t *testing.T) {
	buffer := NewArrayRing[int](1)
	assert.Equal(t, 1, buffer.Cap())
	buffer.Push(1)
	buffer.Push(2)
	assert.Equal(t, 1, buffer.Cap())
	buffer.Clear()
	assert.Equal(t, 1, buffer.Cap())
}

func TestArrayRing_IsEmpty(t *testing.T) {
	buffer := NewArrayRing[int](1)
	assert.True(t, buffer.IsEmpty())
	buffer.Push(1)
	assert.False(t, buffer.IsEmpty())
	buffer.Clear()
	assert.True(t, buffer.IsEmpty())
}

func TestArrayRing_Len(t *testing.T) {
	buffer := NewArrayRing[int](2)
	assert.Zero(t, buffer.Len())
	buffer.Push(1)
	assert.Equal(t, 1, buffer.Len())
	buffer.Push(2)
	buffer.Push(3)
	assert.Equal(t, 2, buffer.Len())
	buffer.Clear()
	assert.Zero(t, buffer.Len())
}

func TestArrayRing_Push(t *testing.T) {
	var uninitialized ArrayRing[int]
	assert.Panics(t, func() { uninitialized.Push(1) })

	buffer := NewArrayRing[int](1)
	evicted, overwritten := buffer.Push(0)
	assert.Zero(t, evicted)
	assert.False(t, overwritten)

	evicted, overwritten = buffer.Push(4)
	assert.Zero(t, evicted)
	assert.True(t, overwritten)

	evicted, overwritten = buffer.Push(5)
	assert.Equal(t, 4, evicted)
	assert.True(t, overwritten)
	assert.Equal(t, []int{5}, slices.Collect(buffer.All()))
}

func TestArrayRing_Newest(t *testing.T) {
	buffer := NewArrayRing[int](2)
	value, ok := buffer.Newest()
	assert.Zero(t, value)
	assert.False(t, ok)

	for _, want := range []int{1, 0, 3} {
		buffer.Push(want)
		value, ok := buffer.Newest()
		assert.Equal(t, want, value)
		assert.True(t, ok)
	}
}

func TestArrayRing_ReplaceNewest(t *testing.T) {
	buffer := NewArrayRing[int](2)
	assert.False(t, buffer.ReplaceNewest(9))
	buffer.Push(1)
	buffer.Push(2)
	assert.True(t, buffer.ReplaceNewest(3))
	assert.Equal(t, []int{1, 3}, slices.Collect(buffer.All()))

	evicted, overwritten := buffer.Push(4)
	assert.Equal(t, 1, evicted)
	assert.True(t, overwritten)
	assert.True(t, buffer.ReplaceNewest(5))
	assert.Equal(t, []int{3, 5}, slices.Collect(buffer.All()))
}

func TestArrayRing_Clear(t *testing.T) {
	buffer := NewArrayRing[int](3)
	for i := range 5 {
		buffer.Push(i)
	}
	buffer.Clear()
	assert.True(t, buffer.IsEmpty())
	assert.Equal(t, 3, buffer.Cap())

	evicted, overwritten := buffer.Push(9)
	assert.Zero(t, evicted)
	assert.False(t, overwritten)
	assert.Equal(t, []int{9}, slices.Collect(buffer.All()))
}

func TestArrayRing_All(t *testing.T) {
	buffer := NewArrayRing[int](3)
	seq := buffer.All()
	assert.Empty(t, slices.Collect(seq))
	buffer.Push(1)
	assert.Equal(t, []int{1}, slices.Collect(seq))

	for _, value := range []int{2, 3, 4, 5} {
		buffer.Push(value)
	}
	assert.Equal(t, []int{3, 4, 5}, slices.Collect(seq))
	for _, want := range [][]int{{3}, {3, 4}} {
		var got []int
		for value := range seq {
			got = append(got, value)
			if len(got) == len(want) {
				break
			}
		}
		assert.Equal(t, want, got)
	}
}

func TestArrayRing_Enumerate(t *testing.T) {
	buffer := NewArrayRing[int](3)
	seq := buffer.Enumerate()
	for idx, value := range seq {
		t.Errorf("empty ring yielded (%d, %d)", idx, value)
	}

	for i := 1; i <= 5; i++ {
		buffer.Push(i)
	}
	for _, limit := range []int{1, 2, 3} {
		count := 0
		for idx, value := range seq {
			assert.Equal(t, count, idx)
			assert.Equal(t, 3+count, value)
			count++
			if count == limit && limit < 3 {
				break
			}
		}
		assert.Equal(t, limit, count)
	}
}

func TestArrayRing_ClearReleasesReferences(t *testing.T) {
	for _, test := range []struct {
		name  string
		count int
	}{
		{name: "Partial", count: 2},
		{name: "Wrapped", count: 5},
	} {
		t.Run(test.name, func(t *testing.T) {
			const capacity = 3
			buffer := NewArrayRing[*int](capacity)
			storage := buffer.data
			for i := range test.count {
				buffer.Push(&i)
			}
			buffer.Clear()

			assert.Equal(t, make([]*int, capacity), storage)
			assert.Same(t, &storage[0], &buffer.data[0])
			assert.Zero(t, buffer.next)
			assert.Zero(t, buffer.count)
		})
	}
}

func TestArrayRing_Format(t *testing.T) {
	buffer := NewArrayRing[int](2)
	buffer.Push(1)
	buffer.Push(2)
	buffer.Push(3)
	assert.Equal(t, "[2 3]", fmt.Sprintf("%v", buffer))
	assert.Contains(t, fmt.Sprintf("%+v", buffer), "len:2")
}

func TestArrayRing_String(t *testing.T) {
	buffer := NewArrayRing[int](1)
	buffer.Push(7)
	assert.Equal(t, "[7]", buffer.String())
}

func TestArrayRing_MarshalJSON(t *testing.T) {
	buffer := NewArrayRing[int](2)
	buffer.Push(1)
	buffer.Push(2)
	buffer.Push(3)
	data, err := buffer.MarshalJSON()
	assert.NoError(t, err)
	assert.JSONEq(t, "[2,3]", string(data))
	buffer.Clear()
	data, err = json.Marshal(buffer)
	assert.NoError(t, err)
	assert.JSONEq(t, "[]", string(data))
}

func TestArrayRing_IsFull(t *testing.T) {
	var zero ArrayRing[int]
	assert.True(t, zero.IsFull())
	buffer := NewArrayRing[int](2)
	assert.False(t, buffer.IsFull())
	buffer.Push(1)
	assert.False(t, buffer.IsFull())
	buffer.Push(2)
	assert.True(t, buffer.IsFull())
	buffer.Truncate(1)
	assert.False(t, buffer.IsFull())
}

func TestArrayRing_Oldest(t *testing.T) {
	buffer := NewArrayRing[int](2)
	value, ok := buffer.Oldest()
	assert.Zero(t, value)
	assert.False(t, ok)
	buffer.Push(1)
	value, ok = buffer.Oldest()
	assert.Equal(t, 1, value)
	assert.True(t, ok)
	buffer.Push(2)
	buffer.Push(3)
	value, ok = buffer.Oldest()
	assert.Equal(t, 2, value)
	assert.True(t, ok)
}

func TestArrayRing_At(t *testing.T) {
	buffer := NewArrayRing[int](3)
	for _, value := range []int{1, 2, 3, 4, 5} {
		buffer.Push(value)
	}
	for idx, want := range []int{3, 4, 5} {
		value, ok := buffer.At(idx)
		assert.True(t, ok)
		assert.Equal(t, want, value)
	}
	for _, idx := range []int{-1, 3} {
		value, ok := buffer.At(idx)
		assert.Zero(t, value)
		assert.False(t, ok)
	}
	buffer.Truncate(2)
	value, ok := buffer.At(0)
	assert.True(t, ok)
	assert.Equal(t, 4, value)
}

func TestArrayRing_Truncate(t *testing.T) {
	for _, test := range []struct {
		name   string
		values []int
		n      int
		want   []int
	}{
		{"Partial", []int{1, 2}, 1, []int{2}},
		{"Full", []int{1, 2, 3}, 2, []int{2, 3}},
		{"Wrapped", []int{1, 2, 3, 4, 5}, 2, []int{4, 5}},
		{"Unchanged", []int{1, 2}, 3, []int{1, 2}},
		{"Zero", []int{1, 2, 3}, 0, nil},
		{"Negative", []int{1}, -1, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			buffer := NewArrayRing[int](3)
			for _, value := range test.values {
				buffer.Push(value)
			}
			buffer.Truncate(test.n)
			assert.Equal(t, test.want, slices.Collect(buffer.All()))
			assert.Equal(t, 3, buffer.Cap())
			buffer.Push(9)
			assert.Equal(t, 9, buffer.data[buffer.newestIndex()])
		})
	}
	t.Run("ReleaseReferences", func(t *testing.T) {
		buffer := NewArrayRing[*int](3)
		for i := range 5 {
			buffer.Push(&i)
		}
		buffer.Truncate(1)
		assert.Nil(t, buffer.data[1])
		assert.Nil(t, buffer.data[2])
	})
}
