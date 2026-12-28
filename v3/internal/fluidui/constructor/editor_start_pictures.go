package constructor

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// A template on the Start screen is a picture: its view, drawn as the canvas draws it,
// scaled to a card and closed to input, with no frame, header or size label of the
// kind a canvas has. It is the toolkit's pan and zoom surface with its gestures off,
// which, unlike a transform on a laid-out page, is not cut where the page is laid out
// in a list that scrolls.

// startPictureLeast is the smallest a picture is drawn: smaller, its text is a grey line.
const startPictureLeast = .3

// startDocument reads a template's view once.
func (e *Editor) startDocument(template StartTemplate) (*Document, error) {
	if doc := e.start.docs[template.Name]; doc != nil {
		return doc, nil
	}
	doc, err := Load(template.View)
	if err != nil {
		return nil, err
	}
	e.start.docs[template.Name] = doc
	return doc, nil
}

// pictureTheme is a look in the appearance Constructor is in or on its way to, with the
// template's own settings, and the skin that paints it.
func (e *Editor) pictureTheme(doc *Document, look string) (fluidui.Theme, fluidui.Skin) {
	family, ok := skins.Lookup(look)
	if !ok {
		family, _ = skins.Lookup(startLook)
	}
	theme := family.Light
	if e.themeTarget.Dark {
		theme = family.Dark
	}
	if settings, err := doc.Project.Settings(); err == nil {
		if applied, err := settings.Theme.Apply(theme); err == nil {
			theme = applied
		}
	}
	if e.pictureSkins == nil {
		e.pictureSkins = map[fluidui.Theme]fluidui.Skin{}
	}
	e.pictureSkins[theme] = family.Skin
	return theme, family.Skin
}

// pictureSkin is the skin that paints a picture in theme, for the look skin to hand
// its controls to.
func (e *Editor) pictureSkin(theme fluidui.Theme) (fluidui.Skin, bool) {
	skin, ok := e.pictureSkins[theme]
	return skin, ok && skin != nil
}

// mountStartPicture shows a template in a look at a place in parent. The picture is the
// template's window from its top left corner, which is where an application says what
// it is: as wide as its place, cropped at the foot, or for a window so wide that it would
// be too small to read, cropped at the right as well.
func (e *Editor) mountStartPicture(id, parent string, template StartTemplate, look string, at fluidui.Rect) error {
	_ = e.UI.RemoveTree(id)
	if at.W <= 0 || at.H <= 0 {
		return nil
	}
	doc, err := e.startDocument(template)
	if err != nil {
		return err
	}
	window := doc.CurrentWindow()
	if window == nil || window.Width <= 0 || window.Height <= 0 {
		return fmt.Errorf("it has no window")
	}
	theme, skin := e.pictureTheme(doc, look)
	options := viewdoc.RenderOptions{Design: true, SampleRows: true, Theme: &theme, Skin: skin, UI: e.UI, ResolveImage: viewdoc.NewAssetResolver(filepath.Dir(template.View))}
	defs, _, err := viewdoc.BuildWidgetsWithOptions(window, id+":window", options)
	if err != nil {
		return err
	}
	renamePicture(defs, id+":")
	width, height := float64(window.Width), float64(window.Height)
	zoom := max(at.W/width, startPictureLeast)
	canvas, err := e.UI.AddPanZoom(fluidui.PanZoomOptions{ID: id, Parent: parent, Bounds: at, Background: fluidui.FlowBackgroundNone, MinZoom: .01, MaxZoom: 4,
		Viewport: flow.Viewport{Zoom: zoom}})
	if err != nil {
		return err
	}
	canvas.SetGestures(false)
	root := canvas.Root()
	root.Inert, root.CursorOverride = true, nil
	root.Flex = absolute(at.X, at.Y, at.W, at.H)
	root.Surface = &fluidui.SurfaceStyle{Fill: fluidui.Paint{Color: theme.Background}, Radius: e.Theme.Corner(fluidui.RadiusMD) - 1,
		BorderWidth: 1, Border: fluidui.Paint{Theme: fluidui.ColorBorder}} // the chrome's, around a picture in any look
	root.ClipContent = true
	box := &fluidui.Widget{ID: id + ":window", Parent: id, Kind: fluidui.FlexKind, Inert: true, ClipContent: true, Flex: &fluidui.FlexStyle{Width: fluidui.Px(width), Height: fluidui.Px(height)},
		Surface: &fluidui.SurfaceStyle{Fill: fluidui.Paint{Color: theme.Background}}}
	page := defs[0]
	page.Theme = &theme
	if page.Flex != nil {
		page.Flex.Position, page.Flex.Left, page.Flex.Top = fluidui.Absolute, fluidui.Px(0), fluidui.Px(0)
	}
	for _, w := range defs {
		w.Inert = true
	}
	if err := e.UI.AddWidgets(append([]*fluidui.Widget{box}, defs...)...); err != nil {
		_ = e.UI.RemoveTree(id)
		return err
	}
	canvas.SetContent(box.ID)
	return nil
}

// renamePicture moves a compiled view's widgets under a name of the picture's own. A
// view compiles to the names the canvas uses, and a template pictured beside the canvas,
// or beside another template, would take them.
func renamePicture(defs []*fluidui.Widget, prefix string) {
	names := make(map[string]string, len(defs))
	for _, w := range defs {
		names[w.ID] = prefix + strings.TrimPrefix(w.ID, viewdoc.WidgetID(""))
	}
	rename := func(id *string) {
		if name, ok := names[*id]; ok {
			*id = name
		}
	}
	for _, w := range defs {
		rename(&w.ID)
		rename(&w.Parent)
		rename(&w.Trigger)
		rename(&w.CloseTarget)
		if group, ok := strings.CutPrefix(w.Group, viewdoc.WidgetID("")); ok {
			w.Group = prefix + group // a radio group is named as its node is
		}
		if w.Dialog != nil {
			dialog := *w.Dialog
			rename(&dialog.ContentID)
			rename(&dialog.FooterID)
			w.Dialog = &dialog
		}
	}
}
