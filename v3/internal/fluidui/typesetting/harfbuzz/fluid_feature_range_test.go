package harfbuzz

import "testing"

func TestParseFeatureValueOutOfRange(t *testing.T) {
	if f, err := ParseFeature("aalt=4294967295"); err != nil || f.Value != 4294967295 {
		t.Errorf("largest value: got %d, %v", f.Value, err)
	}
	// 2^32+2 used to be cut to 2. A value that does not fit is not a value.
	if f, err := ParseFeature("aalt=4294967298"); err != nil || f.Value != 1 {
		t.Errorf("value over 32 bits: got %d, %v, want the default 1", f.Value, err)
	}
}

func TestParseFeatureIndicesStayPositive(t *testing.T) {
	f, err := ParseFeature("kern[4294967295:4294967295]")
	if err != nil || f.Start < 0 || f.End < f.Start {
		t.Errorf("got start %d end %d, %v", f.Start, f.End, err)
	}
}
