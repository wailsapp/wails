package fluiduidemo

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func studyControls(d *Demo) fluidui.Element {
	left := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Basis: fluidui.Px(420), Grow: 1, MinWidth: fluidui.Px(300), Gap: 24}, studySwitches(d), studyPlans(d), studyDisclosures(d)).ID("study-controls-left")
	right := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Basis: fluidui.Px(420), Grow: 1, MinWidth: fluidui.Px(300), Gap: 24}, studyCheckboxes(d), studyTabs(d), studyProgress(d)).ID("study-controls-right")
	board := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Padding: fluidui.AllEdges(24), Gap: 24},
		fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 24, AlignItems: fluidui.AlignStart}, left, right).ID("study-controls-columns"), studyEditors(d), studySpecialized(d)).ID("study-controls-board")
	return fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, board).ID("study-controls-scroll").WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)})
}

func studySection(id, title, description string, children ...fluidui.Element) fluidui.Element {
	body := []fluidui.Element{studioText(id+"-title", title, 16, 600, false), studioText(id+"-description", description, 12, 400, true).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(20), NoShrink: true, Margin: fluidui.Edges{Bottom: 6}})}
	body = append(body, children...)
	e := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(20), Gap: 6}, body...).ID(id)
	e.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 8, r.Theme.Card)
		r.Border(b, 8, 1, r.Theme.Border)
	}
	return e
}

func studySetting(id, title, description string, control fluidui.Element) fluidui.Element {
	label := title
	control.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &label}
	text := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, MinWidth: fluidui.Px(0), Gap: 3}, studioText(id+"-label", title, 13, 400, false).For(control.Widget.ID), studioText(id+"-hint", description, 12, 400, true)).ID(id + "-text")
	return fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(40), Gap: 16, AlignItems: fluidui.AlignCenter, NoShrink: true}, text, control).ID(id)
}

func studySwitches(d *Demo) fluidui.Element {
	rows := []fluidui.Element{}
	for i, item := range []struct {
		id, title, hint string
		checked         bool
	}{{"notifications", "Notifications", "Banners, sounds and badges", true}, {"badges", "Badges", "The unread count on the icon", true}, {"haptics", "Haptics", "Feedback when values change", false}, {"data", "Low data mode", "Load smaller previews", false}} {
		item := item
		if i > 0 {
			rows = append(rows, dividerLine("study-switch-rule-"+item.id))
		}
		rows = append(rows, studySetting("study-setting-"+item.id, item.title, item.hint, fluidui.NewSwitch(fluidui.SwitchProps{Checked: item.checked, OnChange: func(v bool) { d.status(fmt.Sprintf("%s: %t", item.title, v)) }}).ID("study-switch-"+item.id)))
	}
	return studySection("study-switches", "Switch", "Settings that take effect immediately", rows...)
}

func studyPlans(d *Demo) fluidui.Element {
	chosen := "Plus"
	button := fluidui.Button("Continue with Plus").ID("study-plan-continue").OnClick(func() { d.status(chosen + " plan selected") })
	names := []string{"Free", "Plus", "Team", "Enterprise"}
	hints := []string{"One device, 5 GB", "Three devices, 200 GB", "A shared library, 2 TB", "Managed by your organisation"}
	prices := []string{"$0", "$3 / mo", "$12 / mo", "—"}
	plans := fluidui.NewRadioGroup(fluidui.RadioGroupProps{Value: "plus", Options: []fluidui.Choice{{Value: "free", Text: "Free"}, {Value: "plus", Text: "Plus"}, {Value: "team", Text: "Team"}, {Value: "enterprise", Text: "Enterprise", Disabled: true}}, OnChange: func(v string) {
		for i, value := range []string{"free", "plus", "team", "enterprise"} {
			if v == value {
				chosen = names[i]
			}
		}
		button.Widget.Text = "Continue with " + chosen
		d.status("Plan: " + chosen)
	}}).ID("study-plan")
	plans.Widget.Flex.Gap = 8
	for i := range plans.Children {
		child := &plans.Children[i]
		child.Widget.Flex.Height, child.Widget.Flex.NoShrink = fluidui.Px(44), true
		label := child.Children[1]
		label.Widget.Flex.Grow = 0
		child.Children[1] = fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, MinWidth: fluidui.Px(0), Gap: 1}, label, studioText(fmt.Sprintf("study-plan-hint-%d", i), hints[i], 12, 400, true)).ID(fmt.Sprintf("study-plan-text-%d", i))
		child.Children = append(child.Children, studioText(fmt.Sprintf("study-plan-price-%d", i), prices[i], 12, 500, true))
	}
	return studySection("study-plans", "Radio", "One choice from a small, visible set", plans, fluidui.NewFlex(fluidui.FlexStyle{Justify: fluidui.JustifyEnd, Margin: fluidui.Edges{Top: 8}}, button).ID("study-plan-action"))
}

func studyCheckboxes(d *Demo) fluidui.Element {
	checks := []*fluidui.Widget{}
	counts := []int{1204, 86, 312, 48}
	caption := studioText("study-checkbox-count", "Showing 1,338 items · 3 of 4 selected", 12, 400, true)
	all := fluidui.NewCheckbox(fluidui.CheckboxProps{}).ID("study-checkbox-all")
	refresh := func() {
		n, total := 0, 0
		for i, w := range checks {
			if w.Checked {
				n++
				total += counts[i]
			}
		}
		all.Widget.Checked = n == len(checks)
		all.Widget.Indeterminate = n > 0 && n < len(checks)
		caption.Widget.Text = fmt.Sprintf("Showing %s items · %d of 4 selected", studyInteger(total), n)
	}
	all.Widget.OnEvent = func(event fluidui.Event) {
		if event.Type == fluidui.Change {
			for _, w := range checks {
				w.Checked = all.Widget.Checked
			}
			refresh()
			d.status("Updated media filter")
		}
	}
	rows := []fluidui.Element{fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(28), Gap: 10, AlignItems: fluidui.AlignCenter}, all, studioText("study-checkbox-all-label", "Select all", 13, 600, false).For("study-checkbox-all")).ID("study-checkbox-all-row"), dividerLine("study-check-all-rule")}
	for i, item := range []struct{ id, text string }{{"photos", "Photos"}, {"videos", "Videos"}, {"screenshots", "Screenshots"}, {"live", "Live Photos"}} {
		checkbox := fluidui.NewCheckbox(fluidui.CheckboxProps{Checked: i != 2, OnChange: func(bool) { refresh() }}).ID("study-checkbox-" + item.id)
		label := item.text
		checkbox.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &label}
		checks = append(checks, checkbox.Widget)
		rows = append(rows, fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(28), Gap: 10, AlignItems: fluidui.AlignCenter}, checkbox, studioText("study-checkbox-label-"+item.id, item.text, 13, 400, false).For(checkbox.Widget.ID), fluidui.NewFlex(fluidui.FlexStyle{Grow: 1}).ID("study-checkbox-space-"+item.id), studioText("study-checkbox-total-"+item.id, studyInteger(counts[i]), 11, 400, true)).ID("study-checkbox-row-"+item.id))
	}
	refresh()
	rows = append(rows, caption.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(20), Margin: fluidui.Edges{Top: 6}, NoShrink: true}))
	return studySection("study-checkboxes", "Checkbox", "Filter the collection with independent choices", rows...)
}
func studyInteger(n int) string {
	if n >= 1000 {
		return fmt.Sprintf("%d,%03d", n/1000, n%1000)
	}
	return fmt.Sprint(n)
}

func studyTabs(d *Demo) fluidui.Element {
	metrics := func(prefix string, labels, values []string) []fluidui.Element {
		rows := []fluidui.Element{}
		for i, label := range labels {
			rows = append(rows, fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(30), AlignItems: fluidui.AlignCenter}, studioText(fmt.Sprintf("%s-label-%d", prefix, i), label, 13, 400, false), fluidui.NewFlex(fluidui.FlexStyle{Grow: 1}).ID(fmt.Sprintf("%s-space-%d", prefix, i)), studioText(fmt.Sprintf("%s-value-%d", prefix, i), values[i], 12, 500, true)).ID(fmt.Sprintf("%s-%d", prefix, i)))
		}
		return rows
	}
	tabs := fluidui.NewTabs(fluidui.TabsProps{Value: "overview", Items: []fluidui.TabItem{
		{Value: "overview", Text: "Overview", Children: metrics("study-overview", []string{"Visitors", "Sign-ups", "Conversion"}, []string{"12,480", "342", "2.74%"})},
		{Value: "activity", Text: "Activity", Children: metrics("study-activity", []string{"Today", "This week", "This month"}, []string{"48 events", "310 events", "1,204 events"})},
		{Value: "members", Text: "Members", Children: metrics("study-members", []string{"Editors", "Viewers", "Invitations"}, []string{"8", "24", "2 pending"})},
		{Value: "billing", Text: "Billing", Disabled: true}}, OnChange: studyStatus(d, "Section")}).ID("study-control-tabs")
	return studySection("study-tabs", "Tabs", "Switch sections while preserving their state", tabs)
}

func studyDisclosures(d *Demo) fluidui.Element {
	return studySection("study-collapsible", "Collapsible", "Reveal detail without leaving the workspace",
		disclosure("study-disclosure-storage", "Storage", false, studioText("study-storage-detail", "212 GB used · 44 GB available", 12, 400, false), fluidui.NewProgress(212.0/256).ID("study-storage-progress")),
		disclosure("study-disclosure-advanced", "Advanced", false, studySetting("study-advanced-setting", "Sync on launch", "Keep your local collection current", fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("study-sync"))))
}

func studyProgress(d *Demo) fluidui.Element {
	progress := fluidui.NewProgress(0).ID("study-upload-progress")
	percent := studioText("study-upload-percent", "0%", 12, 500, true)
	reset := fluidui.Button("Reset").ID("study-upload-reset").Variant(fluidui.Outline).Disabled(true)
	send := fluidui.Button("Send").ID("study-upload-send")
	send.Widget.OnEvent = func(event fluidui.Event) {
		if event.Type == fluidui.Click {
			progress.Widget.Value = min(1, progress.Widget.Value+.25)
			percent.Widget.Text = fmt.Sprintf("%.0f%%", progress.Widget.Value*100)
			reset.Widget.Disabled = false
			send.Widget.Disabled = progress.Widget.Value == 1
			d.status("Sample upload advanced")
		}
	}
	reset.Widget.OnEvent = func(event fluidui.Event) {
		if event.Type == fluidui.Click {
			progress.Widget.Value = 0
			percent.Widget.Text = "0%"
			reset.Widget.Disabled = true
			send.Widget.Disabled = false
		}
	}
	return studySection("study-progress", "Progress", "Transfer status with an explicit next action", studySetting("study-upload", "Upload", "24 photos to send", percent), progress, dividerLine("study-upload-rule"),
		studySetting("study-backup", "Backup", "Preparing · waiting for size", fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter}, fluidui.NewSpinner().ID("study-backup-spinner").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(16), Height: fluidui.Px(16), NoShrink: true}), studioText("study-backup-preparing", "Preparing", 12, 400, true)).ID("study-backup-state")),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Margin: fluidui.Edges{Top: 12}}, send, reset).ID("study-progress-actions"))
}

func studyEditors(d *Demo) fluidui.Element {
	options := []fluidui.SelectOption{{Value: "design", Label: "Design"}, {Value: "engineering", Label: "Engineering"}, {Value: "product", Label: "Product"}}
	left := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Basis: fluidui.Px(360), Grow: 1, MinWidth: fluidui.Px(260), Gap: 16},
		studyField("study-name-field", "Project name", fluidui.NewInput(fluidui.InputProps{Value: "Desktop workspace", OnChange: studyStatus(d, "Project name")}).ID("study-input")),
		studyField("study-description-field", "Description", fluidui.NewTextarea(fluidui.TextareaProps{Value: "A clear, focused place for the team's work.", OnChange: studyStatus(d, "Description")}).ID("study-textarea")),
		studyField("study-select-field", "Discipline", fluidui.NewSelect(fluidui.SelectProps{Value: "design", Options: options, OnChange: studyStatus(d, "Discipline")}).ID("study-select"))).ID("study-editors-left")
	right := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Basis: fluidui.Px(360), Grow: 1, MinWidth: fluidui.Px(260), Gap: 16},
		studyField("study-combobox-field", "Assignee", fluidui.NewCombobox(fluidui.ComboboxProps{Options: fluidui.ComboboxOptions{Selected: "ada", ShowClear: true, Options: []fluidui.ComboboxOption{{Value: "ada", Text: "Ada Lovelace"}, {Value: "grace", Text: "Grace Hopper"}, {Value: "alan", Text: "Alan Turing"}}}, OnChange: func(v fluidui.ComboboxSelection) { d.status("Assignee: " + v.Text) }}).ID("study-combobox")),
		studyField("study-number-field", "Review interval", numberField("study-number", 14, 1, 90, 1, d.value("Days"))),
		studyField("study-invalid-field", "Email address", fluidui.NewInput(fluidui.InputProps{Value: "ada@", Invalid: true}).ID("study-invalid")), studioText("study-invalid-help", "Enter a complete email address.", 11, 400, true),
		studyField("study-disabled-field", "Organisation", fluidui.NewInput(fluidui.InputProps{Value: "Managed by your organisation", Disabled: true}).ID("study-disabled"))).ID("study-editors-right")
	return studySection("study-editors", "Text and selection", "Shared editor geometry, labels and complete states", fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 24, AlignItems: fluidui.AlignStart}, left, right).ID("study-editor-columns"))
}

func studySpecialized(d *Demo) fluidui.Element {
	progress := fluidui.NewProgress(.64).ID("study-value-progress")
	slider := fluidui.NewSlider(fluidui.SliderProps{Value: 64, OnChange: func(v float64) { progress.Widget.Value = v / 100; d.status(fmt.Sprintf("Level: %.0f%%", v)) }}).ID("study-slider")
	actions := row("study-actions", fluidui.Button("Apply changes").ID("study-action-primary").OnClick(d.action("Changes applied")), fluidui.Button("Cancel").ID("study-action-outline").Variant(fluidui.Outline).OnClick(d.action("Changes cancelled")), fluidui.Button("Unavailable").ID("study-action-disabled").Disabled(true), fluidui.NewButton("Refresh", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: d.action("Refreshed"), Icons: fluidui.IconSlots{Leading: lucide.RefreshCw}, IconOnly: true}).ID("study-action-icon"), fluidui.Button("Open dialog").ID("study-action-dialog").Variant(fluidui.Outline).Trigger("study-controls-dialog"))
	return studySection("study-specialized", "Values and feedback", "Precision controls share the same visual language", actions,
		fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 24, AlignItems: fluidui.AlignStart},
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Basis: fluidui.Px(260), Grow: 1}, studyField("study-slider-field", "Level", slider), progress, fluidui.NewDial(fluidui.SliderProps{Value: 64, OnChange: d.value("Dial")}).ID("study-dial"), fluidui.NewNotification(fluidui.NotificationProps{Title: "Changes saved", Description: "Your workspace is up to date.", Severity: fluidui.ToneSuccess, OnDismiss: d.action("Notice dismissed")}).ID("study-notification")).ID("study-values-sliders"),
			colorEditor("study-color", fluidui.RGB(0x6655d9), nil).WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Basis: fluidui.Px(300), Grow: 1, MinWidth: fluidui.Px(240)})).ID("study-values"))
}

func studyControlDialog(d *Demo) fluidui.Element {
	footer := fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Justify: fluidui.JustifyEnd},
		fluidui.Button("Cancel").ID("study-dialog-cancel").Variant(fluidui.Outline).OnClick(func() { _ = d.UI.CloseOverlay("study-controls-dialog") }),
		fluidui.Button("Save preferences").ID("study-dialog-save").OnClick(func() { d.status("Preferences saved"); _ = d.UI.CloseOverlay("study-controls-dialog") })).ID("study-dialog-footer")
	return fluidui.NewDialog(fluidui.DialogProps{Title: "Workspace preferences", Description: "An example of the same controls in a modal surface.", Options: fluidui.DialogOptions{FooterID: "study-dialog-footer"}}, studyField("study-dialog-name-field", "Workspace name", fluidui.NewInput(fluidui.InputProps{Value: "Borealis"}).ID("study-dialog-name")), footer).ID("study-controls-dialog")
}
