package viewdoc

import "slices"

// Native additions stay separate from the unmodified imported prototype data.
func applyNativeCatalog(components []ComponentSpec) []ComponentSpec {
	for i := range components {
		honourOptions(&components[i])
		formProperties(&components[i])
		switch components[i].Type {
		case "table":
			components[i].Props = append(components[i].Props, PropertySpec{
				Key: "rowEdit", Label: "Edit button", Type: "bool", Group: "Behaviour", Default: false,
				Help: "Add an Edit button to every row, which puts the row in the form that edits its data-source's current record.",
			})
			if components[i].Defaults == nil {
				components[i].Defaults = make(map[string]any)
			}
			components[i].Defaults["rowEdit"] = false
			tableViewProperties(&components[i]) // table_view.go
			groupViewProperties(&components[i]) // table_groups.go
		case "stat":
			statViewProperties(&components[i]) // stat.go
		case "search":
			// A search field is named by its label, as an input is: the accessibility
			// check asks for one, and a placeholder is not a name.
			components[i].Props = append(components[i].Props,
				PropertySpec{Key: "label", Label: "Label", Type: "string", Group: "Content", Default: ""},
				PropertySpec{Key: "helpText", Label: "Help text", Type: "string", Group: "Content", Default: ""})
		case "list":
			// A child is the row, repeated for each value bound to rows.
			components[i].Container = true
			if index := slices.IndexFunc(components[i].Props, func(field PropertySpec) bool { return field.Key == "items" }); index >= 0 {
				components[i].Props[index].Help = "Rows of plain text. A row is known by its text, so rows that say the same thing are one choice: for records, bind rows to a slice of a struct."
			}
			components[i].Props = append(components[i].Props, PropertySpec{Key: "rowKey", Label: "Row key", Type: "string", Group: "Behaviour", Default: "",
				Help: "The field that identifies a row, so an update follows rows rather than positions. A bound selected needs it."})
			components[i].Props = append(components[i].Props, PropertySpec{Key: "sampleRows", Label: "Sample rows", Type: "json", Group: "Content", Default: []any{},
				Help: "What the canvas shows in place of the bound rows, which only a running application has: a list of objects named by the fields the row uses."})
			if components[i].Defaults == nil {
				components[i].Defaults = make(map[string]any)
			}
			components[i].Defaults["rowKey"] = ""
			components[i].Defaults["sampleRows"] = []any{}
			listViewProperties(&components[i])  // list.go
			groupViewProperties(&components[i]) // table_groups.go
		case "sidebar":
			if index := slices.IndexFunc(components[i].Props, func(field PropertySpec) bool { return field.Key == "side" }); index >= 0 {
				components[i].Props[index].Help = "Right puts the sidebar at the end of the row it is in, wherever it is placed. Left keeps it where it is placed."
			}
		case "grid":
			// Column shares, after Columns (grid_columns.go).
			at := slices.IndexFunc(components[i].Props, func(field PropertySpec) bool { return field.Key == "columns" }) + 1
			components[i].Props = slices.Insert(components[i].Props, at, gridColumnWidthsProperty())
		case "card":
			// The compiler draws this beneath the title.
			components[i].Props = append(components[i].Props, PropertySpec{Key: "description", Label: "Description", Type: "string", Group: "Content", Default: ""})
		case "row":
			// A row with no align of its own centres its children, which is what the
			// Inspector must say of one. A new row starts them at the top instead, where
			// a short list stays level with the tall form beside it. That goes into the
			// node, so files with no align keep meaning what they always did.
			setDefault(&components[i], "align", "center")
			components[i].NewProps = map[string]any{"align": "start"}
		case "titlebar":
			// A new title bar starts with the application's menu, as a GNOME application's
			// header bar has it; on macOS the button hides itself for the menu bar.
			components[i].Children = append([]*Node{{Type: "app-menu"}}, components[i].Children...)
		case "event-log":
			// The log keeps any positive number of lines.
			least := 1.
			components[i].Props[slices.IndexFunc(components[i].Props, func(field PropertySpec) bool { return field.Key == "maxItems" })].Min = &least
		}
	}
	layout := layoutCatalog()
	for i := range layout {
		if layout[i].Type == "chart" {
			chartViewProperties(&layout[i]) // chart.go
		}
	}
	return markRuntime(append(append(append(components, layout...), nativeCatalog()...), interactiveCatalog()...))
}

func setDefault(spec *ComponentSpec, key string, value any) {
	if index := slices.IndexFunc(spec.Props, func(field PropertySpec) bool { return field.Key == key }); index >= 0 {
		spec.Props[index].Default = value
	}
	if spec.Defaults != nil {
		spec.Defaults[key] = value
	}
}

// honouredOptions are the values the renderer accepts beyond the imported data.
var honouredOptions = map[string]map[string][]string{
	"text":       {"size": {"xs", "xl"}, "weight": {"100", "200", "300", "400", "500", "600", "700", "800", "900"}},
	"row":        {"align": {"flex-start", "flex-end"}, "justify": {"flex-start", "flex-end", "space-between", "space-around", "space-evenly"}},
	"column":     {"align": {"flex-start", "flex-end"}, "justify": {"flex-start", "flex-end", "space-between", "space-around", "space-evenly"}},
	"grid":       {"align": {"flex-start", "flex-end"}},
	"badge":      {"variant": {"primary", "secondary", "destructive", "ghost", "link"}},
	"button":     {"variant": {"destructive"}},
	"iconbutton": {"variant": {"destructive", "link"}},
	"dropdown":   {"variant": {"destructive"}},
	"image":      {"fit": {"scale-down"}},
}

func honourOptions(spec *ComponentSpec) {
	for i := range spec.Props {
		spec.Props[i].Options = append(spec.Props[i].Options, honouredOptions[spec.Type][spec.Props[i].Key]...)
	}
}

func nativeCatalog() []ComponentSpec {
	return []ComponentSpec{{
		Type: "color-picker", Label: "Colour picker", Category: "inputs", Icon: "palette", DefaultName: "Colour picker",
		Description: "Choose a colour with saturation, brightness, hue, opacity and hex controls.",
		Props: []PropertySpec{
			{Key: "value", Label: "Colour", Type: "color", Group: "Content", Default: "#3b82f6"},
			{Key: "alpha", Label: "Allow transparency", Type: "bool", Group: "Appearance", Default: true},
			{Key: "compact", Label: "Compact popover", Type: "bool", Group: "Appearance", Default: false},
			{Key: "disabled", Label: "Disabled", Type: "bool", Group: "State", Default: false},
		},
		Defaults: map[string]any{"value": "#3b82f6", "alpha": true, "compact": false, "disabled": false},
	}, {
		Type: "database-form", Label: "Database form", Category: "inputs", Icon: "database", DefaultName: "Database form",
		Description: "Create or edit rows in a declared local database table.",
		Props: []PropertySpec{
			{Key: "source", Label: "Database table", Type: "dbtable", Group: "Data", Default: ""},
			{Key: "title", Label: "Title", Type: "string", Group: "Content", Default: "New record"},
			{Key: "submitLabel", Label: "Submit button", Type: "string", Group: "Content", Default: "Create"},
			{Key: "gap", Label: "Gap", Type: "css", Group: "Layout", Default: "12px"},
		},
		Defaults: map[string]any{"source": "", "title": "New record", "submitLabel": "Create", "gap": "12px"},
	}}
}
