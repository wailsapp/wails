package main

import (
	"fmt"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const exerciseFrames = 120

// motionExercise sends events to the real UI state machine. Logical viewport
// changes exercise layout and renderer replacement without moving the OS window.
type motionExercise struct {
	tick, width, height           int
	originalWidth, originalHeight int
	x, startY, endY               float64
	cardY                         float64
	startTime                     float64
	shape                         string
	completed                     []string
}

func newMotionExercise(width, height int) *motionExercise {
	return &motionExercise{width: width, height: height, originalWidth: width, originalHeight: height}
}

func clickMotion(app *fluidui.UI, id string) error {
	b, ok := app.Bounds(id)
	if !ok || b.W <= 0 || b.H <= 0 {
		return fmt.Errorf("exercise cannot reach %s", id)
	}
	x, y := b.X+b.W/2, b.Y+b.H/2
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	return nil
}

func (e *motionExercise) step(d *gallery.MotionDemo) error {
	e.tick++
	app := d.UI
	switch e.tick {
	case 1:
		if !d.Playing {
			if err := clickMotion(app, "motion-play"); err != nil {
				return err
			}
		}
		if !d.Playing {
			return fmt.Errorf("exercise play did not start playback")
		}
	case 5:
		e.shape = d.Field.Shape
		source, ok := app.Bounds("motion-" + e.shape)
		targetID := "motion-wails"
		if e.shape == "wails" {
			targetID = "motion-helix"
		}
		target, targetOK := app.Bounds(targetID)
		if !ok || !targetOK {
			return fmt.Errorf("exercise study cards are missing")
		}
		e.x, e.startY, e.endY, e.cardY = source.X+source.W/2, source.Y+source.H/2, target.Y+target.H-10, source.Y
		if e.shape == "wails" {
			e.endY = target.Y + 10
		}
		app.PointerDown(e.x, e.startY)
	case 26:
		event, active := app.DragState()
		if !active || !event.Accepted {
			return fmt.Errorf("exercise study drag was not accepted")
		}
		app.PointerUp(e.x, e.endY)
		moved, _ := app.Bounds("motion-" + e.shape)
		if _, active := app.DragState(); active || moved.Y == e.cardY || d.Field.Shape != e.shape {
			return fmt.Errorf("exercise study reorder failed or changed the selected scene")
		}
		e.completed = append(e.completed, "playing study drag and reorder")
	case 30:
		before := d.Theme.Dark
		if err := clickMotion(app, "motion-theme"); err != nil {
			return err
		}
		if d.Theme.Dark == before {
			return fmt.Errorf("exercise theme toggle had no effect")
		}
		e.completed = append(e.completed, "theme toggle")
	case 35:
		if err := clickMotion(app, "motion-play"); err != nil {
			return err
		}
		if d.Playing {
			return fmt.Errorf("exercise pause did not stop playback")
		}
		e.startTime = d.Field.Time
	case 60:
		if d.Field.Time != e.startTime {
			return fmt.Errorf("exercise paused playhead advanced")
		}
		if err := clickMotion(app, "motion-play"); err != nil {
			return err
		}
		if !d.Playing {
			return fmt.Errorf("exercise play did not resume playback")
		}
	case 65:
		if d.Field.Time == e.startTime {
			return fmt.Errorf("exercise resumed playback did not advance")
		}
		if err := clickMotion(app, "motion-play"); err != nil {
			return err
		}
		if d.Playing {
			return fmt.Errorf("exercise pause failed after playback")
		}
		e.completed = append(e.completed, "playback and pause")
	case 70:
		e.width, e.height = 420, 800
	case 85:
		if app.Viewport.W != 420 || app.Viewport.H != 800 {
			return fmt.Errorf("exercise narrow viewport did not commit: %+v", app.Viewport)
		}
		e.completed = append(e.completed, "narrow logical viewport")
	case 90:
		e.width, e.height = e.originalWidth, e.originalHeight
	case 110:
		if app.Viewport.W != float64(e.width) || app.Viewport.H != float64(e.height) {
			return fmt.Errorf("exercise original viewport did not restore: %+v", app.Viewport)
		}
		e.completed = append(e.completed, "restored logical viewport")
	}
	if e.tick >= 6 && e.tick <= 25 {
		t := float64(e.tick-5) / 20
		app.PointerMove(e.x, e.startY+(e.endY-e.startY)*t)
	}
	return nil
}
