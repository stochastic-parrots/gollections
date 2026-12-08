package set_test

import (
	"slices"
	"testing"

	"github.com/stochastic-parrots/gollections/set"
	"github.com/stretchr/testify/assert"
)

func TestNewHashSetWithHasher(t *testing.T) {
	values := set.NewHashSetWithHasher(memberIDHasher{}, 2)
	first := member{ID: 1, Name: "first", Labels: []string{"a"}}

	assert.Equal(t, 1, values.Add(first))
	assert.Zero(t, values.Add(member{ID: 1, Name: "duplicate"}))

	assert.Equal(t, 1, values.Len())
	assert.Equal(t, []member{first}, slices.Collect(values.All()))
}

func TestHashSetFromWithHasher(t *testing.T) {
	first := member{ID: 1, Name: "first"}
	data := []member{first, {ID: 1, Name: "duplicate"}, {ID: 2, Name: "second"}}
	values := set.HashSetFromWithHasher(memberIDHasher{}, data)
	data[0] = member{ID: 3, Name: "changed"}

	assert.ElementsMatch(t, []member{first, {ID: 2, Name: "second"}}, slices.Collect(values.All()))
}

func TestHashSetFromSeqWithHasher(t *testing.T) {
	first := member{ID: 1, Name: "first"}
	values := set.HashSetFromSeqWithHasher(memberIDHasher{}, slices.Values([]member{
		first,
		{ID: 1, Name: "duplicate"},
		{ID: 2, Name: "second"},
	}))

	assert.ElementsMatch(t, []member{first, {ID: 2, Name: "second"}}, slices.Collect(values.All()))
}

func TestCustomHashSetConstructors_NilHasher(t *testing.T) {
	constructors := map[string]func(){
		"New":     func() { set.NewHashSetWithHasher[int](nil, 0) },
		"From":    func() { set.HashSetFromWithHasher[int](nil, nil) },
		"FromSeq": func() { set.HashSetFromSeqWithHasher(nil, slices.Values([]int(nil))) },
	}
	for name, construct := range constructors {
		t.Run(name, func(t *testing.T) {
			assert.PanicsWithValue(t, "set: nil hasher", construct)
		})
	}
}
