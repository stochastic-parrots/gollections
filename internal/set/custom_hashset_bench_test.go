package set

import "testing"

type benchmarkRecord struct {
	ID   int
	Data []byte
}

func benchmarkRecordID(value benchmarkRecord) int {
	return value.ID
}

func BenchmarkCustomHashSet_AddBatch(b *testing.B) {
	const size = 10_000
	values := make([]benchmarkRecord, size)
	for idx := range values {
		values[idx] = benchmarkRecord{ID: idx}
	}

	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		set := NewCustomHashSet(testHasher(benchmarkRecordID), size)
		b.StartTimer()
		set.Add(values...)
	}
}

func BenchmarkCustomHashSet_Contains(b *testing.B) {
	const size = 10_000
	values := make([]benchmarkRecord, size)
	for idx := range values {
		values[idx] = benchmarkRecord{ID: idx}
	}
	set := customHashSetFrom(values, benchmarkRecordID)

	b.ReportAllocs()
	for b.Loop() {
		_ = set.Contains(values[size-1])
	}
}

func BenchmarkCustomHashSet_Remove(b *testing.B) {
	const size = 10_000
	values := make([]benchmarkRecord, size)
	for idx := range values {
		values[idx] = benchmarkRecord{ID: idx}
	}

	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		set := customHashSetFrom(values, benchmarkRecordID)
		b.StartTimer()
		for _, value := range values {
			set.Remove(value)
		}
	}
}

func BenchmarkCustomHashSet_RemoveBatch(b *testing.B) {
	const size = 10_000
	values := make([]benchmarkRecord, size)
	for idx := range values {
		values[idx] = benchmarkRecord{ID: idx}
	}

	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		set := customHashSetFrom(values, benchmarkRecordID)
		b.StartTimer()
		set.Remove(values...)
	}
}

func BenchmarkCustomHashSet_Clone(b *testing.B) {
	const size = 10_000
	values := make([]benchmarkRecord, size)
	for idx := range values {
		values[idx] = benchmarkRecord{ID: idx}
	}
	set := customHashSetFrom(values, benchmarkRecordID)

	b.ReportAllocs()
	for b.Loop() {
		_ = set.Clone()
	}
}

func BenchmarkCustomHashSet_Union(b *testing.B) {
	left, right := benchmarkCustomHashSets()

	b.ReportAllocs()
	for b.Loop() {
		_ = left.Union(right)
	}
}

func BenchmarkCustomHashSet_UnionSelf(b *testing.B) {
	set, _ := benchmarkCustomHashSets()

	b.ReportAllocs()
	for b.Loop() {
		_ = set.Union(set)
	}
}

func BenchmarkCustomHashSet_UnionWith(b *testing.B) {
	left, right := benchmarkCustomHashSets()

	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		set := left.Clone()
		b.StartTimer()
		set.UnionWith(right)
	}
}

func BenchmarkCustomHashSet_UnionWithPreallocated(b *testing.B) {
	left, right := benchmarkCustomHashSets()

	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		set := NewCustomHashSet(testHasher(benchmarkRecordID), left.Len()+right.Len())
		set.UnionWith(left)
		b.StartTimer()
		set.UnionWith(right)
	}
}

func BenchmarkCustomHashSet_Intersection(b *testing.B) {
	left, right := benchmarkCustomHashSets()

	b.ReportAllocs()
	for b.Loop() {
		_ = left.Intersection(right)
	}
}

func BenchmarkCustomHashSet_IntersectionSelf(b *testing.B) {
	set, _ := benchmarkCustomHashSets()

	b.ReportAllocs()
	for b.Loop() {
		_ = set.Intersection(set)
	}
}

func BenchmarkCustomHashSet_IntersectWith(b *testing.B) {
	left, right := benchmarkCustomHashSets()

	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		set := left.Clone()
		b.StartTimer()
		set.IntersectWith(right)
	}
}

func BenchmarkCustomHashSet_Difference(b *testing.B) {
	left, right := benchmarkCustomHashSets()

	b.ReportAllocs()
	for b.Loop() {
		_ = left.Difference(right)
	}
}

func BenchmarkCustomHashSet_DifferenceSelf(b *testing.B) {
	set, _ := benchmarkCustomHashSets()

	b.ReportAllocs()
	for b.Loop() {
		_ = set.Difference(set)
	}
}

func BenchmarkCustomHashSet_DifferenceWith(b *testing.B) {
	left, right := benchmarkCustomHashSets()

	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		set := left.Clone()
		b.StartTimer()
		set.DifferenceWith(right)
	}
}

func BenchmarkCustomHashSet_SymmetricDifference(b *testing.B) {
	left, right := benchmarkCustomHashSets()

	b.ReportAllocs()
	for b.Loop() {
		_ = left.SymmetricDifference(right)
	}
}

func BenchmarkCustomHashSet_SymmetricDifferenceSelf(b *testing.B) {
	set, _ := benchmarkCustomHashSets()

	b.ReportAllocs()
	for b.Loop() {
		_ = set.SymmetricDifference(set)
	}
}

func BenchmarkCustomHashSet_SymmetricDifferenceWith(b *testing.B) {
	left, right := benchmarkCustomHashSets()

	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		set := left.Clone()
		b.StartTimer()
		set.SymmetricDifferenceWith(right)
	}
}

func BenchmarkCustomHashSet_Equal(b *testing.B) {
	left, _ := benchmarkCustomHashSets()
	equal := left.Clone()

	b.ReportAllocs()
	for b.Loop() {
		_ = left.Equal(equal)
	}
}

func BenchmarkCustomHashSet_EqualSelf(b *testing.B) {
	set, _ := benchmarkCustomHashSets()

	b.ReportAllocs()
	for b.Loop() {
		_ = set.Equal(set)
	}
}

func BenchmarkCustomHashSet_IsSubset(b *testing.B) {
	left, superset := benchmarkHashedSubset()

	b.ReportAllocs()
	for b.Loop() {
		_ = left.IsSubset(superset)
	}
}

func BenchmarkCustomHashSet_IsProperSubset(b *testing.B) {
	left, superset := benchmarkHashedSubset()

	b.ReportAllocs()
	for b.Loop() {
		_ = left.IsProperSubset(superset)
	}
}

func BenchmarkCustomHashSet_IsSuperset(b *testing.B) {
	subset, superset := benchmarkHashedSubset()

	b.ReportAllocs()
	for b.Loop() {
		_ = superset.IsSuperset(subset)
	}
}

func BenchmarkCustomHashSet_IsProperSuperset(b *testing.B) {
	subset, superset := benchmarkHashedSubset()

	b.ReportAllocs()
	for b.Loop() {
		_ = superset.IsProperSuperset(subset)
	}
}

func BenchmarkCustomHashSet_IsDisjoint(b *testing.B) {
	const size = 10_000
	leftValues := make([]benchmarkRecord, size)
	rightValues := make([]benchmarkRecord, size)
	for idx := range size {
		leftValues[idx] = benchmarkRecord{ID: idx}
		rightValues[idx] = benchmarkRecord{ID: idx + size}
	}
	left := customHashSetFrom(leftValues, benchmarkRecordID)
	right := customHashSetFrom(rightValues, benchmarkRecordID)

	b.ReportAllocs()
	for b.Loop() {
		_ = left.IsDisjoint(right)
	}
}

func benchmarkCustomHashSets() (
	*CustomHashSet[benchmarkRecord],
	*CustomHashSet[benchmarkRecord],
) {
	const size = 10_000
	leftValues := make([]benchmarkRecord, size)
	rightValues := make([]benchmarkRecord, size)
	for idx := range size {
		leftValues[idx] = benchmarkRecord{ID: idx}
		rightValues[idx] = benchmarkRecord{ID: idx + size/2}
	}
	return customHashSetFrom(leftValues, benchmarkRecordID),
		customHashSetFrom(rightValues, benchmarkRecordID)
}

func benchmarkHashedSubset() (
	*CustomHashSet[benchmarkRecord],
	*CustomHashSet[benchmarkRecord],
) {
	const size = 10_000
	subsetValues := make([]benchmarkRecord, size)
	supersetValues := make([]benchmarkRecord, size+size/2)
	for idx := range subsetValues {
		subsetValues[idx] = benchmarkRecord{ID: idx}
	}
	for idx := range supersetValues {
		supersetValues[idx] = benchmarkRecord{ID: idx}
	}
	return customHashSetFrom(subsetValues, benchmarkRecordID),
		customHashSetFrom(supersetValues, benchmarkRecordID)
}
