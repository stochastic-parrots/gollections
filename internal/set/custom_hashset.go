package set

import (
	"hash/maphash"
	"iter"
	"math/bits"
	"slices"
	"sync"

	"github.com/stochastic-parrots/gollections/internal/shared/collection"
)

// Passing a Hash to a caller-provided hasher can make it escape. Reuse this
// scratch space across lookups and mutations while keeping each call isolated.
var hashScratch = sync.Pool{New: func() any { return new(maphash.Hash) }}

// CustomHashSet stores the first representative for each seeded hash in the
// main map. Only additional values with the same hash need a collision slice.
//
// Complexity bounds assume constant-time hashing and equality and bounded
// average collision buckets and index probes. N is the receiver's initial
// size, S is the sum of operand lengths, and C is the allocated map capacity
// traversed or cleared, counting repeated traversals.
type CustomHashSet[T any] struct {
	seed       maphash.Seed
	hasher     maphash.Hasher[T]
	values     map[uint64]T
	collisions map[uint64][]T
	size       int
}

// NewCustomHashSet creates an empty set using hasher to determine membership.
//
// Complexity: O(capacity).
func NewCustomHashSet[T any](hasher maphash.Hasher[T], capacity int) *CustomHashSet[T] {
	return &CustomHashSet[T]{
		seed:   maphash.MakeSeed(),
		hasher: hasher,
		values: make(map[uint64]T, capacity),
	}
}

// NewCustomHashSetFromSeq collects values from sequences in order with the given initial capacity.
//
// Complexity: O(capacity + len(sequences) + S) Amortized, where S
// is the total number of values yielded, plus sequence traversal costs.
func NewCustomHashSetFromSeq[T any](hasher maphash.Hasher[T], capacity int, sequences ...iter.Seq[T]) *CustomHashSet[T] {
	set := NewCustomHashSet(hasher, capacity)
	var hash maphash.Hash
	for _, seq := range sequences {
		set.addSeq(&hash, seq)
	}
	return set
}

// Len returns the number of distinct values.
func (set *CustomHashSet[T]) Len() int { return set.size }

// IsEmpty reports whether the set contains any values.
func (set *CustomHashSet[T]) IsEmpty() bool { return set.size == 0 }

// Contains reports whether x has a representative in the set.
//
// Complexity: O(1).
func (set *CustomHashSet[T]) Contains(x T) bool {
	if set.IsEmpty() {
		return false
	}
	hash := hashScratch.Get().(*maphash.Hash)
	sum := set.sum(hash, x)
	hashScratch.Put(hash)
	return set.contains(sum, x)
}

// Add inserts new identities, preserving the first representative for each.
//
// Complexity: O(len(xs)) Amortized.
func (set *CustomHashSet[T]) Add(xs ...T) (added int) {
	if len(xs) == 0 {
		return 0
	}
	hash := hashScratch.Get().(*maphash.Hash)
	for _, value := range xs {
		if set.insert(set.sum(hash, value), value) {
			added++
		}
	}
	hashScratch.Put(hash)
	return added
}

// Remove deletes the identities found in xs and returns how many were removed.
//
// Complexity: O(len(xs)).
func (set *CustomHashSet[T]) Remove(xs ...T) (removed int) {
	if len(xs) == 0 || set.IsEmpty() {
		return 0
	}
	hash := hashScratch.Get().(*maphash.Hash)
	for _, value := range xs {
		if set.remove(set.sum(hash, value), value) {
			removed++
		}
	}
	hashScratch.Put(hash)
	return removed
}

// All returns a lazy iterator over the stored representatives in unspecified order.
//
// Complexity: O(C + N) for complete iteration, plus the cost of yield.
func (set *CustomHashSet[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		hasCollisions := len(set.collisions) != 0
		for sum, value := range set.values {
			if !yield(value) {
				return
			}
			if !hasCollisions {
				continue
			}
			for _, collision := range set.collisions[sum] {
				if !yield(collision) {
					return
				}
			}
		}
	}
}

// Enumerate pairs each representative with its position in the current traversal.
//
// Complexity: O(C + N) for complete iteration, plus the cost of yield.
func (set *CustomHashSet[T]) Enumerate() iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		idx := 0
		for value := range set.All() {
			if !yield(idx, value) {
				return
			}
			idx++
		}
	}
}

// Clear removes all representatives and keeps the set ready for reuse.
//
// Complexity: O(C).
func (set *CustomHashSet[T]) Clear() {
	clear(set.values)
	clear(set.collisions)
	set.size = 0
}

// MarshalJSON encodes the representatives as a JSON array in unspecified order.
//
// Complexity: O(C + N), plus the cost of encoding the values.
func (set *CustomHashSet[T]) MarshalJSON() ([]byte, error) { return collection.Marshal(set) }

func (set *CustomHashSet[T]) sum(hash *maphash.Hash, value T) uint64 {
	hash.SetSeed(set.seed)
	set.hasher.Hash(hash, value)
	return hash.Sum64()
}

// Index zero refers to the value in the main map. Later indexes refer to the
// collision slice for the same hash.
func (set *CustomHashSet[T]) indexOf(sum uint64, value T) int {
	first, ok := set.values[sum]
	if !ok {
		return -1
	}
	if set.hasher.Equal(first, value) {
		return 0
	}
	idx := slices.IndexFunc(set.collisions[sum], func(stored T) bool {
		return set.hasher.Equal(stored, value)
	})
	if idx < 0 {
		return -1
	}
	return idx + 1
}

func (set *CustomHashSet[T]) contains(sum uint64, value T) bool {
	first, ok := set.values[sum]
	return ok && (set.hasher.Equal(first, value) || set.containsCollision(set.collisions[sum], value))
}

func (set *CustomHashSet[T]) containsCollision(collisions []T, value T) bool {
	return slices.ContainsFunc(collisions, func(stored T) bool {
		return set.hasher.Equal(stored, value)
	})
}

func (set *CustomHashSet[T]) insert(sum uint64, value T) bool {
	if first, ok := set.values[sum]; ok {
		if set.hasher.Equal(first, value) {
			return false
		}
		collisions := set.collisions[sum]
		if set.containsCollision(collisions, value) {
			return false
		}
		set.appendCollision(sum, collisions, value)
	} else {
		set.values[sum] = value
	}
	set.size++
	return true
}

func (set *CustomHashSet[T]) insertDistinct(sum uint64, value T) {
	if _, ok := set.values[sum]; ok {
		set.appendCollision(sum, set.collisions[sum], value)
	} else {
		set.values[sum] = value
	}
	set.size++
}

func (set *CustomHashSet[T]) appendCollision(sum uint64, collisions []T, value T) {
	if set.collisions == nil {
		set.collisions = make(map[uint64][]T)
	}
	set.collisions[sum] = append(collisions, value)
}

func (set *CustomHashSet[T]) remove(sum uint64, value T) bool {
	if idx := set.indexOf(sum, value); idx >= 0 {
		set.removeAt(sum, idx)
		return true
	}
	return false
}

func (set *CustomHashSet[T]) removeAt(sum uint64, idx int) {
	set.size--
	var collisions []T
	if len(set.collisions) != 0 {
		collisions = set.collisions[sum]
	}
	if len(collisions) == 0 {
		delete(set.values, sum)
		return
	}

	last := len(collisions) - 1
	if idx == 0 {
		set.values[sum] = collisions[last]
	} else {
		collisions[idx-1] = collisions[last]
	}
	var zero T
	collisions[last] = zero
	if last == 0 {
		delete(set.collisions, sum)
	} else {
		set.collisions[sum] = collisions[:last]
	}
}

func (set *CustomHashSet[T]) addSeq(hash *maphash.Hash, seq iter.Seq[T]) (added int) {
	for value := range seq {
		if set.insert(set.sum(hash, value), value) {
			added++
		}
	}
	return added
}

// Clone returns an independent set using the receiver's hasher.
//
// Complexity: O(C + N) Amortized.
func (set *CustomHashSet[T]) Clone() *CustomHashSet[T] {
	return NewCustomHashSetFromSeq(set.hasher, set.Len(), set.All())
}

// Union returns a copy containing the identities in the receiver and all operands.
//
// Complexity: O(C + len(others) + N + S) Amortized.
func (set *CustomHashSet[T]) Union(others ...*CustomHashSet[T]) *CustomHashSet[T] {
	result := set.Clone()
	if len(others) == 1 && others[0] == set {
		return result
	}
	result.UnionWith(others...)
	return result
}

// Intersection returns the receiver representatives whose identities occur in every operand.
//
// Complexity: O(C + len(others) + N + S + N*len(others)) Amortized.
func (set *CustomHashSet[T]) Intersection(others ...*CustomHashSet[T]) *CustomHashSet[T] {
	if set.IsEmpty() {
		return NewCustomHashSet(set.hasher, 0)
	}
	smallestIdx := -1
	for idx, other := range others {
		if other != set && (smallestIdx < 0 || other.Len() < others[smallestIdx].Len()) {
			smallestIdx = idx
		}
	}
	if smallestIdx < 0 {
		return set.Clone()
	}

	// Start with the smallest operand to limit the size of the result's index.
	hash := hashScratch.Get().(*maphash.Hash)
	defer hashScratch.Put(hash)
	smallest := others[smallestIdx]
	matches := set.matchingPositions(hash, smallest.Len(), smallest.All())
	result := NewCustomHashSet(set.hasher, matches.size)
	for _, position := range matches.slots {
		if position.idx == 0 {
			continue
		}
		position.idx--
		value := set.valueAt(position)
		result.insertDistinct(result.sum(hash, value), value)
	}
	matches.release()

	for _, other := range others {
		if result.IsEmpty() {
			break
		}
		if other != set && other != smallest {
			IntersectCustomHashSetSeq(result, hash, other.Len(), other.All())
		}
	}
	return result
}

// Difference returns the receiver representatives whose identities are absent from all operands.
//
// Complexity: O(C + len(others) + N + S) Amortized.
func (set *CustomHashSet[T]) Difference(others ...*CustomHashSet[T]) *CustomHashSet[T] {
	if slices.Contains(others, set) {
		return NewCustomHashSet(set.hasher, 0)
	}
	result := set.Clone()
	result.DifferenceWith(others...)
	return result
}

// SymmetricDifference returns a copy with each operand's identities toggled in turn.
//
// Complexity: O(C + len(others) + N + S) Amortized.
func (set *CustomHashSet[T]) SymmetricDifference(others ...*CustomHashSet[T]) *CustomHashSet[T] {
	if len(others) == 1 && others[0] == set {
		return NewCustomHashSet(set.hasher, 0)
	}
	result := set.Clone()
	for _, other := range others {
		ToggleCustomHashSetSeq(result, other.Len(), other.All(), nil)
	}
	return result
}

// Equal reports whether both sets contain the same identities under the receiver's hasher.
//
// Complexity: O(C + N + other.Len()).
func (set *CustomHashSet[T]) Equal(other *CustomHashSet[T]) bool {
	return other == set || CustomHashSetEqualsSeq(set, other.Len(), other.All())
}

// IsSubset reports whether every receiver identity occurs in other.
//
// Complexity: O(C + N + other.Len()).
func (set *CustomHashSet[T]) IsSubset(other *CustomHashSet[T]) bool {
	if other == set || set.IsEmpty() {
		return true
	}
	if set.Len() > other.Len() {
		return false
	}
	return CustomHashSetMatchesAll(set, other.Len(), other.All())
}

// IsProperSubset reports whether other contains every receiver identity and at least one more.
//
// Complexity: O(C + N + other.Len()).
func (set *CustomHashSet[T]) IsProperSubset(other *CustomHashSet[T]) bool {
	return CustomHashSetProperSubsetSeq(set, other.Len(), other.All())
}

// IsSuperset reports whether every identity in other occurs in the receiver.
//
// Complexity: O(C + other.Len()).
func (set *CustomHashSet[T]) IsSuperset(other *CustomHashSet[T]) bool {
	return other == set || set.containsSet(other)
}

// IsProperSuperset reports whether the receiver contains every identity in other and at least one more.
//
// Complexity: O(C + N + other.Len()).
func (set *CustomHashSet[T]) IsProperSuperset(other *CustomHashSet[T]) bool {
	if other == set || set.IsEmpty() {
		return false
	}
	if set.Len() > other.Len() {
		return set.containsSet(other)
	}
	matched, contained := set.countContainedPositions(other.All())
	return contained && matched < set.Len()
}

// IsDisjoint reports whether the receiver and other have no identities in common.
//
// Complexity: O(C + other.Len()).
func (set *CustomHashSet[T]) IsDisjoint(other *CustomHashSet[T]) bool {
	if set.IsEmpty() || other.IsEmpty() {
		return true
	}
	if other == set {
		return false
	}
	hash := hashScratch.Get().(*maphash.Hash)
	defer hashScratch.Put(hash)
	for value := range other.All() {
		if set.contains(set.sum(hash, value), value) {
			return false
		}
	}
	return true
}

func (set *CustomHashSet[T]) containsSet(other *CustomHashSet[T]) bool {
	hash := hashScratch.Get().(*maphash.Hash)
	defer hashScratch.Put(hash)
	for value := range other.All() {
		if !set.contains(set.sum(hash, value), value) {
			return false
		}
	}
	return true
}

// UnionWith adds the operands' identities and returns the number added.
//
// Complexity: O(C + len(others) + S) Amortized.
func (set *CustomHashSet[T]) UnionWith(others ...*CustomHashSet[T]) (added int) {
	var hash maphash.Hash
	for _, other := range others {
		if other != set {
			added += set.addSeq(&hash, other.All())
		}
	}
	return added
}

// IntersectWith removes identities absent from any operand and returns the number removed.
//
// Complexity: O(C + len(others) + S + N*len(others)).
func (set *CustomHashSet[T]) IntersectWith(others ...*CustomHashSet[T]) int {
	initialSize := set.Len()
	if initialSize == 0 || len(others) == 0 {
		return 0
	}
	hash := hashScratch.Get().(*maphash.Hash)
	defer hashScratch.Put(hash)
	for _, other := range others {
		if set.IsEmpty() {
			break
		}
		if other == set {
			continue
		}
		IntersectCustomHashSetSeq(set, hash, other.Len(), other.All())
	}
	return initialSize - set.Len()
}

// DifferenceWith removes the operands' identities and returns the number removed.
//
// Complexity: O(C + len(others) + S).
func (set *CustomHashSet[T]) DifferenceWith(others ...*CustomHashSet[T]) int {
	initialSize := set.Len()
	var hash maphash.Hash
	for _, other := range others {
		if set.IsEmpty() {
			break
		}
		if other == set {
			set.Clear()
			break
		}
		RemoveCustomHashSetSeq(set, &hash, other.All())
	}
	return initialSize - set.Len()
}

// SymmetricDifferenceWith toggles each operand's identities and returns the number of memberships changed.
//
// Complexity: O(C + len(others) + N + S) Amortized.
func (set *CustomHashSet[T]) SymmetricDifferenceWith(others ...*CustomHashSet[T]) int {
	if len(others) == 0 {
		return 0
	}
	if len(others) == 1 {
		if others[0] == set {
			changed := set.Len()
			set.Clear()
			return changed
		}
		return ToggleCustomHashSetSeq(set, others[0].Len(), others[0].All(), nil)
	}

	// An aliased operand must contribute the receiver's original identities,
	// even if earlier operands changed them.
	var original *CustomHashSet[T]
	if slices.Contains(others, set) {
		original = set.Clone()
	}
	changes := NewCustomHashSet(set.hasher, 0)
	for _, other := range others {
		if other == set {
			other = original
		}
		ToggleCustomHashSetSeq(set, other.Len(), other.All(), changes)
	}
	return changes.Len()
}

// CustomHashSetContainsAll reports whether every value in seq matches a member of set.
func CustomHashSetContainsAll[T any](set *CustomHashSet[T], seq iter.Seq[T]) bool {
	var hash maphash.Hash
	for value := range seq {
		if !set.contains(set.sum(&hash, value), value) {
			return false
		}
	}
	return true
}

// CustomHashSetDisjoint reports whether seq and set have no identities in common.
func CustomHashSetDisjoint[T any](set *CustomHashSet[T], seq iter.Seq[T]) bool {
	var hash maphash.Hash
	for value := range seq {
		if set.contains(set.sum(&hash, value), value) {
			return false
		}
	}
	return true
}

// CustomHashSetMatchesAll reports whether seq covers every identity in set.
func CustomHashSetMatchesAll[T any](set *CustomHashSet[T], length int, seq iter.Seq[T]) bool {
	hash := hashScratch.Get().(*maphash.Hash)
	matches := set.matchingPositions(hash, length, seq)
	defer matches.release()
	hashScratch.Put(hash)
	return matches.size == set.Len()
}

// CustomHashSetProperSubsetSeq reports whether seq contains all identities in
// set and at least one identity outside set.
func CustomHashSetProperSubsetSeq[T any](set *CustomHashSet[T], length int, seq iter.Seq[T]) bool {
	if set.Len() >= length {
		return false
	}
	if set.IsEmpty() {
		return true
	}
	hash := hashScratch.Get().(*maphash.Hash)
	matches := newMatchedPositions(set.Len())
	defer matches.release()
	hasExtra := false
	for value := range seq {
		position := set.positionOf(hash, value)
		if position.idx >= 0 {
			matches.add(position)
		} else {
			hasExtra = true
		}
		if hasExtra && matches.size == set.Len() {
			hashScratch.Put(hash)
			return true
		}
	}
	hashScratch.Put(hash)
	return false
}

type bucketPosition struct {
	sum uint64
	idx int
}

// matchedPositions is a temporary linear-probing index. Its caller knows the
// upper bound on matching positions, and entries stay live until the operation
// finishes. Store indexes plus one so a zero slot is empty.
type matchedPositions struct {
	slots []bucketPosition
	size  int
	owner *[]bucketPosition // Keep the pooled header so release can return it directly.
}

// Bound each pooled index to 256 KiB; larger indexes are left to the GC.
// Separate size classes prevent small operations from retaining a large index.
const maxPooledPositionBits = 14

var positionScratch [maxPooledPositionBits + 1]sync.Pool

func newMatchedPositions(limit int) matchedPositions {
	// Keep the load below two thirds to leave room for probes to terminate.
	class := bits.Len(uint(limit) + uint(limit)/2)
	capacity := 1 << class
	if class > maxPooledPositionBits {
		return matchedPositions{slots: make([]bucketPosition, capacity)}
	}
	if cached := positionScratch[class].Get(); cached != nil {
		owner := cached.(*[]bucketPosition)
		return matchedPositions{slots: *owner, owner: owner}
	}
	slots := make([]bucketPosition, capacity)
	return matchedPositions{slots: slots, owner: &slots}
}

func (matches matchedPositions) release() {
	if matches.owner == nil {
		return
	}
	clear(matches.slots)
	class := bits.Len(uint(len(matches.slots))) - 1
	positionScratch[class].Put(matches.owner)
}

func (matches matchedPositions) findSlot(position bucketPosition) int {
	mask := len(matches.slots) - 1
	// Mix the index into the hash so identities in a collision bucket spread
	// across the table even when all their hashes are identical.
	sum := (position.sum ^ (position.sum >> 32)) + uint64(position.idx)*0x9e3779b97f4a7c15
	idx := int(sum & uint64(mask))
	for matches.slots[idx].idx != 0 && matches.slots[idx] != position {
		idx = (idx + 1) & mask
	}
	return idx
}

func (matches *matchedPositions) add(position bucketPosition) {
	position.idx++
	idx := matches.findSlot(position)
	if matches.slots[idx].idx == 0 {
		matches.slots[idx] = position
		matches.size++
	}
}

func (matches matchedPositions) contains(position bucketPosition) bool {
	position.idx++
	return matches.slots[matches.findSlot(position)].idx != 0
}

func (set *CustomHashSet[T]) positionOf(hash *maphash.Hash, value T) bucketPosition {
	sum := set.sum(hash, value)
	return bucketPosition{sum, set.indexOf(sum, value)}
}

func (set *CustomHashSet[T]) valueAt(position bucketPosition) T {
	if position.idx == 0 {
		return set.values[position.sum]
	}
	return set.collisions[position.sum][position.idx-1]
}

// CustomHashSetEqualsSeq reports whether seq covers exactly the identities in set.
func CustomHashSetEqualsSeq[T any](set *CustomHashSet[T], length int, seq iter.Seq[T]) bool {
	if length < set.Len() {
		return false
	}
	if set.IsEmpty() {
		return length == 0
	}
	matched, contained := set.countContainedPositions(seq)
	return contained && matched == set.Len()
}

func (set *CustomHashSet[T]) countContainedPositions(seq iter.Seq[T]) (count int, contained bool) {
	hash := hashScratch.Get().(*maphash.Hash)
	matches := newMatchedPositions(set.Len())
	defer matches.release()
	for value := range seq {
		position := set.positionOf(hash, value)
		if position.idx < 0 {
			hashScratch.Put(hash)
			return 0, false
		}
		matches.add(position)
	}
	hashScratch.Put(hash)
	return matches.size, true
}

// matchingPositions records each matching receiver identity once, even if seq
// has duplicates. Including the index distinguishes values that collide.
func (set *CustomHashSet[T]) matchingPositions(hash *maphash.Hash, length int, seq iter.Seq[T]) matchedPositions {
	limit := min(set.Len(), length)
	if limit == 0 {
		return matchedPositions{}
	}
	matches := newMatchedPositions(limit)
	for value := range seq {
		position := set.positionOf(hash, value)
		if position.idx >= 0 {
			matches.add(position)
			if matches.size == limit {
				break
			}
		}
	}
	return matches
}

// IntersectCustomHashSetSeq keeps the set's representatives that occur in seq.
func IntersectCustomHashSetSeq[T any](set *CustomHashSet[T], hash *maphash.Hash, length int, seq iter.Seq[T]) {
	matches := set.matchingPositions(hash, length, seq)
	defer matches.release()
	if matches.size == set.Len() {
		return
	}
	if matches.size == 0 {
		set.Clear()
		return
	}
	if len(set.collisions) == 0 {
		for sum := range set.values {
			if !matches.contains(bucketPosition{sum: sum}) {
				delete(set.values, sum)
			}
		}
		set.size = matches.size
		return
	}
	for sum := range set.values {
		// Removal can move the last value into the vacated slot. Scan
		// backwards so every value is checked exactly once.
		for idx := len(set.collisions[sum]); idx >= 0; idx-- {
			if !matches.contains(bucketPosition{sum, idx}) {
				set.removeAt(sum, idx)
			}
		}
	}
}

// RemoveCustomHashSetSeq removes each identity yielded by seq from set.
func RemoveCustomHashSetSeq[T any](set *CustomHashSet[T], hash *maphash.Hash, seq iter.Seq[T]) {
	for value := range seq {
		set.remove(set.sum(hash, value), value)
	}
}

// ToggleCustomHashSetSeq toggles each identity in seq once and optionally tracks its parity in changes.
func ToggleCustomHashSetSeq[T any](set *CustomHashSet[T], capacity int, seq iter.Seq[T], changes *CustomHashSet[T]) int {
	projected := NewCustomHashSetFromSeq(set.hasher, capacity, seq)
	var hash maphash.Hash
	for value := range projected.All() {
		set.toggle(set.sum(&hash, value), value)
		if changes != nil {
			changes.toggle(changes.sum(&hash, value), value)
		}
	}
	return projected.Len()
}

func (set *CustomHashSet[T]) toggle(sum uint64, value T) {
	if set.remove(sum, value) {
		return
	}
	set.insertDistinct(sum, value)
}
