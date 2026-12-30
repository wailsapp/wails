package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestCommandAccessibilityNative(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			for _, width := range []int{220, 400} {
				t.Run(fmt.Sprintf("dark-%t-%gx-width-%d", dark, scale, width), func(t *testing.T) { checkCommandAccessibilityNative(t, dark, scale, width) })
			}
		}
	}
}

func checkCommandAccessibilityNative(t *testing.T, dark bool, scale float64, width int) {
	t.Helper()
	theme := fluidui.NeutralLight()
	if dark {
		theme = fluidui.NeutralDark()
	}
	b, err := gpudraw.New(int(float64(width)*scale), int(240*scale), scale, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, int(float64(width)*scale), int(240*scale), scale, theme, b)
	if err != nil {
		b.Close()
		t.Fatal(err)
	}
	defer r.Close()
	app := fluidui.NewUI()
	app.ReducedMotion = true
	app.MeasureWidget = r.MeasureWidget
	status := fluidui.Text("Ready").ID("status").Height(fluidui.Px(24))
	var commits []fluidui.CommandSelection
	command := fluidui.NewCommand(fluidui.CommandProps{Options: fluidui.CommandOptions{
		Groups: []fluidui.CommandGroup{{ID: "files", Heading: "Files"}, {ID: "settings", Heading: "Settings"}},
		Items:  []fluidui.CommandItem{{ID: "open", Text: "Open", Group: "files"}, {ID: "save", Text: "Save", Group: "files"}, {ID: "disabled", Text: "Unavailable", Group: "files", Disabled: true}, {ID: "preferences", Text: "Preferences", Group: "settings"}, {ID: "profile", Text: "Profile", Group: "settings"}},
	}, OnSelect: func(selection fluidui.CommandSelection) {
		commits = append(commits, selection)
		status.Widget.Text = "Ran " + selection.ID
	}}).ID("commands").Width(fluidui.Percent(100)).Height(fluidui.Px(144))
	if err := app.AddTree(fluidui.FlexColumn(command, fluidui.Button("After").ID("after").Height(fluidui.Px(24)), status).ID("stage").Gap(8).Padding(12).Width(fluidui.Px(float64(width)))); err != nil {
		t.Fatal(err)
	}
	find := func(id string) fluidui.AccessibilityNode {
		for _, n := range app.AccessibilityTree() {
			if n.WidgetID == id {
				return n
			}
		}
		t.Fatalf("missing command semantic node %s", id)
		return fluidui.AccessibilityNode{}
	}
	frame := 0
	draw := func(name string) {
		t.Helper()
		if err := app.Layout(fluidui.Rect{W: float64(width), H: 240}); err != nil {
			t.Fatal(err)
		}
		b.BeginFrame()
		r.Clear()
		app.DrawPrepared(r)
		b.EndFrame()
		if recording, _ := b.Retained(); recording == nil || len(recording.Entries) == 0 {
			t.Fatal("command produced no retained drawing")
		}
		if x, y, count, _ := b.VerifyFrame(); count != 0 {
			t.Fatalf("%s: %d retained/full differences at %d,%d", name, count, x, y)
		}
		saveEffectFrame(t, b, fmt.Sprintf("command-a11y-dark-%t-%gx-width-%d-%02d-%s.png", dark, scale, width, frame, name))
		frame++
	}
	var completed []fluidui.AccessibilityID
	check := func(count int, id fluidui.AccessibilityID) {
		t.Helper()
		completed = append(completed, id)
		journal := app.AccessibilityInvocations(0)
		if len(commits) != count || len(journal) != len(completed) {
			t.Fatalf("commits/journal: %v/%v", commits, journal)
		}
		for i, event := range journal {
			if event.ID != completed[i] || event.Sequence != uint64(i+1) {
				t.Fatalf("invocation provenance: %+v", journal)
			}
		}
	}
	draw("rest")
	open, save := find("commands::a11y:item:open"), find("commands::a11y:item:save")
	if save.Role != fluidui.AccessibilityListItem || save.Selected != fluidui.AccessibilityFalse || save.VisibleBounds != save.Bounds || save.Bounds.X+save.Bounds.W > float64(width)-12 {
		t.Fatalf("result semantics/geometry: %+v", save)
	}
	if !app.PerformAccessibilityAction(save.ID, fluidui.AccessibilityFocus) || app.Focused() != "commands::input" || find("commands::a11y:item:save").Focused {
		t.Fatal("result focus forged keyboard focus or rejected input")
	}
	app.KeyDown(fluidui.KeyEnter, false)
	check(1, save.ID)
	if commits[0].ID != "save" {
		t.Fatal("keyboard activated wrong result")
	}
	draw("keyboard")
	x, y := open.Bounds.X+open.Bounds.W/2, open.Bounds.Y+open.Bounds.H/2
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	check(2, open.ID)
	if commits[1].ID != "open" {
		t.Fatal("pointer activated wrong result")
	}
	draw("pointer")
	if !app.FocusWidget("after") || !app.PerformAccessibilityAction(save.ID, fluidui.AccessibilityActivate) || app.Focused() != "after" {
		t.Fatal("native activation stole focus or rejected result")
	}
	check(3, save.ID)
	draw("native")
	next := find("commands::a11y:next")
	if !app.PerformAccessibilityAction(next.ID, fluidui.AccessibilityActivate) {
		t.Fatal("next result range rejected")
	}
	check(3, next.ID)
	draw("paged")
	list := find("commands::a11y:results")
	for _, node := range app.AccessibilityTree() {
		if node.Role == fluidui.AccessibilityListItem && node.VisibleBounds.H > 0 && (node.VisibleBounds.Y < list.VisibleBounds.Y || node.VisibleBounds.Y+node.VisibleBounds.H > list.VisibleBounds.Y+list.VisibleBounds.H) {
			t.Fatalf("scrolled result escaped list clip: %+v", node)
		}
	}
	if !app.FocusWidget("commands::input") {
		t.Fatal("search focus rejected")
	}
	app.TextInput("prof")
	draw("search")
	profile, input := find("commands::a11y:item:profile"), find("commands::input")
	if profile.Selected != fluidui.AccessibilityTrue || profile.Focused || !input.Focused || input.Name != "Search commands" || input.Text == nil || input.Text.Value != "prof" || app.PerformAccessibilityAction(save.ID, fluidui.AccessibilityActivate) {
		t.Fatal("filtering/editing/result focus mismatch")
	}
	if !app.PerformAccessibilityAction(profile.ID, fluidui.AccessibilityActivate) {
		t.Fatal("filtered result activation rejected")
	}
	check(4, profile.ID)
	draw("filtered")
	command.Widget.Disabled = true
	if find("commands::a11y:item:profile").Actions != 0 || app.PerformAccessibilityAction(profile.ID, fluidui.AccessibilityActivate) || app.PerformAccessibilityAction(profile.ID, fluidui.AccessibilityFocus) || len(commits) != 4 || len(app.AccessibilityInvocations(0)) != 5 {
		t.Fatal("disabled command accepted queued action")
	}
	draw("disabled")
	t.Logf("verified %d command accessibility retained/full frames", frame)
}
