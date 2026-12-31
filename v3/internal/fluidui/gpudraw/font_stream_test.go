package gpudraw

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
)

// A virtual unused tail detects whole-file buffering without allocating a
// giant fixture. Reads after Close fail, and Close destroys the original bytes.
type trackedFontFile struct {
	data                        []byte
	size, position              int64
	bytesRead, maxReadEnd       int64
	readAtCalls, seekCalls      int
	closeCalls, afterCloseCalls int
	readErr, readAtErr, seekErr error
	closeErr                    error
	closed                      bool
}

var _ fontFileResource = (*trackedFontFile)(nil)

func newTrackedFontFile(data []byte) *trackedFontFile {
	return &trackedFontFile{data: append([]byte(nil), data...), size: int64(len(data))}
}

func (f *trackedFontFile) Read(p []byte) (int, error) {
	if f.closed {
		f.afterCloseCalls++
		return 0, os.ErrClosed
	}
	if f.readErr != nil {
		return 0, f.readErr
	}
	n, err := f.copyAt(p, f.position)
	f.position += int64(n)
	return n, err
}

func (f *trackedFontFile) ReadAt(p []byte, offset int64) (int, error) {
	f.readAtCalls++
	if f.closed {
		f.afterCloseCalls++
		return 0, os.ErrClosed
	}
	if f.readAtErr != nil {
		return 0, f.readAtErr
	}
	return f.copyAt(p, offset)
}

func (f *trackedFontFile) copyAt(p []byte, offset int64) (int, error) {
	if offset < 0 {
		return 0, fmt.Errorf("negative font offset %d", offset)
	}
	if offset >= f.size {
		return 0, io.EOF
	}
	n := int(min(int64(len(p)), f.size-offset))
	clear(p[:n])
	if offset < int64(len(f.data)) {
		copy(p[:n], f.data[offset:])
	}
	f.bytesRead += int64(n)
	f.maxReadEnd = max(f.maxReadEnd, offset+int64(n))
	if n != len(p) {
		return n, io.EOF
	}
	return n, nil
}

func (f *trackedFontFile) Seek(offset int64, whence int) (int64, error) {
	f.seekCalls++
	if f.closed {
		f.afterCloseCalls++
		return 0, os.ErrClosed
	}
	if f.seekErr != nil {
		return 0, f.seekErr
	}
	switch whence {
	case io.SeekStart:
	case io.SeekCurrent:
		offset += f.position
	case io.SeekEnd:
		offset += f.size
	default:
		return 0, fmt.Errorf("invalid seek whence %d", whence)
	}
	if offset < 0 {
		return 0, fmt.Errorf("negative seek offset %d", offset)
	}
	f.position = offset
	return offset, nil
}

func (f *trackedFontFile) Close() error {
	f.closeCalls++
	f.closed = true
	clear(f.data)
	return f.closeErr
}

func TestFontStreamLoadsOnlyTablesAndOwnsTheirData(t *testing.T) {
	data, err := os.ReadFile("../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	resource := newTrackedFontFile(data)
	resource.size += 64 << 20
	source, err := loadFontSource(resource, 0)
	if err != nil {
		t.Fatal(err)
	}
	if resource.closeCalls != 1 || resource.readAtCalls == 0 || resource.seekCalls == 0 {
		t.Fatalf("font did not use seekable table reads and close once: %+v", fontStreamCounts(resource))
	}
	if resource.maxReadEnd > int64(len(data)) || resource.bytesRead >= resource.size {
		t.Fatalf("font consumed its unused 64MiB tail: %+v", fontStreamCounts(resource))
	}
	assertFontStreamSourceAfterClose(t, resource, source, data)
}

func assertFontStreamSourceAfterClose(t *testing.T, resource *trackedFontFile, source *text.GoTextFaceSource, data []byte) {
	t.Helper()
	reference, err := text.NewGoTextFaceSource(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if source.Metadata() != reference.Metadata() || !reflect.DeepEqual(source.AppendVariationAxes(nil), reference.AppendVariationAxes(nil)) {
		t.Fatal("closing the stream changed font metadata or variation axes")
	}
	for _, weight := range []float32{400, 700} {
		actual, expected := &text.GoTextFace{Source: source, Size: 14.5}, &text.GoTextFace{Source: reference, Size: 14.5}
		for _, face := range []*text.GoTextFace{actual, expected} {
			face.SetVariation(text.Tag(0x77676874), weight)
			face.SetVariation(text.Tag(0x6f70737a), 14.5)
		}
		if actual.Metrics() != expected.Metrics() {
			t.Fatal("closing the stream changed variable-font metrics")
		}
		const label = "AV Wails e\u0301"
		got := text.AppendLazyGlyphs(nil, label, actual, nil)
		want := text.AppendLazyGlyphs(nil, label, expected, nil)
		compareGlyphLayout(t, got, want)
		for i, glyph := range got {
			renderable, colored := source.GlyphSupport(glyph.GID)
			wantRenderable, wantColored := reference.GlyphSupport(want[i].GID)
			if renderable != wantRenderable || colored != wantColored || glyph.Colored() != want[i].Colored() {
				t.Fatal("closing the stream changed lazy glyph data")
			}
		}
	}
	if resource.afterCloseCalls != 0 || resource.closeCalls != 1 {
		t.Fatalf("source accessed or closed its released stream: %+v", fontStreamCounts(resource))
	}
}

func TestFontStreamClosesOnceAndPreservesErrors(t *testing.T) {
	data, err := os.ReadFile("../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	readFailure, seekFailure, closeFailure := errors.New("font read fault"), errors.New("font seek fault"), errors.New("font close fault")
	for _, tc := range []struct {
		name                      string
		index                     int
		data                      []byte
		read, readAt, seek, close error
		want                      []error
	}{
		{name: "read", data: data, read: readFailure, want: []error{readFailure}},
		{name: "read-at", data: data, readAt: readFailure, want: []error{readFailure}},
		{name: "seek", data: data, seek: seekFailure, want: []error{seekFailure}},
		{name: "malformed", data: []byte("not a font")},
		{name: "negative-index", data: data, index: -1},
		{name: "missing-face", data: data, index: 1},
		{name: "close", data: data, close: closeFailure, want: []error{closeFailure}},
		{name: "read-and-close", data: data, read: readFailure, close: closeFailure, want: []error{readFailure, closeFailure}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resource := newTrackedFontFile(tc.data)
			resource.readErr, resource.readAtErr, resource.seekErr, resource.closeErr = tc.read, tc.readAt, tc.seek, tc.close
			source, err := loadFontSource(resource, tc.index)
			if err == nil || source != nil || resource.closeCalls != 1 {
				t.Fatalf("failed load returned source=%v err=%v close count=%d", source != nil, err, resource.closeCalls)
			}
			for _, want := range tc.want {
				if !errors.Is(err, want) {
					t.Fatalf("load error %v lost %v", err, want)
				}
			}
		})
	}
}

func TestFontStreamCollectionParsesOnlySelectedFace(t *testing.T) {
	data, err := os.ReadFile("../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	collection := fontStreamCollection(data)
	first := newTrackedFontFile(collection)
	source, err := loadFontSource(first, 0)
	if err != nil {
		t.Fatalf("valid selected collection face failed: %v", err)
	}
	assertFontStreamSourceAfterClose(t, first, source, data)
	second := newTrackedFontFile(collection)
	if source, err := loadFontSource(second, 1); err == nil || source != nil || second.closeCalls != 1 {
		t.Fatalf("malformed selected collection face: source=%v err=%v closes=%d", source != nil, err, second.closeCalls)
	}
}

// Reuse Inter's real SFNT data; the second face has a valid table directory but
// no required cmap. Loading face zero must not try to decode face one's tables.
func fontStreamCollection(sfnt []byte) []byte {
	const header = 20
	second := (header + len(sfnt) + 3) &^ 3
	collection := make([]byte, second+12)
	copy(collection, "ttcf")
	binary.BigEndian.PutUint32(collection[4:], 0x00010000)
	binary.BigEndian.PutUint32(collection[8:], 2)
	binary.BigEndian.PutUint32(collection[12:], header)
	binary.BigEndian.PutUint32(collection[16:], uint32(second))
	copy(collection[header:], sfnt)
	for i := range int(binary.BigEndian.Uint16(sfnt[4:])) {
		at := 12 + 16*i + 8
		binary.BigEndian.PutUint32(collection[header+at:], binary.BigEndian.Uint32(sfnt[at:])+header)
	}
	binary.BigEndian.PutUint32(collection[second:], 0x00010000)
	return collection
}

func TestFontStreamColorBitmapRemainsUsableAfterClose(t *testing.T) {
	data, err := os.ReadFile("../gpu/text/testdata/chromacheck-sbix.ttf")
	if err != nil {
		t.Fatal(err)
	}
	resource := newTrackedFontFile(data)
	source, err := loadFontSource(resource, 0)
	if err != nil {
		t.Fatal(err)
	}
	glyphs := text.AppendLazyGlyphs(nil, "\ue901", &text.GoTextFace{Source: source, Size: 24}, nil)
	if len(glyphs) == 0 || glyphs[0].GID == 0 || glyphs[0].ImageBounds.Empty() || !glyphs[0].Colored() {
		t.Fatal("closed/wiped stream lost the real colour bitmap glyph")
	}
	if supported, colored := source.GlyphSupport(glyphs[0].GID); !supported || !colored {
		t.Fatal("closed/wiped stream lost bitmap support data")
	}
	if resource.afterCloseCalls != 0 || resource.closeCalls != 1 {
		t.Fatalf("lazy bitmap metadata revisited the stream: %+v", fontStreamCounts(resource))
	}
}

func fontStreamCounts(f *trackedFontFile) map[string]int64 {
	return map[string]int64{"readBytes": f.bytesRead, "maxReadEnd": f.maxReadEnd, "readAt": int64(f.readAtCalls), "seek": int64(f.seekCalls), "close": int64(f.closeCalls), "afterClose": int64(f.afterCloseCalls)}
}
