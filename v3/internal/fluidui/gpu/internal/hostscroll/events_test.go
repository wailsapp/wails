package hostscroll

import "testing"

func TestBoundariesOrderAndIndependentDrain(t *testing.T) {
	AppendTo(nil)
	events := []Event{{Phase: 1, Precise: true}, {DeltaY: 2.5, Phase: 4, Precise: true}, {Phase: 8, Precise: true}, {DeltaY: 1, MomentumPhase: 1, Precise: true}, {MomentumPhase: 8, Precise: true}}
	for _, event := range events {
		Push(event)
	}
	got := AppendTo(nil)
	if len(got) != len(events) {
		t.Fatal("lost zero-delta gesture boundaries")
	}
	for i, event := range got {
		if event != events[i] {
			t.Fatalf("event %d: %+v", i, event)
		}
	}
	Push(Event{DeltaY: 42})
	if got[0] != events[0] {
		t.Fatal("drained storage was reused")
	}
	if len(AppendTo(nil)) != 1 || len(AppendTo(nil)) != 0 {
		t.Fatal("drain replayed input")
	}
}

func TestOverflowCancelsLostGesture(t *testing.T) {
	AppendTo(nil)
	for i := 0; i < 257; i++ {
		Push(Event{DeltaY: 1, Phase: 4})
	}
	got := AppendTo(nil)
	if len(got) != 2 || got[0].Phase != 16 {
		t.Fatal("queue overflow must cancel the incomplete gesture")
	}
}
