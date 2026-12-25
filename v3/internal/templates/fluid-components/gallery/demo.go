// Package gallery is every FluidUI component in one window, each live: the gallery
// that wails3 init -t fluid-components makes.
// demo and software-device pixel verification.
package gallery

import (
	"fmt"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type Demo struct {
	UI             *fluidui.UI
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
	mapView        *galleryMap
	inspector      *inspectorDemo
	structuralInit func() error
	gallerySection string
	compactStyles  map[*fluidui.Widget]fluidui.FlexStyle
}

func New(dark bool) (_ *Demo, err error) {
	d := &Demo{UI: fluidui.NewUI(), Dark: dark}
	defer func() {
		if err != nil {
			d.Close()
		}
	}()
	d.UI.SetSkin(look.Skin)
	message := fluidui.NewText("Ready · All controls are live", fluidui.TextProps{Truncate: true}).ID("status")
	d.message = message.Widget
	header := d.header()
	footer := d.footer()
	panels := []fluidui.Element{
		d.dashboardTop(), d.dashboardSecondary(), d.dashboardTertiary(), d.curve(),
		dynamicControls(d),
		d.featureBand(d.charts(), d.shell(), d.colors(), d.disclosures()),
		d.buttons(), d.holdConfirm(), d.avatars(), d.imageComparison(), d.inputs(), d.tagInput(), d.dateTime(), d.sliders(), d.menus(),
		d.maps(), d.inspectors(), d.workspaceSection(), d.gridLayout(), d.sharedControls(), d.structuralControls(), d.projectionSection(),
		d.tree(), d.relationshipGraph(), d.workflowSection(), d.virtualGrid(), d.editableGrid(), d.dataGridSection(), d.pixelArt(),
		d.richTextSection(), d.pdfSection(), d.markdownSection(), d.unifiedPatch(), d.terminal(), d.icons(), d.dialogs(), d.notices(),
		d.progress(), d.cardStack(), d.typography(), d.conversation(),
	}
	// The examples stay mounted for keyboard navigation and accessibility.
	// Leave room for shadows, focus rings and controls that overhang a card.
	for _, panel := range panels {
		panel.Widget.CullMargin = 128
	}
	board := fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Wrap: fluidui.Wrap, Gap: galleryGap, Padding: fluidui.AllEdges(galleryBoardPadding), AlignItems: fluidui.AlignStart}, panels...).ID("board")
	board.Widget.Paint = paintRoot
	scroll := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, board).ID("gallery").WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)})
	scroll.Widget.ScrollArea = &fluidui.ScrollAreaOptions{RequireChildScrollFocus: true, AnchorOnResize: true}
	sidebar := d.navigation()
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column}, header, d.compactNavigation(), fluidui.NewFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0)}, sidebar, scroll).ID("workspace"), footer).ID("app")
	root = root.WithBeforeLayout(d.prepareGalleryLayout)
	root.Widget.Paint = paintRoot
	if err := d.UI.AddTree(root, d.settings()); err != nil {
		return nil, err
	}
	if err := d.structuralInit(); err != nil {
		return nil, err
	}
	if err := d.addTree(); err != nil {
		return nil, err
	}
	if err := d.addInspectors(); err != nil {
		return nil, err
	}
	if err := d.addGalleryWorkspace(); err != nil {
		return nil, err
	}
	if err := d.addTagInput(); err != nil {
		return nil, err
	}
	if err := d.addRelationshipGraph(); err != nil {
		return nil, err
	}
	if err := d.addWorkflow(); err != nil {
		return nil, err
	}
	if err := d.addVirtualGrid(); err != nil {
		return nil, err
	}
	if err := d.addEditableGrid(); err != nil {
		return nil, err
	}
	if err := d.addDataGrid(); err != nil {
		return nil, err
	}
	if err := d.addPixelGrid(); err != nil {
		return nil, err
	}
	if err := d.addConversation(); err != nil {
		return nil, err
	}
	if err := d.addMarkdown(); err != nil {
		return nil, err
	}
	if err := d.addRichText(); err != nil {
		return nil, err
	}
	if err := d.addUnifiedPatch(); err != nil {
		return nil, err
	}
	if err := d.addTerminal(); err != nil {
		return nil, err
	}
	if err := d.addConsole(); err != nil {
		return nil, err
	}
	return d, nil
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
