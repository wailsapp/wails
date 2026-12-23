package animations

import "testing"

func TestValueOnChangeAndDerive(t *testing.T) {
	v := NewValue(10)
	var seen []float64
	stop := v.OnChange(func(next float64) { seen = append(seen, next) })
	v.Set(20)
	v.Set(20)
	if len(seen) != 1 || seen[0] != 20 {
		t.Fatalf("listener saw %v", seen)
	}
	d := v.Derive(func(next float64) float64 { return next * 2 })
	if d.Get() != 40 {
		t.Fatalf("derived = %v", d.Get())
	}
	v.Set(30)
	if d.Get() != 60 {
		t.Fatalf("derived after set = %v", d.Get())
	}
	stop()
	d.Stop()
	v.Set(40)
	if d.Get() != 60 {
		t.Fatalf("stopped derived changed to %v", d.Get())
	}
}

func TestSpringValueSettlesAndReportsChanges(t *testing.T) {
	s := NewSpringValue(0, SpringStiff())
	if !s.Settled() {
		t.Fatal("new spring value should be settled")
	}
	s.Set(100, 0)
	if !s.Step(.05) {
		t.Fatal("spring step did not report a change")
	}
	if value := s.Value().Get(); value <= 0 || value >= 100 {
		t.Fatalf("spring mid = %v", value)
	}
	for i := 0; i < 120 && !s.Settled(); i++ {
		s.Step(.05 + float64(i)/60)
	}
	if value := s.Value().Get(); value != 100 || !s.Settled() {
		t.Fatalf("spring settled value = %v settled=%v", value, s.Settled())
	}
}
