// SPDX-License-Identifier: Unlicense OR BSD-3-Clause

package tables

import (
	"encoding/binary"
	"fmt"
	"reflect"
	"testing"
)

// This is the 202-byte subtable from TestMorxLigature in aat_common_test.go,
// which attributes its corrected example to fonttools and Apple's morx spec.
// No installed font or new binary fixture is needed.
// https://developer.apple.com/fonts/TrueType-Reference-Manual/RM06/Chap6morx.html
func fluidUIMorxLigatureFixture() []byte {
	return deHexStr(
		"00 00 00 ca 80 00 00 02 00 00 00 01 00 00 00 07 00 00 00 1c 00 00 00 40" +
			"00 00 00 78 00 00 00 90 00 00 00 9c 00 00 00 ae 00 02 00 06 00 03 00 0c" +
			"00 01 00 06 00 16 00 14 00 04 00 18 00 17 00 05 00 1c 00 1a 00 06 ff ff" +
			"ff ff 00 00 00 00 00 00 00 00 00 00 00 01 00 00 00 00 00 00 00 00 00 00" +
			"00 00 00 01 00 00 00 00 00 00 00 00 00 00 00 00 00 01 00 02 00 00 00 00" +
			"00 00 00 00 00 00 00 01 00 02 00 03 00 00 00 00 00 00 00 02 80 00 00 00" +
			"00 03 80 00 00 00 00 00 a0 00 00 00 3f ff ff e7 3f ff ff ed bf ff ff f2" +
			"00 00 00 01 00 02 00 03 00 00 00 04 00 00 00 08 00 10 03 e8 03 e9 03 ea" +
			"03 eb 03 ec 03 ed 03 ee 03 ef")
}

// Tiny no-op state machines exercise the other payload dispatches. One glyph
// maps to predefined class 3; two states reference the sole no-op entry.
func fluidUIMorxFixture(kind MorxSubtableVersion) []byte {
	if kind == MorxSubtableVersionLigature {
		return fluidUIMorxLigatureFixture()
	}
	header, entry := 16, 4
	if kind == MorxSubtableVersionContextual || kind == MorxSubtableVersionInsertion {
		header, entry = 20, 8
	}
	body := make([]byte, header+4+16+entry)
	binary.BigEndian.PutUint32(body[0:], 4)
	binary.BigEndian.PutUint32(body[4:], uint32(header))
	binary.BigEndian.PutUint32(body[8:], uint32(header+4))
	binary.BigEndian.PutUint32(body[12:], uint32(header+4+16))
	binary.BigEndian.PutUint16(body[header+2:], 3) // lookup format 0, one glyph
	if kind == MorxSubtableVersionNonContextual {
		body = []byte{0, 0, 0, 3}
	}
	src := make([]byte, 12+len(body))
	binary.BigEndian.PutUint32(src, uint32(len(src)))
	src[7] = byte(kind)
	copy(src[12:], body)
	return src
}

func TestFluidUIMorxSubtableIgnoresFollowingPayload(t *testing.T) {
	for _, kind := range []MorxSubtableVersion{0, 1, 2, 4, 5} {
		t.Run(fmt.Sprint(kind), func(t *testing.T) {
			src := fluidUIMorxFixture(kind)
			want, n, err := ParseMorxChainSubtable(src, 1)
			if err != nil || n != len(src) {
				t.Fatalf("invalid standalone fixture: consumed=%d error=%v", n, err)
			}
			if kind == MorxSubtableVersionLigature {
				lig := want.Data.(MorxSubtableLigature)
				if !reflect.DeepEqual(lig.Ligatures, []GlyphID{1000, 1001, 1002, 1003, 1004, 1005, 1006, 1007}) {
					t.Fatalf("original fixture ligatures changed: %v", lig.Ligatures)
				}
			}
			for _, tail := range [][]byte{{0xCA, 0xFE, 0xBE, 0xEF}, fluidUIMorxFixture(MorxSubtableVersionNonContextual)} {
				joined := append(append([]byte(nil), src...), tail...)
				got, consumed, err := ParseMorxChainSubtable(joined, 1)
				if err != nil || consumed != len(src) || !reflect.DeepEqual(got, want) {
					t.Errorf("following bytes changed type %d: consumed=%d error=%v data=%+v", kind, consumed, err, got.Data)
				}
			}
			// A whole payload present outside the declared header-only length
			// must not make any of the five payload types parse successfully.
			binary.BigEndian.PutUint32(src, 12)
			fluidUIRequireMorxError(t, src)
		})
	}
}

func TestFluidUIMorxSubtableRejectsInvalidLengths(t *testing.T) {
	fixture := fluidUIMorxLigatureFixture()
	for _, length := range []uint32{0, 1, 11, uint32(len(fixture) + 1), 1 << 31, ^uint32(0)} {
		t.Run(fmt.Sprint(length), func(t *testing.T) {
			src := append([]byte(nil), fixture...)
			binary.BigEndian.PutUint32(src, length)
			fluidUIRequireMorxError(t, src)
		})
	}
	for size := 0; size < len(fixture); size++ {
		t.Run(fmt.Sprintf("truncated-%d", size), func(t *testing.T) {
			fluidUIRequireMorxError(t, fixture[:size])
		})
	}
}

func TestFluidUIMorxSubtableRejectsOffsetsIntoFollowingPayload(t *testing.T) {
	for _, kind := range []MorxSubtableVersion{0, 1, 2, 5} {
		t.Run(fmt.Sprintf("class-%d", kind), func(t *testing.T) {
			src := fluidUIMorxFixture(kind)
			offset := uint32(len(src) - 12 + 4)
			src = append(src, make([]byte, 64)...)
			binary.BigEndian.PutUint32(src[16:], offset)
			fluidUIRequireMorxError(t, src)
		})
	}
	for _, field := range []int{28, 32, 36} {
		t.Run(fmt.Sprintf("ligature-field-%d", field), func(t *testing.T) {
			src := fluidUIMorxLigatureFixture()
			offset := uint32(len(src) - 12 + 4)
			src = append(src, make([]byte, 64)...)
			binary.BigEndian.PutUint32(src[field:], offset)
			if field == 32 { // retain sorted component/ligature offsets
				binary.BigEndian.PutUint32(src[36:], offset+2)
			}
			fluidUIRequireMorxError(t, src)
		})
	}
	for _, field := range []int{28, 32, 36} {
		t.Run(fmt.Sprintf("huge-ligature-field-%d", field), func(t *testing.T) {
			src := fluidUIMorxLigatureFixture()
			binary.BigEndian.PutUint32(src[field:], ^uint32(0))
			fluidUIRequireMorxError(t, src)
		})
	}
}

func fluidUIRequireMorxError(t *testing.T, src []byte) {
	t.Helper()
	defer func() {
		if failure := recover(); failure != nil {
			t.Errorf("malformed subtable panicked instead of returning an error: %v", failure)
		}
	}()
	if _, _, err := ParseMorxChainSubtable(src, 1); err == nil {
		t.Error("malformed declared length or offset was accepted")
	}
}

// This targets the length boundary and the three ligature-array offsets only;
// the remaining valid fixture bytes stay fixed. It is not a general font fuzzer.
func FuzzFluidUIMorxSubtableBounds(f *testing.F) {
	f.Add(uint32(202), uint32(144), uint32(156), uint32(174), []byte{0xCA, 0xFE})
	f.Add(uint32(11), uint32(144), uint32(156), uint32(174), []byte{})
	f.Add(uint32(202), uint32(144), uint32(156), uint32(194), make([]byte, 64))
	f.Add(^uint32(0), uint32(144), uint32(156), uint32(174), []byte{})
	f.Fuzz(func(t *testing.T, length, action, component, ligature uint32, tail []byte) {
		if len(tail) > 4096 {
			t.Skip()
		}
		src := append(fluidUIMorxLigatureFixture(), tail...)
		binary.BigEndian.PutUint32(src, length)
		binary.BigEndian.PutUint32(src[28:], action)
		binary.BigEndian.PutUint32(src[32:], component)
		binary.BigEndian.PutUint32(src[36:], ligature)
		if length < 12 || uint64(length) > uint64(len(src)) {
			fluidUIRequireMorxError(t, src)
			return
		}
		got, n, err := ParseMorxChainSubtable(src, 1)
		want, boundedN, boundedErr := ParseMorxChainSubtable(src[:length], 1)
		if (err == nil) != (boundedErr == nil) {
			t.Fatalf("trailing payload changed parse success: full=%v bounded=%v", err, boundedErr)
		}
		if err == nil && (n != int(length) || boundedN != n || !reflect.DeepEqual(got, want)) {
			t.Fatal("trailing payload changed the parsed subtable")
		}
	})
}
