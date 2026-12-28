// Package fluiduidemo builds the interactive reference gallery used by the native
// demo and software-device pixel verification.
package fluiduidemo

import (
	"fmt"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type Demo struct {
	UI             *fluidui.UI
	application    *studioApp
	transitions    *transitionStudy
	Workspace      *fluidui.DockWorkspace
	Dark           bool
	OnTheme        func(bool)
	message        *fluidui.Widget
	headerTheme    *fluidui.Widget
	profileTheme   *fluidui.Widget
	console        *quakeConsole
	chat           *fluidui.Conversation
	composer       *fluidui.Composer
	chatCount      int
	graph          *fluidui.ForceGraph
	workflow       *fluidui.Flow
	assetGrid      *fluidui.VirtualGrid
	pixelGrid      *fluidui.PixelGrid
	columnGrid     *fluidui.DataGrid
	columnGridCols []fluidui.DataGridColumnLayout
	markdownView   *fluidui.MarkdownView
	richText       *fluidui.RichTextEditor
	dataGrid       *fluidui.DataGrid
	editableRows   []fluidui.DataGridRow
	patchSource    *fluidui.TextView
	dynamicLights  bool
	structuralInit func() error
	gallerySection string
	compactStyles  map[*fluidui.Widget]fluidui.FlexStyle
}

func (d *Demo) status(message string) { d.message.Text = message }

// SetThemeState synchronises the demo controls after a host preference change
// without treating it as a user request to override the system theme.
func (d *Demo) SetThemeState(dark bool) {
	d.Dark = dark
	if d.headerTheme != nil {
		d.headerTheme.Checked = dark
	}
	if d.profileTheme != nil {
		d.profileTheme.Checked = dark
	}
}

// setDark synchronises controls and publishes an explicit user theme choice.
func (d *Demo) setDark(dark bool) {
	d.SetThemeState(dark)
	if d.OnTheme != nil {
		d.OnTheme(dark)
	}
}
func section(id, title, description string, width, height float64, children ...fluidui.Element) fluidui.Element {
	_, file, line, _ := runtime.Caller(1)
	panel := fluidui.NewCard(fluidui.CardProps{Title: title, Description: description}, children...).ID(id).WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Basis: fluidui.Px(width), MinWidth: fluidui.Px(260), Height: fluidui.Px(height), Grow: 1}).WithSource(fluidui.SourceLocation{File: file, Line: line})
	panel.Widget.Paint = paintRoot
	return panel
}
func row(id string, children ...fluidui.Element) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter, Wrap: fluidui.Wrap}, children...).ID(id)
}
func grow(e fluidui.Element) fluidui.Element {
	style := fluidui.FlexStyle{Grow: 1}
	if e.Widget.Flex != nil {
		style = *e.Widget.Flex
		style.Grow = 1
	}
	return e.WithFlex(style)
}
func (d *Demo) action(name string) func() { return func() { d.status(name) } }
func (d *Demo) value(name string) func(float64) {
	return func(v float64) { d.status(fmt.Sprintf("%s: %.0f", name, v)) }
}

// View is the UI the demo builds, for a host that shows it.
func (d *Demo) View() *fluidui.UI { return d.UI }

// SetOnTheme sets what hears the demo's own light and dark switch.
func (d *Demo) SetOnTheme(changed func(dark bool)) { d.OnTheme = changed }
