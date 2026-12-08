package set_test

import (
	"hash/maphash"
	"math"
	"slices"
	"testing"

	"github.com/stochastic-parrots/gollections/set"
	"github.com/stretchr/testify/assert"
)

func mixedAlgebraOperands() (maphash.Hasher[string], *set.HashSet[string], *set.CustomHashSet[string]) {
	hasher := lowercaseHasher{}
	left := set.HashSetFrom([]string{"Alpha", "beta"})
	right := set.HashSetFromWithHasher(maphash.ComparableHasher[string]{}, []string{"ALPHA", "alpha", "Gamma"})
	return hasher, left, right
}

func TestUnion(t *testing.T) {
	hasher, left, right := mixedAlgebraOperands()
	result := set.Union(hasher, left, set.AsReadonly(right), set.HashSetFrom([]string{"delta"}))

	assert.ElementsMatch(t, []string{"Alpha", "beta", "Gamma", "delta"}, slices.Collect(result.All()))
	assert.True(t, result.Contains("ALPHA"))
	result.Clear()
	assert.Equal(t, 2, left.Len())
	assert.Equal(t, 3, right.Len())

	copy := set.Union(hasher, right)
	assert.Equal(t, 2, copy.Len())
	assert.True(t, copy.Contains("ALPHA"))
}

func TestIntersection(t *testing.T) {
	hasher, left, right := mixedAlgebraOperands()
	result := set.Intersection(hasher, set.AsReadonly(left), right, set.HashSetFrom([]string{"ALPHA"}))

	assert.Equal(t, []string{"Alpha"}, slices.Collect(result.All()))
	assert.Equal(t, 2, left.Len())
	assert.True(t, set.Intersection(hasher, left, set.NewHashSet[string](0), right).IsEmpty())
}

func TestDifference(t *testing.T) {
	hasher, left, right := mixedAlgebraOperands()
	result := set.Difference(hasher, left, set.AsReadonly(right), set.HashSetFrom([]string{"GAMMA"}))

	assert.Equal(t, []string{"beta"}, slices.Collect(result.All()))
	assert.Equal(t, 2, left.Len())
	assert.True(t, set.Difference(hasher, left, left, right).IsEmpty())
}

func TestSymmetricDifference(t *testing.T) {
	hasher, left, right := mixedAlgebraOperands()
	result := set.SymmetricDifference(hasher, left, set.AsReadonly(right), set.HashSetFrom([]string{"aLpHa", "BETA"}))

	assert.ElementsMatch(t, []string{"aLpHa", "Gamma"}, slices.Collect(result.All()))
	assert.Equal(t, 3, right.Len())
}

func readonlyHashSet(values ...int) set.Readonly[int] {
	return set.AsReadonly(set.HashSetFrom(values))
}

func TestRelations_Equal(t *testing.T) {
	left := set.HashSetFrom([]int{1, 2})
	right := readonlyHashSet(2, 1)

	assert.True(t, set.Equal(maphash.ComparableHasher[int]{}, left, right))
	assert.False(t, set.Equal(maphash.ComparableHasher[int]{}, left, readonlyHashSet(1, 3)))
}

func TestRelations_IsSubset(t *testing.T) {
	assert.True(t, set.IsSubset(maphash.ComparableHasher[int]{}, readonlyHashSet(1), readonlyHashSet(1, 2)))
	assert.False(t, set.IsSubset(maphash.ComparableHasher[int]{}, readonlyHashSet(3), readonlyHashSet(1, 2)))
	assert.True(t, set.IsSubset(maphash.ComparableHasher[int]{}, readonlyHashSet(), readonlyHashSet(1)))
}

func TestRelations_IsProperSubset(t *testing.T) {
	assert.True(t, set.IsProperSubset(maphash.ComparableHasher[int]{}, readonlyHashSet(1), readonlyHashSet(1, 2)))
	assert.False(t, set.IsProperSubset(maphash.ComparableHasher[int]{}, readonlyHashSet(1), readonlyHashSet(1)))
	assert.False(t, set.IsProperSubset(maphash.ComparableHasher[int]{}, readonlyHashSet(), readonlyHashSet()))
}

func TestRelations_IsSuperset(t *testing.T) {
	assert.True(t, set.IsSuperset(maphash.ComparableHasher[int]{}, readonlyHashSet(1, 2), readonlyHashSet(1)))
	assert.False(t, set.IsSuperset(maphash.ComparableHasher[int]{}, readonlyHashSet(1, 2), readonlyHashSet(3)))
}

func TestRelations_IsProperSuperset(t *testing.T) {
	assert.True(t, set.IsProperSuperset(maphash.ComparableHasher[int]{}, readonlyHashSet(1, 2), readonlyHashSet(1)))
	assert.False(t, set.IsProperSuperset(maphash.ComparableHasher[int]{}, readonlyHashSet(1), readonlyHashSet(1)))
}

func TestRelations_IsDisjoint(t *testing.T) {
	assert.True(t, set.IsDisjoint(maphash.ComparableHasher[int]{}, readonlyHashSet(1), readonlyHashSet(2, 3)))
	assert.False(t, set.IsDisjoint(maphash.ComparableHasher[int]{}, readonlyHashSet(1, 2), readonlyHashSet(2)))
}

type memberNameHasher struct{}

func (memberNameHasher) Hash(hash *maphash.Hash, value member) {
	_, _ = hash.WriteString(value.Name)
}

func (memberNameHasher) Equal(left, right member) bool { return left.Name == right.Name }

func TestRelations_ProjectIdentity(t *testing.T) {
	byName := memberNameHasher{}
	hasher := memberIDHasher{}

	left := set.HashSetFromWithHasher(byName, []member{
		{ID: 1, Name: "left one"},
		{ID: 1, Name: "left duplicate by ID"},
	})
	right := set.HashSetFromWithHasher(byName, []member{
		{ID: 1, Name: "right one"},
		{ID: 2, Name: "right two"},
	})
	equal := set.HashSetFromWithHasher(byName, []member{
		{ID: 1, Name: "other one"},
		{ID: 1, Name: "other duplicate by ID"},
	})

	assert.True(t, set.Equal(hasher, left, equal))
	assert.True(t, set.Equal(hasher, left, equal, set.HashSetFromWithHasher(byName, []member{
		{ID: 1, Name: "third one"},
		{ID: 1, Name: "third duplicate"},
	})))
	assert.False(t, set.Equal(hasher, left, equal, right))
	assert.True(t, set.IsSubset(hasher, left, right))
	assert.True(t, set.IsProperSubset(hasher, left, right))
	assert.True(t, set.IsSuperset(hasher, right, left))
	assert.True(t, set.IsProperSuperset(hasher, right, left))
	assert.False(t, set.IsDisjoint(hasher, left, right))
	assert.True(t, set.IsDisjoint(hasher, left, set.HashSetFromWithHasher(byName, []member{
		{ID: 3, Name: "unrelated"},
	})))
	assert.False(t, set.IsDisjoint(
		hasher,
		set.HashSetFromWithHasher(byName, []member{{ID: 1, Name: "first"}}),
		set.HashSetFromWithHasher(byName, []member{{ID: 2, Name: "second"}}),
		set.HashSetFromWithHasher(byName, []member{{ID: 2, Name: "overlap with second"}}),
	))
	assert.False(t, set.IsSubset(hasher, set.HashSetFromWithHasher(byName, []member{
		{ID: 3, Name: "missing"},
	}), right))
}

func TestRelations_ProjectReadonlyOperands(t *testing.T) {
	byName := memberNameHasher{}
	hasher := memberIDHasher{}
	asReadonly := func(values set.Set[member]) set.Readonly[member] {
		return set.AsReadonly(values)
	}

	subset := set.HashSetFromWithHasher(byName, []member{{ID: 1, Name: "a"}})
	superset := set.HashSetFromWithHasher(byName, []member{
		{ID: 1, Name: "b"},
		{ID: 2, Name: "c"},
	})
	assert.True(t, set.Equal(hasher, asReadonly(subset), asReadonly(set.HashSetFromWithHasher(byName, []member{{ID: 1, Name: "different"}}))))
	assert.True(t, set.IsSubset(hasher, asReadonly(subset), asReadonly(superset)))
	assert.True(t, set.IsProperSubset(hasher, asReadonly(subset), asReadonly(superset)))
	assert.True(t, set.IsSuperset(hasher, asReadonly(superset), asReadonly(subset)))
	assert.True(t, set.IsProperSuperset(hasher, asReadonly(superset), asReadonly(subset)))
	assert.True(t, set.IsDisjoint(
		hasher,
		asReadonly(subset),
		asReadonly(set.HashSetFromWithHasher(byName, []member{{ID: 3, Name: "unrelated"}})),
	))

	longSubset := set.HashSetFromWithHasher(byName, []member{
		{ID: 1, Name: "one"},
		{ID: 1, Name: "one duplicate identity"},
		{ID: 2, Name: "two"},
		{ID: 2, Name: "two duplicate identity"},
	})
	shortSuperset := set.HashSetFromWithHasher(byName, []member{
		{ID: 1, Name: "other one"},
		{ID: 2, Name: "other two"},
		{ID: 3, Name: "three"},
	})
	assert.True(t, set.IsSubset(hasher, asReadonly(longSubset), asReadonly(shortSuperset)))
	assert.True(t, set.IsProperSubset(hasher, asReadonly(longSubset), asReadonly(shortSuperset)))
	assert.True(t, set.Equal(
		hasher,
		asReadonly(longSubset),
		asReadonly(set.HashSetFromWithHasher(byName, []member{
			{ID: 1, Name: "same first ID"},
			{ID: 2, Name: "same second ID"},
		})),
	))
	assert.False(t, set.IsProperSubset(hasher, asReadonly(longSubset), asReadonly(superset)))
	assert.False(t, set.IsSubset(hasher, asReadonly(shortSuperset), asReadonly(longSubset)))
	assert.False(t, set.IsSubset(hasher, asReadonly(longSubset), asReadonly(set.HashSetFromWithHasher(byName, []member{
		{ID: 1, Name: "one"},
	}))))
}

func TestRelations_HashSetOperands(t *testing.T) {
	hasher := maphash.ComparableHasher[int]{}
	left := set.HashSetFrom([]int{1, 2})
	same := set.HashSetFrom([]int{2, 1})
	superset := set.HashSetFrom([]int{1, 2, 3})
	disjoint := set.HashSetFrom([]int{4})

	assert.True(t, set.Equal(hasher, left, same))
	assert.True(t, set.Equal(hasher, left))
	assert.False(t, set.Equal(hasher, left, set.HashSetFrom([]int{1, 3})))
	assert.True(t, set.IsSubset(hasher, left, superset))
	assert.True(t, set.IsProperSubset(hasher, left, superset))
	assert.False(t, set.IsProperSubset(hasher, left, set.HashSetFrom([]int{1, 3, 4})))
	assert.True(t, set.IsDisjoint(hasher, left))
	assert.True(t, set.IsDisjoint(hasher, left, disjoint))
	assert.False(t, set.IsDisjoint(hasher, left, superset))
}

func TestRelations_ReadonlyOperands(t *testing.T) {
	hasher := maphash.ComparableHasher[int]{}
	left := set.HashSetFrom([]int{1, 2})
	right := set.HashSetFrom([]int{2, 1})
	leftView := readonlyHashSet(1, 2)
	rightView := readonlyHashSet(2, 1)

	assert.True(t, set.Equal(hasher, left, rightView))
	assert.True(t, set.Equal(hasher, leftView, right))
	assert.True(t, set.Equal(hasher, leftView, rightView))
	assert.True(t, set.Equal(hasher, left, rightView, readonlyHashSet(1, 2)))
	assert.False(t, set.Equal(hasher, left, rightView, readonlyHashSet(1, 3)))
	assert.False(t, set.Equal(hasher, readonlyHashSet(1), rightView))

	assert.True(t, set.IsSubset(hasher, left, rightView))
	assert.True(t, set.IsSubset(hasher, readonlyHashSet(1), right))
	assert.False(t, set.IsSubset(hasher, readonlyHashSet(3), right))
	assert.True(t, set.IsSubset(hasher, readonlyHashSet(1), rightView))
	assert.False(t, set.IsSubset(hasher, readonlyHashSet(1, 3, 4), rightView))

	assert.True(t, set.IsProperSubset(hasher, left, readonlyHashSet(1, 2, 3)))
	assert.True(t, set.IsProperSubset(hasher, readonlyHashSet(1), rightView))
	assert.False(t, set.IsProperSubset(hasher, readonlyHashSet(1, 2), rightView))
	assert.False(t, set.IsProperSubset(hasher, readonlyHashSet(1, 2, 3), rightView))

	assert.True(t, set.IsSuperset(hasher, right, leftView))
	assert.True(t, set.IsSuperset(hasher, rightView, readonlyHashSet(1)))
	assert.False(t, set.IsSuperset(hasher, readonlyHashSet(1), rightView))

	assert.True(t, set.IsProperSuperset(hasher, right, readonlyHashSet(1)))
	assert.True(t, set.IsProperSuperset(hasher, rightView, readonlyHashSet(1)))
	assert.False(t, set.IsProperSuperset(hasher, readonlyHashSet(1), rightView))

	assert.False(t, set.IsDisjoint(hasher, left, rightView))
	assert.False(t, set.IsDisjoint(hasher, leftView, right))
	assert.True(t, set.IsDisjoint(hasher, readonlyHashSet(1), readonlyHashSet(2, 3)))
	assert.True(t, set.IsDisjoint(hasher, readonlyHashSet(1), readonlyHashSet(2), readonlyHashSet(3)))
	assert.False(t, set.IsDisjoint(hasher, readonlyHashSet(1), readonlyHashSet(2), readonlyHashSet(2, 3)))
}

type floatBitsHasher struct{}

func (floatBitsHasher) Hash(hash *maphash.Hash, value float64) {
	maphash.WriteComparable(hash, math.Float64bits(value))
}

func (floatBitsHasher) Equal(left, right float64) bool {
	return math.Float64bits(left) == math.Float64bits(right)
}

func TestRelations_SignedZero(t *testing.T) {
	hasher := maphash.ComparableHasher[float64]{}
	zeros := set.HashSetFromWithHasher(floatBitsHasher{}, []float64{0, math.Copysign(0, -1)})
	zero := set.HashSetFrom([]float64{0})
	withOne := set.HashSetFrom([]float64{0, 1})

	assert.Equal(t, 2, zeros.Len())
	assert.True(t, set.Equal(hasher, zeros, zero))
	assert.True(t, set.Equal(hasher, zero, zeros))
	assert.True(t, set.IsSubset(hasher, zeros, zero))
	assert.True(t, set.IsSuperset(hasher, zero, zeros))
	assert.False(t, set.IsProperSubset(hasher, zero, zeros))
	assert.False(t, set.IsProperSuperset(hasher, zeros, zero))
	assert.True(t, set.IsProperSubset(hasher, zeros, withOne))
	assert.True(t, set.IsProperSuperset(hasher, withOne, zeros))

	duplicateZeros := set.AsReadonly(zeros)
	assert.True(t, set.IsSubset(hasher, duplicateZeros, set.AsReadonly(zero)))
	assert.True(t, set.IsProperSubset(hasher, duplicateZeros, set.AsReadonly(withOne)))
	assert.False(t, set.IsSubset(hasher, withOne, duplicateZeros))
}

func TestIsDisjoint_DuplicateIdentitiesInLaterOperand(t *testing.T) {
	byName := memberNameHasher{}
	left := set.HashSetFromWithHasher(byName, []member{{ID: 1, Name: "one"}})
	right := set.HashSetFromWithHasher(byName, []member{
		{ID: 2, Name: "two"},
		{ID: 2, Name: "two again"},
	})
	other := set.HashSetFromWithHasher(byName, []member{{ID: 2, Name: "another two"}})

	assert.True(t, set.IsDisjoint(memberIDHasher{}, left, right))
	assert.False(t, set.IsDisjoint(memberIDHasher{}, left, right, other))
}

func TestEqual_NilHasher(t *testing.T) {
	assert.PanicsWithValue(t, "set: nil hasher", func() {
		set.Equal[member](nil, nil)
	})
}

type byteLengthHasher struct{}

func (byteLengthHasher) Hash(*maphash.Hash, []byte) {}

func (byteLengthHasher) Equal(left, right []byte) bool { return len(left) == len(right) }

func TestRelations_NonComparableValues(t *testing.T) {
	hasher := byteLengthHasher{}
	left := set.HashSetFromWithHasher(bytesHasher{}, [][]byte{[]byte("a"), []byte("b")})
	right := set.AsReadonly(set.HashSetFromWithHasher(bytesHasher{}, [][]byte{[]byte("c")}))
	longer := set.HashSetFromWithHasher(bytesHasher{}, [][]byte{[]byte("dd")})

	assert.True(t, set.Equal(hasher, left, right))
	assert.False(t, set.IsProperSubset(hasher, right, left))
	assert.False(t, set.IsSubset(hasher, left, longer))
	assert.True(t, set.IsDisjoint(hasher, left, longer))
}
