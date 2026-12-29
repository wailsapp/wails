package gpudraw

import "testing"

// Measure a new renderer with bundled fonts already parsed. No driver work
// happens until the first draw.
func BenchmarkOpenRenderer(b *testing.B) {
	backend, err := New(800, 600, 1, "")
	if err != nil {
		b.Fatal(err)
	}
	backend.Close()
	b.ReportAllocs()
	for b.Loop() {
		backend, err := New(800, 600, 1, "")
		if err != nil {
			b.Fatal(err)
		}
		backend.Close()
	}
}

func TestWindowShadersHaveIndependentLifetimes(t *testing.T) {
	PrepareWindowShaders()
	first, err := New(800, 600, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := New(800, 600, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if first.shared.shape == second.shared.shape || first.shared.texture == second.shared.texture {
		t.Fatal("window renderers share a disposable shader")
	}
	first.Close()
	second.shared.shape.Deallocate()
	second.shared.texture.Deallocate()
}
