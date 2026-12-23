package constructor

import (
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	libraryCardID      = "editor:library-card"
	libraryCardBody    = libraryCardID + ":body"
	libraryCardStage   = libraryCardID + ":stage"
	libraryCardName    = libraryCardID + ":name"
	libraryCardAbout   = libraryCardID + ":about"
	libraryCardActions = libraryCardID + ":actions"
	libraryCardEdit    = libraryCardID + ":edit"
	libraryCardDelete  = libraryCardID + ":delete"
	paletteInfoPrefix  = "palette:info:"
	paletteInfoSize    = 18. // in the corner, where a label that fills its row is not
	paletteInfoInset   = 3.
	libraryCardWidth   = 320.
	libraryCardGap     = 8.
	libraryCardPadding = 12.
	libraryCardHeight  = 360. // for four lines of description and Edit and Delete, so that it holds still
	previewStageHeight = 188.
	previewStageWidth  = libraryCardWidth - 2 - 2*libraryCardPadding
	previewMargin      = 12. // kept around a component that has been scaled to fit
	previewRootID      = "library-preview-page"
	previewNodeID      = "library-preview"
)

// libraryCard is the Library's preview. A person asks for it with the button on a row,
// so a pointer passing through the list shows nothing. Once it is open they have
// said they are browsing, and it follows the row they move to. It is a Manual hover
// card, and not a popover, for what happens next: a popover takes focus and swallows
// the press that closes it, and the press that closes this one is usually the drag
// the person read the card to make.
type libraryCard struct {
	want, shown      string // the component asked for, and the one in the card
	hovered, focused string // the rows last seen under the pointer and the focus
	revealed         []string
	theme            fluidui.Theme // what the preview was compiled in
	mounted          bool
	closed           string // what a press has just closed, until the next Tick
	keepClosed       bool   // that press was on the button that would open it again
}

func (e *Editor) mountLibraryCard() error {
	offset := libraryCardGap
	widgets := []*fluidui.Widget{
		{ID: libraryCardID, Kind: fluidui.HoverCardKind, Bounds: fluidui.Rect{W: libraryCardWidth, H: libraryCardHeight}, HoverCard: &fluidui.HoverCardOptions{AnchorID: e.Workspace.ContentID("library"), Side: fluidui.HoverRight, Align: fluidui.HoverStart, SideOffset: &offset, CollisionPadding: libraryCardGap, Manual: true}, OnEvent: e.libraryCardEvent},
		{ID: libraryCardBody, Parent: libraryCardID, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Height: fluidui.Percent(100), Padding: fluidui.Edges{Top: libraryCardPadding, Left: libraryCardPadding, Right: libraryCardPadding}, Gap: 4}},
		{ID: libraryCardStage, Parent: libraryCardBody, Kind: fluidui.FlexKind, ClipContent: true, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(previewStageHeight), NoShrink: true, Margin: fluidui.Edges{Bottom: 6}}},
		{ID: libraryCardName, Parent: libraryCardBody, Kind: fluidui.TextKind, Size: 14, Weight: 600, Flex: &fluidui.FlexStyle{Height: fluidui.Px(20), NoShrink: true}},
	}
	about := &fluidui.Widget{ID: libraryCardAbout, Parent: libraryCardBody, Kind: fluidui.CustomKind, Size: 12, Weight: 400, Flex: &fluidui.FlexStyle{MinHeight: fluidui.Px(18)}}
	about.MeasureWrappedText(12, 400, 18, fluidui.Edges{})
	about.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		for i, line := range r.WrapText(about.Text, b.W, 12, 400) {
			r.Text(fluidui.Rect{X: b.X, Y: b.Y + float64(i)*18, W: b.W, H: 18}, line, 12, 400, r.Theme.MutedForeground, false)
		}
	}
	act := func(id, text string, variant fluidui.Variant, run func(string)) *fluidui.Widget {
		return &fluidui.Widget{ID: id, Parent: libraryCardActions, Kind: fluidui.ButtonKind, Text: text, Variant: variant, Flex: &fluidui.FlexStyle{Height: fluidui.Px(32), Grow: 1, Basis: fluidui.Px(0)}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				name := e.libraryCard.shown
				e.reportBuild(e.UI.CloseHoverCard(libraryCardID))
				run(name)
			}
		}}
	}
	widgets = append(widgets, about,
		&fluidui.Widget{ID: libraryCardActions, Parent: libraryCardBody, Kind: fluidui.FlexKind, Hidden: true, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Height: fluidui.Px(32), NoShrink: true, Margin: fluidui.Edges{Top: 6}}},
		act(libraryCardEdit, "Edit", fluidui.Outline, e.editComponentFile),
		act(libraryCardDelete, "Delete…", fluidui.Ghost, e.askToDeleteComponent))
	for _, w := range widgets {
		if err := e.add(w); err != nil {
			return err
		}
	}
	return nil
}

// paletteInfo is the button that asks for a row's card, which shows only on the row in
// use so that the list stays quiet. It is a tab stop after the row it belongs to.
func (e *Editor) paletteInfo(cell string, spec viewdoc.ComponentSpec) *fluidui.Widget {
	label := "Preview " + spec.Label
	return &fluidui.Widget{ID: paletteInfoPrefix + spec.Type, Parent: cell, Kind: fluidui.ButtonKind, Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.Info}, Hidden: !slices.Contains(e.libraryCard.revealed, spec.Type), Accessibility: &fluidui.AccessibilityOptions{Label: &label}, Flex: &fluidui.FlexStyle{Position: fluidui.Absolute, Right: fluidui.Px(paletteInfoInset), Top: fluidui.Px(paletteInfoInset), Width: fluidui.Px(paletteInfoSize), Height: fluidui.Px(paletteInfoSize)}, OnPointer: func(ev fluidui.PointerEvent) bool {
		if ev.Phase == fluidui.PointerPress {
			e.libraryCard.keepClosed = e.libraryCard.closed == spec.Type
		}
		return false
	}, OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			e.toggleLibraryCard(spec.Type)
		}
	}}
}

// toggleLibraryCard is the row's button. The press on it that closes an open card is
// outside the card, so what arrives here afterwards must not open it again.
func (e *Editor) toggleLibraryCard(typeName string) {
	c := &e.libraryCard
	switch {
	case c.keepClosed:
		c.keepClosed = false
	case c.shown == typeName:
		e.reportBuild(e.UI.CloseHoverCard(libraryCardID))
	default:
		c.want = typeName
	}
}

// ShowLibraryCard opens the preview of a component, as its row's button does.
func (e *Editor) ShowLibraryCard(typeName string) { e.libraryCard.want = typeName }

func (e *Editor) libraryCardEvent(ev fluidui.Event) {
	if ev.Type != fluidui.OpenChange || ev.Value == true {
		return
	}
	e.libraryCard.closed, e.libraryCard.shown = e.libraryCard.shown, ""
}

// paletteRow is the component a Library widget is the row of.
func paletteRow(id string) string {
	name, ok := strings.CutPrefix(id, "palette:")
	if !ok {
		return ""
	}
	name = strings.TrimPrefix(name, "info:")
	if _, known := viewdoc.Component(name); !known {
		return ""
	}
	return name
}

func (e *Editor) tickLibraryCard() bool {
	c := &e.libraryCard
	c.closed = ""
	hovered, focused := paletteRow(e.UI.Hovered()), paletteRow(e.UI.Focused())
	changed := e.revealPaletteInfo(hovered, focused, c.shown)
	if c.shown != "" {
		switch {
		case focused != "" && focused != c.focused:
			c.want = focused
		case hovered != "" && hovered != c.hovered:
			c.want = hovered
		}
		if _, ok := e.UI.Lookup("palette:" + c.shown); !ok {
			c.want = ""
			e.reportBuild(e.UI.CloseHoverCard(libraryCardID))
		} else if c.want == "" && c.theme != e.canvasTheme() {
			c.want = c.shown
			c.theme = fluidui.Theme{}
		}
	}
	c.hovered, c.focused = hovered, focused
	if c.want != "" && (c.want != c.shown || c.theme == fluidui.Theme{}) {
		changed = e.openLibraryCard(c.want) || changed
	}
	c.want = ""
	if c.shown == "" && c.mounted {
		c.mounted = false
		e.reportBuild(e.UI.Remove(viewdoc.WidgetID(previewRootID)))
		changed = true
	}
	return changed
}

// revealPaletteInfo shows the button on the rows in use, and on the row the card is
// about, and takes it off the others.
func (e *Editor) revealPaletteInfo(rows ...string) bool {
	c := &e.libraryCard
	rows = slices.DeleteFunc(rows, func(row string) bool { return row == "" })
	if slices.Equal(rows, c.revealed) {
		return false
	}
	changed := false
	set := func(row string, hidden bool) {
		if w, ok := e.UI.Lookup(paletteInfoPrefix + row); ok && w.Hidden != hidden {
			w.Hidden = hidden
			changed = true
		}
	}
	for _, row := range c.revealed {
		set(row, true)
	}
	for _, row := range rows {
		set(row, false)
	}
	c.revealed = slices.Clone(rows)
	return changed
}

func (e *Editor) openLibraryCard(typeName string) bool {
	c := &e.libraryCard
	row, ok := e.UI.Bounds("palette:" + typeName)
	spec, known := viewdoc.Component(typeName)
	if !ok || !known {
		return false // not in the Library yet, or not in this one
	}
	if err := e.mountPreview(spec); err != nil {
		e.Status = err.Error()
		return false
	}
	e.widgets[libraryCardName].Text, e.widgets[libraryCardAbout].Text = spec.Label, spec.Description
	e.widgets[libraryCardActions].Hidden = viewdoc.CurrentProjectComponents()[typeName] == nil
	if c.shown == "" {
		// It stays where it opened while the person looks along the list.
		if anchor, ok := e.UI.Bounds(e.Workspace.ContentID("library")); ok {
			e.widgets[libraryCardID].HoverCard.AlignOffset = row.Y - anchor.Y
		}
	}
	e.reportBuild(e.UI.Layout(e.bounds))
	e.fitPreview()
	if err := e.UI.OpenHoverCard(libraryCardID); err != nil {
		e.Status = err.Error()
		return false
	}
	c.shown = typeName
	return true
}

// mountPreview puts a component in the card, built as dropping it on a page builds it:
// the same defaults, compiled the same way, in the project's theme. Design mode keeps a
// dialog or a sheet in the page, as the canvas shows them, instead of over the window.
// None of this goes near the document.
func (e *Editor) mountPreview(spec viewdoc.ComponentSpec) error {
	c := &e.libraryCard
	defs, theme, err := e.previewWidgets(spec)
	if err != nil {
		return err
	}
	if c.mounted {
		if err := e.UI.Remove(defs[0].ID); err != nil {
			return err
		}
		c.mounted = false
	}
	stage := e.widgets[libraryCardStage]
	stage.Surface = &fluidui.SurfaceStyle{Radius: e.Theme.Corner(fluidui.RadiusMD), Fill: fluidui.Paint{Color: theme.Background}, Border: fluidui.Paint{Color: e.Theme.Border}, BorderWidth: 1}
	if err := e.UI.AddWidgets(defs...); err != nil {
		return err
	}
	c.mounted, c.theme = true, theme
	return nil
}

// previewWidgets compiles a component on a page of its own, beneath the card's stage.
func (e *Editor) previewWidgets(spec viewdoc.ComponentSpec) ([]*fluidui.Widget, fluidui.Theme, error) {
	theme := e.canvasTheme()
	page, err := viewdoc.NewNode("page", previewRootID)
	if err != nil {
		return nil, theme, err
	}
	page.Props["padding"], page.Props["scroll"] = fmt.Sprintf("%gpx", previewMargin), false
	node, err := previewPlacement(spec)
	if err != nil {
		return nil, theme, err
	}
	page.Children = []*viewdoc.Node{node}
	width, height := previewRoom(spec)
	defs, _, err := viewdoc.BuildWidgetsWithOptions(&viewdoc.Window{Width: width, Height: height, Root: page}, libraryCardStage, e.designOptions(&theme))
	if err != nil {
		return nil, theme, err
	}
	defs[0].Theme = &theme
	defs[0].Surface = nil                               // the stage is the page, and this one is bigger than it shows
	defs[0].TransformTransition = &fluidui.Transition{} // it has its size the moment it shows
	defs[0].Flex.Position, defs[0].Flex.Left, defs[0].Flex.Top = fluidui.Absolute, fluidui.Px(0), fluidui.Px(0)
	for _, w := range defs {
		w.Inert = true
	}
	return defs, theme, nil
}

// previewPlacement is the component with what it needs to be seen for what it is. An
// empty container would only say that things can be dropped on it, and a Row would look
// like a Column, so containers are shown holding something. What cannot stand alone
// goes where it belongs. The node called previewNodeID is what fits the stage.
func previewPlacement(spec viewdoc.ComponentSpec) (*viewdoc.Node, error) {
	subject := previewNodeID
	around := ""
	switch {
	case spec.Type == "divider":
		around = "column"
	case spec.Type == "spacer":
		around = "row"
	case len(spec.AllowedParents) > 0 && !slices.Contains(spec.AllowedParents, "page"):
		around = spec.AllowedParents[0]
	}
	if around != "" {
		subject += "-subject"
	}
	node, err := viewdoc.NewNode(spec.Type, subject)
	if err != nil {
		return nil, err
	}
	for key, value := range previewProps[spec.Type] {
		node.Props[key] = value
	}
	if spec.Type == "dialog" || spec.Type == "sheet" {
		// The canvas shows these flat, in the page. On a window, their panel pads them.
		node.Style = map[string]string{"padding": "16px"}
	}
	switch spec.Type {
	case "row", "column":
		node.Children = sampleButtons("One", "Two", "Three")
	case "grid":
		node.Children = sampleButtons("One", "Two", "Three", "Four")
	case "form":
		node.Children = sampleButtons("Save")
		field, err := viewdoc.NewNode("input", subject+"-field")
		if err != nil {
			return nil, err
		}
		node.Children = append([]*viewdoc.Node{field}, node.Children...)
	case "scroll":
		for i := range 12 {
			node.Children = append(node.Children, sampleText(fmt.Sprintf("Line %d", i+1), fmt.Sprintf("%s-%d", subject, i)))
		}
	}
	fillEmptyContainers(node)
	if around == "" {
		return node, nil
	}
	parent, err := viewdoc.NewNode(around, previewNodeID)
	if err != nil {
		return nil, err
	}
	switch spec.Type {
	case "divider":
		parent.Children = []*viewdoc.Node{sampleText("Above", "library-preview-above"), node, sampleText("Below", "library-preview-below")}
	case "spacer":
		parent.Style = map[string]string{"width": "100%"}
		before, after := sampleButtons("Before", "After")[0], sampleButtons("Before", "After")[1]
		after.ID = "library-preview-after"
		parent.Children = []*viewdoc.Node{before, node, after}
	default:
		parent.Children = []*viewdoc.Node{node}
	}
	return parent, nil
}

// previewProps fills in what a component is blank without.
var previewProps = map[string]map[string]any{
	"go-element":  {"slot": "NotesChart"},
	"data-source": {"object": "Notes"},
}

func sampleButtons(labels ...string) []*viewdoc.Node {
	var nodes []*viewdoc.Node
	for i, label := range labels {
		button, err := viewdoc.NewNode("button", fmt.Sprintf("library-preview-sample-%d", i))
		if err != nil {
			panic(err) // the catalogue has buttons
		}
		button.Props["label"], button.Props["variant"] = label, "outline"
		nodes = append(nodes, button)
	}
	return nodes
}

func sampleText(text, id string) *viewdoc.Node {
	node, err := viewdoc.NewNode("text", id)
	if err != nil {
		panic(err) // the catalogue has text
	}
	node.Props["text"] = text
	return node
}

// fillEmptyContainers says what goes in a slide or a panel, where the canvas would ask
// for it to be dropped.
func fillEmptyContainers(root *viewdoc.Node) {
	index := 0
	root.Walk(func(n *viewdoc.Node) bool {
		if spec, ok := viewdoc.Component(n.Type); ok && spec.Container && len(n.Children) == 0 && n.Type != "list" {
			index++
			n.Children = []*viewdoc.Node{sampleText("Your content", fmt.Sprintf("library-preview-content-%d", index))}
			return false
		}
		return true
	})
}

// previewRoom is the page a component is laid out on. Most get the stage's own width,
// and so their own size. What is made to fill a window gets room to look like itself,
// and is then scaled down to the stage.
func previewRoom(spec viewdoc.ComponentSpec) (int, int) {
	switch spec.Type {
	case "table", "chart", "sidebar", "titlebar", "statusbar", "toolbar", "menubar", "navigation-menu", "resizable", "carousel", "dialog", "sheet", "database-form", "event-log", "system-info", "calendar", "command", "pagination":
		return 460, 320
	}
	return int(previewStageWidth), int(previewStageHeight)
}

// fitPreview centres the component on the stage, scaled down only if it does not fit.
func (e *Editor) fitPreview() {
	e.fitOnStage(viewdoc.WidgetID(previewRootID), viewdoc.WidgetID(previewNodeID), previewStageWidth, previewStageHeight)
}

// fitOnStage centres what is in a page on a stage of that size.
func (e *Editor) fitOnStage(pageID, nodeID string, width, height float64) {
	root, ok := e.UI.Lookup(pageID)
	page, placed := e.UI.Bounds(root.ID)
	node, found := e.UI.Bounds(nodeID)
	if !ok || !placed || !found || node.W <= 0 || node.H <= 0 {
		return
	}
	scale := min(1, (width-2*previewMargin)/node.W, (height-2*previewMargin)/node.H)
	root.Transform = &fluidui.Transform{ScaleX: scale, ScaleY: scale,
		X: (width-node.W*scale)/2 - (node.X-page.X)*scale,
		Y: (height-node.H*scale)/2 - (node.Y-page.Y)*scale}
}
