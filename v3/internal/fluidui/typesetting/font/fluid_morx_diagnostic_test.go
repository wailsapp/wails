// SPDX-License-Identifier: Unlicense OR BSD-3-Clause

package font

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"reflect"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	ot "github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype/tables"
)

// Runtime repacking keeps the existing licensed Roboto fixture's real glyphs
// and all other tables. No additional binary font is needed for these tests.
// A nil morx omits the table; a nonnil empty slice installs a malformed table.
func fluidUIMorxDiagnosticFont(t testing.TB, morx []byte) ([]byte, int64) {
	t.Helper()
	src, err := os.ReadFile("testdata/Roboto-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	ld, err := ot.NewLoader(bytes.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	data := make(map[ot.Tag][]byte)
	morxTag, headTag := ot.MustNewTag("morx"), ot.MustNewTag("head")
	for _, tag := range ld.Tables() {
		if tag == morxTag {
			continue
		}
		data[tag], err = ld.RawTable(tag)
		if err != nil {
			t.Fatal(err)
		}
	}
	if morx != nil {
		data[morxTag] = morx
	}
	binary.BigEndian.PutUint32(data[headTag][8:], 0)
	tags := make([]ot.Tag, 0, len(data))
	for tag := range data {
		tags = append(tags, tag)
	}
	sort.Slice(tags, func(i, j int) bool { return tags[i] < tags[j] })
	out := make([]byte, 12+16*len(tags))
	binary.BigEndian.PutUint32(out, uint32(ld.Type))
	binary.BigEndian.PutUint16(out[4:], uint16(len(tags)))
	power, selector := 1, 0
	for power*2 <= len(tags) {
		power, selector = power*2, selector+1
	}
	binary.BigEndian.PutUint16(out[6:], uint16(power*16))
	binary.BigEndian.PutUint16(out[8:], uint16(selector))
	binary.BigEndian.PutUint16(out[10:], uint16((len(tags)-power)*16))
	morxOffset, headOffset := int64(-1), 0
	for i, tag := range tags {
		offset := len(out)
		out = append(out, data[tag]...)
		out = append(out, make([]byte, (-len(out))&3)...)
		if len(out) == offset {
			out = append(out, make([]byte, 4)...)
		}
		record := out[12+16*i:]
		binary.BigEndian.PutUint32(record, uint32(tag))
		binary.BigEndian.PutUint32(record[4:], fluidUIMorxChecksum(out[offset:]))
		binary.BigEndian.PutUint32(record[8:], uint32(offset))
		binary.BigEndian.PutUint32(record[12:], uint32(len(data[tag])))
		if tag == morxTag {
			morxOffset = int64(offset)
		}
		if tag == headTag {
			headOffset = offset
		}
	}
	binary.BigEndian.PutUint32(out[headOffset+8:], 0xb1b0afba-fluidUIMorxChecksum(out))
	return out, morxOffset
}

func fluidUIMorxChecksum(src []byte) (sum uint32) {
	for i := 0; i < len(src); i += 4 {
		sum += binary.BigEndian.Uint32(src[i:])
	}
	return sum
}

// These valid no-op chains exercise optional-table loading and prefix retention,
// not shaping substitutions. Their different flags make retained chains visible.
func fluidUIMorxDiagnosticTable(flags ...uint32) []byte {
	out := make([]byte, 8+16*len(flags))
	binary.BigEndian.PutUint16(out, 2)
	binary.BigEndian.PutUint32(out[4:], uint32(len(flags)))
	for i, flag := range flags {
		binary.BigEndian.PutUint32(out[8+16*i:], flag)
		binary.BigEndian.PutUint32(out[12+16*i:], 16)
	}
	return out
}

type fluidUIMorxDiagnosticReader struct {
	*bytes.Reader
	offset int64
	err    error
	reads  atomic.Int32
}

func (r *fluidUIMorxDiagnosticReader) ReadAt(dst []byte, offset int64) (int, error) {
	if offset == r.offset {
		r.reads.Add(1)
		if r.err != nil {
			return 0, r.err
		}
	}
	return r.Reader.ReadAt(dst, offset)
}

func fluidUILoadDiagnosticFont(t testing.TB, data []byte, offset int64, readError error) (*Font, *fluidUIMorxDiagnosticReader) {
	t.Helper()
	r := &fluidUIMorxDiagnosticReader{Reader: bytes.NewReader(data), offset: offset, err: readError}
	ld, err := ot.NewLoader(r)
	if err != nil {
		t.Fatal(err)
	}
	font, err := NewFont(ld)
	if err != nil || font == nil {
		t.Fatalf("optional morx prevented usable font loading: font=%v error=%v", font, err)
	}
	return font, r
}

type fluidUIMorxDiagnosticGlyph struct {
	glyph   GID
	advance float32
	outline GlyphOutline
}

func fluidUIMorxDiagnosticGlyphs(t testing.TB, font *Font) []fluidUIMorxDiagnosticGlyph {
	t.Helper()
	face := NewFace(font)
	var out []fluidUIMorxDiagnosticGlyph
	for _, r := range "Az" {
		glyph, ok := face.NominalGlyph(r)
		if !ok || glyph == 0 {
			t.Fatalf("missing primary glyph %q", r)
		}
		outline, ok := face.GlyphDataOutline(glyph)
		advance := face.HorizontalAdvance(glyph)
		if !ok || len(outline.Segments) == 0 || advance <= 0 {
			t.Fatalf("unusable primary glyph %q", r)
		}
		out = append(out, fluidUIMorxDiagnosticGlyph{glyph, advance, outline})
	}
	return out
}

func TestFluidUIMorxDiagnosticOptionalTable(t *testing.T) {
	base, offset := fluidUIMorxDiagnosticFont(t, nil)
	baseFont, _ := fluidUILoadDiagnosticFont(t, base, offset, nil)
	wantGlyphs := fluidUIMorxDiagnosticGlyphs(t, baseFont)
	badFirst := fluidUIMorxDiagnosticTable(3)
	binary.BigEndian.PutUint32(badFirst[12:], 15)
	badSecond := fluidUIMorxDiagnosticTable(3, 7)
	binary.BigEndian.PutUint32(badSecond[28:], 15)
	for _, tc := range []struct {
		name      string
		morx      []byte
		wantFlags []uint32
		wantError bool
	}{
		{"absent", nil, nil, false},
		{"valid-empty", fluidUIMorxDiagnosticTable(), nil, false},
		{"valid-chains", fluidUIMorxDiagnosticTable(3, 7), []uint32{3, 7}, false},
		{"present-empty", []byte{}, nil, true},
		{"truncated-header", []byte{0, 2, 0, 0}, nil, true},
		{"invalid-first", badFirst, nil, true},
		{"valid-first-invalid-second", badSecond, []uint32{3}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, offset := fluidUIMorxDiagnosticFont(t, tc.morx)
			font, reader := fluidUILoadDiagnosticFont(t, data, offset, nil)
			if got := fluidUIMorxDiagnosticGlyphs(t, font); !reflect.DeepEqual(got, wantGlyphs) {
				t.Fatal("optional morx changed primary glyph metrics or outlines")
			}
			var flags []uint32
			for _, chain := range font.Morx {
				flags = append(flags, chain.DefaultFlags)
			}
			if !reflect.DeepEqual(flags, tc.wantFlags) {
				t.Fatalf("retained chain flags=%v, want %v", flags, tc.wantFlags)
			}
			accessor := fluidUIRequireMorxDiagnostic(t, font)
			got := accessor.MorxError()
			if (got != nil) != tc.wantError {
				t.Fatalf("MorxError=%v, want error=%v", got, tc.wantError)
			}
			if tc.wantError {
				_, _, parseError := tables.ParseMorx(tc.morx, font.nGlyphs)
				cause := errors.Unwrap(got)
				if !strings.Contains(got.Error(), "parsing morx") || cause == nil || parseError == nil || cause.Error() != parseError.Error() {
					t.Fatalf("diagnostic lost the morx parse cause: %v (parser: %v)", got, parseError)
				}
			}
			wantReads := int32(1)
			if tc.morx == nil {
				wantReads = 0
			}
			fluidUICheckMorxDiagnosticStable(t, accessor, reader, wantReads)
		})
	}
}

// An interface assertion lets the unpatched dependency compile: the regression
// first proves that the font loads and its parsed prefix survives, then reports
// the missing diagnostic capability instead of merely producing a build error.
func fluidUIRequireMorxDiagnostic(t testing.TB, font *Font) interface{ MorxError() error } {
	t.Helper()
	accessor, ok := any(font).(interface{ MorxError() error })
	if !ok {
		t.Fatal("font loaded successfully but MorxError diagnostic is unavailable")
	}
	return accessor
}

func fluidUICheckMorxDiagnosticStable(t testing.TB, accessor interface{ MorxError() error }, reader *fluidUIMorxDiagnosticReader, wantReads int32) {
	t.Helper()
	want := accessor.MorxError()
	var changed atomic.Bool
	var workers sync.WaitGroup
	for i := 0; i < 8; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for j := 0; j < 100; j++ {
				if accessor.MorxError() != want {
					changed.Store(true)
				}
			}
		}()
	}
	workers.Wait()
	if changed.Load() || reader.reads.Load() != wantReads {
		t.Fatalf("getter changed stored error or reread table: changed=%v reads=%d want=%d", changed.Load(), reader.reads.Load(), wantReads)
	}
}

func TestFluidUIMorxDiagnosticReadFailure(t *testing.T) {
	data, offset := fluidUIMorxDiagnosticFont(t, fluidUIMorxDiagnosticTable(3))
	wantFont, _ := fluidUILoadDiagnosticFont(t, data, offset, nil)
	wantGlyphs := fluidUIMorxDiagnosticGlyphs(t, wantFont)
	want := errors.New("synthetic optional table read failure")
	font, reader := fluidUILoadDiagnosticFont(t, data, offset, want)
	if len(font.Morx) != 0 || !reflect.DeepEqual(fluidUIMorxDiagnosticGlyphs(t, font), wantGlyphs) {
		t.Fatal("optional table read failure changed usable font or retained morx data")
	}
	accessor := fluidUIRequireMorxDiagnostic(t, font)
	got := accessor.MorxError()
	if !errors.Is(got, want) || !strings.Contains(got.Error(), "reading morx") {
		t.Fatalf("MorxError=%v, want wrapped read cause %v", got, want)
	}
	fluidUICheckMorxDiagnosticStable(t, accessor, reader, 1)
}
