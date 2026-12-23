package constructor

import (
	"fmt"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	tileGutter = 48.  // the row's name, at the left
	tileHeader = 22.  // the column's name, at the top
	tileGap    = 8.   // between tiles
	tileWidth  = 320. // what a component is laid out at before it is fitted to its tile
	tileHeight = 220.
)

// tileState is one column of the preview, a state controls can be in.
type tileState struct {
	id, label string
	shown     *fluidui.ShownState
	disabled  bool
}

var tileStates = []tileState{
	{id: "rest", label: "Default"},
	{id: "hover", label: "Hover", shown: &fluidui.ShownState{Hovered: true}},
	{id: "pressed", label: "Pressed", shown: &fluidui.ShownState{Hovered: true, Pressed: true}},
	{id: "focus", label: "Focus", shown: &fluidui.ShownState{Focused: true}},
	{id: "disabled", label: "Disabled", disabled: true},
}

// tileSet is the preview: the component in each state, light and dark, compiled as a view
// would compile it. Nothing in it takes input or goes near the document.
type tileSet struct {
	room    fluidui.Rect // the panel
	built   string       // what the tiles show
	hosts   []string
	problem string
}

func (t *tileSet) want(room fluidui.Rect) { t.room = room }

// tileTheme is the project's look in either mode, with its settings applied.
func (e *Editor) tileTheme(dark bool) fluidui.Theme {
	theme := e.style.Light
	if dark {
		theme = e.style.Dark
	}
	if settings, err := e.design().Project.Settings(); err == nil {
		if applied, err := settings.Theme.Apply(theme); err == nil {
			return applied
		}
	}
	return theme
}

func (e *Editor) clearTiles() {
	c := e.component
	if c == nil {
		return
	}
	for _, id := range c.tiles.hosts {
		e.reportBuild(e.UI.Remove(id))
	}
	c.tiles.hosts, c.tiles.built = nil, ""
}

// tileBounds is where a tile goes in the panel.
func tileBounds(room fluidui.Rect, column, row int) fluidui.Rect {
	columns := float64(len(tileStates))
	width := (room.W - tileGutter - componentHeadInset - (columns-1)*tileGap) / columns
	height := (room.H - componentHeadRow - tileHeader - componentHeadInset - tileGap) / 2
	return fluidui.Rect{X: tileGutter + float64(column)*(width+tileGap), Y: componentHeadRow + tileHeader + float64(row)*(height+tileGap), W: max(0, width), H: max(0, height)}
}

// syncTiles compiles the preview again when what it shows has changed, which is what
// makes an agent's edits show here as they happen.
func (e *Editor) syncTiles() bool {
	c := e.component
	if e.stage != stageComponent || c.tiles.room.W <= 0 {
		return false
	}
	key := fmt.Sprint(c.doc.Revision, c.tiles.room, e.tileTheme(false).Primary, e.tileTheme(true).Primary, e.Theme.Dark, len(viewdoc.CurrentProjectComponents()))
	if key == c.tiles.built {
		return false
	}
	e.clearTiles()
	c.tiles.built, c.tiles.problem = key, ""
	component, err := c.doc.component()
	if err != nil || component.Root == nil {
		return true
	}
	component.Version = viewdoc.SchemaVersion
	var fits []func()
	for row, dark := range []bool{false, true} {
		for column, state := range tileStates {
			fit, err := e.mountTile(component, state, dark, tileBounds(c.tiles.room, column, row))
			if err != nil {
				e.clearTiles()
				c.tiles.built, c.tiles.problem = key, err.Error()
				return true
			}
			fits = append(fits, fit)
		}
	}
	e.reportBuild(e.UI.Layout(e.bounds))
	for _, fit := range fits {
		fit()
	}
	return true
}

func (e *Editor) mountTile(component *viewdoc.ProjectComponent, state tileState, dark bool, at fluidui.Rect) (func(), error) {
	mode := "light"
	if dark {
		mode = "dark"
	}
	theme := e.tileTheme(dark)
	host := "component:tile:" + state.id + ":" + mode
	page := "component-tile-" + state.id + "-" + mode
	subject := page + "-subject"
	node, err := component.Expanded(subject)
	if err != nil {
		return nil, err
	}
	root, err := viewdoc.NewNode("page", page)
	if err != nil {
		return nil, err
	}
	root.Props["padding"], root.Props["scroll"] = fmt.Sprintf("%gpx", previewMargin), false
	root.Children = []*viewdoc.Node{node}
	options := e.designOptions(&theme)
	defs, _, err := viewdoc.BuildWidgetsWithOptions(&viewdoc.Window{Width: tileWidth, Height: tileHeight, Root: root}, host, options)
	if err != nil {
		return nil, err
	}
	defs[0].Theme = &theme
	defs[0].Surface = nil
	defs[0].TransformTransition = &fluidui.Transition{}
	// Every page is laid out where the first row is and moved to its tile, because a control
	// is cut to where it is laid out, before the page's transform: laid out lower it loses
	// part of itself, however well it fits once it is scaled. That still limits a component
	// taller than the room below the first row, whose foot is cut in the tiles alone.
	lift := at.Y - tileBounds(e.component.tiles.room, 0, 0).Y
	defs[0].Flex.Position, defs[0].Flex.Left, defs[0].Flex.Top = fluidui.Absolute, fluidui.Px(0), fluidui.Px(-lift)
	for _, w := range defs {
		w.Inert = true
		w.ShowAs = state.shown
		w.Disabled = w.Disabled || state.disabled
	}
	tile := &fluidui.Widget{ID: host, Parent: e.Workspace.ContentID(componentPanelID), Kind: fluidui.FlexKind, ClipContent: true, Bounds: at, Surface: &fluidui.SurfaceStyle{Radius: e.Theme.Corner(fluidui.RadiusMD), Fill: fluidui.Paint{Color: theme.Background}, Border: fluidui.Paint{Color: e.Theme.Border}, BorderWidth: 1}, Flex: absolute(at.X, at.Y, at.W, at.H)}
	if err := e.UI.AddWidgets(append([]*fluidui.Widget{tile}, defs...)...); err != nil {
		return nil, err
	}
	e.component.tiles.hosts = append(e.component.tiles.hosts, host)
	return func() {
		e.fitOnStage(viewdoc.WidgetID(page), viewdoc.WidgetID(subject), at.W, at.H)
		if placed, ok := e.UI.Lookup(viewdoc.WidgetID(page)); ok && placed.Transform != nil {
			placed.Transform.Y += lift
		}
	}, nil
}

// paintComponentTiles names the rows and columns, and says why there is nothing to see.
func (e *Editor) paintComponentTiles(r *fluidui.Renderer, b fluidui.Rect) {
	c := e.component
	if c == nil {
		return
	}
	muted := e.Theme.MutedForeground
	if len(c.tiles.hosts) == 0 {
		text := "Nothing to preview yet. Add a control to the component."
		if c.tiles.problem != "" {
			text = "This cannot be previewed yet: " + c.tiles.problem
		}
		r.Text(fluidui.Rect{X: b.X + componentHeadInset, Y: b.Y + 8, W: b.W - 2*componentHeadInset, H: 20}, text, 12, 400, muted, false)
		return
	}
	room := c.tiles.room
	for column, state := range tileStates {
		at := tileBounds(room, column, 0)
		r.Text(fluidui.Rect{X: b.X + at.X, Y: b.Y, W: at.W, H: tileHeader - 2}, state.label, 11, 500, muted, false)
	}
	for row, label := range []string{"Light", "Dark"} {
		at := tileBounds(room, 0, row)
		r.Text(fluidui.Rect{X: b.X + componentHeadInset, Y: b.Y + at.Y - componentHeadRow + at.H/2 - 9, W: tileGutter - componentHeadInset, H: 18}, label, 11, 500, muted, false)
	}
}
