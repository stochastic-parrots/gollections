package set_test

import (
	"encoding/json"
	"hash/maphash"
	"slices"
	"testing"

	"github.com/stochastic-parrots/gollections/set"
	"github.com/stretchr/testify/assert"
)

type member struct {
	ID     int
	Name   string
	Labels []string
}

type memberIDHasher struct{}

func (memberIDHasher) Hash(hash *maphash.Hash, value member) {
	maphash.WriteComparable(hash, value.ID)
}

func (memberIDHasher) Equal(left, right member) bool { return left.ID == right.ID }

func TestFactoriesImplementSet(t *testing.T) {
	assert.IsType(t, (*set.HashSet[int])(nil), set.NewHashSet[int](0))
	assert.IsType(t, (*set.HashSet[int])(nil), set.HashSetFrom([]int{1}))
	assert.IsType(t, (*set.HashSet[int])(nil), set.HashSetFromSeq(slices.Values([]int{1})))
	assert.IsType(t, (*set.CustomHashSet[member])(nil), set.NewHashSetWithHasher(memberIDHasher{}, 0))
	assert.IsType(t, (*set.CustomHashSet[member])(nil), set.HashSetFromWithHasher(memberIDHasher{}, []member{{ID: 1}}))
	assert.IsType(t, (*set.CustomHashSet[member])(nil), set.HashSetFromSeqWithHasher(memberIDHasher{}, slices.Values([]member{{ID: 1}})))
	var _ set.Set[int] = set.NewHashSet[int](0)
	var _ set.Set[member] = set.NewHashSetWithHasher(memberIDHasher{}, 0)
	var _ set.Algebra[int, *set.HashSet[int]] = set.NewHashSet[int](0)
	var _ set.Algebra[member, *set.CustomHashSet[member]] = set.NewHashSetWithHasher(memberIDHasher{}, 0)
	var _ set.InPlaceAlgebra[int, *set.HashSet[int]] = set.NewHashSet[int](0)
	var _ set.InPlaceAlgebra[member, *set.CustomHashSet[member]] = set.NewHashSetWithHasher(memberIDHasher{}, 0)
}

func TestConcreteZeroValues(t *testing.T) {
	var values set.HashSet[int]

	assert.Equal(t, 1, values.Add(1))
	assert.Equal(t, 1, values.Add(2, 1))

	assert.Equal(t, 2, values.Len())
	assert.ElementsMatch(t, []int{1, 2}, slices.Collect(values.All()))
}

func TestEmptySliceConstructors(t *testing.T) {
	for name, construct := range map[string]func() set.Set[int]{
		"HashSetFromNil":       func() set.Set[int] { return set.HashSetFrom([]int(nil)) },
		"HashSetFromEmpty":     func() set.Set[int] { return set.HashSetFrom(make([]int, 0, 4)) },
		"CustomHashSetFromNil": func() set.Set[int] { return set.HashSetFromWithHasher(maphash.ComparableHasher[int]{}, nil) },
		"CustomHashSetFromEmpty": func() set.Set[int] {
			return set.HashSetFromWithHasher(maphash.ComparableHasher[int]{}, make([]int, 0, 4))
		},
	} {
		t.Run(name, func(t *testing.T) {
			values := construct()
			assert.True(t, values.IsEmpty())
			assert.Equal(t, 1, values.Add(1))
			assert.True(t, values.Contains(1))
		})
	}
}

func TestAsReadonly(t *testing.T) {
	t.Run("Nil", func(t *testing.T) {
		assert.Nil(t, set.AsReadonly[int](nil))
	})

	t.Run("View", func(t *testing.T) {
		mutable := set.HashSetFrom([]int{1, 2})
		view := set.AsReadonly(mutable)

		_, mutableView := any(view).(set.Set[int])
		_, unmarshals := any(view).(json.Unmarshaler)
		assert.False(t, mutableView)
		assert.False(t, unmarshals)
		assert.True(t, view.Contains(1))
		assert.False(t, view.IsEmpty())
		assert.Equal(t, 2, view.Len())
		assert.ElementsMatch(t, []int{1, 2}, slices.Collect(view.All()))

		var indexes []int
		for idx := range view.Enumerate() {
			indexes = append(indexes, idx)
		}
		assert.Equal(t, []int{0, 1}, indexes)

		data, err := view.MarshalJSON()
		assert.NoError(t, err)
		var decoded []int
		assert.NoError(t, json.Unmarshal(data, &decoded))
		assert.ElementsMatch(t, []int{1, 2}, decoded)

		mutable.Add(3)
		assert.True(t, view.Contains(3))
	})
}

func TestConcreteZeroValue_SymmetricDifferenceWith(t *testing.T) {
	var values set.HashSet[int]
	other := set.HashSetFrom([]int{1})

	assert.Equal(t, 1, values.SymmetricDifferenceWith(other))
	assert.True(t, values.Contains(1))
}

func TestInPlaceAlgebra_ReceiverAlias(t *testing.T) {
	t.Run("HashSet", func(t *testing.T) {
		values := set.HashSetFrom([]int{1, 2})

		assert.Zero(t, values.UnionWith(values))
		assert.Zero(t, values.IntersectWith(values))
		assert.Zero(t, values.SymmetricDifferenceWith(values, values))
		assert.ElementsMatch(t, []int{1, 2}, slices.Collect(values.All()))

		assert.Equal(t, 2, values.SymmetricDifferenceWith(values))
		assert.True(t, values.IsEmpty())

		values.Add(1, 2)
		assert.Equal(t, 2, values.DifferenceWith(values))
		assert.True(t, values.IsEmpty())
	})

	t.Run("CustomHashSet", func(t *testing.T) {
		values := set.HashSetFromWithHasher(memberIDHasher{}, []member{{ID: 1}, {ID: 2}})

		assert.Zero(t, values.UnionWith(values))
		assert.Zero(t, values.IntersectWith(values))
		assert.Zero(t, values.SymmetricDifferenceWith(values, values))
		assert.ElementsMatch(t, []member{{ID: 1}, {ID: 2}}, slices.Collect(values.All()))

		assert.Equal(t, 2, values.SymmetricDifferenceWith(values))
		assert.True(t, values.IsEmpty())

		values.Add(member{ID: 1}, member{ID: 2})
		assert.Equal(t, 2, values.DifferenceWith(values))
		assert.True(t, values.IsEmpty())
	})
}
