package fluidui

import (
	"fmt"
	"testing"
)

func BenchmarkWidgetAncestorWalk(b *testing.B) {
	b.Run("shallow", func(b *testing.B) { benchmarkWidgetAncestorWalk(b, 0, 2) })
	b.Run("deep", func(b *testing.B) { benchmarkWidgetAncestorWalk(b, 3000, 8) })
}

func benchmarkWidgetAncestorWalk(b *testing.B, unrelated, depth int) {
	app := NewUI()
	for i := 0; i < unrelated; i++ {
		if err := app.Add(&Widget{ID: fmt.Sprintf("unrelated-registry-entry-%04d", i), Kind: ButtonKind}); err != nil {
			b.Fatal(err)
		}
	}
	var leaf *Widget
	parent := ""
	for i := 0; i < depth; i++ {
		leaf = &Widget{ID: fmt.Sprintf("application::workspace::panel::group-%d", i), Parent: parent, Kind: FlexKind, Bounds: Rect{X: 1, Y: 1, W: 100, H: 100}}
		if err := app.Add(leaf); err != nil {
			b.Fatal(err)
		}
		parent = leaf.ID
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = app.worldBounds(leaf)
		_ = app.visible(leaf)
		_ = app.enabled(leaf)
	}
}
