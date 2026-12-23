package fluidui

import (
	"image/color"
	"reflect"
	"testing"
)

type motionPolicyLines struct {
	*recordingGPU
	points [][][2]float64
}

func (g *motionPolicyLines) Line(points [][2]float64, width float64, ink color.Color) {
	g.points = append(g.points, append([][2]float64(nil), points...))
	g.recordingGPU.Line(points, width, ink)
}

func TestFlowAnimationHonorsGlobalMotionAndIdle(t *testing.T) {
	props := flowTestProps()
	view, graph, gpu, renderer := newFlowTest(t, props, 800, 500)
	lines := &motionPolicyLines{recordingGPU: gpu}
	renderer.gpu = lines
	graph.step(view, graph.Root())
	if !view.HasPendingTimers() {
		t.Fatal("animated edges lost timer")
	}
	view.AnimationTime = 0
	view.Draw(renderer)
	first := lines.points
	lines.points = nil
	view.AnimationTime = 1
	view.Draw(renderer)
	if reflect.DeepEqual(first, lines.points) {
		t.Fatal("normal animated dashes did not advance")
	}
	view.ReducedMotion = true
	if graph.step(view, graph.Root()) || view.HasPendingTimers() {
		t.Fatal("reduced-motion flow keeps animated timers")
	}
	lines.points = nil
	view.AnimationTime = 2
	view.Draw(renderer)
	first = lines.points
	lines.points = nil
	view.AnimationTime = 3
	view.Draw(renderer)
	if !reflect.DeepEqual(first, lines.points) {
		t.Fatal("reduced-motion dash geometry keeps moving")
	}
	view.ReducedMotion = false
	graph.options.Edges[1].Animated = false
	if graph.step(view, graph.Root()) || view.HasPendingTimers() {
		t.Fatal("static flow keeps host awake")
	}
	graph.options.Edges[1].Animated = true
	graph.Root().Hidden = true
	if graph.step(view, graph.Root()) || view.HasPendingTimers() {
		t.Fatal("hidden flow keeps host awake")
	}
}
