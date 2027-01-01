package fluidui

import (
	"fmt"
	"testing"
	"unsafe"
)

var parentLookupBenchmarkResult *Widget

// Every operation walks eight live registry links, across a widget population
// large enough to expose the extra cache object rather than one hot link.
func BenchmarkParentLookupWalk(b *testing.B) {
	for _, leaves := range []int{128, 2048} {
		b.Run(fmt.Sprint(leaves), func(b *testing.B) {
			app := NewUI()
			starts := make([]*Widget, leaves)
			for branch := range leaves {
				parent := ""
				for depth := range 8 {
					w := &Widget{ID: fmt.Sprintf("branch-%d-%d", branch, depth), Parent: parent, Kind: FlexKind}
					if err := app.Add(w); err != nil {
						b.Fatal(err)
					}
					starts[branch] = w
					parent = w.ID
				}
			}
			for _, w := range starts {
				for p := w; p != nil; p = app.parentOf(p) {
				}
			}
			b.ReportMetric(float64(unsafe.Sizeof(Widget{})), "widget-bytes")
			b.ReportAllocs()
			b.ResetTimer()
			var result *Widget
			for i := 0; i < b.N; i++ {
				for p := starts[(i*97)%len(starts)]; p != nil; p = app.parentOf(p) {
					result = p
				}
			}
			parentLookupBenchmarkResult = result
		})
	}
}
