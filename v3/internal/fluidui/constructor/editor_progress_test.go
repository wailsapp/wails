package constructor

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func progressEditor(t *testing.T) *Editor {
	t.Helper()
	return canvasEditor(t, fluidui.Rect{W: 1280, H: 800})
}

func TestTheProgressLineComesAndGoes(t *testing.T) {
	e := progressEditor(t)
	start := time.Now()
	if e.followProgress(start) {
		t.Fatal("it moves with nothing being made")
	}
	e.console.job = &fakeJob{}
	e.console.kind = BuildJob
	if !e.followProgress(start) {
		t.Fatal("it is still during a build")
	}
	e.console.job = nil
	e.console.banner.kind = resultBanner
	finish := start.Add(time.Second)
	if !e.followProgress(finish) {
		t.Fatal("it did not mark the build finishing")
	}
	if e.progress.end != progressGood {
		t.Fatalf("a result ended as %v", e.progress.end)
	}
	if e.followProgress(finish.Add(time.Second)) {
		t.Fatal("it never stopped asking for frames")
	}
}

func TestTheProgressLineSaysSoWhenABuildFails(t *testing.T) {
	e := progressEditor(t)
	e.console.job = &fakeJob{}
	e.console.kind = BuildJob
	now := time.Now()
	e.followProgress(now)
	e.console.job = nil
	e.console.headline = "Build failed: exit status 1"
	e.followProgress(now.Add(time.Second))
	if e.progress.end != progressBad {
		t.Fatalf("it ended as %v", e.progress.end)
	}
}

func TestAStoppedCommandEndsQuietly(t *testing.T) {
	e := progressEditor(t)
	e.console.job = &fakeJob{}
	e.console.kind = BuildJob
	now := time.Now()
	e.followProgress(now)
	e.console.job = nil
	e.console.headline = "Stopped"
	e.followProgress(now.Add(time.Second))
	if e.progress.end != progressNone || e.progress.moving(now.Add(time.Second), false) {
		t.Fatalf("stopping made a moment of it: %v", e.progress.end)
	}
}

func TestARunningApplicationIsNotProgress(t *testing.T) {
	e := progressEditor(t)
	e.console.job = &fakeJob{}
	e.console.kind = RunJob
	e.console.headline = "Running"
	if e.making() {
		t.Fatal("an application that is running is still being made")
	}
	e.console.headline = "Building"
	if !e.making() {
		t.Fatal("a Run that is compiling is not being made")
	}
}

func TestReducedMotionAsksForNoFrames(t *testing.T) {
	e := progressEditor(t)
	e.UI.ReducedMotion = true
	e.console.job = &fakeJob{}
	e.console.kind = BuildJob
	now := time.Now()
	if !e.followProgress(now) {
		t.Fatal("the line appearing did not ask to be drawn")
	}
	if e.followProgress(now.Add(time.Second)) {
		t.Fatal("a still line asked for frames")
	}
	if !e.progress.busy {
		t.Fatal("it lost track of the build")
	}
	e.console.job = nil
	if !e.followProgress(now.Add(2 * time.Second)) {
		t.Fatal("the line going did not ask to be drawn")
	}
}

func TestTheCometLeavesTheBar(t *testing.T) {
	if got := progressHead(0); got != 0 {
		t.Fatalf("it starts at %v", got)
	}
	if got := progressHead(progressPeriod * .999); got < 1 {
		t.Fatalf("it stops short at %v", got)
	}
	for k := 0.; k < 1.2; k += .1 {
		if progressHead(k+.01) < progressHead(k) && k < progressPeriod-.1 {
			t.Fatalf("it went backwards at %v", k)
		}
	}
}
