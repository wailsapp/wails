package gallery

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The gallery shell is intentionally composed from a small, fixed set of
// measurements. Every surface in the demo uses the same rhythm so the wide
// gallery and the compact window share a hierarchy instead of diverging.
const (
	galleryHeaderHeight  = 52.0
	galleryFooterHeight  = 28.0
	gallerySidebarWidth  = 192.0
	galleryGap           = 18.0
	galleryBoardPadding  = 22.0
	galleryLogoHeight    = 22.0
	galleryHeroHeight    = 316.0
	galleryShellHeight   = 288.0
	galleryColorHeight   = 320.0
	galleryStatesHeight  = 340.0
	galleryFeatureHeight = galleryShellHeight + galleryColorHeight + galleryStatesHeight + 2*galleryGap
)

// navItem is one section of the gallery. terms are the words a search finds it by:
// each is the text of one component it shows, and a search shows the section when one
// of them holds every word typed.
type navItem struct {
	id, label string
	terms     []string
}
type navGroup struct {
	label string
	items []navItem
}

var galleryNavigation = []navGroup{
	{label: "Foundations", items: []navItem{
		{id: "dash-top", label: "Dashboard", terms: []string{"dash-top dashboard foundations"}},
		{id: "curve", label: "Tone curve", terms: []string{"curve tone curve foundations"}},
		{id: "charts", label: "Charts", terms: []string{"chart chart shared controls", "charts charts foundations"}},
	}},
	{label: "Controls", items: []navItem{
		{id: "dynamic-controls", label: "Dynamic controls", terms: []string{"dynamic-controls dynamic controls controls"}},
		{id: "shell", label: "App shell", terms: []string{"breadcrumb breadcrumb shared controls", "pages pages shared controls", "sidebar sidebar shared controls", "shell app shell controls"}},
		{id: "buttons", label: "Buttons", terms: []string{"badge badge shared controls", "button button shared controls", "button-group button group shared controls", "toggle toggle shared controls", "toggle-group toggle group shared controls", "buttons buttons controls"}},
		{id: "hold-confirm", label: "Hold to confirm", terms: []string{"hold-confirm hold to confirm controls"}},
		{id: "avatars", label: "Avatar groups", terms: []string{"avatar avatar shared controls", "avatars avatar groups controls"}},
		{id: "image-comparison", label: "Image comparison", terms: []string{"carousel carousel shared controls", "image-comparison image comparison controls"}},
		{id: "inputs", label: "Controls", terms: []string{"checkbox checkbox shared controls", "combobox combobox shared controls", "field field shared controls", "form-of form on a struct shared controls", "input input shared controls", "input-group input group shared controls", "native-select native select shared controls", "number-input number input shared controls", "radio-group radio group shared controls", "select select shared controls", "switch switch shared controls", "textarea textarea shared controls", "inputs controls controls"}},
		{id: "tags", label: "Tag input", terms: []string{"tags tag input controls"}},
		{id: "date-time", label: "Date & time", terms: []string{"calendar calendar shared controls", "date-picker date picker shared controls", "time-picker time picker media and time", "date-time date & time controls"}},
		{id: "colors", label: "Colour", terms: []string{"colors color colours colour controls"}},
		{id: "sliders", label: "Sliders & dials", terms: []string{"slider slider shared controls", "sliders sliders & dials controls"}},
		{id: "menus", label: "Menus", terms: []string{"command command shared controls", "context-menu context menu shared controls", "dropdown-menu dropdown menu shared controls", "menubar menubar shared controls", "navigation-menu navigation menu shared controls", "popover popover shared controls", "menus menus controls"}},
		{id: "icons", label: "Icons & tools", terms: []string{"icons icons & tools controls"}},
	}},
	{label: "Data & structure", items: []navItem{
		{id: "grid-layout", label: "Grid layout", terms: []string{"grid-layout grid layout data & structure"}},
		{id: "shared-controls", label: "Shared controls", terms: []string{"aspect-ratio aspect ratio shared controls", "hover-card hover card shared controls", "input-otp input otp shared controls", "item item shared controls", "kbd kbd shared controls", "scroll-area scroll area shared controls", "separator separator shared controls", "tooltip tooltip shared controls", "shared-controls shared controls data & structure"}},
		{id: "structural-controls", label: "Combining controls", terms: []string{"structural-controls combining controls data & structure"}},
		{id: "projection", label: "Spatial controls", terms: []string{"projection spatial controls data & structure"}},
		{id: "maps", label: "Map & city search", terms: []string{"map map media and time", "maps map & city search data & structure"}},
		{id: "inspectors", label: "Inspectors", terms: []string{"inspectors inspectors data & structure"}},
		{id: "dock-workspace", label: "Docking", terms: []string{"resizable resizable shared controls", "tabs tabs shared controls", "dock-workspace docking data & structure"}},
		{id: "states", label: "Panel states", terms: []string{"accordion accordion shared controls", "collapsible collapsible shared controls", "empty empty shared controls", "states panel states data & structure"}},
		{id: "tree", label: "Lists & trees", terms: []string{"list list shared controls", "tree lists & trees data & structure"}},
		{id: "graph", label: "Relationship graph", terms: []string{"graph relationship graph data & structure"}},
		{id: "workflow", label: "Workflow builder", terms: []string{"workflow workflow builder data & structure"}},
		{id: "virtual-grid", label: "Virtual grid", terms: []string{"virtual-grid virtual grid data & structure"}},
		{id: "editable-grid", label: "Editable grid", terms: []string{"editable-grid editable grid data & structure"}},
		{id: "data-grid", label: "Data grid", terms: []string{"data-table data table shared controls", "pagination pagination shared controls", "table table shared controls", "table-of table of structs shared controls", "data-grid data grid data & structure"}},
		{id: "pixel-grid", label: "Pixel grid", terms: []string{"pixel-grid pixel grid data & structure"}},
	}},
	{label: "Documents & dialogue", items: []navItem{
		{id: "pdf", label: "PDF viewer", terms: []string{"pdf pdf viewer media and time"}},
		{id: "markdown", label: "Markdown", terms: []string{"markdown markdown documents & dialogue"}},
		{id: "rich-text", label: "Rich text", terms: []string{"rich-text rich text documents & dialogue"}},
		{id: "unified-patch", label: "Unified patches", terms: []string{"unified-patch unified patches documents & dialogue"}},
		{id: "dialogs", label: "Dialogs", terms: []string{"alert-dialog alert dialog shared controls", "dialog dialog shared controls", "drawer drawer shared controls", "sheet sheet shared controls", "dialogs dialogs documents & dialogue"}},
		{id: "notices", label: "Notifications", terms: []string{"alert alert shared controls", "toast toast shared controls", "notices notifications documents & dialogue"}},
		{id: "card-stack", label: "Card stack", terms: []string{"card card shared controls", "card-stack card stack documents & dialogue"}},
		{id: "type", label: "Typography", terms: []string{"direction direction shared controls", "label label shared controls", "typography typography shared controls", "type typography documents & dialogue"}},
		{id: "conversation", label: "Conversation", terms: []string{"approval-request approval request shared controls", "attachment attachment shared controls", "bubble bubble shared controls", "marker marker shared controls", "message message shared controls", "message-scroller message scroller shared controls", "plan-card plan card shared controls", "prompt-input prompt input shared controls", "questionnaire questionnaire shared controls", "reasoning reasoning shared controls", "status-dot status dot shared controls", "task-list task list shared controls", "tool-call tool call shared controls", "work-group work group shared controls", "conversation conversation documents & dialogue"}},
		{id: "terminal", label: "Terminal", terms: []string{"terminal terminal documents & dialogue"}},
		{id: "progress", label: "Progress", terms: []string{"progress progress shared controls", "skeleton skeleton shared controls", "spinner spinner shared controls"}},
	}},
}

func (d *Demo) header() fluidui.Element {
	// The Wails logo is an animated SVG: an image plays it once as the window opens.
	logo := fluidui.NewImage(fluidui.ImageProps{Image: wailsLogo, Fit: fluidui.ImageContain}).ID("wails-logo").
		WithFlex(fluidui.FlexStyle{Width: fluidui.Px(galleryLogoHeight * 1291 / 314), Height: fluidui.Px(galleryLogoHeight), NoShrink: true})
	label := "Wails"
	logo.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &label}
	brand := fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.TextPx(76), Height: fluidui.TextPx(32), NoShrink: true, AlignItems: fluidui.AlignCenter},
		fluidui.NewText("Borealis", fluidui.TextProps{Size: 16, Weight: 600}).ID("brand")).ID("brand-lockup")
	context := fluidui.Text("Component gallery").ID("gallery-context").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}).WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), Height: fluidui.TextPx(32)})
	theme := fluidui.Switch().ID("theme").Checked(d.Dark).OnChange(d.setDark).
		WithTooltip("Use the dark theme")
	d.headerTheme = theme.Widget
	motion := fluidui.NewSwitch(fluidui.SwitchProps{Checked: !d.UI.ReducedMotion, OnChange: func(enabled bool) {
		d.UI.ReducedMotion = !enabled
	}}).ID("gallery-motion").WithTooltip("Animate control state changes")
	motionOption := dynamicOption("gallery-motion-option", "Animations", motion)
	themeOption := dynamicOption("gallery-theme-option", "Dark", theme)
	motionOption.Widget.Flex.NoShrink, themeOption.Widget.Flex.NoShrink = true, true
	header := fluidui.NewFlex(fluidui.FlexStyle{MinHeight: fluidui.TextPx(galleryHeaderHeight), NoShrink: true, Wrap: fluidui.Wrap,
		Padding: fluidui.Edges{Left: 16, Right: 16, Top: 10, Bottom: 10}, Gap: 12, AlignItems: fluidui.AlignCenter},
		logo, brand, context, motionOption, themeOption).ID("header")
	header.Widget.Paint = paintHeader
	return header
}

func paintHeader(r *fluidui.Renderer, b fluidui.Rect) {
	t := r.Theme
	// Compact application chrome keeps attention on the working controls.
	r.Fill(b, 0, mixTone(t.Card, t.Background, chooseAmount(t.Dark, .30, .55)))
	r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, mixTone(t.Border, t.Background, .30))
}

func (d *Demo) footer() fluidui.Element {
	dot := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, b.W/2, r.Theme.Chart[1])
	}).ID("footer-status-dot").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(7), Height: fluidui.Px(7), NoShrink: true})
	message := d.message
	message.Flex = &fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)}
	meta := fluidui.Text("Choose a component from the list to jump to its example").ID("footer-meta").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	footer := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.TextPx(galleryFooterHeight), NoShrink: true, Padding: fluidui.Edges{Left: 20, Right: 20}, Gap: 10, AlignItems: fluidui.AlignCenter},
		dot, fluidui.Element{Widget: message}, meta).ID("footer")
	footer.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		t := r.Theme
		r.Fill(b, 0, mixTone(t.Background, t.Card, .28))
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: 1}, 0, mixTone(t.Border, t.Background, .35))
	}
	return footer
}

// ShowGallerySection shares the scroll target and selection between sidebar
// navigation and the command's --section entry point.
func (d *Demo) ShowGallerySection(id string) error {
	bounds, ok := d.UI.Bounds(id)
	if !ok {
		return fmt.Errorf("unknown gallery section %q", id)
	}
	scroll, ok := d.UI.Lookup("gallery")
	if !ok {
		return fmt.Errorf("section navigation requires the gallery")
	}
	viewport, _ := d.UI.Bounds("gallery")
	// Keep the board's padding above the section so it never sits flush
	// against the header.
	top := max(0, bounds.Y-viewport.Y+scroll.ScrollY-galleryBoardPadding)
	if err := d.UI.ScrollTo("gallery", 0, top); err != nil {
		return err
	}
	d.gallerySection = id
	if _, ok := d.UI.Lookup("gallery-section-picker"); ok {
		_ = d.UI.SetComboboxSelection("gallery-section-picker", id)
	}
	return nil
}

func (d *Demo) navigation() fluidui.Element {
	d.gallerySection = "dash-top"
	nav := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 2, Padding: fluidui.Edges{Top: galleryBoardPadding, Left: 12, Right: 12, Bottom: 12}}).ID("navigation")
	for groupIndex, group := range galleryNavigation {
		gi := groupIndex
		margin := fluidui.Edges{Top: 16}
		if gi == 0 {
			margin = fluidui.Edges{Top: 0}
		}
		groupTitle := group.label
		label := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			// Group labels follow the same alignment in both themes.
			r.Text(fluidui.Rect{X: b.X + 10, Y: b.Y, W: max(0, b.W-14), H: b.H}, groupTitle, 11, 500, r.Theme.MutedForeground, false)
		}).ID("nav-group-" + strings.ToLower(strings.ReplaceAll(group.label, " ", "-"))).WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.TextPx(24), NoShrink: true, Margin: margin})
		nav = nav.WithChildren(label)
		for _, p := range group.items {
			p := p
			item := fluidui.Button(p.label).ID("nav-" + p.id).Variant(fluidui.Ghost).OnClick(func() {
				if err := d.ShowGallerySection(p.id); err == nil {
					d.status("Viewing " + p.label)
				}
			}).WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.TextPx(32), NoShrink: true})
			item.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
				part := fluidui.PartPaint{Kind: fluidui.PartTreeRow, Bounds: w.Bounds, State: state.State,
					Selected: d.gallerySection == p.id, Ink: r.Theme.Foreground}
				r.WithOpacity(state.DisabledOpacity(.45), func() {
					look.Skin.PaintPart(r, &part)
					r.Text(fluidui.Rect{X: w.Bounds.X + 12, Y: w.Bounds.Y, W: max(0, w.Bounds.W-24), H: w.Bounds.H},
						p.label, 13, 400, part.Ink, false)
				})
				return true
			}
			nav = nav.WithChildren(item)
		}
	}
	search := fluidui.Input().ID("catalogue-search").Placeholder("Find a component…").OnChange(d.FilterCatalogue).WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.TextPx(32), NoShrink: true})
	nav.Children = append([]fluidui.Element{search}, nav.Children...)
	nav.Widget.Flex.Width = fluidui.Percent(100)
	scroll := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, nav).ID("nav-scroll").WithFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0)})
	sidebar := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(gallerySidebarWidth), NoShrink: true},
		scroll).ID("sidebar")
	sidebar.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		t := r.Theme
		r.Fill(b, 0, t.Sidebar)
		r.Fill(fluidui.Rect{X: b.X + b.W - 1, Y: b.Y, W: 1, H: b.H}, 0, mixTone(t.SidebarBorder, t.Background, .20))
	}
	return sidebar
}

func paintFluidUITile(r *fluidui.Renderer, b fluidui.Rect) {
	paintBrandGlyph(r, b)
}

// paintBrandGlyph keeps the dashboard sample's monogram crisp at any density.
func paintBrandGlyph(r *fluidui.Renderer, b fluidui.Rect) {
	size := min(b.W*.92, b.H*.9)
	r.Text(fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: b.H}, "A", size, 800, r.Theme.Primary, true)
}

func paintRoot(r *fluidui.Renderer, b fluidui.Rect) {
	r.Fill(b, 0, r.Theme.Background)
}

func (d *Demo) featureBand(charts fluidui.Element, side ...fluidui.Element) fluidui.Element {
	heights := []float64{galleryShellHeight, galleryColorHeight, galleryStatesHeight}
	for i := range side {
		side[i] = withHeight(side[i], heights[min(i, len(heights)-1)])
		side[i].Widget.Flex.Basis = fluidui.Length{}
	}
	charts = withHeight(charts, galleryFeatureHeight)
	charts.Widget.Flex.Basis, charts.Widget.Flex.Grow, charts.Widget.Flex.MinWidth = fluidui.Px(760), 2, fluidui.Px(360)
	// Keep the feature height fixed but let the chart column shrink to the board
	// width, so a narrow window wraps the rail below instead of overflowing the
	// vertical scroll area horizontally.
	charts.Widget.Flex.NoShrink = false
	rail := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: galleryGap, Basis: fluidui.Px(430), Grow: 1, MinWidth: fluidui.Px(300)}, side...).ID("feature-rail")
	rail = withHeight(rail, galleryFeatureHeight)
	rail.Widget.Flex.NoShrink = false
	return fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Wrap: fluidui.Wrap, Gap: galleryGap, AlignItems: fluidui.AlignStart}, charts, rail).ID("feature-band")
}

func withHeight(e fluidui.Element, height float64) fluidui.Element {
	style := fluidui.FlexStyle{}
	if e.Widget.Flex != nil {
		style = *e.Widget.Flex
	}
	style.Height, style.Grow, style.NoShrink = fluidui.Px(height), 0, true
	return e.WithFlex(style)
}

func mixTone(a, b color.NRGBA, amount float64) color.NRGBA {
	amount = max(0, min(1, amount))
	return color.NRGBA{
		R: uint8(math.Round(float64(a.R)*(1-amount) + float64(b.R)*amount)),
		G: uint8(math.Round(float64(a.G)*(1-amount) + float64(b.G)*amount)),
		B: uint8(math.Round(float64(a.B)*(1-amount) + float64(b.B)*amount)),
		A: uint8(math.Round(float64(a.A)*(1-amount) + float64(b.A)*amount)),
	}
}

func withAlpha(c color.NRGBA, alpha uint8) color.NRGBA {
	c.A = alpha
	return c
}

func choose(dark bool, darkValue, lightValue uint8) uint8 {
	if dark {
		return darkValue
	}
	return lightValue
}

func chooseAmount(dark bool, darkValue, lightValue float64) float64 {
	if dark {
		return darkValue
	}
	return lightValue
}

// FilterCatalogue shows the sections a search finds.
// It filters navigation only, preserving every live example and its state.
func (d *Demo) FilterCatalogue(query string) {
	if field, ok := d.UI.Lookup("catalogue-search"); ok {
		field.Text = query
	}
	words := strings.Fields(strings.ToLower(query))
	visible := map[string]bool{}
	for _, group := range galleryNavigation {
		for _, item := range group.items {
			for _, text := range item.terms {
				found := true
				for _, word := range words {
					found = found && strings.Contains(text, word)
				}
				visible[item.id] = visible[item.id] || found
			}
		}
	}
	for _, group := range galleryNavigation {
		any := false
		for _, item := range group.items {
			if w, ok := d.UI.Lookup("nav-" + item.id); ok {
				w.Hidden = !visible[item.id]
				any = any || !w.Hidden
			}
		}
		id := "nav-group-" + strings.ToLower(strings.ReplaceAll(group.label, " ", "-"))
		if w, ok := d.UI.Lookup(id); ok {
			w.Hidden = !any
		}
	}
}
