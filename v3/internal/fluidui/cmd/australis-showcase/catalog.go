package main

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// demo is one sidebar destination.
type demo struct {
	ID, Title, Description string
	Icon                   lucide.Icon
	Build                  func() fluidui.Element
	// Mount, if set, adds components that need the live UI (menubars, tables,
	// drawers, toasters) under host once the page tree exists.
	Mount func(u *fluidui.UI, host string) error
}

// section is a Finder-style group of destinations.
type section struct {
	Title string
	Demos []demo
}

// catalog is the sidebar, top to bottom.
var catalog = []section{
	{"Actions", []demo{
		{"button", "Button", "Displays a button or a component that looks like a button.", lucide.MousePointerClick, demoButton, nil},
		{"button-group", "Button Group", "A container that groups related buttons together.", lucide.Group, demoButtonGroup, nil},
		{"toggle", "Toggle", "A two-state button that can be either on or off.", lucide.ToggleLeft, demoToggle, nil},
		{"toggle-group", "Toggle Group", "A set of two-state buttons that can be toggled on or off.", lucide.LayoutGrid, demoToggleGroup, nil},
		{"dropdown-menu", "Dropdown Menu", "A menu of actions that opens from a button, with a choice of entrance animations.", lucide.Menu, demoDropdownMenu, nil},
		{"context-menu", "Context Menu", "A menu opened by right-clicking an area.", lucide.Pointer, demoContextMenu, nil},
		{"menubar", "Menubar", "A visually persistent menu common in desktop applications.", lucide.AppWindowMac, demoMenubar, mountMenubar},
	}},
	{"Forms", []demo{
		{"input", "Input", "A text field that reports every edit.", lucide.TextCursorInput, demoInput, nil},
		{"textarea", "Textarea", "A multi-line text field.", lucide.Type, demoTextarea, nil},
		{"label", "Label", "Renders an accessible label associated with a control.", lucide.Tag, demoLabel, nil},
		{"field", "Field", "A label, control, description and error laid out together.", lucide.ListChecks, demoField, nil},
		{"input-group", "Input Group", "An input with addons, text and buttons attached.", lucide.Link2, demoInputGroup, nil},
		{"input-otp", "Input OTP", "A one-time password field with grouped slots.", lucide.KeyRound, demoInputOTP, nil},
		{"checkbox", "Checkbox", "A control that allows the user to toggle between checked and not checked.", lucide.SquareCheck, demoCheckbox, nil},
		{"switch", "Switch", "A control that allows the user to toggle between on and off.", lucide.ToggleRight, demoSwitch, nil},
		{"radio-group", "Radio Group", "A set of checkable buttons where only one can be checked at a time.", lucide.CircleDot, demoRadioGroup, nil},
		{"select", "Select", "Displays a list of options for the user to pick from.", lucide.ChevronsUpDown, demoSelect, nil},
		{"native-select", "Native Select", "A styled select with a single-tap list of options.", lucide.ChevronsUpDown, demoNativeSelect, nil},
		{"combobox", "Combobox", "An input with a searchable list of suggestions.", lucide.Search, demoCombobox, nil},
		{"command", "Command", "A fast, searchable command palette.", lucide.Command, demoCommand, nil},
		{"slider", "Slider", "An input where the user selects a value from within a given range.", lucide.SlidersHorizontal, demoSlider, nil},
		{"date-picker", "Date Picker", "A date field with a calendar popover.", lucide.CalendarDays, demoDatePicker, nil},
		{"calendar", "Calendar", "A date field component that lets users enter and edit dates.", lucide.Calendar, demoCalendar, nil},
		{"time-picker", "Time Picker", "A time-of-day field.", lucide.Clock, demoTimePicker, nil},
	}},
	{"Display", []demo{
		{"badge", "Badge", "Displays a badge or a component that looks like a badge.", lucide.Tag, demoBadge, nil},
		{"avatar", "Avatar", "An image element with a fallback for representing the user.", lucide.User, demoAvatar, nil},
		{"card", "Card", "Displays a card with header, content and actions.", lucide.CreditCard, demoCard, nil},
		{"item", "Item", "A versatile container for a title, description and media.", lucide.LayoutList, demoItem, nil},
		{"empty", "Empty", "Use the empty component to display an empty state.", lucide.Inbox, demoEmpty, nil},
		{"progress", "Progress", "Displays an indicator showing the completion progress of a task.", lucide.Loader, demoProgress, nil},
		{"spinner", "Spinner", "An indicator that can be used to show a loading state.", lucide.Loader, demoSpinner, nil},
		{"skeleton", "Skeleton", "Use to show a placeholder while content is loading.", lucide.Square, demoSkeleton, nil},
		{"alert", "Alert", "Displays a callout for user attention.", lucide.TriangleAlert, demoAlert, nil},
		{"tooltip", "Tooltip", "A popup that displays information related to an element on hover.", lucide.MessageSquare, demoTooltip, nil},
		{"hover-card", "Hover Card", "A preview card shown when hovering a link or button.", lucide.Hand, demoHoverCard, nil},
		{"kbd", "Kbd", "Used to display textual user input from keyboard.", lucide.Keyboard, demoKbd, nil},
		{"separator", "Separator", "Visually or semantically separates content.", lucide.Minus, demoSeparator, nil},
		{"aspect-ratio", "Aspect Ratio", "Displays content within a desired ratio.", lucide.Frame, demoAspectRatio, nil},
		{"typography", "Typography", "Styles for headings, paragraphs, quotes and code.", lucide.Type, demoTypography, nil},
		{"table", "Table", "A responsive table component.", lucide.Table, demoTable, mountTable},
		{"data-table", "Data Table", "A sortable, filterable, pageable and selectable table.", lucide.TableProperties, demoDataTable, mountDataTable},
		{"chart", "Chart", "Line, bar, area and circular charts.", lucide.ChartLine, demoChart, nil},
	}},
	{"Media", []demo{
		{"map", "Map", "A pan-and-zoom OpenStreetMap view with markers and fly-to.", lucide.MapPin, demoMap, nil},
		{"pdf", "PDF Viewer", "A native, multi-page PDF viewer with thumbnails and zoom.", lucide.FileText, demoPDF, nil},
	}},
	{"Overlays", []demo{
		{"dialog", "Dialog", "A window overlaid on the primary window.", lucide.AppWindow, demoDialog, nil},
		{"alert-dialog", "Alert Dialog", "A modal dialog that interrupts the user with important content.", lucide.ShieldAlert, demoAlertDialog, nil},
		{"sheet", "Sheet", "Extends the Dialog to display content that complements the main content.", lucide.PanelRight, demoSheet, nil},
		{"drawer", "Drawer", "A drawer with snap points that slides in from the edge.", lucide.PanelBottom, demoDrawer, mountDrawer},
		{"popover", "Popover", "Displays rich content in a portal, triggered by a button.", lucide.MessageSquare, demoPopover, nil},
		{"toast", "Toast", "A succinct message that is displayed temporarily.", lucide.Bell, demoToast, mountToast},
	}},
	{"Navigation", []demo{
		{"tabs", "Tabs", "A set of layered sections of content, displayed one at a time.", lucide.PanelTop, demoTabs, nil},
		{"accordion", "Accordion", "A vertically stacked set of interactive headings that reveal content.", lucide.ListCollapse, demoAccordion, nil},
		{"collapsible", "Collapsible", "An interactive component which expands and collapses a panel.", lucide.ChevronsUpDown, demoCollapsible, nil},
		{"breadcrumb", "Breadcrumb", "Displays the path to the current resource.", lucide.ChevronRight, demoBreadcrumb, nil},
		{"pagination", "Pagination", "Pagination with page navigation, next and previous links.", lucide.Ellipsis, demoPagination, nil},
		{"navigation-menu", "Navigation Menu", "A collection of links for navigating a website.", lucide.Compass, demoNavigationMenu, mountNavigationMenu},
		{"sidebar", "Sidebar", "A composable, collapsible side navigation.", lucide.PanelLeft, demoSidebar, mountSidebar},
		{"resizable", "Resizable", "Accessible resizable panel groups with keyboard support.", lucide.Columns2, demoResizable, nil},
		{"scroll-area", "Scroll Area", "Augments native scroll functionality for custom styling.", lucide.ScrollText, demoScrollArea, nil},
		{"carousel", "Carousel", "A carousel with motion and swipe built on a scrolling track.", lucide.GalleryHorizontal, demoCarousel, nil},
	}},
}
