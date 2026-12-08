package set_test

import (
	"bytes"
	"fmt"
	"hash/maphash"
	"slices"
	"strings"

	"github.com/stochastic-parrots/gollections/list"
	"github.com/stochastic-parrots/gollections/set"
)

func ExampleNewHashSet() {
	values := set.HashSetFrom([]string{"go", "collections", "go"})
	fmt.Println("added:", values.Add("iterators"))
	fmt.Println("added:", values.Add("go"))
	fmt.Println("removed:", values.Remove("collections", "missing", "collections"))

	fmt.Println(slices.Sorted(values.All()))
	fmt.Println(values.Contains("go"))
	fmt.Println(values.Contains("maps"))

	// Output:
	// added: 1
	// added: 0
	// removed: 1
	// [go iterators]
	// true
	// false
}

type bytesHasher struct{}

func (bytesHasher) Hash(hash *maphash.Hash, value []byte) { _, _ = hash.Write(value) }

func (bytesHasher) Equal(left, right []byte) bool { return bytes.Equal(left, right) }

func ExampleNewHashSetWithHasher() {
	values := set.NewHashSetWithHasher(bytesHasher{}, 2)
	fmt.Println(values.Add([]byte("go"), []byte("collections"), []byte("go")))
	fmt.Println(values.Contains([]byte("go")))
	fmt.Println(values.Remove([]byte("go")))

	// Output:
	// 2
	// true
	// 1
}

type lowercaseHasher struct{}

func (lowercaseHasher) Hash(hash *maphash.Hash, value string) {
	_, _ = hash.WriteString(strings.ToLower(value))
}

func (lowercaseHasher) Equal(left, right string) bool {
	// Compare the same lowercase representation used by Hash.
	left, right = strings.ToLower(left), strings.ToLower(right)
	return left == right
}

func ExampleEqual() {
	hasher := lowercaseHasher{}
	left := set.HashSetFrom([]string{"Go"})
	right := set.HashSetFromWithHasher(hasher, []string{"go"})
	fmt.Println(set.Equal(hasher, left, right))

	// Output:
	// true
}

func ExampleHashSet_Union() {
	left := set.HashSetFrom([]int{1, 2, 3})
	right := set.HashSetFrom([]int{3, 4})

	union := left.Union(right)

	fmt.Println(slices.Sorted(union.All()))
	fmt.Println(slices.Sorted(left.All()))

	// Output:
	// [1 2 3 4]
	// [1 2 3]
}

func ExampleUnion() {
	byLowercase := lowercaseHasher{}
	left := set.HashSetFrom([]string{"Go"})
	right := set.HashSetFromWithHasher(byLowercase, []string{"go", "maps"})

	result := set.Union(byLowercase, left, set.AsReadonly(right))
	fmt.Println(slices.Sorted(result.All()))

	// Output:
	// [Go maps]
}

func ExampleHashSetFromSeq() {
	values := list.ArrayFrom([]int{1, 2, 2})
	result := set.HashSetFromSeq(values.All())

	fmt.Println(slices.Sorted(result.All()))

	// Output:
	// [1 2]
}

func ExampleHashSet_IntersectWith() {
	values := set.HashSetFrom([]int{1, 2, 3, 4})
	allowed := set.HashSetFrom([]int{2, 4, 6})

	removed := values.IntersectWith(allowed)

	fmt.Println("removed:", removed)
	fmt.Println(slices.Sorted(values.All()))

	// Output:
	// removed: 2
	// [2 4]
}

func ExampleAsReadonly() {
	mutable := set.HashSetFrom([]int{1, 2})
	view := set.AsReadonly(mutable)

	fmt.Println(slices.Sorted(view.All()))
	mutable.Add(3)
	fmt.Println(slices.Sorted(view.All()))

	// Output:
	// [1 2]
	// [1 2 3]
}
