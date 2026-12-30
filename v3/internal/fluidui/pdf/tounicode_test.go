package pdf

import (
	"fmt"
	"maps"
	"testing"
)

func TestParseToUnicodeBFChar(t *testing.T) {
	for name, tc := range map[string]struct {
		cmap string
		want map[int]string
	}{
		"one-byte codes": {"2 beginbfchar\n<92> <2019>\n<96> <2013>\nendbfchar", map[int]string{0x92: "’", 0x96: "–"}},
		"two-byte codes": {"1 beginbfchar\n<0003> <0041>\nendbfchar", map[int]string{3: "A"}},
		"ligature":       {"1 beginbfchar <0C> <00660069> endbfchar", map[int]string{12: "fi"}},
	} {
		t.Run(name, func(t *testing.T) {
			got := map[int]string{}
			parseToUnicode([]byte(tc.cmap), got)
			if !maps.Equal(got, tc.want) {
				t.Fatalf("got %+q, want %+q", fmt.Sprint(got), fmt.Sprint(tc.want))
			}
		})
	}
}
