package fluiduidemo

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

func operationModel() *dynamicOperation {
	return &dynamicOperation{phase: "idle", shape: animations.NewSpringValue(0, animations.SpringStiff()), action: &fluidui.Widget{Flex: &fluidui.FlexStyle{}}, cancel: &fluidui.Widget{}, reset: &fluidui.Widget{}, caption: &fluidui.Widget{}}
}

func TestDynamicOperationStartCancelCompleteAndRestart(t *testing.T) {
	o := operationModel()
	o.sync()
	o.tick(10, false)
	o.activate(false)
	if o.phase != "running" || o.cancel.Disabled || !o.reset.Disabled {
		t.Fatal("job did not start")
	}
	o.activate(false) // Repeated activation must not restart a running job.
	o.tick(11.8, false)
	if o.progress < .49 || o.progress > .51 {
		t.Fatal("progress is not job time", o.progress)
	}
	if !o.action.Accessibility.Busy || !strings.Contains(o.action.Accessibility.Description, "50 percent") {
		t.Fatal("progress semantics missing", o.action.Accessibility)
	}
	o.cancelJob(false)
	if o.phase != "cancelled" || len(o.previews) != 0 || o.progress != 0 {
		t.Fatal("cancel retained partial result")
	}
	o.tick(12, false)
	o.activate(false)
	o.tick(15.7, false)
	if o.phase != "done" || len(o.previews) != 3 || o.action.Text != "Show result" {
		t.Fatal("missing retained previews", o.phase, o.previews)
	}
	o.activate(false)
	if o.revealed {
		t.Fatal("completion double-click revealed new action")
	}
	o.tick(16.2, false)
	o.activate(false)
	if !o.revealed || o.previews[0] != "cover-preview.png" {
		t.Fatal("result cannot be inspected")
	}
	if o.action.Accessibility.Busy || !strings.Contains(o.action.Accessibility.Description, "thumbnail-preview.png") {
		t.Fatal("preview semantics missing", o.action.Accessibility)
	}
	o.resetJob(false)
	if o.phase != "idle" || len(o.previews) != 0 || o.revealed {
		t.Fatal("reset did not clear result")
	}
	o.activate(false)
	if o.phase != "running" {
		t.Fatal("cannot restart")
	}
}

func TestDynamicOperationIdleAndReducedMotion(t *testing.T) {
	o := operationModel()
	o.sync()
	if o.tick(1, false) || o.tick(2, false) {
		t.Fatal("idle job requests frames")
	}
	o.activate(true)
	if !o.shape.Settled() || o.shape.Value().Get() != 1 {
		t.Fatal("reduced motion did not snap shape")
	}
	o.tick(3, true)
	if o.phase != "running" || o.progress <= 0 || o.progress >= 1 {
		t.Fatal("reduced motion skipped meaningful work")
	}
	o.tick(6, true)
	if o.phase != "done" || !o.shape.Settled() {
		t.Fatal("reduced motion completion did not snap")
	}
	if o.tick(7, true) {
		t.Fatal("completed result requests idle frames")
	}
	o.resetJob(false)
	for frame := 0; frame < 240; frame++ {
		o.tick(7+float64(frame)/60, false)
	}
	if !o.shape.Settled() || o.tick(20, false) {
		t.Fatal("reset spring never rests")
	}
}

func TestDynamicOperationKeepsNativeIdentityAndFocus(t *testing.T) {
	d := &Demo{UI: fluidui.NewUI()}
	example := dynamicOperationExample(d)
	if example.pending() {
		t.Fatal("idle example keeps scheduler awake")
	}
	if err := d.UI.AddTree(example.element); err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 350, H: 280}); err != nil {
		t.Fatal(err)
	}
	action, _ := d.UI.Lookup("dynamic-operation-action")
	initial := action.Bounds
	if err := d.UI.Focus(action.ID); err != nil {
		t.Fatal(err)
	}
	example.tick(10)
	d.UI.KeyDown(fluidui.KeyEnter, false)
	example.tick(11)
	if !example.pending() {
		t.Fatal("running operation lost scheduler")
	}
	d.UI.Layout(fluidui.Rect{W: 350, H: 280})
	retained, _ := d.UI.Lookup(action.ID)
	if retained != action || d.UI.Focused() != action.ID {
		t.Fatal("morph replaced native control or focus")
	}
	if action.Bounds.H <= initial.H || action.Bounds.W <= initial.W || action.Bounds.X != initial.X || action.Bounds.Y != initial.Y {
		t.Fatal("outer action did not evolve in place", initial, action.Bounds)
	}
	cancel, _ := d.UI.Lookup("dynamic-operation-cancel")
	if cancel.Disabled {
		t.Fatal("running job cannot be cancelled")
	}
	d.UI.Focus(cancel.ID)
	d.UI.KeyDown(fluidui.KeyEnter, false)
	if d.UI.Focused() != action.ID {
		t.Fatal("cancel stranded focus on disabled control")
	}
}

func TestDynamicOperationStartsFromCurrentHostClockAfterIdle(t *testing.T) {
	d := &Demo{UI: fluidui.NewUI()}
	example := dynamicOperationExample(d)
	if err := d.UI.AddTree(example.element); err != nil {
		t.Fatal(err)
	}
	example.tick(1)
	d.UI.AnimationTime = 100
	d.UI.Focus("dynamic-operation-action")
	d.UI.KeyDown(fluidui.KeyEnter, false)
	example.tick(100)
	action, _ := d.UI.Lookup("dynamic-operation-action")
	if action.Text != "Preparing sample 1 of 3" {
		t.Fatal("new job used stale idle clock", action.Text)
	}
	example.tick(103.7)
	d.UI.AnimationTime = 200
	d.UI.KeyDown(fluidui.KeyEnter, false)
	if action.Text != "Three previews ready" {
		t.Fatal("result activation used stale idle clock", action.Text)
	}
	example.tick(201)
	d.UI.AnimationTime = 300
	d.UI.Focus("dynamic-operation-reset")
	d.UI.KeyDown(fluidui.KeyEnter, false)
	example.tick(300)
	if action.Flex.Height.Value <= 48 {
		t.Fatal("reset skipped shape animation after idle")
	}
	example.tick(301)
	if action.Flex.Height.Value != 48 {
		t.Fatal("reset did not settle")
	}
}

func TestDynamicOperationRevealsGrowingFocusedBody(t *testing.T) {
	d := &Demo{UI: fluidui.NewUI()}
	example := dynamicOperationExample(d)
	content := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column}, fluidui.NewText("", fluidui.TextProps{}).ID("operation-test-spacer").WithHeight(fluidui.Px(200)), example.element).ID("operation-test-content")
	scroll := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, content).ID("operation-test-scroll").WithBounds(fluidui.Rect{W: 350, H: 220})
	if err := d.UI.AddTree(scroll); err != nil {
		t.Fatal(err)
	}
	viewport := fluidui.Rect{W: 350, H: 220}
	d.UI.Layout(viewport)
	focuses := 0
	d.UI.OnEvent = func(event fluidui.Event) {
		if event.Type == fluidui.Focus && event.ID == "dynamic-operation-action" {
			focuses++
		}
	}
	d.UI.Focus("dynamic-operation-action")
	d.UI.KeyDown(fluidui.KeyEnter, false)
	for frame := 0; frame < 300; frame++ {
		now := float64(frame) / 60
		d.UI.AnimationTime = now
		if frame == 250 {
			d.UI.KeyDown(fluidui.KeyEnter, false)
		}
		example.tick(now)
		d.UI.Layout(viewport)
	}
	bounds, _ := d.UI.Bounds("dynamic-operation-action")
	if bounds.Y < 0 || bounds.Y+bounds.H > viewport.H+1 {
		t.Fatal("growing focused result clipped", bounds)
	}
	if focuses != 1 || d.UI.Focused() != "dynamic-operation-action" {
		t.Fatal("reveal changed native focus", focuses, d.UI.Focused())
	}
}
