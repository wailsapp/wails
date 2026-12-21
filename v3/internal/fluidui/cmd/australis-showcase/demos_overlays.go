package main

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// overlayContent is the body shared by the modal demos: a real input and a
// button that closes the overlay named by target.
func overlayContent(id, target string) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(280)},
		fluidui.NewInput(fluidui.InputProps{Placeholder: "A real native input"}).ID(id+"-input"),
		fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: target}).ID(id+"-done")).ID(id).WithBounds(fluidui.Rect{X: 24, Y: 100})
}

func demoDialog() fluidui.Element {
	return column("dialog-demo",
		fluidui.NewButton("Open dialog", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dialog-overlay"}).ID("dialog-open"),
		fluidui.NewDialog(fluidui.DialogProps{
			Title: "Edit profile", Description: "Changes are held in Go widget state.",
			Options: fluidui.DialogOptions{ContentID: "dialog-body"}}, overlayContent("dialog-body", "dialog-overlay")).ID("dialog-overlay"))
}

func demoAlertDialog() fluidui.Element {
	status := fluidui.NewText("", fluidui.TextProps{}).ID("alertdialog-status")
	content := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Width: fluidui.Px(280)},
		fluidui.NewButton("Cancel", fluidui.ButtonProps{Variant: fluidui.Outline, CloseTarget: "alertdialog-overlay"}).ID("alertdialog-cancel"),
		fluidui.NewButton("Continue", fluidui.ButtonProps{CloseTarget: "alertdialog-overlay", OnClick: func() { status.Widget.Text = "Continued" }}).ID("alertdialog-continue")).ID("alertdialog-body").
		WithBounds(fluidui.Rect{X: 24, Y: 100})
	return column("alertdialog-demo",
		fluidui.NewButton("Open alert dialog", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "alertdialog-overlay"}).ID("alertdialog-open"),
		fluidui.NewAlertDialog(fluidui.AlertDialogProps{
			Title: "Continue with this action?", Description: "A modal confirmation with keyboard focus management.",
			Options: fluidui.AlertDialogOptions{CancelID: "alertdialog-cancel"}}, content).ID("alertdialog-overlay").WithBounds(fluidui.Rect{W: 440, H: 300}),
		status)
}

func demoSheet() fluidui.Element {
	return column("sheet-demo",
		fluidui.NewButton("Open sheet", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "sheet-overlay"}).ID("sheet-open"),
		fluidui.NewSheet(fluidui.SheetProps{
			Title: "Settings", Description: "An independently scrollable side panel.",
			Options: fluidui.SheetOptions{Side: fluidui.SheetRight, Extent: 380}}, overlayContent("sheet-body", "sheet-overlay")).ID("sheet-overlay"))
}

func demoPopover() fluidui.Element {
	return column("popover-demo",
		fluidui.NewButton("Open popover", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "popover-overlay"}).ID("popover-open"),
		fluidui.NewPopover(fluidui.PopoverProps{
			Title: "Dimensions", Description: "Edit the value below.",
			Options: fluidui.PopoverOptions{AnchorID: "popover-open", Align: fluidui.PopoverStart, CollisionPadding: 8}},
			overlayContent("popover-body", "popover-overlay")).ID("popover-overlay").WithBounds(fluidui.Rect{W: 360, H: 240}))
}

var demoDrawerHandle *fluidui.Drawer

func demoDrawer() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14},
		fluidui.NewButton("Open drawer", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
			if demoDrawerHandle != nil {
				_ = demoDrawerHandle.Open()
			}
		}}).ID("drawer-open")).ID("drawer-host")
}

func mountDrawer(u *fluidui.UI, host string) error {
	d, err := u.AddDrawer(fluidui.DrawerOptions{ID: "drawer-panel", Parent: host, Title: "Move goal",
		Description: "Drag the handle or use its arrow keys to choose a snap point.",
		Content: []fluidui.Element{
			fluidui.NewTypography("The drawer holds native controls and its own scroll area.", fluidui.TypographyProps{}).ID("drawer-copy"),
			fluidui.NewSlider(fluidui.SliderProps{Value: 65, Max: 100}).ID("drawer-slider")},
		Footer: []fluidui.Element{fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "drawer-panel"}).ID("drawer-close")}})
	demoDrawerHandle = d
	return err
}

var demoToaster *fluidui.Toaster

func demoToast() fluidui.Element {
	return row("toast-host",
		fluidui.NewButton("Show notification", fluidui.ButtonProps{OnClick: func() {
			if demoToaster != nil {
				_, _ = demoToaster.Add(fluidui.ToastOptions{Title: "Changes saved", Description: "This notification expires after five seconds. Hover to pause.", ActionLabel: "Undo", OnAction: func() {}})
			}
		}}).ID("toast-show"),
		fluidui.NewButton("Show error", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: func() {
			if demoToaster != nil {
				_, _ = demoToaster.Add(fluidui.ToastOptions{Title: "Something went wrong", Description: "Errors include a readable explanation.", Variant: fluidui.Destructive})
			}
		}}).ID("toast-error"))
}

func mountToast(u *fluidui.UI, host string) error {
	t, err := u.AddToaster(fluidui.ToasterOptions{ID: "toaster"})
	demoToaster = t
	return err
}

func demoContextMenu() fluidui.Element {
	status := fluidui.NewText("Right-click the area (or focus it and press Shift+F10)", fluidui.TextProps{}).ID("context-status")
	area := fluidui.NewContextMenu(fluidui.ContextMenuProps{Options: menuOptions(), OnAction: func(v string) { status.Widget.Text = "Selected: " + v }},
		fluidui.NewText("Right-click here", fluidui.TextProps{}).ID("context-hint")).ID("context-area").WithWidth(fluidui.Px(420)).WithHeight(fluidui.Px(140))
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
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(420)}).ID("menubar-host"),
		fluidui.NewText("Open a menu", fluidui.TextProps{}).ID("menubar-status"))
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
