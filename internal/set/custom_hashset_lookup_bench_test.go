package set

import (
	"bytes"
	"encoding/binary"
	"hash/maphash"
	"math/rand"
	"testing"
)

type benchmarkBytesHasher struct{}

func (benchmarkBytesHasher) Hash(hash *maphash.Hash, value []byte) { hash.Write(value) }
func (benchmarkBytesHasher) Equal(left, right []byte) bool         { return bytes.Equal(left, right) }

func BenchmarkCustomHashSet_BytesLookup(b *testing.B) {
	const size = 10_000
	values := make([][]byte, size)
	missing := make([][]byte, size)
	set := NewCustomHashSet(benchmarkBytesHasher{}, size)
	for idx := range size {
		values[idx] = make([]byte, 8)
		missing[idx] = make([]byte, 8)
		binary.LittleEndian.PutUint64(values[idx], uint64(idx))
		binary.LittleEndian.PutUint64(missing[idx], uint64(idx+size))
	}
	set.Add(values...)
	rand.New(rand.NewSource(1)).Shuffle(size, func(i, j int) { values[i], values[j] = values[j], values[i] })
	sums := make([]uint64, size)
	for idx, value := range values {
		sums[idx] = maphash.Bytes(set.seed, value)
	}
	for _, workload := range []struct {
		name string
		run  func(int)
	}{
		{"Hit", func(i int) { _ = set.Contains(values[i]) }},
		{"Miss", func(i int) { _ = set.Contains(missing[i]) }},
		{"Pool", func(int) { hash := hashScratch.Get().(*maphash.Hash); hashScratch.Put(hash) }},
		{"HashCallback", func(i int) {
			hash := hashScratch.Get().(*maphash.Hash)
			_ = set.sum(hash, values[i])
			hashScratch.Put(hash)
		}},
		{"FreshHashHit", func(i int) {
			var hash maphash.Hash
			_ = set.contains(set.sum(&hash, values[i]), values[i])
		}},
		{"DirectMapHit", func(i int) {
			value := values[i]
			stored, ok := set.values[maphash.Bytes(set.seed, value)]
			_ = ok && bytes.Equal(stored, value)
		}},
		{"DirectHash", func(i int) { _ = maphash.Bytes(set.seed, values[i]) }},
		{"Bucket", func(i int) { _ = set.contains(sums[i], values[i]) }},
	} {
		b.Run(workload.name, func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				workload.run(i)
				i++
				if i == size {
					i = 0
				}
			}
		})
	}
	collisions := NewCustomHashSet(collidingBytesHasher{}, 64)
	collisions.Add(values[:64]...)
	b.Run("CollisionHit", func(b *testing.B) {
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			_ = collisions.Contains(values[i%64])
			i++
		}
	})
	b.Run("CollisionMiss", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = collisions.Contains(missing[0])
		}
	})
}

func BenchmarkMatchedPositions(b *testing.B) {
	for _, tc := range []struct {
		name string
		size int
	}{{"Small", 16}, {"Large", 10_000}, {"OverLimit", 20_000}} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				matches := newMatchedPositions(tc.size)
				for i := range tc.size {
					matches.add(bucketPosition{sum: uint64(i), idx: 0})
				}
				matches.release()
			}
		})
	}
}
