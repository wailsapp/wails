package fluidui

import "testing"

func TestRemovalObserversFollowIncarnations(t *testing.T) {
	view := NewUI()
	w := &Widget{ID: "label", Kind: TextKind}
	if err := view.Add(w); err != nil {
		t.Fatal(err)
	}
	calls := 0
	cancel, err := view.OnRemove("label", func() { t.Fatal("cancelled callback ran") })
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	cancel()
	_, err = view.OnRemove("label", func() {
		calls++
		if _, found := view.Lookup("label"); found {
			t.Fatal("callback preceded removal")
		}
		if err := view.Add(w); err != nil {
			t.Fatal(err)
		}
		if _, err := view.OnRemove("label", func() { calls++ }); err != nil {
			t.Fatal(err)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := view.Remove("label"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("first removal: %d", calls)
	}
	if err := view.Remove("label"); err != nil {
		t.Fatal(err)
	}
	if calls != 2 || len(view.removalObservers) != 0 {
		t.Fatalf("reinserted widget: %d callbacks, %d subscriptions", calls, len(view.removalObservers))
	}
}

func TestFailedReplacementPreservesRemovalObserver(t *testing.T) {
	view := NewUI()
	if err := view.AddWidgets(&Widget{ID: "label", Kind: TextKind}, &Widget{ID: "other", Kind: TextKind}); err != nil {
		t.Fatal(err)
	}
	calls := 0
	if _, err := view.OnRemove("label", func() { calls++ }); err != nil {
		t.Fatal(err)
	}
	if err := view.Replace("label", &Widget{ID: "other", Kind: TextKind}); err == nil {
		t.Fatal("duplicate replacement accepted")
	}
	if calls != 0 {
		t.Fatal("failed edit disposed subscription")
	}
	if err := view.Replace("label", &Widget{ID: "label", Kind: TextKind}); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("successful edit: %d callbacks", calls)
	}
}

func TestRemovalObserverReinsertionFollowsComponentCleanup(t *testing.T) {
	view := NewUI()
	w := &Widget{ID: "label", Kind: TextKind, Text: "old"}
	w.component = &componentHooks{removed: func(_ *UI, old *Widget) { old.Text = "disposed" }}
	if err := view.Add(w); err != nil {
		t.Fatal(err)
	}
	if _, err := view.OnRemove("label", func() {
		if w.Text != "disposed" {
			t.Fatal("observer ran before old component cleanup")
		}
		if err := view.Add(w); err != nil {
			t.Fatal(err)
		}
		w.Text = "new"
	}); err != nil {
		t.Fatal(err)
	}
	if err := view.Remove("label"); err != nil {
		t.Fatal(err)
	}
	if w.Text != "new" {
		t.Fatalf("cleanup changed reinserted component: %s", w.Text)
	}
}
