package datasamples

import (
	"hash/fnv"
	"strings"
)

var

// sampleRepeatRotations are the rotations of sampleRepeatCycle whose first
// five rows read two, two and one of three values.
sampleRepeatRotations = []int{0, 1, 3, 4, 7}

// sampleTableSeed is table's seed: which rotation its first category-like
// column takes.
func sampleTableSeed(table *DatabaseTable) int {
	h := fnv.New32a()
	h.Write([]byte(strings.ToLower(strings.TrimSpace(table.Key()))))
	return int(h.Sum32() % uint32(len(sampleRepeatRotations)))
}

// sampleRepeatIndexAt is sampleRepeatIndex for a column that starts at
// rotation offset of sampleRepeatCycle. Values past the third still appear
// from the eleventh row on.
func sampleRepeatIndexAt(index, offset, n int) int {
	if n <= 0 {
		return 0
	}
	pick := sampleRepeatCycle[(index+offset)%len(sampleRepeatCycle)]
	if cycle := index / len(sampleRepeatCycle); cycle > 0 && n > 3 {
		pick += 3 * cycle
	}
	return pick % n
}

// repeatIndex is which of n values row index of column takes. Each
// category-like column of the table gets the next rotation after the one
// before it, in the order the columns are first generated (the table's
// column order), so no two of them move in step.
func (s sampleRow) repeatIndex(column string, index, n int) int {
	if s.rotations == nil {
		return sampleRepeatIndex(index, n)
	}
	key := strings.ToLower(column)
	offset, ok := s.rotations[key]
	if !ok {
		offset = sampleRepeatRotations[(s.seed+len(s.rotations))%len(sampleRepeatRotations)]
		s.rotations[key] = offset
	}
	return sampleRepeatIndexAt(index, offset, n)
}

// categoryValue is row index's value for a category-like text column
// (sampleCategoryLists) of the table; ok is false for a column that isn't
// one.
func (s sampleRow) categoryValue(name string, index int) (string, bool) {
	for _, list := range sampleCategoryLists {
		if sampleNameHas(name, list.words...) {
			return list.values[s.repeatIndex(name, index, len(list.values))], true
		}
	}
	return "", false
}
