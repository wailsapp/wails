package fluidui

import (
	"fmt"
	"strconv"
	"testing"
)

func BenchmarkAccessibilityTree(b *testing.B) {
	for _, count := range []int{100, 1000} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			ui := NewUI()
			for i := 0; i < count; i++ {
				if err := ui.Add(&Widget{ID: strconv.Itoa(i), Kind: ButtonKind, Text: "Action", Bounds: Rect{W: 80, H: 30}}); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if len(ui.AccessibilityTree()) != count {
					b.Fatal("snapshot lost nodes")
				}
			}
		})
	}
}

// A list of clickable rows, each named by the text inside it, as AccessibilityTree
// reads it on every frame.
func BenchmarkAccessibilityTreeClickableRows(b *testing.B) {
	for _, count := range []int{100, 1000} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			ui := NewUI()
			for i := 0; i < count; i++ {
				id := strconv.Itoa(i)
				row := FlexRow(Text("Backups").ID("title"+id), Text("Every night").ID("sub"+id)).ID(id).OnClick(func() {})
				if err := ui.AddTree(row); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if len(ui.AccessibilityTree()) != 3*count {
					b.Fatal("snapshot lost nodes")
				}
			}
		})
	}
}
