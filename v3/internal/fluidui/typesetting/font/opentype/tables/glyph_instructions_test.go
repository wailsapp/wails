package tables

import (
	"testing"
)

func TestSimpleGlyphInstructionsDoNotAliasSource(t *testing.T) {
	// One contour, one on-curve point at (0,0), three instruction bytes.
	src := []byte{
		0x00, 0x01, // numberOfContours = 1
		0x00, 0x00, 0x00, 0x00, 0x00, 0x0A, 0x00, 0x0A, // bbox
		0x00, 0x00, // endPtsOfContours = [0]
		0x00, 0x03, // instructionLength = 3
		0x01, 0x02, 0x03, // instructions
		0x31, // flag: on-curve, x/y same, no coordinate bytes
	}
	glyph, _, err := ParseGlyph(src)
	if err != nil {
		t.Fatal(err)
	}
	sg, ok := glyph.Data.(SimpleGlyph)
	if !ok {
		t.Fatalf("expected SimpleGlyph, got %T", glyph.Data)
	}
	if got := sg.Instructions; len(got) != 3 || got[0] != 0x01 {
		t.Fatalf("unexpected instructions: %v", got)
	}
	src[14] = 0xFF
	if sg.Instructions[0] != 0x01 {
		t.Fatal("instructions alias the source buffer")
	}
}
