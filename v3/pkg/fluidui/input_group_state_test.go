package fluidui

import (
	"fmt"
	"testing"
)

func BenchmarkInputGroupState(b *testing.B) {
	ui := NewUI()
	for _, w := range []*Widget{
		{ID: "group", Kind: InputGroupKind},
		{ID: "wrapper", Parent: "group", Kind: FlexKind},
		{ID: "editor", Parent: "wrapper", Kind: InputKind},
		{ID: "elsewhere", Kind: FlexKind},
	} {
		if err := ui.Add(w); err != nil {
			b.Fatal(err)
		}
	}
	for i := 0; i < 2500; i++ {
		if err := ui.Add(&Widget{ID: fmt.Sprintf("unrelated-%d", i), Parent: "elsewhere", Kind: ButtonKind}); err != nil {
			b.Fatal(err)
		}
	}
	group := ui.byID["group"]
	for _, indexed := range []bool{false, true} {
		b.Run(fmt.Sprintf("indexed-%t", indexed), func(b *testing.B) {
			if indexed {
				ui.childIndexOn()
				defer ui.childIndexOff()
			}
			b.ReportAllocs()
			for b.Loop() {
				ui.inputGroupState(group)
			}
		})
	}
}

func TestInputGroupStateIncludesOnlyVisibleDescendants(t *testing.T) {
	ui := NewUI()
	for _, w := range []*Widget{
		{ID: "group", Kind: InputGroupKind},
		{ID: "wrapper", Parent: "group", Kind: FlexKind},
		{ID: "nested", Parent: "wrapper", Kind: InputGroupKind},
		{ID: "editor", Parent: "nested", Kind: TextareaKind},
		{ID: "action", Parent: "nested", Kind: ButtonKind},
		{ID: "other", Kind: InputGroupKind},
		{ID: "other-editor", Parent: "other", Kind: InputKind, Invalid: true},
	} {
		addWidget(t, ui, w)
	}
	group, wrapper, editor := ui.byID["group"], ui.byID["wrapper"], ui.byID["editor"]
	check := func(invalid, focused, disabled bool) {
		t.Helper()
		state := ui.inputGroupState(group)
		if state.Invalid != invalid || state.Focused != focused || state.Disabled != disabled {
			t.Fatalf("state = %+v, want invalid=%t focused=%t disabled=%t", state, invalid, focused, disabled)
		}
	}
	ui.focused = "other-editor"
	check(false, false, false)
	ui.focused, editor.Invalid = "editor", true
	check(true, true, false)
	wrapper.Hidden = true
	check(false, false, false)
	wrapper.Hidden, wrapper.Disabled = false, true
	check(true, false, false)
	wrapper.Disabled, editor.Invalid, wrapper.Invalid = false, false, true
	check(true, true, false)
	wrapper.Invalid = false
	ui.focused = "action"
	check(false, false, false)
	group.Disabled = true
	ui.focused = "editor"
	check(false, false, true)
	group.Disabled = false

	// Public reparenting between traversals must not reuse a stale child index.
	editor.Parent, editor.Invalid = "other", true
	check(false, false, false)
	editor.Parent = "nested"
	check(true, true, false)
	ui.withChildIndex(func() {
		check(true, true, false)
		if err := ui.Remove("editor"); err != nil {
			t.Fatal(err)
		}
		check(false, false, false)
		addWidget(t, ui, &Widget{ID: "replacement", Parent: "nested", Kind: InputKind, Invalid: true})
		check(true, false, false)
	})
}
