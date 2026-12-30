package constructor

import (
	"testing"
	"time"
)

func TestTheStageHighlightTravelsAndArrives(t *testing.T) {
	e := consoleEditor(t)
	e.pill = stagePill{}
	now := time.Now()
	e.tickStagePill(now)
	from, ok := e.stagePillGoal()
	if !ok {
		t.Fatal("no stages")
	}
	if e.pill.left != from.X {
		t.Fatalf("it starts at %v, over a tab at %v", e.pill.left, from.X)
	}
	e.stage = stageCode
	if e.pill.heading == e.stage {
		e.stage = stageDeploy
	}
	e.Layout(e.bounds)
	to, _ := e.stagePillGoal()
	if e.tickStagePill(now); e.pill.left != from.X {
		t.Fatalf("it jumped to %v", e.pill.left)
	}
	stretched := false
	for i := 1; i < 240 && e.pill.moving; i++ {
		now = now.Add(time.Second / 120)
		if !e.tickStagePill(now) {
			t.Fatal("it stopped asking for frames on the way")
		}
		stretched = stretched || e.pill.right-e.pill.left > max(from.W, to.W)+4
	}
	if e.pill.moving {
		t.Fatal("it never arrived")
	}
	if e.pill.left != to.X || e.pill.right != to.X+to.W {
		t.Fatalf("it stopped at %v to %v, not over %v", e.pill.left, e.pill.right, to)
	}
	if !stretched {
		t.Fatal("it did not stretch on the way")
	}
	if e.tickStagePill(now) {
		t.Fatal("at rest it still asks for frames")
	}
}

func TestLayoutMovesTheStageHighlightAtOnce(t *testing.T) {
	e := consoleEditor(t)
	e.pill = stagePill{}
	e.tickStagePill(time.Now())
	if _, ok := e.stagePillGoal(); !ok {
		t.Fatal("no stages")
	}
	e.pill.left -= 100
	if e.tickStagePill(time.Now()) {
		t.Fatal("a layout change was animated")
	}
	if goal, _ := e.stagePillGoal(); e.pill.left != goal.X {
		t.Fatalf("it stayed at %v", e.pill.left)
	}
}

func TestTheStageHighlightDoesNotMoveWhenMotionIsOff(t *testing.T) {
	e := consoleEditor(t)
	e.UI.ReducedMotion = true
	now := time.Now()
	e.tickStagePill(now)
	if _, ok := e.stagePillGoal(); !ok {
		t.Fatal("no stages")
	}
	e.stage = stageDeploy
	e.Layout(e.bounds)
	if e.tickStagePill(now) {
		t.Fatal("it animated with motion off")
	}
	if goal, _ := e.stagePillGoal(); e.pill.left != goal.X {
		t.Fatalf("it is at %v, not %v", e.pill.left, goal.X)
	}
}
