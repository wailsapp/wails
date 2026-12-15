// SPDX-License-Identifier: Unlicense OR BSD-3-Clause

package tables

import (
	"encoding/binary"
	"fmt"
	"reflect"
	"testing"
)

// Each synthetic chain has one feature and one noncontextual lookup. It maps
// glyph 0 to itself; distinct flags prove that both chains are parsed.
// Reuse the maintained subtable fixture; trailing bytes represent padding or
// v3 glyph coverage, whose semantics are deliberately not interpreted here.
func fluidUIMorxChainFixture(flags uint32, trailing []byte) []byte {
	subtable := fluidUIMorxFixture(MorxSubtableVersionNonContextual)
	binary.BigEndian.PutUint32(subtable[8:], flags)
	binary.BigEndian.PutUint16(subtable[len(subtable)-2:], 0)
	src := make([]byte, 28+len(subtable)+len(trailing))
	binary.BigEndian.PutUint32(src, flags)
	binary.BigEndian.PutUint32(src[4:], uint32(len(src)))
	binary.BigEndian.PutUint32(src[8:], 1)
	binary.BigEndian.PutUint32(src[12:], 1)
	binary.BigEndian.PutUint16(src[18:], 1) // Enable Glyph Effects, off selector
	copy(src[28:], subtable)
	copy(src[28+len(subtable):], trailing)
	return src
}

func TestFluidUIMorxChainAdvancesPastTrailingData(t *testing.T) {
	for _, tc := range []struct {
		name    string
		version uint16
		first   []byte
		second  []byte
	}{
		{"v2-no-padding", 2, nil, nil},
		{"v2-padding", 2, make([]byte, 4), nil},
		// One subtable coverage offset (4), then one glyph's coverage bit
		// and three pad bytes. Each chain length stays a multiple of four.
		{"v3-coverage", 3, []byte{0, 0, 0, 4, 0x01, 0, 0, 0}, []byte{0, 0, 0, 4, 0x01, 0, 0, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first, second := fluidUIMorxChainFixture(3, tc.first), fluidUIMorxChainFixture(7, tc.second)
			want := make([]MorxChain, 2)
			for i, bytes := range [][]byte{first, second} {
				chain, n, err := ParseMorxChain(bytes, 1)
				if err != nil {
					t.Fatalf("standalone chain %d: %v", i, err)
				}
				if n != len(bytes) {
					t.Errorf("standalone chain %d consumed %d bytes, want declared %d", i, n, len(bytes))
				}
				want[i] = chain
			}
			src := make([]byte, 8)
			binary.BigEndian.PutUint16(src, tc.version)
			binary.BigEndian.PutUint32(src[4:], 2)
			src = append(append(src, first...), second...)
			got, n, err := ParseMorx(src, 1)
			if err != nil || n != len(src) || !reflect.DeepEqual(got.Chains, want) {
				t.Fatalf("two-chain parse: consumed=%d want=%d error=%v chains=%+v", n, len(src), err, got.Chains)
			}
			for i, flags := range []uint32{3, 7} {
				chain := got.Chains[i]
				if chain.Flags != flags || len(chain.Features) != 1 || chain.Features[0].FeatureSetting != 1 || len(chain.Subtables) != 1 {
					t.Fatalf("chain %d fields changed: %+v", i, chain)
				}
				subtable := chain.Subtables[0]
				lookup := subtable.Data.(MorxSubtableNonContextual).Class
				if glyph, ok := lookup.Class(0); !ok || glyph != 0 || subtable.SubFeatureFlags != flags {
					t.Fatalf("chain %d substitution changed: glyph=%d present=%v", i, glyph, ok)
				}
			}
		})
	}
}

func TestFluidUIMorxChainRejectsInvalidLengths(t *testing.T) {
	fixture := fluidUIMorxChainFixture(3, nil)
	for _, length := range []uint32{0, 1, 15, uint32(len(fixture) + 1), 1 << 31, ^uint32(0)} {
		t.Run(fmt.Sprint(length), func(t *testing.T) {
			src := append([]byte(nil), fixture...)
			binary.BigEndian.PutUint32(src[4:], length)
			fluidUIRequireMorxChainError(t, src)
		})
	}
	for length := 0; length < len(fixture); length++ {
		t.Run(fmt.Sprintf("truncated-%d", length), func(t *testing.T) {
			fluidUIRequireMorxChainError(t, fixture[:length])
		})
	}
}

func TestFluidUIMorxChainRejectsCrossChainReads(t *testing.T) {
	first, next := fluidUIMorxChainFixture(3, nil), fluidUIMorxChainFixture(7, nil)
	for _, tc := range []struct {
		name   string
		offset int
		value  uint32
	}{
		{"features-after-chain", 4, 16},
		{"subtable-after-chain", 4, 28},
		{"subtable-payload-after-chain", 4, 40},
		{"subtable-length-into-next-chain", 28, uint32(len(first) - 28 + len(next))},
		{"extra-feature", 8, 2},
		{"feature-count-int32-overflow", 8, 1 << 31},
		{"feature-count-multiplication-overflow", 8, 0x40000000},
		{"feature-count-max", 8, ^uint32(0)},
		{"extra-subtable", 12, 2},
		{"subtable-count-int32-overflow", 12, 1 << 31},
		{"subtable-count-max", 12, ^uint32(0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := append(append([]byte(nil), first...), next...)
			binary.BigEndian.PutUint32(src[tc.offset:], tc.value)
			fluidUIRequireMorxChainError(t, src)
		})
	}
}

func fluidUIRequireMorxChainError(t *testing.T, src []byte) {
	t.Helper()
	defer func() {
		if failure := recover(); failure != nil {
			t.Errorf("malformed chain panicked instead of returning an error: %v", failure)
		}
	}()
	if _, _, err := ParseMorxChain(src, 1); err == nil {
		t.Error("malformed chain boundary or count was accepted")
	}
}

func TestFluidUIMorxChainCountAndPartialPrefix(t *testing.T) {
	for _, count := range []uint32{0, 1, 2, 1 << 31, ^uint32(0)} {
		t.Run(fmt.Sprintf("header-count-%d", count), func(t *testing.T) {
			src := make([]byte, 8)
			binary.BigEndian.PutUint16(src, 2)
			binary.BigEndian.PutUint32(src[4:], count)
			got, n, err := ParseMorx(src, 1)
			if count == 0 {
				if err != nil || n != 8 || len(got.Chains) != 0 {
					t.Fatalf("empty table changed: consumed=%d error=%v chains=%v", n, err, got.Chains)
				}
			} else if err == nil || n != 0 || len(got.Chains) != 0 {
				t.Fatalf("impossible chain count accepted: count=%d consumed=%d error=%v", count, n, err)
			}
		})
	}
	t.Run("impossible-count-before-valid-first-chain", func(t *testing.T) {
		src := make([]byte, 8)
		binary.BigEndian.PutUint16(src, 2)
		binary.BigEndian.PutUint32(src[4:], 4)
		src = append(src, fluidUIMorxChainFixture(3, nil)...)
		// Four chains require at least 64 bytes; only 44 follow the header.
		// Reject before publishing even the otherwise valid first chain.
		got, n, err := ParseMorx(src, 1)
		if err == nil || n != 0 || len(got.Chains) != 0 {
			t.Fatalf("impossible count published a prefix: consumed=%d error=%v chains=%+v", n, err, got.Chains)
		}
	})
	t.Run("completed-prefix-on-later-error", func(t *testing.T) {
		first := fluidUIMorxChainFixture(3, nil)
		want, _, err := ParseMorxChain(first, 1)
		if err != nil {
			t.Fatal(err)
		}
		second := make([]byte, 16)
		binary.BigEndian.PutUint32(second[4:], 16)
		binary.BigEndian.PutUint32(second[8:], 1) // feature is missing
		src := make([]byte, 8)
		binary.BigEndian.PutUint16(src, 2)
		binary.BigEndian.PutUint32(src[4:], 2)
		src = append(append(src, first...), second...)
		got, n, err := ParseMorx(src, 1)
		if err == nil || n != 0 || len(got.Chains) != 1 || !reflect.DeepEqual(got.Chains[0], want) {
			t.Fatalf("completed chain prefix changed on later error: consumed=%d error=%v chains=%+v", n, err, got.Chains)
		}
	})
}

// Only declared length and trailing bytes vary. Counts and the valid payload
// stay fixed; deterministic tests above cover overflowing feature/subtable
// and top-level chain counts. This does not fuzz other AAT payload parsers.
func FuzzFluidUIMorxChainBounds(f *testing.F) {
	f.Add(uint32(44), []byte{})
	f.Add(uint32(48), []byte{0, 0, 0, 0})
	f.Add(uint32(52), []byte{0, 0, 0, 4, 0x01, 0, 0, 0})
	f.Add(uint32(15), []byte{})
	f.Add(^uint32(0), []byte{})
	f.Fuzz(func(t *testing.T, length uint32, tail []byte) {
		if len(tail) > 4096 {
			t.Skip()
		}
		src := append(fluidUIMorxChainFixture(3, nil), tail...)
		binary.BigEndian.PutUint32(src[4:], length)
		if length < 16 || uint64(length) > uint64(len(src)) {
			fluidUIRequireMorxChainError(t, src)
			return
		}
		got, n, err := ParseMorxChain(src, 1)
		want, boundedN, boundedErr := ParseMorxChain(src[:length], 1)
		if (err == nil) != (boundedErr == nil) {
			t.Fatalf("following bytes changed parse success: full=%v bounded=%v", err, boundedErr)
		}
		if err == nil && (n != int(length) || boundedN != n || !reflect.DeepEqual(got, want)) {
			t.Fatal("following bytes changed parsed fields or declared chain advancement")
		}
	})
}
