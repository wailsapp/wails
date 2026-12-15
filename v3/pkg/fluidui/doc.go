// Package ui builds native desktop windows in Go. Widgets are drawn on the GPU
// by this toolkit, with no web view. You describe a tree of Elements, each widget
// keeps its own state, and callbacks are plain Go functions.
//
// # A complete application
//
//	package main
//
//	import (
//		"log"
//
//		"github.com/wailsapp/wails/v3/pkg/application"
//		"github.com/wailsapp/wails/v3/pkg/fluidui"
//		"github.com/wailsapp/wails/v3/pkg/fluidui/window"
//	)
//
//	func notes() fluidui.Element {
//		var toasts *fluidui.Toaster
//		return fluidui.FlexColumn("root",
//			fluidui.Text("title", "Notes").FontSize(24).Weight(600),
//			fluidui.Textarea("note").Placeholder("Write something").Fluid().Grow(1),
//			fluidui.Button("save", "Save").OnClick(func() {
//				toasts.Add(fluidui.ToastOptions{Title: "Saved"})
//			}),
//			fluidui.NewToaster("toasts", fluidui.ToasterOptions{}).Into(&toasts),
//		).Padding(24).Gap(12)
//	}
//
//	func main() {
//		app := application.New(application.Options{
//			Name: "Notes",
//			Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
//		})
//		app.Window.NewFluidWindow(application.FluidWindowOptions{
//			Title: "Notes", Width: 900, Height: 600,
//			Content: window.Content(notes),
//		})
//		if err := app.Run(); err != nil {
//			log.Fatal(err)
//		}
//	}
//
// It is a normal Wails application, so a second window is a second call to
// NewFluidWindow, and menus, dialogs, services and events are app's, as in any other.
//
// wails3 init makes a project like this one, with the same setup as any other:
// wails3 dev, wails3 build and wails3 package. To see what you wrote without opening
// a window, run wails3 shot in the project: it draws the first window to shot.png,
// on the CPU, with no GPU. To inspect and drive a running window from an MCP client,
// set WAILS_FLUIDUI_MCP to a loopback address for wails3 dev. A production build has
// neither.
//
// # How a tree is written
//
// Every widget is an Element made by a constructor. Button, Text, Input, Select,
// Tabs, Dialog and the other short names take an ID and are refined with chained
// modifiers. NewButton, NewDataTable and the other New names take a props struct.
// Both return the same Element, and both accept the same modifiers:
//
//	fluidui.Button("save", "Save").Variant(fluidui.Outline).OnClick(save)
//	fluidui.Input("name").Placeholder("Your name").OnChange(setName).Fluid()
//
// IDs are unique within a window. Layout is flexbox: FlexRow and FlexColumn hold
// children, and Gap, Padding, Grow, Fill, Fluid, Width, Height and Size place them.
//
// Widgets that hold data have a controller for changing them later. Use
// Element.Into to keep it. The constructor's options are its starting state:
//
//	var table *fluidui.DataTable
//	fluidui.NewDataTable("orders", fluidui.DataTableOptions{Columns: columns}).Into(&table)
//	// later, on the UI goroutine
//	table.SetRows(rows)
//
// NewDataTable, NewTable, NewTreeView, NewVirtualList, NewVirtualGrid, NewSidebar,
// NewMenubar, NewNavigationMenu, NewDrawer, NewToaster, NewMarkdownView, NewTextView,
// NewDiffView, NewRichTextEditor, NewTerminal, NewTagInput, NewPixelGrid,
// NewQuestionnaire, NewMessageScroller, NewStatusDot, NewToolCall, NewWorkGroup,
// NewReasoning, NewTaskList, NewApprovalRequest, NewPlanCard and NewPromptInput work
// this way. Each has a UI.Add form, such as UI.AddDataTable, for adding to a
// live tree.
//
// For a chat with an agent, a MessageScroller holds the turns: NewMessage for what
// the user wrote, NewMarkdownView with AutoHeight for a reply, NewToolCall for each
// tool the agent ran, with syntax.Diff for an edit, and NewWorkGroup to fold a run
// of tool calls under one line such as "Ran 3 commands". NewReasoning shows the
// model's thinking, NewTaskList its todo list, NewApprovalRequest asks the user to
// allow a tool call, and NewPlanCard shows a proposed plan with its actions.
// NewMarker closes a turn.
// Element.Shimmer marks text for work under way. NewPromptInput is the composer
// and NewStatusDot says whether the agent is running.
//
// All calls that touch widgets belong on the UI goroutine, where callbacks run.
//
// # Lists and tables
//
// List shows a slice of any type, one Element per row. Only the rows in view exist,
// in slots that are reused as it scrolls, so a long slice costs what a screenful
// does. Key says what identifies a row, and Select copies the chosen row into a Ref:
//
//	fluidui.List("notes", notes, func(n Note) fluidui.Element {
//		return fluidui.Text("title", n.Title)
//	}).Key(noteID).Select(current).Grow(1)
//
// TableOf is the same list as a table of a struct, with a column for each exported
// field of simple type and headings that sort. A `ui:"Name"` tag renames a column and
// `ui:"-"` leaves a field out:
//
//	fluidui.TableOf("orders", orders).Key(orderID).Select(current)
//
// # Forms
//
// FormOf is a form on a struct. FieldOf presents one field as a Ref a control can
// bind, Field adds a label and a message, and a valid submit passes the whole value
// to a function that runs off the UI thread. Required needs no code. The last Button
// of the default variant submits, as Enter does in a single-line field:
//
//	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
//	fluidui.FormOf("note", current, save,
//		fluidui.Field("title", fluidui.Input("title-input").BindValue(title)).Label("Title").Required(),
//		fluidui.Button("save", "Save"))
//
// Keep saves a value somewhere lasting after each change, also off the UI thread:
//
//	fluidui.Keep(notes, func(all []Note) error { return store(file, all) })
//
// # Pages
//
// Pages shows one of its pages and keeps the others mounted, so what the user typed
// is still there when they come back. It follows a Ref[string], usually a Nav, which
// adds history:
//
//	nav := fluidui.NewNav("home")
//	fluidui.Pages("main", nav).Page("home", home()).Page("settings", settings())
//	fluidui.Button("back", "Back").OnClick(nav.Back)
//
// # Where each part lives
//
//	pkg/fluidui            widgets, layout, Theme, Skin, Property
//	pkg/fluidui/window     window.Content, and the Wails window host
//	pkg/fluidui/view       views: screens from .view.json files, compiled at startup
//	pkg/fluidui/skins      the looks: skins.Borealis, skins.Australis
//	pkg/fluidui/syntax     the languages Element.WithSyntax and TextView highlight
//	pkg/fluidui/lucide     icons
//	pkg/fluidui/animations timelines, springs, presets
//	pkg/fluidui/flow       the graph model behind NewFlow
//	pkg/fluidui/maps       the tile and place model behind NewMap
//	pkg/fluidui/media      the player behind NewVideo
//
// Only pkg/fluidui/window and pkg/fluidui/view import pkg/application, and it imports none of
// this: application.Content is how a window gets to the toolkit.
//
// To keep structs in a database, see pkg/data: a store's Rows is a Ref that a List or
// TableOf binds, and its Put and Delete are what FormOf and With take. Nothing here
// imports it, so an application that does not use it does not contain SQLite.
//
// # Skins
//
// There is one set of widgets. A Skin changes how they look and move, never what
// they do, and each skin has a light and a dark Theme. A window uses Borealis and
// follows the system's appearance; window.Skin chooses another, and window.Theme
// chooses a look of your own from skins.ParseTheme.
//
// # What is stable
//
// Element, the constructors, the modifiers, Theme, Skin and Property are the
// contract. Code written against them keeps working.
//
// Widget and Renderer are public but unstable. Reach for them to inspect a widget
// or to paint a custom element, and expect them to change. The optional Backend
// interfaces are part of the same tier.
//
// # Motion
//
// Any element can move, in every skin. WithAnimationPreset plays one of 97 named
// animations, and WithMotion takes a MotionSpec for an entrance, an exit, hover and
// press, which BindVisible and UI.RemoveAnimated play. WithComponentTransition works on
// the pixels of a subtree, with a shader of your own if you want one. WithMorphStates
// gives a component named looks that BindMorphState chooses from, and UI.MorphComponent
// and UI.MorphStructure do the same from code, or move a control or change which
// controls exist. OnFrame drives what paints from a clock. A window follows the system's
// reduced motion setting in UI.ReducedMotion, and all of these respect it.
//
// Functions that take a uihost.Key belong to this module's own hosts and tools:
// the Key cannot be named outside it, so they cannot be called from an application.
package fluidui
