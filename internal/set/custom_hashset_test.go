package set

import (
	"bytes"
	"encoding/json"
	"hash/maphash"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type record struct {
	ID   int      `json:"id"`
	Name string   `json:"name"`
	Tags []string `json:"tags,omitempty"`
}

func recordID(value record) int {
	return value.ID
}

type testKeyHasher[T any, K comparable] struct {
	keyOf func(T) K
}

func (hasher testKeyHasher[T, K]) Hash(hash *maphash.Hash, value T) {
	maphash.WriteComparable(hash, hasher.keyOf(value))
}

func (hasher testKeyHasher[T, K]) Equal(left, right T) bool {
	return hasher.keyOf(left) == hasher.keyOf(right)
}

func testHasher[T any, K comparable](keyOf func(T) K) maphash.Hasher[T] {
	return testKeyHasher[T, K]{keyOf: keyOf}
}

func customHashSetFrom[T any, K comparable](data []T, keyOf func(T) K) *CustomHashSet[T] {
	set := NewCustomHashSet(testHasher(keyOf), len(data))
	set.Add(data...)
	return set
}

func TestNewCustomHashSet(t *testing.T) {
	set := NewCustomHashSet(testHasher(recordID), 4)

	assert.NotNil(t, set.values)
	assert.NotNil(t, set.hasher)
	assert.Empty(t, set.values)
	assert.Nil(t, set.collisions)
}

func TestNewCustomHashSetFromSeq(t *testing.T) {
	first := record{ID: 1, Name: "first"}
	duplicate := record{ID: 1, Name: "duplicate"}
	second := record{ID: 2, Name: "second"}

	set := NewCustomHashSetFromSeq(testHasher(recordID), 0, slices.Values([]record{first, duplicate, second}))

	assert.Equal(t, 2, set.Len())
	assert.ElementsMatch(t, []record{first, second}, slices.Collect(set.All()))
	assert.Nil(t, set.collisions)
}

func TestCustomHashSet_Len(t *testing.T) {
	set := customHashSetFrom([]record{{ID: 1}, {ID: 2}}, recordID)

	assert.Equal(t, 2, set.Len())
}

func TestCustomHashSet_IsEmpty(t *testing.T) {
	set := NewCustomHashSet(testHasher(recordID), 0)
	assert.True(t, set.IsEmpty())

	set.Add(record{ID: 1})
	assert.False(t, set.IsEmpty())
}

func TestCustomHashSet_Contains(t *testing.T) {
	assert.False(t, NewCustomHashSet(testHasher(recordID), 0).Contains(record{ID: 1}))
	set := customHashSetFrom([]record{{ID: 1, Name: "stored"}}, recordID)

	assert.True(t, set.Contains(record{ID: 1, Name: "query"}))
	assert.False(t, set.Contains(record{ID: 2}))
}

func TestCustomHashSet_ContainsConcurrentReads(t *testing.T) {
	set := customHashSetFrom([]record{{ID: 1}}, recordID)
	for _, name := range []string{"FirstReader", "SecondReader"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for range 100 {
				assert.True(t, set.Contains(record{ID: 1}))
				assert.False(t, set.Contains(record{ID: 2}))
			}
		})
	}
}

func TestCustomHashSet_Add(t *testing.T) {
	set := NewCustomHashSet(testHasher(recordID), 0)
	first := record{ID: 1, Name: "first"}

	assert.Equal(t, 1, set.Add(first))
	assert.Zero(t, set.Add(record{ID: 1, Name: "duplicate"}))

	assert.Equal(t, 1, set.Len())
	assert.Equal(t, []record{first}, slices.Collect(set.All()))
}

func TestCustomHashSet_Adds(t *testing.T) {
	first := record{ID: 1, Name: "first"}
	set := NewCustomHashSet(testHasher(recordID), 0)

	assert.Equal(t, 2, set.Add(first, record{ID: 1, Name: "duplicate"}, record{ID: 2, Name: "second"}))
	assert.Zero(t, set.Add())
	assert.Zero(t, set.Add(record{ID: 1}, record{ID: 2}))

	assert.Equal(t, 2, set.Len())
	assert.Contains(t, slices.Collect(set.All()), first)
}

func TestCustomHashSet_Remove(t *testing.T) {
	assert.Zero(t, NewCustomHashSet(testHasher(recordID), 0).Remove(record{ID: 1}))
	set := customHashSetFrom([]record{{ID: 1}, {ID: 2}}, recordID)

	assert.Equal(t, 1, set.Remove(record{ID: 1, Name: "query"}))
	assert.Zero(t, set.Remove(record{ID: 1}))
	assert.False(t, set.Contains(record{ID: 1}))
	assert.Equal(t, 1, set.Len())
}

type collidingBytesHasher struct{}

func (collidingBytesHasher) Hash(*maphash.Hash, []byte) {}

func (collidingBytesHasher) Equal(left, right []byte) bool { return bytes.Equal(left, right) }

func TestCustomHashSet_Collisions(t *testing.T) {
	hasher := collidingBytesHasher{}
	values := NewCustomHashSet(hasher, 0)
	first := []byte("first")
	second, third := []byte("second"), []byte("third")
	require.Equal(t, 3, values.Add(first, second, third, []byte("first"), []byte("second")))
	require.Len(t, values.values, 1)
	var hash maphash.Hash
	sum := values.sum(&hash, first)
	assert.Same(t, &first[0], &values.values[sum][0])
	collisions := values.collisions[sum]
	require.Equal(t, [][]byte{second, third}, collisions)
	assert.True(t, values.Contains([]byte("second")))
	assert.False(t, values.Contains([]byte("different")))
	count := 0
	for range values.All() {
		count++
		if count == 2 {
			break
		}
	}
	assert.Equal(t, 2, count)

	clone := values.Clone()
	assert.Equal(t, 1, values.Remove([]byte("second"), []byte("second")))
	assert.Nil(t, collisions[1])
	assert.Equal(t, 2, values.Len())
	assert.True(t, clone.Contains([]byte("second")))
	assert.False(t, values.Contains([]byte("second")))
	assert.True(t, values.Contains([]byte("third")))

	keepers := NewCustomHashSetFromSeq(hasher, 0, slices.Values([][]byte{first, []byte("third")}))
	assert.ElementsMatch(t, [][]byte{first, []byte("third")}, slices.Collect(clone.Intersection(keepers).All()))
	assert.Equal(t, 1, clone.IntersectWith(keepers))
	assert.ElementsMatch(t, [][]byte{first, []byte("third")}, slices.Collect(clone.All()))
	cloneSum := clone.sum(&hash, first)
	cloneCollisions := clone.collisions[cloneSum]
	assert.Equal(t, 1, clone.Remove(first))
	assert.Equal(t, third, clone.values[cloneSum])
	assert.Empty(t, clone.collisions)
	assert.Nil(t, cloneCollisions[0])
	clone.Add(second)
	clone.Clear()
	assert.Empty(t, clone.values)
	assert.Empty(t, clone.collisions)

	assert.Equal(t, 1, values.IntersectWith(NewCustomHashSetFromSeq(hasher, 0, slices.Values([][]byte{first}))))
	assert.Equal(t, [][]byte{first}, slices.Collect(values.All()))
	assert.Equal(t, 1, values.Remove(first))
	assert.Empty(t, values.values)
	assert.Empty(t, values.collisions)
	assert.Zero(t, values.Len())
}

func TestCustomHashSet_Removes(t *testing.T) {
	set := customHashSetFrom([]record{{ID: 1}, {ID: 2}, {ID: 3}}, recordID)

	assert.Equal(t, 2, set.Remove(record{ID: 2}, record{ID: 2}, record{ID: 4}, record{ID: 3}))
	assert.Zero(t, set.Remove())
	assert.Zero(t, set.Remove(record{ID: 2}, record{ID: 4}))
	assert.Equal(t, []record{{ID: 1}}, slices.Collect(set.All()))
}

func TestCustomHashSet_All(t *testing.T) {
	t.Run("FullIteration", func(t *testing.T) {
		values := []record{{ID: 1}, {ID: 2}, {ID: 3}}
		set := customHashSetFrom(values, recordID)

		assert.ElementsMatch(t, values, slices.Collect(set.All()))
	})

	t.Run("PartialIteration", func(t *testing.T) {
		set := customHashSetFrom([]record{{ID: 1}, {ID: 2}}, recordID)
		count := 0

		set.All()(func(record) bool {
			count++
			return false
		})

		assert.Equal(t, 1, count)
	})

	t.Run("EmptySet", func(t *testing.T) {
		set := NewCustomHashSet(testHasher(recordID), 0)

		assert.Empty(t, slices.Collect(set.All()))
	})
}

func TestCustomHashSet_Enumerate(t *testing.T) {
	t.Run("FullIteration", func(t *testing.T) {
		input := []record{{ID: 1}, {ID: 2}, {ID: 3}}
		set := customHashSetFrom(input, recordID)
		var indexes []int
		var values []record

		for idx, value := range set.Enumerate() {
			indexes = append(indexes, idx)
			values = append(values, value)
		}

		assert.Equal(t, []int{0, 1, 2}, indexes)
		assert.ElementsMatch(t, input, values)
	})

	t.Run("PartialIteration", func(t *testing.T) {
		set := customHashSetFrom([]record{{ID: 1}, {ID: 2}}, recordID)
		count := 0

		set.Enumerate()(func(int, record) bool {
			count++
			return false
		})

		assert.Equal(t, 1, count)
	})

	t.Run("EmptySet", func(t *testing.T) {
		set := NewCustomHashSet(testHasher(recordID), 0)
		count := 0

		set.Enumerate()(func(int, record) bool {
			count++
			return true
		})

		assert.Zero(t, count)
	})
}

func TestCustomHashSet_Clear(t *testing.T) {
	set := customHashSetFrom([]record{{ID: 1}, {ID: 2}}, recordID)
	storage := set.values

	set.Clear()

	assert.True(t, set.IsEmpty())
	assert.Empty(t, storage)

	value := record{ID: 3}
	set.Add(value)
	assert.Equal(t, []record{value}, slices.Collect(set.All()))
	assert.Len(t, storage, 1)
}

func TestCustomHashSet_MarshalJSON(t *testing.T) {
	t.Run("Values", func(t *testing.T) {
		values := []record{{ID: 1}, {ID: 2}}
		set := customHashSetFrom(values, recordID)

		data, err := set.MarshalJSON()
		assert.NoError(t, err)

		var decoded []record
		assert.NoError(t, json.Unmarshal(data, &decoded))
		assert.ElementsMatch(t, values, decoded)
	})

	t.Run("EmptySet", func(t *testing.T) {
		set := NewCustomHashSet(testHasher(recordID), 0)

		data, err := set.MarshalJSON()
		assert.NoError(t, err)
		assert.Equal(t, "[]", string(data))
	})

	t.Run("UnsupportedValue", func(t *testing.T) {
		set := NewCustomHashSet(testHasher(func(chan int) int { return 0 }), 0)
		set.Add(make(chan int))

		_, err := set.MarshalJSON()
		assert.Error(t, err)
	})
}

func TestCustomHashSet_Clone(t *testing.T) {
	original := customHashSetFrom([]record{
		{ID: 1, Name: "one"},
		{ID: 2, Name: "two"},
	}, recordID)
	clone := original.Clone()

	assert.ElementsMatch(t, slices.Collect(original.All()), slices.Collect(clone.All()))
	assert.Equal(t, 1, clone.Add(record{ID: 3, Name: "three"}))
	assert.False(t, original.Contains(record{ID: 3}))
	assert.True(t, clone.Contains(record{ID: 3, Name: "different"}))
	assert.NotEqual(t, original.seed, clone.seed)
}

func TestCustomHashSet_Union(t *testing.T) {
	original := customHashSetFrom([]record{
		{ID: 1, Name: "one"},
		{ID: 2, Name: "left"},
	}, recordID)
	result := original.Union(customHashSetFrom([]record{
		{ID: 2, Name: "right"},
		{ID: 3, Name: "three"},
		{ID: 3, Name: "duplicate"},
	}, recordID))
	self := original.Union(original)

	assert.ElementsMatch(t, []record{
		{ID: 1, Name: "one"},
		{ID: 2, Name: "left"},
		{ID: 3, Name: "three"},
	}, slices.Collect(result.All()))
	assert.ElementsMatch(t, slices.Collect(original.All()), slices.Collect(original.Union().All()))
	assert.ElementsMatch(t, slices.Collect(original.All()), slices.Collect(self.All()))
	assert.Equal(t, 1, self.Add(record{ID: 3}))
	assert.False(t, original.Contains(record{ID: 3}))
}

func TestCustomHashSet_Intersection(t *testing.T) {
	original := customHashSetFrom([]record{
		{ID: 1, Name: "one"},
		{ID: 2, Name: "left"},
		{ID: 3, Name: "three"},
	}, recordID)
	result := original.Intersection(
		customHashSetFrom([]record{{ID: 2, Name: "right"}, {ID: 3}}, recordID),
		customHashSetFrom([]record{{ID: 2, Name: "again"}}, recordID),
	)

	assert.Equal(t, []record{{ID: 2, Name: "left"}}, slices.Collect(result.All()))
	assert.ElementsMatch(t, slices.Collect(original.All()), slices.Collect(original.Intersection().All()))
	assert.ElementsMatch(t, slices.Collect(original.All()), slices.Collect(
		original.Intersection(original).All(),
	))
	assert.True(t, original.Intersection(customHashSetFrom([]record{}, recordID)).IsEmpty())
	assert.True(t, original.Intersection(
		customHashSetFrom([]record{{ID: 1}}, recordID),
		customHashSetFrom([]record{{ID: 2}}, recordID),
	).IsEmpty())
	assert.Equal(t, []record{{ID: 2, Name: "left"}}, slices.Collect(
		original.Intersection(customHashSetFrom(
			[]record{{ID: 2}},
			recordID,
		)).All(),
	))

	empty := NewCustomHashSet(testHasher(recordID), 0)
	assert.True(t, empty.Intersection(customHashSetFrom([]record{{ID: 1}}, recordID)).IsEmpty())
}

func TestCustomHashSet_Difference(t *testing.T) {
	original := customHashSetFrom([]record{
		{ID: 1, Name: "one"},
		{ID: 2, Name: "two"},
		{ID: 3, Name: "three"},
	}, recordID)
	result := original.Difference(
		customHashSetFrom([]record{{ID: 2}, {ID: 2}}, recordID),
		customHashSetFrom([]record{{ID: 4}}, recordID),
	)

	assert.ElementsMatch(t, []record{
		{ID: 1, Name: "one"},
		{ID: 3, Name: "three"},
	}, slices.Collect(result.All()))
	assert.ElementsMatch(t, slices.Collect(original.All()), slices.Collect(original.Difference().All()))
	assert.ElementsMatch(t, []record{{ID: 1, Name: "one"}, {ID: 3, Name: "three"}}, slices.Collect(
		original.Difference(customHashSetFrom([]record{{ID: 2}}, recordID)).All(),
	))
	assert.True(t, original.Difference(original).IsEmpty())
	assert.True(t, original.Difference(
		customHashSetFrom([]record{{ID: 1}, {ID: 2}, {ID: 3}}, recordID),
	).IsEmpty())
}

func TestCustomHashSet_SymmetricDifference(t *testing.T) {
	original := customHashSetFrom([]record{
		{ID: 1, Name: "one"},
		{ID: 2, Name: "left"},
	}, recordID)
	result := original.SymmetricDifference(
		customHashSetFrom([]record{{ID: 2}, {ID: 3, Name: "first"}}, recordID),
		customHashSetFrom([]record{{ID: 3, Name: "second"}}, recordID),
		customHashSetFrom([]record{{ID: 3, Name: "third"}, {ID: 4, Name: "four"}}, recordID),
	)

	assert.ElementsMatch(t, []record{
		{ID: 1, Name: "one"},
		{ID: 3, Name: "third"},
		{ID: 4, Name: "four"},
	}, slices.Collect(result.All()))
	assert.ElementsMatch(t, slices.Collect(original.All()), slices.Collect(original.SymmetricDifference().All()))
	assert.True(t, original.SymmetricDifference(original).IsEmpty())
	assert.ElementsMatch(t, slices.Collect(original.All()), slices.Collect(
		original.SymmetricDifference(original, original).All(),
	))
	assert.ElementsMatch(t, []record{
		{ID: 1, Name: "one"},
		{ID: 3},
	}, slices.Collect(original.SymmetricDifference(
		customHashSetFrom([]record{{ID: 2}, {ID: 3}}, recordID),
	).All()))
	assert.Equal(t, []record{
		{ID: 1, Name: "one"},
	}, slices.Collect(original.SymmetricDifference(
		customHashSetFrom([]record{{ID: 2}, {ID: 2}}, recordID),
	).All()))
	byNameLen := func(value record) int {
		return len(value.Name)
	}
	assert.Equal(t, 1, original.SymmetricDifference(
		customHashSetFrom([]record{
			{ID: 1, Name: "a"},
			{ID: 1, Name: "bb"},
		}, byNameLen),
	).Len())
}

func TestCustomHashSet_RelationsReapplyReceiverIdentity(t *testing.T) {
	byID := customHashSetFrom([]record{{ID: 1}}, recordID)
	byNameLen := func(value record) int {
		return len(value.Name)
	}
	sameIDs := customHashSetFrom([]record{
		{ID: 1, Name: "a"},
		{ID: 1, Name: "bb"},
	}, byNameLen)

	assert.True(t, byID.Equal(sameIDs))
	assert.True(t, byID.IsSubset(sameIDs))
	assert.False(t, byID.IsProperSubset(sameIDs))
	assert.True(t, byID.IsSuperset(sameIDs))
	assert.False(t, byID.IsProperSuperset(sameIDs))
	assert.False(t, byID.IsDisjoint(sameIDs))

	withExtra := customHashSetFrom([]record{
		{ID: 1, Name: "a"},
		{ID: 2, Name: "bb"},
	}, byNameLen)
	assert.False(t, byID.Equal(withExtra))
	assert.True(t, byID.IsProperSubset(withExtra))
	assert.False(t, byID.IsSuperset(withExtra))
	byIDWithExtra := customHashSetFrom([]record{{ID: 1}, {ID: 2}}, recordID)
	assert.True(t, byIDWithExtra.IsProperSuperset(sameIDs))
	assert.False(t, byIDWithExtra.IsSubset(customHashSetFrom(
		[]record{{ID: 1}, {ID: 3}},
		recordID,
	)))
	assert.False(t, byIDWithExtra.IsProperSuperset(customHashSetFrom(
		[]record{{ID: 1}, {ID: 3}},
		recordID,
	)))
	assert.True(t, byID.IsDisjoint(customHashSetFrom(
		[]record{{ID: 2, Name: "a"}},
		byNameLen,
	)))
}

func TestCustomHashSet_Equal(t *testing.T) {
	set := customHashSetFrom([]record{{ID: 1}, {ID: 2}}, recordID)

	assert.True(t, set.Equal(customHashSetFrom([]record{{ID: 1}, {ID: 2}, {ID: 2}}, recordID)))
	assert.True(t, set.Equal(set))
	assert.False(t, set.Equal(customHashSetFrom([]record{{ID: 1}}, recordID)))
	assert.False(t, set.Equal(customHashSetFrom([]record{{ID: 1}, {ID: 3}}, recordID)))
	duplicateID := customHashSetFrom([]record{
		{ID: 1, Name: "first"}, {ID: 1, Name: "second"},
	}, func(value record) string { return value.Name })
	assert.False(t, set.Equal(duplicateID))
	empty := NewCustomHashSet(testHasher(recordID), 0)
	assert.True(t, empty.Equal(empty.Clone()))
	assert.False(t, empty.Equal(set))
}

func TestMatchedPositions_LinearProbing(t *testing.T) {
	matches := newMatchedPositions(3)
	first := bucketPosition{sum: 2}
	second := bucketPosition{sum: 10}
	third := bucketPosition{sum: 2, idx: 1}

	matches.add(first)
	matches.add(second)
	matches.add(third)
	matches.add(second)

	assert.Equal(t, 3, matches.size)
	assert.True(t, matches.contains(first))
	assert.True(t, matches.contains(second))
	assert.True(t, matches.contains(third))
	assert.False(t, matches.contains(bucketPosition{sum: 18}))
}

func TestCustomHashSetContainsAll(t *testing.T) {
	set := customHashSetFrom([]record{{ID: 1}, {ID: 2}}, recordID)

	assert.True(t, CustomHashSetContainsAll(set, slices.Values([]record{{ID: 1}, {ID: 1}})))
	assert.False(t, CustomHashSetContainsAll(set, slices.Values([]record{{ID: 1}, {ID: 3}})))
}

func TestCustomHashSetDisjoint(t *testing.T) {
	set := customHashSetFrom([]record{{ID: 1}}, recordID)

	assert.True(t, CustomHashSetDisjoint(set, slices.Values([]record{{ID: 2}})))
	assert.False(t, CustomHashSetDisjoint(set, slices.Values([]record{{ID: 2}, {ID: 1}})))
}

func TestCustomHashSet_IsSubset(t *testing.T) {
	set := customHashSetFrom([]record{{ID: 1}, {ID: 2}}, recordID)

	assert.True(t, set.IsSubset(customHashSetFrom([]record{{ID: 1}, {ID: 2}, {ID: 2}, {ID: 3}}, recordID)))
	assert.True(t, set.IsSubset(set))
	assert.False(t, set.IsSubset(customHashSetFrom([]record{{ID: 1}}, recordID)))
	assert.False(t, set.IsSubset(customHashSetFrom([]record{{ID: 1}, {ID: 3}}, recordID)))
}

func TestCustomHashSet_IsProperSubset(t *testing.T) {
	set := customHashSetFrom([]record{{ID: 1}, {ID: 2}}, recordID)

	assert.False(t, set.IsProperSubset(customHashSetFrom([]record{{ID: 1}}, recordID)))
	assert.True(t, set.IsProperSubset(customHashSetFrom([]record{{ID: 1}, {ID: 2}, {ID: 3}}, recordID)))
	assert.False(t, set.IsProperSubset(customHashSetFrom([]record{{ID: 1}, {ID: 2}, {ID: 2}}, recordID)))
	assert.False(t, set.IsProperSubset(customHashSetFrom([]record{{ID: 1}, {ID: 3}, {ID: 4}}, recordID)))
	assert.True(t, NewCustomHashSet(testHasher(recordID), 0).IsProperSubset(set))
}

func TestCustomHashSet_IsSuperset(t *testing.T) {
	set := customHashSetFrom([]record{{ID: 1}, {ID: 2}, {ID: 3}}, recordID)

	assert.True(t, set.IsSuperset(customHashSetFrom([]record{{ID: 1}, {ID: 2}, {ID: 2}}, recordID)))
	assert.True(t, set.IsSuperset(set))
	assert.False(t, set.IsSuperset(customHashSetFrom([]record{{ID: 1}, {ID: 4}}, recordID)))
}

func TestCustomHashSet_IsProperSuperset(t *testing.T) {
	set := customHashSetFrom([]record{{ID: 1}, {ID: 2}, {ID: 3}}, recordID)

	assert.True(t, set.IsProperSuperset(customHashSetFrom([]record{{ID: 1}, {ID: 2}, {ID: 2}}, recordID)))
	assert.False(t, set.IsProperSuperset(customHashSetFrom([]record{{ID: 1}, {ID: 2}, {ID: 3}}, recordID)))
	assert.False(t, set.IsProperSuperset(set))
	assert.False(t, set.IsProperSuperset(customHashSetFrom([]record{{ID: 1}, {ID: 4}}, recordID)))
}

func TestCustomHashSet_IsDisjoint(t *testing.T) {
	set := customHashSetFrom([]record{{ID: 1}, {ID: 2}}, recordID)

	assert.True(t, set.IsDisjoint(customHashSetFrom([]record{{ID: 3}, {ID: 4}, {ID: 4}}, recordID)))
	assert.False(t, set.IsDisjoint(customHashSetFrom([]record{{ID: 2}, {ID: 3}}, recordID)))
	assert.False(t, set.IsDisjoint(set))
	empty := NewCustomHashSet(testHasher(recordID), 0)
	assert.True(t, empty.IsDisjoint(empty))
}

func TestCustomHashSet_UnionWith(t *testing.T) {
	set := customHashSetFrom([]record{{ID: 1}, {ID: 2, Name: "left"}}, recordID)

	assert.Equal(t, 2, set.UnionWith(
		customHashSetFrom([]record{{ID: 2, Name: "right"}, {ID: 3, Name: "three"}}, recordID),
		customHashSetFrom([]record{{ID: 4, Name: "four"}}, recordID),
	))
	assert.Zero(t, set.UnionWith())
	assert.Zero(t, set.UnionWith(set))
	assert.Zero(t, set.UnionWith(set, set))
	assert.Equal(t, 1, set.UnionWith(customHashSetFrom(
		[]record{{ID: 5, Name: "five"}},
		recordID,
	)))
	assert.ElementsMatch(t, []record{
		{ID: 1},
		{ID: 2, Name: "left"},
		{ID: 3, Name: "three"},
		{ID: 4, Name: "four"},
		{ID: 5, Name: "five"},
	}, slices.Collect(set.All()))
}

func TestCustomHashSet_IntersectWith(t *testing.T) {
	set := customHashSetFrom([]record{
		{ID: 1},
		{ID: 2},
		{ID: 3, Name: "stored"},
		{ID: 4},
	}, recordID)

	assert.Equal(t, 3, set.IntersectWith(
		customHashSetFrom([]record{{ID: 2}, {ID: 3}, {ID: 4}, {ID: 4}}, recordID),
		customHashSetFrom([]record{{ID: 3, Name: "query"}}, recordID),
	))
	assert.Zero(t, set.IntersectWith())
	assert.Zero(t, set.IntersectWith(set))
	assert.Zero(t, set.IntersectWith(set.Clone()))
	assert.Equal(t, []record{{ID: 3, Name: "stored"}}, slices.Collect(set.All()))

	assert.Equal(t, 1, set.IntersectWith(customHashSetFrom([]record{}, recordID)))
	assert.True(t, set.IsEmpty())

	set.Add(record{ID: 1}, record{ID: 2})
	assert.Equal(t, 2, set.IntersectWith(
		customHashSetFrom([]record{{ID: 1}}, recordID),
		customHashSetFrom([]record{{ID: 2}}, recordID),
		customHashSetFrom([]record{{ID: 3}}, recordID),
	))
	assert.True(t, set.IsEmpty())
}

func TestCustomHashSet_DifferenceWith(t *testing.T) {
	set := customHashSetFrom([]record{{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}}, recordID)

	assert.Equal(t, 2, set.DifferenceWith(
		customHashSetFrom([]record{{ID: 2}, {ID: 2}}, recordID),
		customHashSetFrom([]record{{ID: 4}, {ID: 5}}, recordID),
	))
	assert.Zero(t, set.DifferenceWith())
	assert.ElementsMatch(t, []record{{ID: 1}, {ID: 3}}, slices.Collect(set.All()))

	assert.Equal(t, 2, set.DifferenceWith(set))
	assert.True(t, set.IsEmpty())
	assert.Zero(t, set.DifferenceWith(customHashSetFrom([]record{{ID: 1}}, recordID)))

	set.Add(record{ID: 1}, record{ID: 2})
	assert.Equal(t, 2, set.DifferenceWith(customHashSetFrom([]record{{ID: 1}, {ID: 2}}, recordID)))
	assert.True(t, set.IsEmpty())

	set.Add(record{ID: 1}, record{ID: 2})
	assert.Equal(t, 1, set.DifferenceWith(customHashSetFrom(
		[]record{{ID: 2}},
		recordID,
	)))
	assert.Equal(t, []record{{ID: 1}}, slices.Collect(set.All()))
	assert.Equal(t, 1, set.DifferenceWith(customHashSetFrom(
		[]record{{ID: 1}},
		recordID,
	)))
	assert.True(t, set.IsEmpty())
}

func TestCustomHashSet_SymmetricDifferenceWith(t *testing.T) {
	set := NewCustomHashSet(testHasher(recordID), 0)

	assert.Equal(t, 1, set.SymmetricDifferenceWith(
		customHashSetFrom([]record{{ID: 4}}, recordID),
	))
	assert.Equal(t, []record{{ID: 4}}, slices.Collect(set.All()))
	set.Clear()

	assert.Equal(t, 2, set.SymmetricDifferenceWith(
		customHashSetFrom([]record{{ID: 1, Name: "one"}, {ID: 2}, {ID: 2}}, recordID),
		customHashSetFrom([]record{{ID: 2}, {ID: 3, Name: "three"}, {ID: 3}}, recordID),
	))
	assert.ElementsMatch(t, []record{
		{ID: 1, Name: "one"},
		{ID: 3, Name: "three"},
	}, slices.Collect(set.All()))
	assert.Zero(t, set.SymmetricDifferenceWith())

	assert.Equal(t, 2, set.SymmetricDifferenceWith(set))
	assert.True(t, set.IsEmpty())

	otherKey := func(value record) int {
		return len(value.Name)
	}
	other := customHashSetFrom([]record{
		{ID: 1, Name: "a"},
		{ID: 1, Name: "bb"},
		{ID: 2, Name: "ccc"},
	}, otherKey)

	single := customHashSetFrom([]record{{ID: 1}}, recordID)
	assert.Equal(t, 2, single.SymmetricDifferenceWith(other))
	assert.Equal(t, []record{{ID: 2, Name: "ccc"}}, slices.Collect(single.All()))

	assert.Equal(t, 2, set.SymmetricDifferenceWith(
		other,
		customHashSetFrom([]record{{ID: 2}}, recordID),
		customHashSetFrom([]record{{ID: 3}}, recordID),
	))
	assert.Equal(t, 2, set.Len())
	assert.True(t, set.Contains(record{ID: 1}))
	assert.True(t, set.Contains(record{ID: 3}))

	set.Clear()
	assert.Equal(t, 1, set.SymmetricDifferenceWith(
		customHashSetFrom([]record{{ID: 1}}, recordID),
		customHashSetFrom([]record{{ID: 1}, {ID: 2}}, recordID),
	))
	assert.Equal(t, []record{{ID: 2}}, slices.Collect(set.All()))

	set.Clear()
	assert.Equal(t, 1, set.SymmetricDifferenceWith(
		customHashSetFrom([]record{{ID: 2}}, recordID),
		other,
	))
	assert.Equal(t, 1, set.Len())
	assert.True(t, set.Contains(record{ID: 1}))

	set.Clear()
	set.Add(record{ID: 1})
	assert.Equal(t, 2, set.SymmetricDifferenceWith(
		customHashSetFrom([]record{{ID: 1}}, recordID),
		customHashSetFrom([]record{{ID: 2}}, recordID),
	))
	assert.Equal(t, []record{{ID: 2}}, slices.Collect(set.All()))
}

func TestCustomHashSet_SymmetricDifferenceWithRepresentativeMatchesPure(t *testing.T) {
	initial := customHashSetFrom([]record{{ID: 1, Name: "original"}}, recordID)
	remove := customHashSetFrom([]record{{ID: 1, Name: "remove"}}, recordID)
	reinsert := customHashSetFrom([]record{{ID: 1, Name: "last representative"}}, recordID)

	pure := initial.SymmetricDifference(remove, reinsert)
	inPlace := initial.Clone()

	assert.Zero(t, inPlace.SymmetricDifferenceWith(remove, reinsert))
	assert.Equal(t, slices.Collect(pure.All()), slices.Collect(inPlace.All()))
	assert.Equal(t, []record{{ID: 1, Name: "last representative"}}, slices.Collect(inPlace.All()))
}

func TestCustomHashSet_SymmetricDifferenceWithAliasedLaterOperand(t *testing.T) {
	first := record{ID: 1, Name: "original"}
	values := customHashSetFrom([]record{first, {ID: 2}}, recordID)
	other := customHashSetFrom([]record{{ID: 1, Name: "other"}, {ID: 3}}, recordID)

	assert.Equal(t, 2, values.SymmetricDifferenceWith(other, values))
	assert.ElementsMatch(t, []record{first, {ID: 3}}, slices.Collect(values.All()))
}

func TestCustomHashSet_SymmetricDifferenceWithSingleOperand(t *testing.T) {
	set := NewCustomHashSet(testHasher(recordID), 0)
	source := customHashSetFrom([]record{{ID: 1, Name: "first"}, {ID: 1, Name: "duplicate"}, {ID: 2}}, recordID)

	assert.Equal(t, 2, set.SymmetricDifferenceWith(source))
	assert.ElementsMatch(t, []record{{ID: 1, Name: "first"}, {ID: 2}}, slices.Collect(set.All()))

	assert.Equal(t, 1, set.SymmetricDifferenceWith(customHashSetFrom([]record{{ID: 1, Name: "remove"}}, recordID)))
	assert.ElementsMatch(t, []record{{ID: 2}}, slices.Collect(set.All()))
}

func TestCustomHashSet_RelationsConcurrentReads(t *testing.T) {
	left := customHashSetFrom([]record{{ID: 1}, {ID: 2}, {ID: 3}}, recordID)
	equal := customHashSetFrom([]record{{ID: 1}, {ID: 2}, {ID: 3}}, recordID)
	larger := customHashSetFrom([]record{{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}}, recordID)
	for _, name := range []string{"FirstReader", "SecondReader", "ThirdReader", "FourthReader"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for range 1000 {
				assert.True(t, left.Equal(equal))
				assert.True(t, left.IsSubset(larger))
				assert.True(t, left.IsProperSubset(larger))
				assert.Equal(t, 3, left.Intersection(larger).Len())
			}
		})
	}
}

func TestMatchedPositions_Release(t *testing.T) {
	t.Run("ClearsReleasedSlots", func(t *testing.T) {
		matches := newMatchedPositions(10)
		position := bucketPosition{sum: 42, idx: 0}
		matches.add(position)
		require.True(t, matches.contains(position))

		// Keep this test serial while inspecting slots returned to the pool.
		slots := matches.slots
		matches.release()
		assert.Equal(t, make([]bucketPosition, len(slots)), slots)
	})

	t.Run("OverLimit", func(t *testing.T) {
		matches := newMatchedPositions(1 << maxPooledPositionBits)
		assert.Nil(t, matches.owner)
		matches.release()
	})

	t.Run("Empty", func(t *testing.T) {
		(matchedPositions{}).release()
	})
}
