package viewdoc

// layoutCatalog lists the layout and navigation components the engine provides.
func layoutCatalog() []ComponentSpec {
	goElement := withDefaults(ComponentSpec{
		Type: "go-element", Label: "Go element", Category: "layout", Icon: "braces", DefaultName: "Go element",
		Description: "A place in the view for a fluidui.Element built in Go. Name the method that returns it, such as notes.chart.",
		Props: []PropertySpec{{Key: "slot", Label: "Slot", Type: "string", Group: "Content", Default: "",
			Help: "A method func() fluidui.Element of the view's type."}},
	})
	dataSource := withDefaults(ComponentSpec{
		Type: DataSourceType, Label: "Data source", Category: "wails", Icon: "cable", DefaultName: "Data source",
		Description: "Connects a data object to this view with no code. Nothing is drawn: a list and a form bind its rows and current record, and buttons use new, save and delete.",
		Props: []PropertySpec{
			{Key: "object", Label: "Object", Type: "string", Group: "Data", Default: "", Help: "A file in views/data, such as note."},
			{Key: "name", Label: "Name", Type: "string", Group: "Data", Default: "", Help: "What its names begin with: notes gives notes.rows. Empty is the object's name with an s."},
			{Key: "order", Label: "Order", Type: "string", Group: "Data", Default: "", Help: "Fields or computed values to sort by, with commas, each with a leading - to reverse it."},
			{Key: "where", Label: "Where", Type: "string", Group: "Data", Default: "", Help: "Shows only the rows that make this true, such as value > 100. It reads fields and computed values."},
			{Key: "limit", Label: "Limit", Type: "number", Group: "Data", Default: 0., Help: "The most rows to show. 0 is no limit."},
			{Key: "follows", Label: "Follows", Type: "string", Group: "Data", Default: "", Help: "Another data-source of the view, such as invoices: this one shows only the records that reference the record chosen in it, and its views say what to choose while nothing is. Bind the other's table or list selected to its current."},
			{Key: "followsBy", Label: "Follows by", Type: "string", Group: "Data", Default: "", Help: "The field that references the record followed, when the object has more than one."},
		},
	})
	appMenu := withDefaults(ComponentSpec{
		Type: "app-menu", Label: "App menu", Category: "wails", Icon: "text-align-justify", DefaultName: "App menu",
		Description: "The application's menu behind a ☰ button, for a frameless window's title bar, as a GNOME application has it. macOS keeps an application's menu in the menu bar at the top of the screen, so there the button is hidden unless Show on macOS is on. Picking an item fires `change` with `Menu/Item` as `${event.value}`.",
		Props: []PropertySpec{
			{Key: "items", Label: "Menus", Type: "list", Group: "Content", Default: []any{"File: New, Open, -, Save, -, Quit", "Edit: Undo, Redo, -, Cut, Copy, Paste", "Help: About"},
				Help: "One `Menu: item, item` per line; a `-` item draws a separator. Each menu is a submenu of the button's."},
			{Key: "showOnMac", Label: "Show on macOS", Type: "bool", Group: "Behaviour", Default: false,
				Help: "Off, the button is hidden on macOS, where the menu belongs in the menu bar."},
			{Key: "disabled", Label: "Disabled", Type: "bool", Group: "State", Default: false},
		},
	})
	return append(layoutComponents(), goElement, dataSource, appMenu)
}

func layoutComponents() []ComponentSpec {
	menus := []any{"File: New, Open, -, Save", "Edit: Undo, Redo", "View: Zoom in, Zoom out"}
	links := []any{"Home", "Products: Analytics, Automation", "Docs"}
	chart := []any{"Jan: 186", "Feb: 305", "Mar: 237", "Apr: 173", "May: 209", "Jun: 214"}
	return []ComponentSpec{{
		Type: PagesType, Label: "Pages", Category: "layout", Icon: "layers", DefaultName: "Pages", Container: true,
		Description: "Shows one of its children at a time, as screens of an application. Bind value to the property a menu or sidebar sets, and the motion inspector's Scene moves between them: matching components on the two pages fly from one to the other.",
		Props: []PropertySpec{
			{Key: "active", Label: "First page", Type: "number", Group: "Behaviour", Default: 0., Min: floatPointer(0), Step: floatPointer(1), Help: "Zero-based index of the page shown first, until the value binding says."},
		},
		Defaults: map[string]any{"active": 0.},
		Children: []*Node{
			{Type: "column", Name: "Home", Props: map[string]any{"gap": "12px"}, Children: []*Node{{Type: "heading", Props: map[string]any{"text": "Home", "level": 2.}}}},
			{Type: "column", Name: "Second", Props: map[string]any{"gap": "12px"}, Children: []*Node{{Type: "heading", Props: map[string]any{"text": "Second page", "level": 2.}}}},
		},
	}, {
		Type: "aspect-ratio", Label: "Aspect ratio", Category: "layout", Icon: "proportions", DefaultName: "Aspect ratio", Container: true,
		Description: "Keeps its content at a fixed shape as the width changes.",
		Props: []PropertySpec{
			{Key: "ratio", Label: "Ratio", Type: "select", Group: "Layout", Default: "16/9", Options: []string{"16/9", "21/9", "4/3", "3/2", "1/1", "2/3", "9/16"}},
		},
		Defaults: map[string]any{"ratio": "16/9"},
		Children: []*Node{{Type: "card", Props: map[string]any{"title": "Content"}}},
	}, {
		Type: "collapsible", Label: "Collapsible", Category: "layout", Icon: "chevron-down", DefaultName: "Collapsible", Container: true,
		Description: "Content that shows and hides under a trigger button.",
		Props: []PropertySpec{
			{Key: "title", Label: "Trigger", Type: "string", Group: "Content", Default: "Show more"},
			{Key: "open", Label: "Open at start", Type: "bool", Group: "Behaviour", Default: false, Help: "The canvas always shows the content, so it can be edited."},
			{Key: "gap", Label: "Gap", Type: "css", Group: "Layout", Default: "8px"},
		},
		Defaults: map[string]any{"title": "Show more", "open": false, "gap": "8px"},
		Children: []*Node{{Type: "text", Props: map[string]any{"text": "Collapsible content."}}},
	}, {
		Type: "carousel", Label: "Carousel", Category: "layout", Icon: "gallery-horizontal", DefaultName: "Carousel", Container: true,
		Description: "Slides that move one at a time. Each child is a slide.",
		Props: []PropertySpec{
			{Key: "active", Label: "First slide", Type: "number", Group: "Behaviour", Default: 0., Min: floatPointer(0), Step: floatPointer(1), Help: "Zero-based index of the slide shown first."},
			{Key: "loop", Label: "Loop", Type: "bool", Group: "Behaviour", Default: false},
			{Key: "controls", Label: "Previous and next buttons", Type: "bool", Group: "Behaviour", Default: true},
			{Key: "orientation", Label: "Orientation", Type: "select", Group: "Layout", Default: "horizontal", Options: []string{"horizontal", "vertical"}},
			{Key: "perView", Label: "Slides in view", Type: "number", Group: "Layout", Default: 1., Min: floatPointer(1), Max: floatPointer(6), Step: floatPointer(1)},
			{Key: "align", Label: "Slide alignment", Type: "select", Group: "Layout", Default: "center", Options: []string{"center", "start", "end"}},
			{Key: "gap", Label: "Gap", Type: "css", Group: "Layout", Default: "16px"},
			{Key: "height", Label: "Height", Type: "css", Group: "Layout", Default: "200px"},
		},
		Defaults: map[string]any{"active": 0., "loop": false, "controls": true, "orientation": "horizontal", "perView": 1., "align": "center", "gap": "16px", "height": "200px"},
		Children: []*Node{
			{Type: "card", Props: map[string]any{"title": "Slide 1"}},
			{Type: "card", Props: map[string]any{"title": "Slide 2"}},
			{Type: "card", Props: map[string]any{"title": "Slide 3"}},
		},
	}, {
		Type: "resizable", Label: "Resizable panels", Category: "layout", Icon: "move-horizontal", DefaultName: "Resizable panels", Container: true,
		Description: "Panels with handles to drag between them. Each child is a panel.",
		Props: []PropertySpec{
			{Key: "orientation", Label: "Orientation", Type: "select", Group: "Layout", Default: "horizontal", Options: []string{"horizontal", "vertical"}},
			{Key: "sizes", Label: "Panel sizes", Type: "list", Group: "Layout", Default: []any{"50", "50"}, Help: "One share per panel, in order. Empty shares the space equally."},
			{Key: "minSize", Label: "Smallest panel (%)", Type: "number", Group: "Layout", Default: 10., Min: floatPointer(0), Max: floatPointer(50), Step: floatPointer(1)},
			{Key: "handle", Label: "Show handle", Type: "bool", Group: "Appearance", Default: true},
			{Key: "keyboardStep", Label: "Arrow key step (%)", Type: "number", Group: "Behaviour", Default: 5., Min: floatPointer(1), Max: floatPointer(50), Step: floatPointer(1)},
			{Key: "height", Label: "Height", Type: "css", Group: "Layout", Default: "240px"},
		},
		Defaults: map[string]any{"orientation": "horizontal", "sizes": []any{"50", "50"}, "minSize": 10., "handle": true, "keyboardStep": 5., "height": "240px"},
		Children: []*Node{
			{Type: "column", Props: map[string]any{"padding": "12px"}, Children: []*Node{{Type: "text", Props: map[string]any{"text": "One"}}}},
			{Type: "column", Props: map[string]any{"padding": "12px"}, Children: []*Node{{Type: "text", Props: map[string]any{"text": "Two"}}}},
		},
	}, {
		Type: "chart", Label: "Chart", Category: "display", Icon: "chart-column", DefaultName: "Chart",
		Description: "A bar, line, area, pie or donut chart in the theme's chart colours.",
		Props: []PropertySpec{
			{Key: "chartType", Label: "Type", Type: "select", Group: "Content", Default: "bar", Options: []string{"bar", "line", "area", "pie", "donut"}},
			{Key: "items", Label: "Data", Type: "list", Group: "Content", Default: chart,
				Help: "One `Label: value` per line. Separate values with commas for several series; pie and donut use the first."},
			{Key: "series", Label: "Series names", Type: "list", Group: "Content", Default: []any{}, Help: "One name per line, shown in tooltips and the legend."},
			{Key: "title", Label: "Title", Type: "string", Group: "Content", Default: ""},
			{Key: "description", Label: "Description", Type: "string", Group: "Content", Default: ""},
			{Key: "axes", Label: "Show axes", Type: "bool", Group: "Appearance", Default: true},
			{Key: "legend", Label: "Show legend", Type: "bool", Group: "Appearance", Default: false},
			{Key: "tooltip", Label: "Show tooltips", Type: "bool", Group: "Appearance", Default: true},
			{Key: "height", Label: "Height", Type: "css", Group: "Layout", Default: "240px"},
		},
		Defaults: map[string]any{"chartType": "bar", "items": chart, "series": []any{}, "title": "", "description": "", "axes": true, "legend": false, "tooltip": true, "height": "240px"},
	}, {
		Type: "menubar", Label: "Menubar", Category: "inputs", Icon: "menu", DefaultName: "Menubar",
		Description: "A row of menus. Picking an item fires `change` with `Menu/Item` as `${event.value}`.",
		Props: []PropertySpec{
			{Key: "items", Label: "Menus", Type: "list", Group: "Content", Default: menus, Help: "One `Menu: item, item` per line; a `-` item draws a separator."},
			{Key: "disabled", Label: "Disabled", Type: "bool", Group: "State", Default: false},
		},
		Defaults: map[string]any{"items": menus, "disabled": false},
	}, {
		Type: "navigation-menu", Label: "Navigation menu", Category: "inputs", Icon: "compass", DefaultName: "Navigation menu",
		Description: "Top-level links, some opening a panel of links. Picking one fires `change` with its path as `${event.value}`.",
		Props: []PropertySpec{
			{Key: "items", Label: "Links", Type: "list", Group: "Content", Default: links, Help: "One `Link` or `Link: sublink, sublink` per line."},
			{Key: "contentWidth", Label: "Panel width", Type: "number", Group: "Layout", Default: 240., Min: floatPointer(120), Max: floatPointer(640), Step: floatPointer(10)},
			{Key: "disabled", Label: "Disabled", Type: "bool", Group: "State", Default: false},
		},
		Defaults: map[string]any{"items": links, "contentWidth": 240., "disabled": false},
	}}
}

func floatPointer(value float64) *float64 { return &value }
