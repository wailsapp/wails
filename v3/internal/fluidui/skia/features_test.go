//go:build linux || darwin || windows

package skia

import (
	"testing"
	"unsafe"
)

// The code font is shaped with ligatures off; the features are passed to
// HarfBuzz as hb_feature_t, which is four 32-bit fields.
func TestCodeFontIsShapedWithoutLigatures(t *testing.T) {
	if size := unsafe.Sizeof(hbFeature{}); size != 16 {
		t.Fatalf("hbFeature is %d bytes, hb_feature_t is 16", size)
	}
	if !isCodeFont(fontKey{File: "builtin:ioskeley-mono-term-regular"}) || !isCodeFont(fontKey{File: "builtin:ioskeley-mono-term-semibold"}) {
		t.Fatal("the code font is not recognised")
	}
	if isCodeFont(fontKey{File: "/fonts/Inter.ttf"}) {
		t.Fatal("a text font was shaped as code")
	}
	tags := map[uint32]bool{}
	for _, f := range codeFeatures {
		if f.Value != 0 || f.Start != 0 || f.End != ^uint32(0) {
			t.Fatalf("feature %x does not turn off for the whole run: %+v", f.Tag, f)
		}
		tags[f.Tag] = true
	}
	if !tags[0x63616c74] || !tags[0x6c696761] {
		t.Fatal("calt and liga are not both off")
	}
}
