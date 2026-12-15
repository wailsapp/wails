package main

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// overlayContent is the body shared by the modal demos: a real input and a
// button that closes the overlay named by target.
func overlayContent(id, target string) fluidui.Element {
	return fluidui.NewFlex(id, fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(280)},
		fluidui.NewInput(id+"-input", fluidui.InputProps{Placeholder: "A real native input"}),
		fluidui.NewButton(id+"-done", "Done", fluidui.ButtonProps{CloseTarget: target})).WithBounds(fluidui.Rect{X: 24, Y: 100})
}

func demoDialog() fluidui.Element {
	return column("dialog-demo",
		fluidui.NewButton("dialog-open", "Open dialog", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dialog-overlay"}),
		fluidui.NewDialog("dialog-overlay", fluidui.DialogProps{
			Title: "Edit profile", Description: "Changes are held in Go widget state.",
			Options: fluidui.DialogOptions{ContentID: "dialog-body"}}, overlayContent("dialog-body", "dialog-overlay")))
}

func demoAlertDialog() fluidui.Element {
	status := fluidui.NewText("alertdialog-status", "", fluidui.TextProps{})
	content := fluidui.NewFlex("alertdialog-body", fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Width: fluidui.Px(280)},
		fluidui.NewButton("alertdialog-cancel", "Cancel", fluidui.ButtonProps{Variant: fluidui.Outline, CloseTarget: "alertdialog-overlay"}),
		fluidui.NewButton("alertdialog-continue", "Continue", fluidui.ButtonProps{CloseTarget: "alertdialog-overlay", OnClick: func() { status.Widget.Text = "Continued" }})).
		WithBounds(fluidui.Rect{X: 24, Y: 100})
	return column("alertdialog-demo",
		fluidui.NewButton("alertdialog-open", "Open alert dialog", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "alertdialog-overlay"}),
		fluidui.NewAlertDialog("alertdialog-overlay", fluidui.AlertDialogProps{
			Title: "Continue with this action?", Description: "A modal confirmation with keyboard focus management.",
			Options: fluidui.AlertDialogOptions{CancelID: "alertdialog-cancel"}}, content).WithBounds(fluidui.Rect{W: 440, H: 300}),
		status)
}

func demoSheet() fluidui.Element {
	return column("sheet-demo",
		fluidui.NewButton("sheet-open", "Open sheet", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "sheet-overlay"}),
		fluidui.NewSheet("sheet-overlay", fluidui.SheetProps{
			Title: "Settings", Description: "An independently scrollable side panel.",
			Options: fluidui.SheetOptions{Side: fluidui.SheetRight, Extent: 380}}, overlayContent("sheet-body", "sheet-overlay")))
}

func demoPopover() fluidui.Element {
	return column("popover-demo",
		fluidui.NewButton("popover-open", "Open popover", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "popover-overlay"}),
		fluidui.NewPopover("popover-overlay", fluidui.PopoverProps{
			Title: "Dimensions", Description: "Edit the value below.",
			Options: fluidui.PopoverOptions{AnchorID: "popover-open", Align: fluidui.PopoverStart, CollisionPadding: 8}},
			overlayContent("popover-body", "popover-overlay")).WithBounds(fluidui.Rect{W: 360, H: 240}))
}

var demoDrawerHandle *fluidui.Drawer

func demoDrawer() fluidui.Element {
	return fluidui.NewFlex("drawer-host", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14},
		fluidui.NewButton("drawer-open", "Open drawer", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
			if demoDrawerHandle != nil {
				_ = demoDrawerHandle.Open()
			}
		}}))
}

func mountDrawer(u *fluidui.UI, host string) error {
	d, err := u.AddDrawer(fluidui.DrawerOptions{ID: "drawer-panel", Parent: host, Title: "Move goal",
		Description: "Drag the handle or use its arrow keys to choose a snap point.",
		Content: []fluidui.Element{
			fluidui.NewTypography("drawer-copy", "The drawer holds native controls and its own scroll area.", fluidui.TypographyProps{}),
			fluidui.NewSlider("drawer-slider", fluidui.SliderProps{Value: 65, Max: 100})},
		Footer: []fluidui.Element{fluidui.NewButton("drawer-close", "Done", fluidui.ButtonProps{CloseTarget: "drawer-panel"})}})
	demoDrawerHandle = d
	return err
}

var demoToaster *fluidui.Toaster

func demoToast() fluidui.Element {
	return row("toast-host",
		fluidui.NewButton("toast-show", "Show notification", fluidui.ButtonProps{OnClick: func() {
			if demoToaster != nil {
				_, _ = demoToaster.Add(fluidui.ToastOptions{Title: "Changes saved", Description: "This notification expires after five seconds. Hover to pause.", ActionLabel: "Undo", OnAction: func() {}})
			}
		}}),
		fluidui.NewButton("toast-error", "Show error", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: func() {
			if demoToaster != nil {
				_, _ = demoToaster.Add(fluidui.ToastOptions{Title: "Something went wrong", Description: "Errors include a readable explanation.", Variant: fluidui.Destructive})
			}
		}}))
}

func mountToast(u *fluidui.UI, host string) error {
	t, err := u.AddToaster(fluidui.ToasterOptions{ID: "toaster"})
	demoToaster = t
	return err
}

func demoContextMenu() fluidui.Element {
	status := fluidui.NewText("context-status", "Right-click the area (or focus it and press Shift+F10)", fluidui.TextProps{})
	area := fluidui.NewContextMenu("context-area", fluidui.ContextMenuProps{Options: menuOptions(), OnAction: func(v string) { status.Widget.Text = "Selected: " + v }},
		fluidui.NewText("context-hint", "Right-click here", fluidui.TextProps{})).WithWidth(fluidui.Px(420)).WithHeight(fluidui.Px(140))
	area.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { r.Border(b, 10, 1, r.Theme.Border) }
	return column("context-demo", area, status)
}

func menuOptions() []fluidui.SelectOption {
	return []fluidui.SelectOption{
		{Value: "new", Label: "New file", Shortcut: "Ctrl+N"}, {Value: "save", Label: "Save", Shortcut: "Ctrl+S"},
		{Value: "sep", Kind: fluidui.MenuSeparator},
		{Value: "sidebar", Label: "Show sidebar", Kind: fluidui.MenuCheckbox, Checked: true},
		{Value: "more", Label: "More", Children: []fluidui.SelectOption{{Value: "settings", Label: "Settings"}, {Value: "about", Label: "About"}}}}
}

func demoMenubar() fluidui.Element {
	return column("menubar-demo",
		fluidui.NewFlex("menubar-host", fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(420)}),
		fluidui.NewText("menubar-status", "Open a menu", fluidui.TextProps{}))
}

func mountMenubar(u *fluidui.UI, host string) error {
	_, err := u.AddMenubar(fluidui.MenubarOptions{ID: "menubar-bar", Parent: host,
		Menus: []fluidui.MenubarMenu{
			{ID: "file", Label: "File", Items: menuOptions()},
			{ID: "edit", Label: "Edit", Items: []fluidui.SelectOption{{Value: "undo", Label: "Undo"}, {Value: "redo", Label: "Redo"}}},
			{ID: "view", Label: "View", Items: []fluidui.SelectOption{{Value: "zoom", Label: "Zoom in"}}}},
		OnAction: func(v string) { say(u, "menubar-status", "Action: "+v) }})
	return err
}
