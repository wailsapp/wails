package componentref

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

var overlayEntries = []Entry{
	{
		ID: "dialog", Name: "Dialog",
		Summary: "A dialog is a window over the application that holds the focus until it is closed. A button opens it by naming it as its Trigger, and Escape, the close button or a button naming it as its CloseTarget closes it. A press outside it closes it too, unless StayOpen is set.",
		Alt:     "An open dialog titled Edit profile, with a description, a text input and a Done button, over a dimmed window with the Open dialog button that opened it",
		API:     []string{"NewDialog", "DialogProps", "DialogOptions", "UI.OpenOverlay"},
		Example: dialogExample,
		Open:    func(u *fluidui.UI) error { return u.OpenOverlay("dialog") },
		Height:  320,
		Frame:   []string{"dialog"},
	},
	{
		ID: "alert-dialog", Name: "Alert dialog",
		Summary: "An alert dialog asks the user to confirm something that cannot be taken back. It is modal, ignores clicks outside it, and, when CancelID names its Cancel button, puts the focus there so Enter never confirms by accident.",
		Alt:     "An open alert dialog asking Delete this project?, with a warning that it cannot be undone and Cancel and Delete buttons, over a dimmed window with a Delete project button",
		API:     []string{"NewAlertDialog", "AlertDialogProps", "AlertDialogOptions", "UI.OpenOverlay", "UI.CloseOverlay"},
		Example: alertDialogExample,
		Open:    func(u *fluidui.UI) error { return u.OpenOverlay("confirm") },
		Height:  340,
		Frame:   []string{"confirm"},
	},
	{
		ID: "sheet", Name: "Sheet",
		Summary: "A sheet is a panel that slides in from one edge of the window for a secondary task, such as settings, while the page stays behind it. It is modal and closes with Escape, its close button or a click outside.",
		Alt:     "An open sheet on the right edge titled Settings with a description, a display name input, an Email notifications switch that is on and a Save changes button, over a dimmed window",
		API:     []string{"NewSheet", "SheetProps", "SheetOptions", "SheetSide", "UI.OpenOverlay", "UI.CloseOverlay"},
		Example: sheetExample,
		Open:    func(u *fluidui.UI) error { return u.OpenOverlay("settings") },
		Height:  340,
		Frame:   []string{"settings"},
	},
	{
		ID: "drawer", Name: "Drawer",
		Summary: "A drawer is a sheet that rises from the bottom edge and snaps between sizes. The user drags its handle, or uses the arrow keys on it, to make it taller or shorter.",
		Alt:     "An open drawer at the bottom of the window with a drag handle, the title Daily move goal, a description, a slider and a Done button, over a dimmed window",
		API:     []string{"NewDrawer", "DrawerOptions", "Drawer", "UI.AddDrawer", "UI.OpenOverlay"},
		Example: drawerExample,
		// Focus goes to the slider, so the handle's tooltip does not stand above the frame.
		Open: func(u *fluidui.UI) error {
			if err := u.OpenOverlay("goal"); err != nil {
				return err
			}
			u.FocusWidget("calories")
			return nil
		},
		Height: 420,
		Frame:  []string{"goal"},
	},
	{
		ID: "popover", Name: "Popover",
		Summary: "A popover is a small panel that opens beside a button and holds a little interactive content, such as a short form. It is not modal: a click elsewhere or Escape closes it.",
		Alt:     "An open popover under a Dimensions button, with the heading Dimensions, a muted hint and two inputs for width and height",
		API:     []string{"NewPopover", "PopoverProps", "PopoverOptions", "UI.OpenOverlay", "UI.CloseOverlay"},
		Example: popoverExample,
		Open:    func(u *fluidui.UI) error { return u.OpenOverlay("dimensions") },
		Height:  260,
	},
	{
		ID: "tooltip", Name: "Tooltip",
		Summary: "A tooltip is a short hint that appears beside a control when the pointer rests on it or it takes keyboard focus. Any element can have one with WithTooltip, and WithTooltipOptions sets its side, alignment and width.",
		Alt:     "A Save button with a small hint below it, aligned to its left edge, reading Save the document (Ctrl+S), next to a Share button",
		API:     []string{"Element.WithTooltip", "Element.WithTooltipOptions", "TooltipOptions", "TooltipTiming"},
		Example: tooltipExample,
		Open:    func(u *fluidui.UI) error { _ = u.FocusWidget("save"); return nil },
		Height:  110,
	},
	{
		ID: "hover-card", Name: "Hover card",
		Summary: "A hover card previews what a link or name points to when the pointer rests on it, and closes when the pointer leaves. It is for extra detail that a person can skip.",
		Alt:     "A line reading Released by and a link @wails, with an open card below the link titled The Wails team and a short description",
		API:     []string{"NewHoverCard", "HoverCardProps", "HoverCardOptions", "UI.OpenHoverCard", "UI.CloseHoverCard"},
		Example: hoverCardExample,
		Open:    func(u *fluidui.UI) error { return u.OpenHoverCard("author-card") },
		Height:  180,
	},
	{
		ID: "toast", Name: "Toast",
		Summary: "A toast is a brief message that appears in a corner of the window, then goes away on its own. Put a NewToaster in the window, then add toasts to it from your code, with an optional action such as Undo.",
		Alt:     "A window with Save and Fail buttons and, in its bottom right corner, two toast cards: Changes saved with Undo and Dismiss buttons, and a red Could not save",
		API:     []string{"NewToaster", "ToasterOptions", "Toaster", "ToastOptions", "ToastPosition", "UI.AddToaster"},
		Example: toastExample,
		Open: func(u *fluidui.UI) error {
			// In an application the toaster is a child of the root and sits in the
			// window's corner. Here the example is nested in a padded page, so place it
			// by hand at the corner of the picture instead.
			if w, ok := u.Lookup("toaster"); ok {
				w.Flex.Left, w.Flex.Top = fluidui.Px(200), fluidui.Px(60)
			}
			for _, id := range []string{"saved", "failed"} {
				w, ok := u.Lookup(id)
				if !ok {
					return fmt.Errorf("no button %q", id)
				}
				w.OnEvent(fluidui.Event{Type: fluidui.Click})
			}
			return nil
		},
		Height: 340,
		Frame:  []string{"toaster"},
	},
	{
		ID: "dropdown-menu", Name: "Dropdown menu",
		Summary: "A dropdown menu is a button that opens a list of actions. Items can have shortcuts, separators, checkmarks and submenus, and the menu works from the keyboard like a native one.",
		Alt:     "An open menu under a My account button listing Profile with a shortcut, Billing, a separator, a checked Compact view, and Help with a submenu arrow",
		API:     []string{"NewDropdownMenu", "DropdownMenuProps", "SelectOption", "MenuItemKind", "MenuChange", "UI.OpenMenu"},
		Example: dropdownMenuExample,
		Open:    func(u *fluidui.UI) error { return u.OpenMenu("account") },
		Height:  230,
	},
	{
		ID: "context-menu", Name: "Context menu",
		Summary: "A context menu opens where the user right-clicks, or on Shift+F10 from the keyboard, with actions for the thing under the pointer. It takes the same options as a dropdown menu.",
		Alt:     "A file row named Quarterly report.pdf with an open menu beside it listing Open, Rename, a separator and Move to trash in red",
		API:     []string{"NewContextMenu", "ContextMenuProps", "SelectOption", "UI.OpenContextMenu"},
		Example: contextMenuExample,
		Open:    func(u *fluidui.UI) error { return u.OpenContextMenu("file", 300, 50) },
		Height:  190,
	},
	{
		ID: "command", Name: "Command",
		Summary: "A command palette is a search box over a list of actions. Typing filters the list, the arrow keys move through it, and Enter runs the chosen action.",
		Alt:     "A command palette with a search box reading Type a command or search, and two groups of actions, File and View, each action with its keyboard shortcut",
		API:     []string{"NewCommand", "CommandProps", "CommandOptions", "CommandItem", "CommandGroup", "CommandSelection", "CommandState"},
		Example: commandExample,
	},
	{
		ID: "menubar", Name: "Menubar",
		Summary: "A menubar is the row of menus across the top of an application: File, Edit, View. Each opens a menu of actions, and once one is open the others open as the pointer or arrow keys pass over them.",
		Alt:     "A line reading Last action: none over a menubar with File, Edit and View, and the File menu open beneath it listing New window, Open, a separator and Quit, each with a shortcut",
		API:     []string{"NewMenubar", "MenubarOptions", "MenubarMenu", "Menubar", "SelectOption", "UI.AddMenubar", "UI.OpenMenu"},
		Example: menubarExample,
		Open:    func(u *fluidui.UI) error { return u.OpenMenu("bar::file") },
		Height:  250,
	},
}
