package fluidui

// A date picker's Clear button. A form's optional date field that
// keeps a re-picked day (KeepOnReselect) could be emptied only from
// the keyboard, with Backspace or Delete in its calendar. With Clearable,
// the trigger shows a small × button at its end while a date is chosen and
// the calendar isn't Required: pressing it empties the field, emits Change
// as a pick does, and gives focus back to the trigger. It isn't a Tab stop
// (Backspace and Delete stay the keyboard's way), but a screen reader
// reaches it as "Clear <field>" and can press it.

const datePickerClearSize = 24

func datePickerClearID(w *Widget) string { return w.ID + "::clear" }

// initDatePickerClear adds w's Clear button when its options ask for one.
func (ui *UI) initDatePickerClear(w *Widget) error {
	if w.DatePicker == nil || !w.DatePicker.Clearable {
		return nil
	}
	label := "Clear date"
	button := &Widget{ID: datePickerClearID(w), Parent: w.ID, Kind: ButtonKind, Text: "×", Variant: Ghost,
		Accessibility: &AccessibilityOptions{Label: &label}}
	button.component = &componentHooks{tabStop: func(*UI, *Widget) bool { return false }}
	button.OnEvent = func(e Event) {
		if e.Type == Click && ui.byID[w.ID] == w {
			ui.clearDatePicker(w)
		}
	}
	if err := ui.Add(button); err != nil {
		return err
	}
	ui.positionDatePickerClear(w)
	return nil
}

// datePickerClearShown reports whether w's Clear button shows: it asks
// for one, a date is chosen, the calendar may be empty and w is enabled.
func (ui *UI) datePickerClearShown(w *Widget) bool {
	return w.DatePicker != nil && w.DatePicker.Clearable && !w.DatePicker.Calendar.Required &&
		len(w.DatePicker.Calendar.Selected) > 0 && ui.enabled(w) && ui.byID[datePickerClearID(w)] != nil
}

// datePickerClearRoom is the width the trigger's label leaves for the
// Clear button.
func (ui *UI) datePickerClearRoom(w *Widget) float64 {
	if ui.datePickerClearShown(w) {
		return datePickerClearSize + 2
	}
	return 0
}

// positionDatePickerClear shows or hides w's Clear button and keeps it at
// the trigger's end (its start in right-to-left text), named after the
// field.
func (ui *UI) positionDatePickerClear(w *Widget) {
	button := ui.byID[datePickerClearID(w)]
	if button == nil {
		return
	}
	shown := ui.datePickerClearShown(w)
	button.Hidden = !shown
	x := w.Bounds.W - datePickerClearSize - 6
	if ui.widgetDirection(w) == RightToLeft {
		x = 6
	}
	button.Bounds = Rect{X: max(0, x), Y: max(0, (w.Bounds.H-datePickerClearSize)/2), W: datePickerClearSize, H: datePickerClearSize}
	if shown {
		label := "Clear date"
		if name, _ := ui.accessibilityText(w); name != "" && name != datePickerLabel(w) {
			label = "Clear " + name
		}
		button.Accessibility.Label = &label
	}
}

// clearDatePicker empties w, as Backspace does in its calendar.
func (ui *UI) clearDatePicker(w *Widget) {
	if !ui.datePickerClearShown(w) {
		return
	}
	if err := ui.SetDatePickerSelection(w.ID); err != nil {
		return
	}
	ui.positionDatePickerClear(w)
	ui.setFocus(w, ui.focusVisible)
}

// drawDatePickerClear paints w's Clear button over its trigger. A date
// picker paints as one control (its popup is an overlay), so its children
// aren't drawn with it; the Clear button is the one that sits inside it.
func (ui *UI) drawDatePickerClear(r *Renderer, w *Widget) {
	if c := ui.byID[datePickerClearID(w)]; c != nil && !ui.stacked(c) && ui.paintVisible(c) {
		r.WithTextEffect(nil, func() { r.WithTextTint(nil, func() { ui.drawNode(r, c) }) })
	}
}
