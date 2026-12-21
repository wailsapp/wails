package nova

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// ShowcaseWidth and ShowcaseHeight preserve the supplied reference's density.
const ShowcaseWidth, ShowcaseHeight = 1312, 1199

// ShowcaseImages supplies optional media for the demonstration layouts.
type ShowcaseImages struct {
	Hero    *fluidui.Bitmap
	Photos  []*fluidui.Bitmap
	Avatars []*fluidui.Bitmap
}

// NewShowcase arranges live controls at the reference's desktop scale. Smaller
// windows scroll the board instead of squeezing controls below their text size.
func NewShowcase() fluidui.Element { return NewShowcaseWithImages(ShowcaseImages{}) }

func NewShowcaseWithImages(images ShowcaseImages) fluidui.Element {
	board := fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Px(ShowcaseWidth), Height: fluidui.Px(ShowcaseHeight), NoShrink: true}).ID("nova-board")
	board.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.FillVerticalGradient(b, 0, fluidui.RGB(0x0d1422), fluidui.RGB(0x070c13))
	}
	status := NewCaption("nova-demo-event", "")
	report := func(message string) func() { return func() { status.Widget.Text = message } }
	board = board.WithChildren(
		at(trafficLights("nova-lights"), 33, 23, 56, 12),
		at(textAt("nova-eyebrow", "U I   L I B R A R Y", 10, 400, true), 109, 23, 180, 14),
		at(textAt("nova-title", "Modern Components", 42, 700, false), 32, 43, 670, 49),
		at(textAt("nova-subtitle", "Beautiful building blocks for extraordinary apps.", 21, 400, true), 33, 94, 780, 27),
		at(NewText("nova-tagline-one", "Refined."), 1102, 28, 170, 20),
		at(NewText("nova-tagline-two", "Focused."), 1102, 48, 170, 20),
		at(NewCaption("nova-tagline-three", "Ready for what's next."), 1102, 68, 170, 20),
		at(sidebar(report, images), 21, 131, 169, 469),
		at(hero(report, images), 200, 131, 770, 244),
		at(notifications(report, images), 981, 131, 314, 244),
		at(buttonsPanel(report), 200, 385, 309, 168),
		at(inputsPanel(), 518, 385, 260, 168),
		at(togglesPanel(), 787, 385, 252, 168),
		at(selectionPanel(), 1048, 385, 247, 168),
		at(NewCard("nova-dropdown-backdrop", &fluidui.FlexStyle{}), 200, 563, 216, 271),
		at(projectCard(report, images), 21, 610, 277, 274),
		at(dropdownPanel(), 200, 563, 216, 271),
		at(menuPanel(report), 425, 563, 246, 271),
		at(tabsPanel(), 680, 563, 299, 176),
		at(badgesPanel(), 680, 749, 299, 176),
		at(progressPanel(report), 989, 563, 306, 271),
		at(tooltipsPanel(), 307, 839, 364, 86),
		at(searchPanel(), 989, 842, 306, 83),
		at(windowExample(report), 21, 934, 632, 244),
		at(layoutExample(report, images), 665, 934, 628, 244),
		at(status, 200, 1180, 800, 18),
	)
	scroll := NewScrollArea("nova-showcase", board)
	return fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)},
		scroll.WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)})).ID("nova-root")
}

func at(e fluidui.Element, x, y, w, h float64) fluidui.Element {
	style := fluidui.FlexStyle{}
	if e.Widget.Flex != nil {
		style = *e.Widget.Flex
	}
	style.Position, style.Left, style.Top = fluidui.Absolute, fluidui.Px(x), fluidui.Px(y)
	style.Width, style.Height, style.MinWidth, style.NoShrink = fluidui.Px(w), fluidui.Px(h), fluidui.Px(0), true
	return e.WithFlex(style)
}

func specimen(id, title string, children ...fluidui.Element) fluidui.Element {
	nodes := append([]fluidui.Element{at(NewHeading(id+"::title", title), 16, 12, 280, 21)}, children...)
	return NewCard(id, &fluidui.FlexStyle{}, nodes...)
}

func labelled(id, label string, control fluidui.Element) fluidui.Element {
	field := fluidui.NewField(fluidui.FieldProps{Label: label, Horizontal: true}, control).ID(id)
	caption, body := field.Children[0], field.Children[1]
	caption.Widget.Size = 12
	caption.Widget.PaintControl = paintText
	caption = caption.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(22), Grow: 1, MinWidth: fluidui.Px(0)})
	body = body.WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, NoShrink: true})
	field.Children = []fluidui.Element{body, caption}
	field.Widget.Disabled = control.Widget.Disabled
	field.Widget.Flex = &fluidui.FlexStyle{Gap: 10, AlignItems: fluidui.AlignCenter}
	return field
}

func buttonsPanel(report func(string) func()) fluidui.Element {
	primary := Button("nova-primary", "Primary").OnClick(report("Primary activated"))
	link := Button("nova-icon-action", "Icon").Variant(fluidui.Link).OnClick(report("Link action activated"))
	link.Widget.Icons.Leading = lucide.Link
	danger := Button("nova-delete", "Destructive").Variant(fluidui.Destructive).OnClick(report("Destructive action preview"))
	danger.Widget.Icons.Leading = lucide.Trash
	return specimen("nova-buttons", "Buttons", at(primary, 16, 44, 90, 37),
		at(Button("nova-secondary", "Secondary").Variant(fluidui.Secondary).OnClick(report("Secondary activated")), 115, 44, 95, 37),
		at(Button("nova-tertiary", "Tertiary").Variant(fluidui.Ghost).OnClick(report("Tertiary activated")), 225, 44, 59, 37),
		at(link, 16, 98, 86, 37),
		at(danger, 115, 98, 118, 37),
		at(NewIconButton("nova-more", "More actions", lucide.Ellipsis, fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: report("More actions activated")}), 250, 98, 43, 37))
}

func inputsPanel() fluidui.Element {
	return specimen("nova-inputs", "Text Inputs", at(NewSearchBar("nova-search-input", fluidui.InputProps{Placeholder: "Search anything..."}), 15, 40, 229, 32),
		at(Input("nova-email").Value("name@domain.com"), 15, 77, 229, 32),
		at(NewClearableInput("nova-edit", fluidui.InputProps{Value: "Wails v3"}), 15, 116, 229, 36))
}

func togglesPanel() fluidui.Element {
	percent := NewText("nova-slider-label", "75%")
	slider := Slider("nova-slider").Position(75).OnChange(func(n float64) { percent.Widget.Text = fmt.Sprintf("%.0f%%", n) })
	volume := Slider("nova-volume").Position(25)
	volume.Widget.Variant = fluidui.Secondary
	off := Switch("nova-switch-off")
	off.Widget.Flex.Width = fluidui.Px(44)
	disabled := Switch("nova-switch-disabled").Disabled()
	disabled.Widget.Flex.Width = fluidui.Px(38)
	return specimen("nova-toggles", "Toggles & Sliders",
		at(labelled("nova-switch-on-row", "On", Switch("nova-switch-on").Checked()), 19, 44, 110, 22),
		at(labelled("nova-switch-off-row", "Off", off), 145, 44, 87, 22),
		at(labelled("nova-switch-enabled-row", "Enabled", Switch("nova-switch-enabled").Checked()), 19, 77, 118, 22),
		at(labelled("nova-switch-disabled-row", "Disabled", disabled), 145, 77, 102, 22),
		at(slider, 11, 110, 199, 22),
		at(percent, 211, 110, 35, 22),
		at(NewIcon("nova-volume-low", lucide.VolumeX), 19, 140, 16, 16),
		at(volume, 40, 138, 167, 22),
		at(NewIcon("nova-volume-high", lucide.Volume2), 217, 140, 16, 16))
}

func selectionPanel() fluidui.Element {
	return specimen("nova-selection", "Checkboxes & Radio",
		at(labelled("nova-checked-row", "Checked", Checkbox("nova-check").Checked()), 15, 47, 114, 22),
		at(labelled("nova-unchecked-row", "Unchecked", Checkbox("nova-uncheck")), 15, 78, 114, 22),
		at(labelled("nova-disabled-row", "Disabled", Checkbox("nova-check-disabled").Checked().Disabled()), 15, 109, 114, 22),
		at(NewRadioGroup("nova-radio", fluidui.RadioGroupProps{Value: "selected", Options: []fluidui.Choice{{Value: "selected", Text: "Selected"}, {Value: "unselected", Text: "Unselected"}, {Value: "disabled", Text: "Disabled", Disabled: true}}}), 145, 47, 102, 87))
}

func dropdownPanel() fluidui.Element {
	props := fluidui.SelectProps{Placeholder: "Choose an option", Options: []fluidui.SelectOption{{Value: "one", Label: "Option 1"}, {Value: "two", Label: "Option 2"}, {Value: "three", Label: "Option 3"}, {Value: "four", Label: "Option 4"}}}
	selectBox := NewSelect("nova-select", props)
	list := NewOptionList("nova-option-list", fluidui.RadioGroupProps{Value: "one", Options: []fluidui.Choice{{Value: "one", Text: "Option 1"}, {Value: "two", Text: "Option 2"}, {Value: "three", Text: "Option 3"}, {Value: "four", Text: "Option 4"}}, OnChange: func(value string) { selectBox.Widget.Choice = value }})
	list.Widget.Paint = nil
	popup := NewCard("nova-option-popup", &fluidui.FlexStyle{},
		at(NewCaption("nova-option-placeholder", "Choose an option"), 10, 5, 168, 20),
		at(list, 0, 28, 184, 108))
	panel := specimen("nova-dropdown", "Dropdown / Select", at(selectBox, 16, 46, 184, 32),
		at(popup, 16, 84, 184, 137))
	// The reference's expanded list overlaps the neighbouring project card.
	// Its backdrop is a separate board layer so only the list covers the card.
	panel.Widget.Paint = nil
	return panel
}

func menuPanel(report func(string) func()) fluidui.Element {
	action := func(value string) { report("Menu: " + value)() }
	return specimen("nova-menus", "Menus", at(NewMenuPanel("nova-menu", []MenuAction{
		{Label: "New", Shortcut: "⌘N", Icon: lucide.File, OnAction: action}, {Label: "Open...", Shortcut: "⌘O", Icon: lucide.FolderClosed, OnAction: action}, {Label: "Save", Shortcut: "⌘S", Icon: lucide.Save, OnAction: action}, {},
		{Label: "Share", Icon: lucide.FileUp, Children: []fluidui.SelectOption{{Value: "copy-link", Label: "Copy link"}, {Value: "export", Label: "Export file"}}, OnAction: action},
		{Label: "Duplicate", Shortcut: "⌘D", Icon: lucide.Copy, OnAction: action}, {Label: "Rename", Shortcut: "⌘R", Icon: lucide.TextCursorInput, OnAction: action}, {},
		{Label: "Move to...", Icon: lucide.FolderInput, Children: []fluidui.SelectOption{{Value: "projects", Label: "Projects"}, {Value: "archive", Label: "Archive"}}, OnAction: action},
		{Label: "Delete", Icon: lucide.Trash, Destructive: true, OnAction: action},
	}), 18, 33, 209, 230))
}

func tabsPanel() fluidui.Element {
	panel := func(id, title, description string) fluidui.Element {
		return NewCard(id, &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4, Padding: fluidui.AllEdges(14), Height: fluidui.Px(66)}, NewText(id+"::title", title), textAt(id+"::description", description, 10, 400, true))
	}
	tabs := NewTabs("nova-tabs", fluidui.TabsProps{Items: []fluidui.TabItem{
		{Value: "general", Text: "General", Children: []fluidui.Element{panel("nova-tab-general", "Title", "A clean and modern tab interface for your settings.")}},
		{Value: "appearance", Text: "Appearance", Children: []fluidui.Element{panel("nova-tab-appearance", "Appearance", "Midnight surfaces and luminous blue actions.")}},
		{Value: "advanced", Text: "Advanced", Children: []fluidui.Element{panel("nova-tab-advanced", "Advanced", "Native keyboard and input behaviour.")}},
	}})
	tabs.Widget.Flex.Gap = 12
	return specimen("nova-tabs-panel", "Tabs", at(tabs, 15, 39, 269, 115))
}

func badgesPanel() fluidui.Element {
	panel := specimen("nova-badges", "Badges")
	for i, item := range []struct {
		text    string
		variant fluidui.Variant
	}{{"Default", fluidui.Secondary}, {"Primary", fluidui.Default}, {"Success", Success}, {"Warning", Warning}, {"Danger", fluidui.Destructive}, {"Info", Info}} {
		panel = panel.WithChildren(at(NewBadge(fmt.Sprintf("nova-badge-%d", i), item.text, item.variant), 15+float64(i%3)*91, 40+float64(i/3)*41, 78, 30))
	}
	return panel
}

func progressPanel(report func(string) func()) fluidui.Element {
	return specimen("nova-progress-panel", "Progress & Status", at(NewProgress("nova-progress", .68), 16, 46, 243, 8),
		at(NewCaption("nova-progress-percentage", "68%"), 268, 40, 40, 20),
		at(NewProgressRing("nova-ring", .68), 16, 79, 66, 66),
		at(NewText("nova-upload-label", "Uploading files..."), 90, 89, 130, 24),
		at(NewCaption("nova-upload-detail", "3 of 5 complete"), 90, 111, 130, 20),
		at(Button("nova-upload-cancel", "Cancel").Variant(fluidui.Outline).OnClick(report("Upload cancelled")), 210, 96, 80, 32),
		at(NewStatus("nova-status-success", "Completed successfully", "", StatusSuccess), 20, 158, 255, 20),
		at(NewStatus("nova-status-info", "In progress...", "", StatusInfo), 20, 184, 255, 20),
		at(NewStatus("nova-status-waiting", "Waiting in queue...", "", StatusWaiting), 20, 210, 255, 20),
		at(NewStatus("nova-status-danger", "Something went wrong", "", StatusDanger), 20, 236, 270, 20))
}

func tooltipsPanel() fluidui.Element {
	tooltip := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 5, fluidui.RGB(0x0c111a))
		r.Border(b, 5, 1, r.Theme.Input)
		r.Polygon([][2]float64{{b.X + b.W/2 - 5, b.Y + b.H}, {b.X + b.W/2, b.Y + b.H + 5}, {b.X + b.W/2 + 5, b.Y + b.H}}, r.Theme.Input)
		r.Text(b, "This is a tooltip", 12, 400, r.Theme.Foreground, true)
	}).ID("nova-tooltip-preview")
	anchor := NewIconButton("nova-tooltip-anchor", "This is a tooltip", lucide.Info, fluidui.ButtonProps{Variant: fluidui.Ghost})
	anchor.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		b := fluidui.Rect{X: w.Bounds.X + (w.Bounds.W-20)/2, Y: w.Bounds.Y + (w.Bounds.H-20)/2, W: 20, H: 20}
		r.Shadow(b, 10, 9, opacity(r.Theme.Ring, .4))
		r.Fill(b, 10, fluidui.RGB(0x112a4f))
		drawIcon(r, b.Inset(1), lucide.Info, r.Theme.AccentForeground)
		if s.Focused {
			r.Border(b.Inset(-3), 13, 1, r.Theme.Ring)
		}
		return true
	}
	return specimen("nova-tooltips", "Tooltips", at(tooltip, 125, 21, 127, 29),
		at(anchor, 174, 57, 26, 24))
}

func searchPanel() fluidui.Element {
	search := NewSearchBar("nova-command-search", fluidui.InputProps{Placeholder: "Search..."})
	hint := fluidui.NewKbd("⌘K").ID("nova-command-key")
	search.Children = append(search.Children, fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{Align: fluidui.InputGroupInlineEnd}, hint).ID("nova-command-addon"))
	return specimen("nova-search-panel", "Search Bar", at(search, 16, 38, 275, 34))
}
