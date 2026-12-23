package atspi

import (
	"testing"

	components "github.com/wailsapp/wails/v3/internal/templates/fluid-components/gallery"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func galleryNativeNodes(b *testing.B) []fluidui.AccessibilityNode {
	b.Helper()
	demo, err := components.New(false)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(demo.Close)
	if err := demo.UI.Layout(fluidui.Rect{W: 1200, H: 800}); err != nil {
		b.Fatal(err)
	}
	return demo.UI.AccessibilityTree()
}

// Use the complete gallery's detached snapshot for native diff work, independently
// of UI layout, snapshot construction and D-Bus transport.
func BenchmarkGalleryUnchangedNativeDiff(b *testing.B) {
	entries, order, err := buildSnapshot(galleryNativeNodes(b), Options{Geometry: Geometry{Width: 1200, Height: 800, Scale: 1}})
	if err != nil {
		b.Fatal(err)
	}
	adapter := &Adapter{entries: entries, order: order}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := adapter.emitChanges(entries, entries, order); err != nil {
			b.Fatal(err)
		}
	}
}

// Includes validation, detached node clones, hierarchy construction and storage.
func BenchmarkGalleryNativeSnapshot(b *testing.B) {
	nodes := galleryNativeNodes(b)
	options := Options{Geometry: Geometry{Width: 1200, Height: 800, Scale: 1}}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, err := buildSnapshot(nodes, options); err != nil {
			b.Fatal(err)
		}
	}
}
