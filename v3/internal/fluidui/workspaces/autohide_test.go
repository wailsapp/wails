package workspaces

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAutoHideGivesTheMiddleTheSide(t *testing.T) {
	_, w, _ := fixture(t)
	before := frame(t, w, "canvas")
	panel := content(t, w, "properties")
	if err := w.SetAutoHide("properties", true); err != nil {
		t.Fatal(err)
	}
	if !w.AutoHide("properties") || w.AutoHide("library") {
		t.Fatal("auto-hide is on the wrong panel")
	}
	after := frame(t, w, "canvas")
	if after.W <= before.W+200 {
		t.Fatalf("the middle did not take the column: %+v, was %+v", after, before)
	}
	if got := content(t, w, "properties"); got != panel {
		t.Fatalf("the panel's content would be laid out again: %+v, was %+v", got, panel)
	}
}

func TestAutoHideRoundTripsThroughTheSnapshot(t *testing.T) {
	_, w, _ := fixture(t)
	if err := w.SetAutoHide("library", true); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(w.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"autoHide":true`) {
		t.Fatalf("not saved: %s", data)
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	_, fresh, _ := fixture(t)
	if err := fresh.Restore(s); err != nil {
		t.Fatal(err)
	}
	if !fresh.AutoHide("library") {
		t.Fatal("not restored")
	}
}

func TestAutoHideSurvivesWhatTheDockReportsBack(t *testing.T) {
	_, w, _ := fixture(t)
	if err := w.dock.SetAutoHide("library", true); err != nil {
		t.Fatal(err)
	}
	if !w.AutoHide("library") {
		t.Fatal("the state did not hear of it, as it does from the panel's menu")
	}
	if err := w.dock.ResizeSplit(w.dock.Layout().Root.ID, .3); err != nil {
		t.Fatal(err)
	}
	if !w.AutoHide("library") {
		t.Fatal("another change lost it")
	}
}

func TestAutoHideSnapshotsSavedBeforeItLoadWithItOff(t *testing.T) {
	_, w, _ := fixture(t)
	data, err := json.Marshal(w.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "autoHide") {
		t.Fatalf("off is written down: %s", data)
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	if err := w.Restore(s); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"library", "canvas", "properties"} {
		if w.AutoHide(id) {
			t.Fatalf("%s is on", id)
		}
	}
}

func TestAutoHideRefusesASplit(t *testing.T) {
	_, w, _ := fixture(t)
	s := w.Snapshot()
	s.Root.AutoHide = true
	if err := w.Restore(s); err == nil {
		t.Fatal("a split took auto-hide")
	}
}

func TestAutoHideRefusesAFloat(t *testing.T) {
	_, w, _ := fixture(t)
	if err := w.Float("library", content(t, w, "canvas")); err != nil {
		t.Fatal(err)
	}
	if err := w.SetAutoHide("library", true); err == nil {
		t.Fatal("a float took auto-hide")
	}
}

func TestAutoHideKeptByAHiddenPanelsGroup(t *testing.T) {
	_, w, _ := fixture(t)
	if err := w.SetAutoHide("library", true); err != nil {
		t.Fatal(err)
	}
	if err := w.SetVisible("library", false); err != nil {
		t.Fatal(err)
	}
	if err := w.SetVisible("library", true); err != nil {
		t.Fatal(err)
	}
	if !w.AutoHide("library") {
		t.Fatal("closing and reopening lost it")
	}
}
