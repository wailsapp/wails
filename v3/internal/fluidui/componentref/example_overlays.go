package componentref

import "github.com/wailsapp/wails/v3/pkg/fluidui"

func dialogExample() fluidui.Element {
	return fluidui.NewFlex("dialog-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("open", "Open dialog", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dialog"}),
		fluidui.NewDialog("dialog", fluidui.DialogProps{
			Title:       "Edit profile",
			Description: "Make changes to your profile, then choose Done.",
			Options:     fluidui.DialogOptions{ContentID: "dialog-body"},
		},
			fluidui.NewFlex("dialog-body", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(280)},
				fluidui.NewInput("name", fluidui.InputProps{Placeholder: "Your name"}),
				fluidui.NewButton("done", "Done", fluidui.ButtonProps{CloseTarget: "dialog"}))))
}

func alertDialogExample() fluidui.Element {
	status := fluidui.NewText("delete-status", "Project kept", fluidui.TextProps{})
	return fluidui.NewFlex("alert-dialog-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("delete", "Delete project", fluidui.ButtonProps{Variant: fluidui.Destructive, Trigger: "confirm"}),
		status,
		// Cancel gets the focus first, so Enter never confirms by accident.
		fluidui.NewAlertDialog("confirm", fluidui.AlertDialogProps{
			Title:       "Delete this project?",
			Description: "This removes all 14 files and cannot be undone.",
			Options:     fluidui.AlertDialogOptions{CancelID: "cancel", FooterID: "confirm-footer"},
		},
			fluidui.NewFlex("confirm-footer", fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("cancel", "Cancel", fluidui.ButtonProps{Variant: fluidui.Outline, CloseTarget: "confirm"}),
				fluidui.NewButton("confirm-delete", "Delete", fluidui.ButtonProps{Variant: fluidui.Destructive, CloseTarget: "confirm",
					OnClick: func() { status.Widget.Text = "Project deleted" }}))))
}

func sheetExample() fluidui.Element {
	return fluidui.NewFlex("sheet-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("open", "Open settings", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "settings"}),
		// The children stack under the title and scroll if they need to; a last
		// row of buttons stays at the foot.
		fluidui.NewSheet("settings", fluidui.SheetProps{
			Title:       "Settings",
			Description: "Change how the app looks and behaves.",
			Options:     fluidui.SheetOptions{Side: fluidui.SheetRight, Extent: 320},
		},
			fluidui.NewInput("display-name", fluidui.InputProps{Placeholder: "Display name"}),
			fluidui.NewFlex("notify-row", fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
				fluidui.NewSwitch("notify", fluidui.SwitchProps{Checked: true}),
				fluidui.NewText("notify-label", "Email notifications", fluidui.TextProps{})),
			fluidui.NewFlex("settings-footer", fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("save", "Save changes", fluidui.ButtonProps{CloseTarget: "settings"}))))
}

func drawerExample() fluidui.Element {
	return fluidui.NewFlex("drawer-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("open", "Set daily goal", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "goal"}),
		// A drawer rises from the bottom and snaps to the sizes in SnapPoints; drag its handle or use the arrow keys.
		fluidui.NewDrawer("goal", fluidui.DrawerOptions{
			Title:       "Daily move goal",
			Description: "Set how many calories you want to burn each day.",
			SnapPoints:  []float64{.6, .9},
			Content: []fluidui.Element{
				fluidui.NewSlider("calories", fluidui.SliderProps{Value: 350, Min: 100, Max: 800}),
			},
			Footer: []fluidui.Element{fluidui.NewButton("done", "Done", fluidui.ButtonProps{CloseTarget: "goal"})},
		}))
}

func popoverExample() fluidui.Element {
	return fluidui.NewFlex("popover-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("open", "Dimensions", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dimensions"}),
		// The popover opens beside its anchor; its children stack under the title.
		fluidui.NewPopover("dimensions", fluidui.PopoverProps{
			Title:       "Dimensions",
			Description: "Set the size of the layer.",
			Options:     fluidui.PopoverOptions{AnchorID: "open", Align: fluidui.PopoverStart},
		},
			fluidui.NewInput("width", fluidui.InputProps{Placeholder: "Width, 100%"}),
			fluidui.NewInput("height", fluidui.InputProps{Placeholder: "Height, auto"})))
}

func hoverCardExample() fluidui.Element {
	return fluidui.NewFlex("hover-card-example", fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
		fluidui.NewText("by", "Released by", fluidui.TextProps{}),
		fluidui.NewButton("author", "@wails", fluidui.ButtonProps{Variant: fluidui.Link}),
		// The card opens when the pointer rests on the anchor, and closes when it leaves.
		fluidui.NewHoverCard("author-card", fluidui.HoverCardProps{
			Title:       "The Wails team",
			Description: "Build desktop apps in Go with a native look. Joined March 2019.",
			Options:     fluidui.HoverCardOptions{AnchorID: "author"},
		}))
}

func tooltipExample() fluidui.Element {
	return fluidui.NewFlex("tooltip-example", fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		// Any element can have a tooltip. It shows on hover, and at once on keyboard focus.
		fluidui.NewButton("save", "Save", fluidui.ButtonProps{Variant: fluidui.Outline}).
			WithTooltip("Save the document (Ctrl+S)").
			WithTooltipOptions(fluidui.TooltipOptions{Side: fluidui.HoverBottom, Align: fluidui.HoverStart}),
		fluidui.NewButton("share", "Share", fluidui.ButtonProps{Variant: fluidui.Outline}).
			WithTooltip("Anyone with the link can view").
			WithTooltipOptions(fluidui.TooltipOptions{MaxWidth: 160}))
}

func toastExample() fluidui.Element {
	var toaster *fluidui.Toaster
	return fluidui.NewFlex("toast-example", fluidui.FlexStyle{Gap: 8},
		fluidui.NewButton("saved", "Save", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
			_, _ = toaster.Add(fluidui.ToastOptions{Title: "Changes saved", Description: "Your profile was updated.",
				ActionLabel: "Undo", OnAction: func() {}})
		}}),
		fluidui.NewButton("failed", "Fail", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: func() {
			_, _ = toaster.Add(fluidui.ToastOptions{Title: "Could not save", Description: "The server did not answer.", Variant: fluidui.Destructive})
		}}),
		// Put the toaster last in the window's root, so toasts draw above everything else.
		fluidui.NewToaster("toaster", fluidui.ToasterOptions{Position: fluidui.ToastBottomRight}).Into(&toaster))
}

func dropdownMenuExample() fluidui.Element {
	status := fluidui.NewText("menu-status", "Choose an action", fluidui.TextProps{})
	return fluidui.NewFlex("dropdown-menu-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewDropdownMenu("account", "My account", fluidui.DropdownMenuProps{
			Variant: fluidui.Outline,
			Options: []fluidui.SelectOption{
				{Value: "profile", Label: "Profile", Shortcut: "Ctrl+P"},
				{Value: "billing", Label: "Billing"},
				{Value: "sep", Kind: fluidui.MenuSeparator},
				{Value: "compact", Label: "Compact view", Kind: fluidui.MenuCheckbox, Checked: true},
				{Value: "help", Label: "Help", Children: []fluidui.SelectOption{
					{Value: "docs", Label: "Documentation"}, {Value: "support", Label: "Contact support"}}},
			},
			OnAction: func(value string) { status.Widget.Text = "Chose " + value },
		}),
		status)
}

func contextMenuExample() fluidui.Element {
	status := fluidui.NewText("context-status", "Right-click the file", fluidui.TextProps{})
	file := fluidui.NewContextMenu("file", fluidui.ContextMenuProps{
		Options: []fluidui.SelectOption{
			{Value: "open", Label: "Open", Shortcut: "Enter"},
			{Value: "rename", Label: "Rename", Shortcut: "F2"},
			{Value: "sep", Kind: fluidui.MenuSeparator},
			{Value: "delete", Label: "Move to trash", Variant: fluidui.Destructive},
		},
		OnAction: func(value string) { status.Widget.Text = "Chose " + value },
	}, fluidui.NewItem("report", "Quarterly report.pdf", fluidui.ItemProps{Description: "2.4 MB, edited yesterday", Variant: fluidui.Outline})).
		WithWidth(fluidui.Px(320))
	return fluidui.NewFlex("context-menu-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart}, file, status)
}

func commandExample() fluidui.Element {
	status := fluidui.NewText("command-status", "Type to search, Enter to run", fluidui.TextProps{})
	return fluidui.NewFlex("command-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewCommand("palette", fluidui.CommandProps{
			Options: fluidui.CommandOptions{
				Placeholder: "Type a command or search...",
				EmptyText:   "No results found.",
				Groups: []fluidui.CommandGroup{
					{ID: "file", Heading: "File"},
					{ID: "view", Heading: "View", SeparatorBefore: true},
				},
				Items: []fluidui.CommandItem{
					{ID: "new", Text: "New file", Group: "file", Shortcut: "Ctrl+N"},
					{ID: "open", Text: "Open folder", Group: "file", Shortcut: "Ctrl+O"},
					{ID: "save", Text: "Save all", Group: "file", Shortcut: "Ctrl+Shift+S"},
					{ID: "sidebar", Text: "Toggle sidebar", Group: "view", Shortcut: "Ctrl+B"},
					{ID: "zoom", Text: "Zoom in", Group: "view", Keywords: []string{"bigger"}},
				},
			},
			OnSelect: func(selection fluidui.CommandSelection) { status.Widget.Text = "Ran " + selection.Text },
		}).WithWidth(fluidui.Px(420)),
		status)
}

func menubarExample() fluidui.Element {
	status := fluidui.NewText("menubar-status", "Last action: none", fluidui.TextProps{})
	return fluidui.NewFlex("menubar-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(420)},
		status,
		fluidui.NewMenubar("bar", fluidui.MenubarOptions{
			Menus: []fluidui.MenubarMenu{
				{ID: "file", Label: "File", Items: []fluidui.SelectOption{
					{Value: "new", Label: "New window", Shortcut: "Ctrl+N"},
					{Value: "open", Label: "Open...", Shortcut: "Ctrl+O"},
					{Value: "sep", Kind: fluidui.MenuSeparator},
					{Value: "quit", Label: "Quit", Shortcut: "Ctrl+Q"}}},
				{ID: "edit", Label: "Edit", Items: []fluidui.SelectOption{
					{Value: "undo", Label: "Undo", Shortcut: "Ctrl+Z"}, {Value: "redo", Label: "Redo", Shortcut: "Ctrl+Shift+Z"}}},
				{ID: "view", Label: "View", Items: []fluidui.SelectOption{
					{Value: "sidebar", Label: "Sidebar", Kind: fluidui.MenuCheckbox, Checked: true}, {Value: "zoom", Label: "Zoom in"}}},
			},
			OnAction: func(value string) { status.Widget.Text = "Last action: " + value },
		}))
}
