package fluidui

import (
	"math"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

func addToolCall(t *testing.T, props ToolCallProps) (*UI, *ToolCall) {
	t.Helper()
	ui := NewUI()
	r, _ := newFillRecorder(t, NeutralLight())
	ui.MeasureWidget = r.MeasureWidget
	var call *ToolCall
	if err := ui.AddTree(idFlexColumn("timeline", idNewToolCall("call", props).Into(&call)).Size(480, 600)); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 480, H: 600}); err != nil {
		t.Fatal(err)
	}
	return ui, call
}

func TestToolCallValidation(t *testing.T) {
	for name, element := range map[string]Element{
		"empty ID":       idNewToolCall("", ToolCallProps{Name: "Bash"}),
		"no name":        idNewToolCall("call", ToolCallProps{Name: " "}),
		"unknown status": idNewToolCall("call", ToolCallProps{Name: "Bash", Status: "paused"}),
		"input language": idNewToolCall("call", ToolCallProps{Name: "Bash", InputLanguage: "cobol"}),
		"output":         idNewToolCall("call", ToolCallProps{Name: "Bash", OutputLanguage: "cobol"}),
	} {
		if element.Err() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if call := idNewToolCall("call", ToolCallProps{Name: "Bash"}); call.Err() != nil {
		t.Fatal(call.Err())
	}
}

func TestToolCallClosedIsOneCompactRow(t *testing.T) {
	ui, call := addToolCall(t, ToolCallProps{Name: "Bash", Summary: strings.Repeat("go test ./pkg/fluidui/... ", 20), Input: "{}", Output: "ok"})
	root, _ := ui.Bounds("call")
	header, _ := ui.Bounds("call::header")
	if header.H != 32 || root.H != 32 || root.W != 480 {
		t.Fatalf("root %+v header %+v: a closed call is one 32px row", root, header)
	}
	summary, _ := ui.Bounds("call::summary")
	chevron, _ := ui.Bounds("call::chevron")
	name, _ := ui.Bounds("call::name")
	nameWidget, _ := ui.Lookup("call::name")
	if natural, _ := ui.MeasureWidget(nameWidget); name.W < natural-.5 {
		t.Fatalf("the name is %v wide: a long summary squeezed it", name.W)
	}
	if summary.X <= name.X+name.W-1 || summary.X+summary.W > chevron.X || chevron.X+chevron.W > root.X+root.W-10 {
		t.Fatalf("name %+v summary %+v chevron %+v: a long summary must be cut short before the chevron", name, summary, chevron)
	}
	if ui.Visible("call::input") || ui.Visible("call::output") {
		t.Fatal("closed, the blocks show")
	}
	if !ui.Visible("call::spinner") || ui.Visible("call::status") {
		t.Fatal("a running call shows a spinner, and no check or cross")
	}
	call.SetStatus(ToolCallFailed)
	if ui.Visible("call::spinner") || !ui.Visible("call::status") || call.Status() != ToolCallFailed {
		t.Fatal("a finished call shows its icon")
	}
	call.SetStatus("paused")
	if call.Status() != ToolCallFailed {
		t.Fatal("an unknown status changed the call")
	}
}

func TestToolCallOpensWithPointerEnterAndSpace(t *testing.T) {
	changes := []bool{}
	ui, call := addToolCall(t, ToolCallProps{Name: "Bash", Input: `{"command": "ls"}`, InputLanguage: syntax.JSON, Output: "a\nb", OnOpenChange: func(open bool) { changes = append(changes, open) }})
	header, _ := ui.Bounds("call::header")
	ui.PointerDown(header.X+40, header.Y+16)
	ui.PointerUp(header.X+40, header.Y+16)
	if !call.Open() || !ui.Visible("call::input") || !ui.Visible("call::output") {
		t.Fatal("clicking the row did not open it")
	}
	if err := ui.Focus("call::header"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	if call.Open() {
		t.Fatal("Enter did not close the row")
	}
	ui.KeyDown(KeySpace, false)
	if !call.Open() {
		t.Fatal("Space did not open the row")
	}
	if len(changes) != 3 || !changes[0] || changes[1] || !changes[2] {
		t.Fatalf("OnOpenChange heard %v", changes)
	}
	call.SetOpen(false)
	if call.Open() || len(changes) != 4 {
		t.Fatal("SetOpen(false)", changes)
	}
}

func TestToolCallIsAKeyboardStopNamedByToolAndStatus(t *testing.T) {
	ui, call := addToolCall(t, ToolCallProps{Name: "Edit", Summary: "config.go", Status: ToolCallSucceeded})
	stop := false
	for _, w := range ui.focusOrder() {
		stop = stop || w.ID == "call::header" && ui.tabStop(w)
	}
	if !stop {
		t.Fatal("the row is not a keyboard stop")
	}
	node := accessibleNode(t, ui, "call::header")
	if node.Role != AccessibilityButton || node.Name != "Edit, succeeded" || node.Description != "config.go" || node.Expanded != AccessibilityFalse {
		t.Fatalf("node %+v", node)
	}
	if node.Actions&AccessibilityActivate == 0 || node.Actions&AccessibilityExpand == 0 {
		t.Fatal("the row cannot be activated or expanded by an assistive tool")
	}
	if !ui.PerformAccessibilityAction(node.ID, AccessibilityExpand) || !call.Open() {
		t.Fatal("the expand action did not open the row")
	}
	if accessibleNode(t, ui, "call::header").Expanded != AccessibilityTrue {
		t.Fatal("open, the row is not expanded")
	}
	call.SetStatus(ToolCallRunning)
	if node := accessibleNode(t, ui, "call::header"); node.Name != "Edit, running" || !node.Busy {
		t.Fatalf("node %+v", node)
	}
}

func TestToolCallBlocksHugShortTextAndScrollLongText(t *testing.T) {
	long := strings.TrimSuffix(strings.Repeat("--- PASS: TestSomething (0.00s)\n", 200), "\n")
	ui, call := addToolCall(t, ToolCallProps{Name: "Bash", Status: ToolCallSucceeded, Input: "go test ./...\n-run Thing", Open: true})
	if ui.Visible("call::output") {
		t.Fatal("an empty output shows")
	}
	input, _ := ui.Bounds("call::input::text")
	if math.Abs(input.H-(2*22+16)) > .01 {
		t.Fatalf("a two-line input is %v tall", input.H)
	}
	call.SetOutput(long)
	if err := ui.Layout(Rect{W: 480, H: 600}); err != nil {
		t.Fatal(err)
	}
	output, _ := ui.Bounds("call::output::text")
	if !ui.Visible("call::output") || output.H != toolCallCodeHeight || call.Output() != long {
		t.Fatalf("a long output is %v tall, want capped at %v", output.H, toolCallCodeHeight)
	}
	view, _ := ui.Lookup("call::output::text")
	if view.Kind != ScrollAreaKind || view.ContentHeight <= output.H {
		t.Fatal("a long output does not scroll")
	}
}

func TestToolCallFailedOutputIsDestructive(t *testing.T) {
	ui, call := addToolCall(t, ToolCallProps{Name: "Bash", Output: "exit status 1", Open: true})
	label, _ := ui.Lookup("call::output::label")
	if label.Tone != ToneMuted {
		t.Fatal("a running call's output is muted")
	}
	call.SetStatus(ToolCallFailed)
	if label.Tone != ToneDestructive {
		t.Fatal("a failed call's output label is not destructive")
	}
	call.SetSummary("exit status 1")
	if summary, _ := ui.Lookup("call::summary"); summary.Text != "exit status 1" {
		t.Fatal("SetSummary")
	}
}

func TestToolCallSetOutputBeforeMountAndBindOpen(t *testing.T) {
	var call *ToolCall
	open := NewProperty(false)
	element := idNewToolCall("call", ToolCallProps{Name: "Read"}).Into(&call).BindOpen(open)
	call.SetOutput("package main")
	call.SetOpen(true)
	ui := NewUI()
	if err := ui.AddTree(idFlexColumn("timeline", element).Size(400, 400)); err != nil {
		t.Fatal(err)
	}
	ui.Flush()
	if call.Output() != "package main" {
		t.Fatal("output set before mounting was lost")
	}
	open.Set(true)
	ui.Flush()
	if !call.Open() {
		t.Fatal("BindOpen did not open the row")
	}
	if err := ui.Layout(Rect{W: 400, H: 400}); err != nil {
		t.Fatal(err)
	}
	header, _ := ui.Bounds("call::header")
	ui.PointerDown(header.X+20, header.Y+16)
	ui.PointerUp(header.X+20, header.Y+16)
	if call.Open() || open.Get() {
		t.Fatal("closing the row did not reach the Ref")
	}
}

func TestQuietToolCallIsFramedOnlyWhenOpen(t *testing.T) {
	ui := NewUI()
	r, g := newFillRecorder(t, NeutralLight())
	ui.MeasureWidget = r.MeasureWidget
	var call *ToolCall
	if err := ui.AddTree(idFlexColumn("timeline", idNewToolCall("call", ToolCallProps{Name: "Bash", Summary: "go test", Quiet: true, Output: "ok"}).Into(&call)).Size(400, 200)); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 400, H: 200}); err != nil {
		t.Fatal(err)
	}
	card := NeutralLight().Card
	painted := func() bool {
		g.rects, g.colors = nil, nil
		ui.Draw(r)
		root, _ := ui.Lookup("call")
		for i, c := range g.colors {
			if c == card && g.rects[i].W >= root.Bounds.W-1 {
				return true
			}
		}
		return false
	}
	if painted() {
		t.Fatal("a closed quiet call painted its card")
	}
	call.SetOpen(true)
	if err := ui.Layout(Rect{W: 400, H: 200}); err != nil {
		t.Fatal(err)
	}
	if !painted() {
		t.Fatal("an open quiet call is not framed")
	}
}
