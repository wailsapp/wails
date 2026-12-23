package updates

import "testing"

func TestModesProduceIdenticalRetainedState(t *testing.T) {
	a, err := New("imperative")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := New("reactive")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	for tick := range 300 {
		for _, w := range []*Workload{a, b} {
			w.Step(tick, false)
			if err := w.Layout(); err != nil {
				t.Fatal(err)
			}
		}
		ac, err := a.Checksum()
		if err != nil {
			t.Fatal(err)
		}
		bc, err := b.Checksum()
		if err != nil {
			t.Fatal(err)
		}
		if ac != bc {
			t.Fatalf("tick %d differs: %x != %x", tick, ac, bc)
		}
	}
	for _, w := range []*Workload{a, b} {
		if w.Invalidations != 300*Changes {
			t.Fatalf("invalidations=%d", w.Invalidations)
		}
		w.Step(300, true)
		if w.Invalidations != 300*Changes {
			t.Fatal("equal writes invalidated the frame")
		}
	}
}

func BenchmarkUpdates(b *testing.B)           { benchmark(b, false) }
func BenchmarkUpdatesWithLayout(b *testing.B) { benchmark(b, true) }

func benchmark(b *testing.B, layout bool) {
	for _, mode := range []string{"imperative", "reactive"} {
		for _, workload := range []string{"sparse", "equal"} {
			b.Run(mode+"/"+workload, func(b *testing.B) {
				w, err := New(mode)
				if err != nil {
					b.Fatal(err)
				}
				defer w.Close()
				b.ReportAllocs()
				b.ResetTimer()
				for i := range b.N {
					w.Step(i, workload == "equal")
					if layout {
						if err := w.Layout(); err != nil {
							b.Fatal(err)
						}
					}
				}
				b.StopTimer()
				if _, err := w.Checksum(); err != nil {
					b.Fatal(err)
				}
				b.ReportMetric(float64(w.Invalidations)/float64(b.N), "invalidations/op")
			})
		}
	}
}
