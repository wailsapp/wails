package componentref

var layoutEntries = []Entry{
	{
		ID: "flex", Name: "Flex",
		Summary: "A flex container lays its children out in a row or a column, with a gap between them, and shares out the free space. It is the building block of most layouts and wraps, aligns and justifies like CSS flexbox.",
		Alt:     "A release card: a row with the title Release 2.4 and Share and Publish buttons at the right, a wrapped row of tags, a rule, and a footer with a date at the left and a size at the right",
		API:     []string{"NewFlex", "FlexStyle", "Edges", "Length"},
		Example: flexExample,
	},
	{
		ID: "grid", Name: "Grid",
		Summary: "A grid places its children in rows and columns that line up, with fixed, fractional or content-sized tracks. A child can start in a given cell and span several columns or rows.",
		Alt:     "Three equal cards in a row, Visitors, Orders and Revenue, each with a large number, and a fourth card, Summary with a line of text, spanning the full width beneath them",
		API:     []string{"NewGrid", "GridStyle", "GridTrack", "FixedTrack", "FractionTrack", "ContentTrack", "MinTrack", "GridCell"},
		Example: gridExample,
	},
	{
		ID: "scroll-area", Name: "Scroll area",
		Summary: "A scroll area gives content that is bigger than its box a scrolling viewport with scrollbars, wheel, touch and keyboard scrolling. It reports its offset and can be told where to scroll.",
		Alt:     "An outlined box showing a list of versions from 2.30.0 downward, cut off at the bottom of the box with a scrollbar, above a line saying to scroll the list",
		API:     []string{"NewScrollArea", "ScrollAreaProps", "ScrollOffset", "ScrollAreaOptions"},
		Example: scrollAreaExample,
	},
	{
		ID: "resizable", Name: "Resizable",
		Summary: "Resizable panels are laid side by side or one above the other with draggable dividers between them. Panels can have size limits and collapse, and the divider also works with the keyboard.",
		Alt:     "Two cards side by side, Folders at the left and Message at the right, with a divider with a grip handle between them",
		API:     []string{"NewResizable", "ResizableProps", "ResizableOptions", "ResizablePanelOptions", "ResizablePanelSize"},
		Example: resizableExample,
	},
	{
		ID: "dock-workspace", Name: "Dock workspace",
		Summary: "A dock workspace is an IDE-style arrangement of panels in tab groups and splits, where the user drags tabs to join, split or float them, can close panels, and the layout can be saved and restored. NewWorkspace is the one to use in an app: it wraps the layout model of NewDockWorkspace and mounts it with the skin's chrome.",
		Alt:     "A workspace with a Files tab group at the left, a main.go and notes.md editor group at the top right and a Console group beneath it, each with a tab strip",
		API: []string{"NewWorkspace", "WorkspaceProps", "Workspace", "DockPanel", "DockNode", "TabGroup", "HorizontalSplit", "VerticalSplit",
			"NewDockWorkspace", "DockLayout", "DockWorkspace"},
		Mount:  dockWorkspaceExample,
		Height: 348,
		Frames: 20,
	},
	{
		ID: "direction", Name: "Direction",
		Summary: "A direction container sets the reading direction of everything inside it. Right-to-left mirrors rows, padding, alignment and text, so an interface in Arabic or Hebrew flows from the right.",
		Alt:     "A right-to-left form: an Arabic label for user name at the right, a text field with Arabic placeholder text, and two buttons, Save and Cancel in Arabic, starting at the right edge",
		API:     []string{"NewDirection", "Direction"},
		Example: directionExample,
	},
	{
		ID: "pan-zoom", Name: "Pan and zoom",
		Summary: "A pan and zoom canvas is an unbounded area for ordinary widgets. The wheel or a pinch zooms about the pointer and dragging the background pans, with a dotted background that follows.",
		Alt:     "A dotted canvas holding a card titled Launch poster, with a line of text telling the reader to scroll to zoom and drag the background to pan",
		API:     []string{"NewPanZoom", "PanZoomOptions", "UI.AddPanZoom", "PanZoom"},
		Example: panZoomExample,
	},
}
