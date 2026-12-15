package componentref

var actionEntries = []Entry{
	{
		ID: "button", Name: "Button",
		Summary: "A button runs an action when it is pressed with the pointer, Enter or Space. It comes in six variants, can carry icons, and can be only an icon.",
		Alt:     "Seven buttons: Default, Secondary, Outline, Ghost, Destructive, a Link drawn as coloured text and a dimmed Disabled one, then a row of buttons with icons, and a line saying how many times one was pressed",
		API:     []string{"NewButton", "ButtonProps", "Variant", "IconSlots"},
		Example: buttonExample,
	},
	{
		ID: "button-group", Name: "Button group",
		Summary: "A button group joins related buttons into one segmented control, with optional separators and text labels between them.",
		Alt:     "A joined row of three secondary buttons, List, Grid and Board, with thin separators, a second joined group holding the label Zoom and two icon-only buttons, and a line saying Choose a layout",
		API:     []string{"NewButtonGroup", "ButtonGroupOptions", "NewButtonGroupSeparator", "ButtonGroupSeparatorOptions", "NewButtonGroupText"},
		Example: buttonGroupExample,
	},
	{
		ID: "toggle", Name: "Toggle",
		Summary: "A toggle is a button that stays pressed until it is pressed again. It suits an on or off choice such as bold text, and reports each change.",
		Alt:     "Three outlined toggle buttons in a row, Bold, Italic (pressed) and an icon-only Underline, above a line saying Bold is off",
		API:     []string{"NewToggle", "ToggleProps", "Variant", "IconSlots"},
		Example: toggleExample,
	},
	{
		ID: "toggle-group", Name: "Toggle group",
		Summary: "A toggle group is a row of toggles that belong together. By default one can be on at a time, like radio buttons; with Multiple any number can be.",
		Alt:     "A joined row of three outlined toggles with icons, Left (pressed and tinted), Center and Right, above the line Alignment: left, and a second row of Bold, Italic and Underline with Bold and Italic pressed",
		API:     []string{"NewToggleGroup", "ToggleGroupProps", "Choice", "Variant"},
		Example: toggleGroupExample,
	},
	{
		ID: "hold-to-confirm", Name: "Hold to confirm",
		Summary: "A hold-to-confirm button guards a destructive action: the user has to press and hold it, by pointer or by Enter or Space, until a progress fill completes. Releasing early cancels.",
		Alt:     "A red Delete project button above a line saying Press and hold to delete",
		API:     []string{"NewHoldToConfirm", "HoldToConfirmProps", "HoldToConfirm"},
		Example: holdToConfirmExample,
	},
}
