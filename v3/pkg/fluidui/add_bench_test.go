package fluidui

import (
	"fmt"
	"strconv"
	"testing"
)

// An app adds its widgets one at a time, and a chat keeps adding them, so what
// Add spends should not grow with the number of widgets already there.
func BenchmarkAddWidgets(b *testing.B) {
	for _, count := range []int{1000, 16000} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			ids := make([]string, count)
			for i := range ids {
				ids[i] = "label-" + strconv.Itoa(i)
			}
			b.ReportAllocs()
			for b.Loop() {
				ui := NewUI()
				for _, id := range ids {
					if err := ui.Add(&Widget{ID: id, Kind: LabelKind, Text: "Text"}); err != nil {
						b.Fatal(err)
					}
				}
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*count), "ns/widget")
		})
	}
}
