package viewdoc

// interactiveCatalog adds the components that exist as engine widgets but need
// a view-file shape: pickers, overlays with a trigger, menus and notifications.
func interactiveCatalog() []ComponentSpec {
	label := PropertySpec{Key: "label", Label: "Label", Type: "string", Group: "Content", Default: ""}
	value := PropertySpec{Key: "value", Label: "Value", Type: "string", Group: "Content", Default: ""}
	placeholder := func(text string) PropertySpec {
		return PropertySpec{Key: "placeholder", Label: "Placeholder", Type: "string", Group: "Content", Default: text}
	}
	emptyText := PropertySpec{Key: "emptyText", Label: "No results text", Type: "string", Group: "Content", Default: "No results found."}
	disabled := PropertySpec{Key: "disabled", Label: "Disabled", Type: "bool", Group: "State", Default: false}
	open := PropertySpec{Key: "open", Label: "Open", Type: "bool", Group: "State", Default: false}
	gap := PropertySpec{Key: "gap", Label: "Gap", Type: "css", Group: "Layout", Default: "8px"}
	side := PropertySpec{Key: "side", Label: "Side", Type: "select", Group: "Layout", Default: "bottom", Options: []string{"bottom", "top", "left", "right"}}
	align := PropertySpec{Key: "align", Label: "Align", Type: "select", Group: "Layout", Default: "center", Options: []string{"center", "start", "end"}}
	title := func(text string) PropertySpec {
		return PropertySpec{Key: "title", Label: "Title", Type: "string", Group: "Content", Default: text}
	}
	description := func(text string) PropertySpec {
		return PropertySpec{Key: "description", Label: "Description", Type: "string", Group: "Content", Default: text}
	}
	width := func(pixels float64) PropertySpec {
		return PropertySpec{Key: "width", Label: "Width", Type: "number", Group: "Layout", Default: pixels, Min: bound(120), Max: bound(640), Step: bound(1)}
	}
	return []ComponentSpec{
		withDefaults(ComponentSpec{
			Type: "calendar", Label: "Calendar", Category: "inputs", Icon: "calendar-days", DefaultName: "Calendar",
			Description: "A month of days to pick from. A single value is YYYY-MM-DD; multiple and range values are comma-separated.",
			Props: []PropertySpec{
				value,
				{Key: "mode", Label: "Selection", Type: "select", Group: "Behaviour", Default: "single", Options: []string{"single", "multiple", "range"}},
				{Key: "min", Label: "Earliest date", Type: "string", Group: "Behaviour", Default: "", Help: "YYYY-MM-DD; earlier days cannot be picked."},
				{Key: "max", Label: "Latest date", Type: "string", Group: "Behaviour", Default: "", Help: "YYYY-MM-DD; later days cannot be picked."},
				{Key: "fixedWeeks", Label: "Always six weeks", Type: "bool", Group: "Appearance", Default: false},
				{Key: "weekNumbers", Label: "Week numbers", Type: "bool", Group: "Appearance", Default: false},
				{Key: "hideOutsideDays", Label: "Hide other months' days", Type: "bool", Group: "Appearance", Default: false},
				disabled,
			},
		}),
		withDefaults(ComponentSpec{
			Type: "combobox", Label: "Combobox", Category: "inputs", Icon: "chevrons-up-down", DefaultName: "Combobox",
			Description: "A field that filters a list of options as you type.",
			Props: []PropertySpec{
				label,
				{Key: "options", Label: "Options", Type: "list", Group: "Content", Default: []any{"Option 1", "Option 2", "Option 3"},
					Help: "One option per line. Use `value|Label` to show a label that differs from the value."},
				value, placeholder("Select an option"), emptyText,
				{Key: "clearable", Label: "Clear button", Type: "bool", Group: "Behaviour", Default: false},
				disabled,
			},
		}),
		withDefaults(ComponentSpec{
			Type: "command", Label: "Command", Category: "inputs", Icon: "command", DefaultName: "Command",
			Description: "A search box above a list of actions. Running one fires `change` and sets `value`.",
			Props: []PropertySpec{
				{Key: "items", Label: "Commands", Type: "list", Group: "Content", Default: []any{"New file", "Open file", "Settings"},
					Help: "One command per line. Use `value|Label` to show a label that differs from the value."},
				value, placeholder("Type a command or search..."), emptyText,
				{Key: "height", Label: "Height", Type: "number", Group: "Layout", Default: 280., Min: bound(96), Max: bound(1200), Step: bound(1)},
				disabled,
			},
		}),
		withDefaults(ComponentSpec{
			Type: "popover", Label: "Popover", Category: "layout", Icon: "message-square-text", DefaultName: "Popover",
			Description: "A button that opens a panel beside it. The children are the panel's content.",
			Container:   true,
			Props: []PropertySpec{
				{Key: "label", Label: "Button text", Type: "string", Group: "Content", Default: "Open"},
				{Key: "variant", Label: "Button variant", Type: "select", Group: "Appearance", Default: "outline", Options: []string{"primary", "secondary", "outline", "ghost"}},
				title(""), description(""), side, align, width(288), gap, open, disabled,
			},
		}),
		withDefaults(ComponentSpec{
			Type: "hover-card", Label: "Hover card", Category: "layout", Icon: "message-square-more", DefaultName: "Hover card",
			Description: "A link that shows a preview while the pointer rests on it. The children are the preview's content.",
			Container:   true,
			Props: []PropertySpec{
				{Key: "label", Label: "Link text", Type: "string", Group: "Content", Default: "Hover me"},
				title("Preview"), description("More about this item."), side, align, width(256), gap,
				{Key: "openDelay", Label: "Open delay (ms)", Type: "number", Group: "Behaviour", Default: 700., Min: bound(0), Max: bound(5000), Step: bound(50)},
				{Key: "closeDelay", Label: "Close delay (ms)", Type: "number", Group: "Behaviour", Default: 300., Min: bound(0), Max: bound(5000), Step: bound(50)},
				open,
			},
		}),
		withDefaults(ComponentSpec{
			Type: "context-menu", Label: "Context menu", Category: "layout", Icon: "square-menu", DefaultName: "Context menu",
			Description: "Gives its children a right-click menu. Picking an item fires `change` with its value as `${event.value}`.",
			Container:   true,
			Children:    []*Node{{Type: "text", Props: map[string]any{"text": "Right-click here"}}},
			Props: []PropertySpec{
				{Key: "items", Label: "Menu items", Type: "list", Group: "Content", Default: []any{"Cut", "Copy", "Paste", "-", "Delete"},
					Help: "One item per line; `value|Label` separates the two and a line with only `-` draws a separator."},
				gap,
			},
		}),
		withDefaults(ComponentSpec{
			Type: "toggle", Label: "Toggle", Category: "inputs", Icon: "bold", DefaultName: "Toggle",
			Description: "A button that stays pressed.",
			Props: []PropertySpec{
				{Key: "label", Label: "Label", Type: "string", Group: "Content", Default: "Toggle"},
				{Key: "icon", Label: "Icon", Type: "icon", Group: "Content", Default: ""},
				{Key: "checked", Label: "Pressed", Type: "bool", Group: "State", Default: false},
				{Key: "variant", Label: "Variant", Type: "select", Group: "Appearance", Default: "default", Options: []string{"default", "outline"}},
				{Key: "size", Label: "Size", Type: "select", Group: "Appearance", Default: "md", Options: []string{"sm", "md", "lg"}},
				disabled,
			},
		}),
		withDefaults(ComponentSpec{
			Type: "input-otp", Label: "One-time code", Category: "inputs", Icon: "rectangle-ellipsis", DefaultName: "One-time code",
			Description: "A code entered one character at a time into separate slots.",
			Props: []PropertySpec{
				label, value,
				{Key: "length", Label: "Slots", Type: "number", Group: "Behaviour", Default: 6., Min: bound(1), Max: bound(12), Step: bound(1)},
				{Key: "groups", Label: "Groups", Type: "number", Group: "Appearance", Default: 1., Min: bound(1), Max: bound(4), Step: bound(1), Help: "Splits the slots into evenly sized groups."},
				{Key: "pattern", Label: "Characters", Type: "select", Group: "Behaviour", Default: "digits", Options: []string{"digits", "letters", "alphanumeric", "any"}},
				disabled,
			},
		}),
		withDefaults(ComponentSpec{
			Type: "toaster", Label: "Toaster", Category: "display", Icon: "bell-ring", DefaultName: "Toaster",
			Description: "Where notifications appear. Raise one from Go with View.Toast.",
			Props: []PropertySpec{
				{Key: "position", Label: "Position", Type: "select", Group: "Layout", Default: "bottom-right", Options: []string{"bottom-right", "bottom-left", "top-right", "top-left"}},
				{Key: "maxVisible", Label: "Shown at once", Type: "number", Group: "Behaviour", Default: 3., Min: bound(1), Max: bound(10), Step: bound(1)},
				{Key: "duration", Label: "Seconds shown", Type: "number", Group: "Behaviour", Default: 5., Min: bound(1), Max: bound(120), Step: bound(1)},
			},
		}),
	}
}

func bound(value float64) *float64 { return &value }

func withDefaults(spec ComponentSpec) ComponentSpec {
	spec.Defaults = make(map[string]any, len(spec.Props))
	for _, field := range spec.Props {
		spec.Defaults[field.Key] = field.Default
	}
	return spec
}
