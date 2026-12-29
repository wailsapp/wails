package fluidui

import (
	"math"
	"testing"
)

func inputGroupTestUI(t *testing.T) *UI {
	t.Helper()
	ui := NewUI()
	for _, w := range []*Widget{
		{ID: "group", Kind: InputGroupKind, Bounds: Rect{10, 10, 300, 36}},
		{ID: "editor", Parent: "group", Kind: InputKind, Text: "keep this", Bounds: Rect{W: 180, H: 36}},
		{ID: "prefix", Parent: "group", Kind: InputGroupAddonKind},
		{ID: "prefix-text", Parent: "prefix", Kind: InputGroupTextKind, Text: "Find", Bounds: Rect{W: 28, H: 20}},
		{ID: "suffix", Parent: "group", Kind: InputGroupAddonKind, InputGroupAddon: &InputGroupAddonOptions{Align: InputGroupInlineEnd}},
		{ID: "action", Parent: "suffix", Kind: InputGroupButtonKind, Text: "Run", Bounds: Rect{W: 40, H: 24}},
	} {
		addWidget(t, ui, w)
	}
	layoutAt(t, ui, 400, 240)
	return ui
}

func TestInputGroupAddonFocusAndButtonActivation(t *testing.T) {
	ui := inputGroupTestUI(t)
	b, _ := ui.Bounds("prefix")
	ui.PointerDown(b.X+3, b.Y+b.H/2)
	ui.PointerUp(b.X+3, b.Y+b.H/2)
	if ui.focused != "editor" {
		t.Fatalf("addon focused %q, want editor", ui.focused)
	}
	if err := ui.SetSelection("editor", 0, 4); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("edit")
	if ui.byID["editor"].Text != "edit this" {
		t.Fatal("grouped editor did not use normal selection editing")
	}
	clicks := 0
	ui.byID["action"].OnEvent = func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}
	b, _ = ui.Bounds("action")
	ui.PointerDown(b.X+5, b.Y+5)
	ui.PointerUp(b.X+5, b.Y+5)
	if clicks != 1 || ui.focused != "action" {
		t.Fatalf("addon button: clicks=%d focus=%q", clicks, ui.focused)
	}
	ui.KeyDown(KeySpace, false)
	if clicks != 2 {
		t.Fatal("addon action did not activate from keyboard")
	}
}

func TestInputGroupReflowPreservesEditingAndRestoresInsets(t *testing.T) {
	ui := inputGroupTestUI(t)
	editor := ui.byID["editor"]
	if err := ui.SetSelection("editor", 2, 6); err != nil {
		t.Fatal(err)
	}
	before, _ := ui.Bounds("editor")
	ui.byID["prefix"].Hidden = true
	ui.byID["group"].Flex = &FlexStyle{Width: Px(220)}
	layoutAt(t, ui, 300, 240)
	after, _ := ui.Bounds("editor")
	if after.X >= before.X || after.W >= before.W {
		t.Fatalf("reflow did not release prefix space and fit new width: %v -> %v", before, after)
	}
	if a, c, ok := ui.Selection("editor"); !ok || a != 2 || c != 6 || editor.Text != "keep this" {
		t.Fatal("reflow changed editor state")
	}
	insets, ok := ui.inputGroupInsets(editor)
	if !ok || insets.Left != 12 || insets.Right != 8 {
		t.Fatalf("hidden addon left stale text insets: %v", insets)
	}
	ui.byID["prefix"].Hidden = false
	layoutAt(t, ui, 400, 240)
	insets, _ = ui.inputGroupInsets(editor)
	if insets.Left != 8 {
		t.Fatal("restored addon did not restore input spacing")
	}
}

func TestInputGroupDisabledAndValidation(t *testing.T) {
	ui := inputGroupTestUI(t)
	ui.byID["group"].Disabled = true
	for _, id := range []string{"editor", "action", "prefix"} {
		b, _ := ui.Bounds(id)
		ui.PointerDown(b.X+2, b.Y+2)
		ui.PointerUp(b.X+2, b.Y+2)
		if ui.focused != "" {
			t.Fatalf("disabled group focused %q", ui.focused)
		}
	}
	if err := ui.Add(&Widget{ID: "orphan", Kind: InputGroupAddonKind}); err == nil {
		t.Fatal("accepted orphan addon")
	}
	if err := ui.Add(&Widget{ID: "wrong-align", Parent: "group", Kind: InputGroupAddonKind, InputGroupAddon: &InputGroupAddonOptions{Align: "unknown"}}); err == nil {
		t.Fatal("accepted unknown alignment")
	}
	if err := ui.Add(&Widget{ID: "wrong-size", Kind: InputGroupButtonKind, InputGroupButton: &InputGroupButtonOptions{Size: "unknown"}}); err == nil {
		t.Fatal("accepted unknown button size")
	}
}

func TestInputGroupTextareaDoesNotResizeFromCorner(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "group", Kind: InputGroupKind, Bounds: Rect{10, 10, 300, 160}})
	addWidget(t, ui, &Widget{ID: "editor", Parent: "group", Kind: TextareaKind, Text: "Retained text", Bounds: Rect{W: 240, H: 96}})
	addWidget(t, ui, &Widget{ID: "tools", Parent: "group", Kind: InputGroupAddonKind, InputGroupAddon: &InputGroupAddonOptions{Align: InputGroupBlockEnd}})
	addWidget(t, ui, &Widget{ID: "action", Parent: "tools", Kind: InputGroupButtonKind, Text: "Send", Bounds: Rect{W: 50, H: 24}})
	layoutAt(t, ui, 400, 240)
	b, _ := ui.Bounds("editor")
	ui.PointerDown(b.X+b.W-3, b.Y+b.H-3)
	ui.PointerMove(b.X+b.W-3, b.Y+b.H+30)
	ui.PointerUp(b.X+b.W-3, b.Y+b.H+30)
	after, _ := ui.Bounds("editor")
	if after.H != b.H {
		t.Fatalf("grouped textarea resized from its corner: %v -> %v", b, after)
	}
	if ui.byID["editor"].Text != "Retained text" {
		t.Fatal("pointer selection changed content")
	}
}

func TestInputGroupAllAddonAlignmentsAndAutomaticHeight(t *testing.T) {
	for _, align := range []InputGroupAlign{InputGroupInlineStart, InputGroupInlineEnd, InputGroupBlockStart, InputGroupBlockEnd} {
		t.Run(string(align), func(t *testing.T) {
			ui := NewUI()
			addWidget(t, ui, &Widget{ID: "group", Kind: InputGroupKind, Bounds: Rect{X: 10, Y: 10, W: 200}})
			addWidget(t, ui, &Widget{ID: "editor", Parent: "group", Kind: InputKind, Bounds: Rect{W: 100, H: 36}})
			addWidget(t, ui, &Widget{ID: "addon", Parent: "group", Kind: InputGroupAddonKind, InputGroupAddon: &InputGroupAddonOptions{Align: align}})
			addWidget(t, ui, &Widget{ID: "text", Parent: "addon", Kind: InputGroupTextKind, Text: "unit", Bounds: Rect{W: 28, H: 20}})
			layoutAt(t, ui, 400, 240)
			group, _ := ui.Bounds("group")
			input, _ := ui.Bounds("editor")
			addon, _ := ui.Bounds("addon")
			insets, _ := ui.inputGroupInsets(ui.byID["editor"])
			if align == InputGroupInlineStart || align == InputGroupInlineEnd {
				if group.H != 36 || input.H != 36 || input.Y != 10 || addon.Y != 12 || addon.H != 32 || input.W != 158 {
					t.Fatalf("inline geometry: group=%+v input=%+v addon=%+v", group, input, addon)
				}
				if align == InputGroupInlineStart && (addon.X != 11 || input.X != 51 || insets.Left != 8) || align == InputGroupInlineEnd && (input.X != 11 || addon.X != 169 || insets.Right != 8) {
					t.Fatalf("inline order/insets: input=%+v addon=%+v insets=%+v", input, addon, insets)
				}
			} else {
				if group.H != 74 || input.W != 198 || addon.W != 198 || addon.H != 36 {
					t.Fatalf("block geometry: group=%+v input=%+v addon=%+v", group, input, addon)
				}
				if align == InputGroupBlockStart && (addon.Y != 11 || input.Y != 47 || insets.Bottom != 12) || align == InputGroupBlockEnd && (input.Y != 11 || addon.Y != 47 || insets.Top != 12) {
					t.Fatalf("block order/insets: input=%+v addon=%+v insets=%+v", input, addon, insets)
				}
			}
		})
	}
}

func TestInputGroupNestedControlAndAddonButtonKeepIndependentFocus(t *testing.T) {
	ui := NewUI()
	for _, w := range []*Widget{
		{ID: "group", Kind: InputGroupKind, Bounds: Rect{10, 10, 300, 36}},
		{ID: "control-wrap", Parent: "group", Kind: FlexKind, Bounds: Rect{W: 180, H: 36}, Flex: &FlexStyle{Grow: 1}},
		{ID: "editor", Parent: "control-wrap", Kind: InputKind, Text: "Nested", Invalid: true, Bounds: Rect{W: 180, H: 36}},
		{ID: "addon", Parent: "group", Kind: InputGroupAddonKind},
		{ID: "text-wrap", Parent: "addon", Kind: FlexKind},
		{ID: "unit", Parent: "text-wrap", Kind: InputGroupTextKind, Text: "unit", Bounds: Rect{W: 28, H: 20}},
		{ID: "action-wrap", Parent: "addon", Kind: FlexKind},
		{ID: "action", Parent: "action-wrap", Kind: InputGroupButtonKind, Text: "Run", Bounds: Rect{W: 40, H: 24}},
	} {
		addWidget(t, ui, w)
	}
	layoutAt(t, ui, 400, 240)
	unit, _ := ui.Bounds("unit")
	ui.PointerDown(unit.X+2, unit.Y+2)
	ui.PointerUp(unit.X+2, unit.Y+2)
	if ui.focused != "editor" {
		t.Fatalf("decorative nested addon focused %q", ui.focused)
	}
	if state := ui.inputGroupState(ui.byID["group"]); !state.Invalid || !state.Focused {
		t.Fatalf("nested control did not propagate its state: %+v", state)
	}
	if insets, grouped := ui.inputGroupInsets(ui.byID["editor"]); !grouped || insets.Left != 12 {
		t.Fatalf("nested control not borderless or inherited direct-child padding: %+v %t", insets, grouped)
	}
	clicks := 0
	ui.byID["action"].OnEvent = func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}
	action, _ := ui.Bounds("action")
	ui.PointerDown(action.X+2, action.Y+2)
	ui.PointerUp(action.X+2, action.Y+2)
	if ui.focused != "action" || clicks != 1 || ui.inputGroupState(ui.byID["group"]).Focused {
		t.Fatalf("nested button focus=%q clicks=%d", ui.focused, clicks)
	}
	ui.byID["control-wrap"].Hidden = true
	if ui.inputGroupState(ui.byID["group"]).Invalid {
		t.Fatal("hidden nested control retained invalid frame")
	}
}

func TestInputGroupMultipleAddonsAndControlsKeepOrderAcrossResize(t *testing.T) {
	ui := inputGroupTestUI(t)
	addWidget(t, ui, &Widget{ID: "prefix-two", Parent: "group", Kind: InputGroupAddonKind})
	addWidget(t, ui, &Widget{ID: "prefix-two-text", Parent: "prefix-two", Kind: InputGroupTextKind, Text: "$", Bounds: Rect{W: 8, H: 20}})
	addWidget(t, ui, &Widget{ID: "editor-two", Parent: "group", Kind: InputKind, Text: "Second", Bounds: Rect{W: 100, H: 36}})
	ui.byID["group"].Flex = &FlexStyle{Width: Percent(100)}
	ui.SetSelection("editor", 7, 2)
	for _, width := range []float64{400, 220, 800, 400} {
		layoutAt(t, ui, width, 240)
		prefix, _ := ui.Bounds("prefix")
		secondPrefix, _ := ui.Bounds("prefix-two")
		first, _ := ui.Bounds("editor")
		second, _ := ui.Bounds("editor-two")
		suffix, _ := ui.Bounds("suffix")
		if prefix.X+prefix.W != secondPrefix.X || secondPrefix.X+secondPrefix.W != first.X || first.X+first.W != second.X || second.X+second.W != suffix.X {
			t.Fatalf("resize %g reordered or separated children: %+v %+v %+v %+v %+v", width, prefix, secondPrefix, first, second, suffix)
		}
		if math.Abs(first.W-second.W) > .0001 || first.W < 0 || second.W < 0 {
			t.Fatalf("resize %g unequal/negative editor widths: %g %g", width, first.W, second.W)
		}
		if anchor, caret, _ := ui.Selection("editor"); anchor != 7 || caret != 2 || ui.byID["editor"].Text != "keep this" {
			t.Fatal("resize changed selection or content")
		}
	}
}

func TestInputGroupAddonDoesNotSkipDisabledFirstInput(t *testing.T) {
	ui := inputGroupTestUI(t)
	ui.byID["editor"].Disabled = true
	addWidget(t, ui, &Widget{ID: "second", Parent: "group", Kind: InputKind, Bounds: Rect{W: 40, H: 36}})
	layoutAt(t, ui, 400, 240)
	b, _ := ui.Bounds("prefix")
	ui.PointerDown(b.X+2, b.Y+2)
	ui.PointerUp(b.X+2, b.Y+2)
	if ui.focused != "" {
		t.Fatalf("addon bypassed disabled first control and focused %q", ui.focused)
	}
}
