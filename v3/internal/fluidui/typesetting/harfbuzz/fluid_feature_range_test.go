package harfbuzz

import (
	"math"
	"testing"
)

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

func TestParseFeatureIndexRanges(t *testing.T) {
	const max = math.MaxInt32
	for _, c := range []struct {
		in         string
		start, end int
	}{
		{"kern[3:5]", 3, 5},
		{"kern[3]", 3, 4},
		{"kern[2147483647:2147483647]", max, max},
		{"kern[2147483647]", max - 1, max},
		{"kern[0:4294967296]", 0, max},
		{"kern[0:99999999999999999999]", 0, max},
		{"kern[4294967296:]", max, FeatureGlobalEnd},
	} {
		f, err := ParseFeature(c.in)
		if err != nil || f.Start != c.start || f.End != c.end {
			t.Errorf("%s: got [%d, %d), %v, want [%d, %d)", c.in, f.Start, f.End, err, c.start, c.end)
		}
	}
}
