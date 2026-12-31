package fluidui

import "fmt"

// UpdateWidgets gives widgets new definitions of themselves in place, as a builder
// does when one property of a component changes. Each takes everything from its
// definition, as Replace would give it, and keeps its pointer, its place, its
// children and its accessibility identity. Anything that names it by ID stays with it:
// focus, hover and the like. The rest of the tree is not touched. Replace, by
// contrast, copies every widget of the UI to validate an edit.
//
// A definition is copied, as Replace copies it. It must have the ID, Kind and Parent
// of the widget it updates, and only the kinds that Add validates alone can be
// updated (updatesInPlace). These are refused:
//   - a generated child;
//   - a child of a resizable group;
//   - a custom element;
//   - a number field;
//   - a text field that has focus or is being typed in;
//   - a widget with removal hooks or removal observers;
//   - a definition with a popover or with bindings to start.
//
// Replace handles all of these. Every definition is validated before any widget
// changes, so an error leaves the UI as it was. Nothing is laid out: call Layout, as
// after changing a widget's fields. Call on the application's update goroutine.
func (ui *UI) UpdateWidgets(definitions ...*Widget) error {
	prepared := make([]*Widget, len(definitions))
	seen := make(map[string]bool, len(definitions))
	for i, definition := range definitions {
		if definition == nil {
			return fmt.Errorf("widget %d is nil", i)
		}
		live := ui.byID[definition.ID]
		if live == nil {
			return fmt.Errorf("unknown widget %q", definition.ID)
		}
		if seen[live.ID] {
			return fmt.Errorf("widget %q is updated twice", live.ID)
		}
		seen[live.ID] = true
		if err := ui.updatableInPlace(live, definition); err != nil {
			return err
		}
		w := cloneEditWidget(definition)
		if err := validateUpdate(w); err != nil {
			return err
		}
		prepared[i] = w
	}
	for i, w := range prepared {
		live := ui.byID[w.ID]
		restoreEditCallbacks(w, definitions[i])
		// What Add gives a widget, apart from what keeps it the same widget.
		w.parent = live.parent
		w.textScale = ui.TextScale()
		w.metrics = &ui.metrics
		w.preferred = w.Bounds
		if w.Bounds == live.preferred {
			// Where the last layout put it, until the next one: a widget with no bounds
			// would be drawn and hit nowhere meanwhile. Its effects are new, as Replace
			// makes them, so the next layout puts it straight where it goes.
			w.Bounds = live.Bounds
		}
		w.cursor = len([]rune(w.Text))
		w.selectionAnchor = w.cursor
		w.preferredColumn = -1
		w.accessibilityID = live.accessibilityID
		ui.localizeWidget(w, ui.Locale())
		*live = *w
		ui.showImageSource(live)
	}
	return nil
}

// updatableInPlace reports why live can't take definition in place, if it can't.
func (ui *UI) updatableInPlace(live, definition *Widget) error {
	switch {
	case definition.Kind != live.Kind:
		return fmt.Errorf("widget %q is a %s; an update can't make it a %s", live.ID, live.Kind, definition.Kind)
	case definition.Parent != live.Parent:
		return fmt.Errorf("widget %q is in %q; an update can't move it", live.ID, live.Parent)
	case !updatesInPlace(live.Kind):
		return fmt.Errorf("a %s can't be updated in place", live.Kind)
	case ui.generatedEditChild(live):
		return fmt.Errorf("%q is a generated child; edit its component owner", live.ID)
	case ui.byID[live.Parent] != nil && ui.byID[live.Parent].Kind == ResizableKind:
		return fmt.Errorf("%q is a panel of a resizable group", live.ID)
	case live.custom != nil || definition.custom != nil:
		return fmt.Errorf("%q is a custom element", live.ID)
	case live.number != nil || definition.number != nil:
		return fmt.Errorf("%q is a number field", live.ID)
	case live.parked:
		return fmt.Errorf("%q is a list row waiting to be reused", live.ID)
	case isTextEditor(live) && ui.focused == live.ID, ui.textInput != nil && ui.textInput.widget == live:
		return fmt.Errorf("%q is being typed in", live.ID)
	case live.component != nil && live.component.removed != nil, len(ui.removalObservers[live.accessibilityID]) > 0:
		return fmt.Errorf("%q has removal hooks", live.ID)
	case definition.Popover != nil:
		return fmt.Errorf("%q has a popover", live.ID)
	case len(definition.pendingBinds) > 0:
		return fmt.Errorf("%q has bindings to start", live.ID)
	}
	return nil
}

// validateUpdate is what Add checks of a widget of a kind that updatesInPlace.
func validateUpdate(w *Widget) error {
	for _, validate := range []func() error{
		func() error { return validateDirection(w.Direction) },
		func() error { return validateGrid(w) },
		func() error { return validateFlex(w.Flex) },
		func() error { return validateWidgetEffects(w) },
		func() error { return validateGlass(w) },
		func() error { return validateTooltip(w) },
	} {
		if err := validate(); err != nil {
			return err
		}
	}
	return nil
}

// updatesInPlace reports whether Add validates a widget of kind k alone and sets up
// nothing in other widgets or in generated children.
func updatesInPlace(k Kind) bool {
	switch k {
	case FlexKind, ButtonKind, CheckboxKind, SwitchKind, InputKind, TextareaKind, ToggleKind,
		LabelKind, TextKind, BadgeKind, CardKind, SeparatorKind, ProgressKind, SkeletonKind, AlertKind, AvatarKind, CustomKind, BreadcrumbKind,
		KbdKind, SpinnerKind, EmptyKind, ItemKind, ImageKind, IconKind:
		return true
	}
	return false
}
