package fluidui_test

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func ExampleUI_AccessibilityTree() {
	app := fluidui.NewUI()
	label := "Play track"
	err := app.AddWidgets(
		&fluidui.Widget{ID: "player", Kind: fluidui.FlexKind, Text: "Player"},
		&fluidui.Widget{ID: "play", Parent: "player", Kind: fluidui.ButtonKind,
			Icons:         fluidui.IconSlots{Leading: lucide.Play},
			Accessibility: &fluidui.AccessibilityOptions{Label: &label}},
		&fluidui.Widget{ID: "repeat", Parent: "player", Kind: fluidui.SwitchKind, Text: "Repeat"},
	)
	if err != nil {
		panic(err)
	}
	// A future native adapter consumes this interface on the UI update goroutine.
	// Reading it alone does not publish an operating-system accessibility tree.
	var provider fluidui.AccessibilityProvider = app
	for _, node := range provider.AccessibilityTree() {
		fmt.Println(node.Role, node.Name)
		if node.WidgetID == "repeat" {
			provider.PerformAccessibilityAction(node.ID, fluidui.AccessibilityActivate)
		}
	}
	for _, node := range provider.AccessibilityTree() {
		if node.WidgetID == "repeat" {
			fmt.Println("Repeat checked:", node.Checked)
		}
	}
	// Output:
	// group Player
	// button Play track
	// switch Repeat
	// Repeat checked: true
}

func ExampleAccessibilityRange() {
	app := fluidui.NewUI()
	if err := app.Add(&fluidui.Widget{ID: "volume", Kind: fluidui.SliderKind, Text: "Volume", Min: 0, Max: 100, Step: 5, Value: 50}); err != nil {
		panic(err)
	}
	node := app.AccessibilityTree()[0]
	app.PerformAccessibilityAction(node.ID, fluidui.AccessibilityIncrement)
	updated := app.AccessibilityTree()[0]
	fmt.Printf("%s: %g → %g (range %g–%g)\n", updated.Name, node.Range.Value, updated.Range.Value, updated.Range.Min, updated.Range.Max)
	// Output: Volume: 50 → 55 (range 0–100)
}

func ExampleAccessibilityOptions() {
	app := fluidui.NewUI()
	if err := app.AddWidgets(
		&fluidui.Widget{ID: "volume-label", Kind: fluidui.TextKind, Text: "Output volume"},
		&fluidui.Widget{ID: "volume-help", Kind: fluidui.TextKind, Text: "Use arrow keys"},
		&fluidui.Widget{ID: "volume", Kind: fluidui.SliderKind, Max: 100, Step: 5, Value: 50,
			Accessibility: &fluidui.AccessibilityOptions{LabelledBy: []string{"volume-label"}, DescribedBy: []string{"volume-help"}}},
	); err != nil {
		panic(err)
	}
	for _, node := range app.AccessibilityTree() {
		if node.WidgetID == "volume" {
			fmt.Println(node.Name + ": " + node.Description)
		}
	}
	// Output: Output volume: Use arrow keys
}

func ExampleAccessibilityOptions_FormatValue() {
	app := fluidui.NewUI()
	err := app.Add(&fluidui.Widget{ID: "volume", Kind: fluidui.SliderKind, Max: 100, Step: 5, Value: 50,
		Accessibility: &fluidui.AccessibilityOptions{FormatValue: func(value float64) string {
			if value == 0 {
				return "Muted"
			}
			return fmt.Sprintf("%.0f percent", value)
		}}})
	if err != nil {
		panic(err)
	}
	initial := app.AccessibilityTree()[0]
	app.PerformAccessibilityAction(initial.ID, fluidui.AccessibilityIncrement)
	fmt.Println(initial.ValueText)
	fmt.Println(app.AccessibilityTree()[0].ValueText)
	// Output:
	// 50 percent
	// 55 percent
}

func ExampleAccessibilityNode_Expanded() {
	app := fluidui.NewUI()
	for _, w := range []*fluidui.Widget{
		{ID: "details", Kind: fluidui.CollapsibleKind},
		{ID: "trigger", Parent: "details", Kind: fluidui.ButtonKind, Text: "Details", Trigger: "details"},
		{ID: "content", Parent: "details", Kind: fluidui.CollapsibleContentKind},
		{ID: "description", Parent: "content", Kind: fluidui.TextKind, Text: "Additional settings"},
	} {
		if err := app.Add(w); err != nil {
			panic(err)
		}
	}
	trigger := app.AccessibilityTree()[1]
	fmt.Println(trigger.Expanded)
	app.PerformAccessibilityAction(trigger.ID, fluidui.AccessibilityActivate)
	expanded := app.AccessibilityTree()
	fmt.Println(expanded[1].Expanded, expanded[3].Name)
	// Output:
	// false
	// true Additional settings
}
