package hosttouch

import "testing"

func TestEdgesAndMoveCoalescing(t *testing.T) {
	AppendTo(nil)
	Push(Event{ID: 3, Phase: Start, Contacts: 1, X: 10})
	Push(Event{ID: 3, Phase: Move, Contacts: 1, X: 20})
	Push(Event{ID: 3, Phase: Move, Contacts: 1, X: 30})
	Push(Event{ID: 3, Phase: End, X: 40})
	got := AppendTo(nil)
	if len(got) != 3 || got[0].Phase != Start || got[1].X != 30 || got[2].Phase != End || got[2].X != 40 {
		t.Fatalf("edges %v", got)
	}
	if len(AppendTo(nil)) != 0 {
		t.Fatal("queue not drained")
	}
}

func TestOverflowCancelsBeforeRemainingEdges(t *testing.T) {
	AppendTo(nil)
	for i := 0; i < 257; i++ {
		Push(Event{ID: i, Phase: Start, Contacts: 1})
	}
	got := AppendTo(nil)
	if len(got) != 2 || got[0].Phase != Cancel || got[1].ID != 256 {
		t.Fatalf("overflow %v", got)
	}
}

func TestMultipleContactsAndCancelStayOrdered(t *testing.T) {
	AppendTo(nil)
	for _, e := range []Event{{ID: 1, Phase: Start, Contacts: 1}, {ID: 2, Phase: Start, Contacts: 2}, {ID: 2, Phase: End, Contacts: 1}, {ID: 1, Phase: Cancel}} {
		Push(e)
	}
	got := AppendTo(nil)
	if len(got) != 4 || got[1].Contacts != 2 || got[2].Contacts != 1 || got[3].Phase != Cancel {
		t.Fatalf("contacts %v", got)
	}
}

func TestMovesPreserveTurnsAndOutAndBackDrag(t *testing.T) {
	AppendTo(nil)
	for _, e := range []Event{{ID: 1, Phase: Start, Contacts: 1}, {ID: 1, Phase: Move, Contacts: 1, X: 20}, {ID: 1, Phase: Move, Contacts: 1, X: 20, Y: 20}, {ID: 1, Phase: Move, Contacts: 1}, {ID: 1, Phase: End}} {
		Push(e)
	}
	got := AppendTo(nil)
	if len(got) != 5 {
		t.Fatalf("movement path became a tap: %v", got)
	}
}
