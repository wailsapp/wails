package fluidui

import (
	"fmt"
	"math"
	"slices"
	"time"
)

// DrawerOptions composes a modal Sheet with a keyboard-accessible drag handle,
// independently scrolling Content, and a fixed Footer. Side defaults to bottom.
// SnapPoints are increasing fractions of the viewport's relevant axis in (0,1];
// omitted points default to 50% and 85%. InitialSnap is a zero-based index.
// AnimationDuration optionally eases between snaps using UI.Update's clock;
// zero applies changes immediately. Open/close use the existing modal lifecycle.
type DrawerOptions struct {
	ID, Parent, Title, Description string
	Side                           SheetSide
	SnapPoints                     []float64
	InitialSnap                    int
	Open                           bool
	Content, Footer                []Element
	AnimationDuration              time.Duration
	OnEvent                        func(Event)
	OnOpenChange                   func(bool)
	OnSnapChange                   func(DrawerSnap)
}

// DrawerSnap is the value of a drawer Change event. Extent is the target size in
// logical pixels at the current viewport; Fraction remains stable on resize.
type DrawerSnap struct {
	Index            int
	Fraction, Extent float64
}

// Drawer is a retained Sheet controller. Root can be an ordinary button's
// Trigger or CloseTarget. Dragging is restricted to HandleID, so scrolling and
// editing content never start a drawer gesture.
type Drawer struct {
	HandleID, ContentID, BodyID, FooterID string
	ui                                    *UI
	root, handle, grip, header, content   *Widget
	body, footer                          *Widget
	options                               DrawerOptions
	snap                                  int
	fraction                              float64
	dragging                              bool
	dragCoordinate, dragFraction          float64
	dragAxis                              float64
	animating                             bool
	animationStart, animationFrom         float64
	titleLines, descriptionLines          []string
}

func validateDrawerOptions(options DrawerOptions) error {
	if options.ID == "" {
		return fmt.Errorf("drawer requires an ID")
	}
	switch options.Side {
	case SheetLeft, SheetRight, SheetTop, SheetBottom:
	default:
		return fmt.Errorf("invalid drawer side %q", options.Side)
	}
	if len(options.SnapPoints) == 0 || len(options.SnapPoints) > 16 {
		return fmt.Errorf("drawer requires 1–16 snap points")
	}
	previous := 0.
	for _, point := range options.SnapPoints {
		if !finite(point) || point <= previous || point > 1 {
			return fmt.Errorf("drawer snap points must be increasing viewport fractions in (0,1]")
		}
		previous = point
	}
	if options.InitialSnap < 0 || options.InitialSnap >= len(options.SnapPoints) {
		return fmt.Errorf("drawer InitialSnap is outside SnapPoints")
	}
	if options.AnimationDuration < 0 || options.AnimationDuration > 2*time.Second {
		return fmt.Errorf("drawer AnimationDuration must be between zero and two seconds")
	}
	return nil
}

func (ui *UI) AddDrawer(options DrawerOptions) (*Drawer, error) {
	if ui == nil {
		return nil, fmt.Errorf("cannot add a drawer to a nil UI")
	}
	if options.Open && options.Parent != "" && !ui.available(ui.byID[options.Parent]) {
		return nil, fmt.Errorf("initially open drawer parent %q is unavailable", options.Parent)
	}
	return addMounted[*Drawer](ui, idNewDrawer(options.ID, options))
}

// NewDrawer is a sheet that snaps between sizes and can be dragged by its grip.
// Options.ID is replaced by id. Use Into to reach its *Drawer.
func NewDrawer(options DrawerOptions) Element {
	return idNewDrawer(placeholderID(), options)
}

// idNewDrawer is NewDrawer with the ID it is given.
func idNewDrawer(id string, options DrawerOptions) Element {
	options.ID = id
	if options.Side == "" {
		options.Side = SheetBottom
	}
	if len(options.SnapPoints) == 0 {
		options.SnapPoints = []float64{.5, .85}
	}
	if err := validateDrawerOptions(options); err != nil {
		return failedElement(id, err)
	}
	options.SnapPoints = slices.Clone(options.SnapPoints)
	d := &Drawer{ui: unmounted, options: options, snap: options.InitialSnap, fraction: options.SnapPoints[options.InitialSnap],
		HandleID: options.ID + "::handle", ContentID: options.ID + "::content", BodyID: options.ID + "::body", FooterID: options.ID + "::footer"}
	d.root = &Widget{ID: options.ID, Parent: options.Parent, Kind: SheetKind, HideClose: true, Sheet: &SheetOptions{Side: options.Side, Extent: 1}}
	d.root.component = &componentHooks{state: d,
		beforeLayout: func(*UI, *Widget) { d.beforeLayout() },
		afterLayout:  func(*UI, *Widget) { d.layoutContent() },
		key:          func(_ *UI, _ *Widget, key Key, mods Modifiers) bool { return d.key(key, mods) },
		pointer:      func(_ *UI, _ *Widget, phase pointerPhase, x, y float64) bool { return d.pointer(phase, x, y) },
		step:         func(*UI, *Widget) bool { return d.step() },
		paint:        func(r *Renderer, _ *Widget, b Rect) { d.paint(r, b) },
	}
	d.root.OnEvent = func(event Event) {
		if event.Type == OpenChange {
			d.dragging, d.animating = false, false
			d.fraction = d.options.SnapPoints[d.snap]
			_ = d.reflow()
		}
		if event.Type == OpenChange && d.options.OnOpenChange != nil {
			if open, ok := event.Value.(bool); ok {
				d.options.OnOpenChange(open)
			}
		}
		if event.Type == Change && d.options.OnSnapChange != nil {
			if snap, ok := event.Value.(DrawerSnap); ok {
				d.options.OnSnapChange(snap)
			}
		}
		if d.options.OnEvent != nil {
			d.options.OnEvent(event)
		}
	}
	d.handle = &Widget{ID: d.HandleID, Kind: ButtonKind, Variant: Ghost, Tooltip: "Resize drawer: use arrow keys, Home or End"}
	d.grip = &Widget{ID: options.ID + "::grip", Kind: CustomKind, Paint: d.paintGrip}
	d.header = &Widget{ID: options.ID + "::header", Kind: CustomKind, Paint: d.paintHeader}
	d.body = &Widget{ID: d.BodyID, Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Gap: 12, Width: Percent(100)}}
	d.content = &Widget{ID: d.ContentID, Kind: ScrollAreaKind, Bounds: Rect{W: 300, H: 200}}
	d.footer = &Widget{ID: d.FooterID, Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Gap: 8}}
	tree := Element{Widget: d.root, Children: []Element{
		{Widget: d.handle}, {Widget: d.grip}, {Widget: d.header},
		{Widget: d.content, Children: []Element{{Widget: d.body, Children: options.Content}}},
		{Widget: d.footer, Children: options.Footer},
	}}
	return mounted(tree, d, func(ui *UI) { d.ui = ui }, func(*UI) error {
		if err := d.reflow(); err != nil {
			return err
		}
		if options.Open {
			return d.Open()
		}
		return nil
	})
}

func (d *Drawer) Root() *Widget { return d.root }

func (d *Drawer) Open() error {
	if d.ui.byID[d.root.ID] != d.root {
		return fmt.Errorf("drawer is no longer registered")
	}
	return d.ui.OpenOverlay(d.root.ID)
}

func (d *Drawer) Close() error {
	if d.ui.byID[d.root.ID] != d.root {
		return fmt.Errorf("drawer is no longer registered")
	}
	return d.ui.CloseOverlay(d.root.ID)
}

func (d *Drawer) SnapPoint() int { return d.snap }

// SetSnapPoint changes the target size without opening a closed drawer.
func (d *Drawer) SetSnapPoint(index int) error {
	if index < 0 || index >= len(d.options.SnapPoints) {
		return fmt.Errorf("drawer snap index is outside SnapPoints")
	}
	if d.ui.byID[d.root.ID] != d.root {
		return fmt.Errorf("drawer is no longer registered")
	}
	changed := index != d.snap
	d.snap, d.dragging = index, false
	if d.ui.captured == d.HandleID {
		d.ui.captured = ""
	}
	target := d.options.SnapPoints[index]
	d.animating = d.root.Open && d.options.AnimationDuration > 0 && d.fraction != target
	if d.animating {
		d.animationStart, d.animationFrom = d.ui.AnimationTime, d.fraction
	} else {
		d.fraction = target
	}
	if err := d.reflow(); err != nil {
		return err
	}
	if changed {
		d.ui.emit(d.root, Change, DrawerSnap{Index: index, Fraction: target, Extent: target * d.axisSize()})
	}
	return nil
}

func (d *Drawer) vertical() bool { return d.options.Side == SheetTop || d.options.Side == SheetBottom }

func (d *Drawer) axisSize() float64 {
	if d.vertical() {
		return d.ui.Viewport.H
	}
	return d.ui.Viewport.W
}

func (d *Drawer) coordinate(x, y float64) float64 {
	if d.vertical() {
		return y
	}
	return x
}

func (d *Drawer) expansionSign() float64 {
	if d.options.Side == SheetBottom || d.options.Side == SheetRight {
		return -1
	}
	return 1
}

func (d *Drawer) beforeLayout() {
	axis := d.axisSize()
	if d.dragging && d.dragAxis != axis {
		d.dragAxis, d.dragCoordinate, d.dragFraction = axis, d.coordinate(d.ui.pointerX, d.ui.pointerY), d.fraction
	}
	d.root.Sheet.Extent = max(1, axis*d.fraction)
}

func (d *Drawer) reflow() error {
	if d.ui.Viewport.W <= 0 || d.ui.Viewport.H <= 0 {
		return nil
	}
	return d.ui.Layout(d.ui.Viewport)
}

func (d *Drawer) layoutContent() {
	width, height := modalInnerSize(d.root)
	if width <= 0 || height <= 0 {
		return
	}
	x, y, innerWidth, innerHeight := 16., 16., max(0, width-32), max(0, height-32)
	if d.vertical() {
		handleWidth := min(80., max(0, width-16))
		d.handle.Bounds = Rect{(width - handleWidth) / 2, 4, handleWidth, 28}
		if d.options.Side == SheetTop {
			d.handle.Bounds.Y = max(0, height-32)
		} else {
			y += 24
		}
		innerHeight = max(0, innerHeight-24)
	} else {
		d.handle.Bounds = Rect{4, max(0, (height-80)/2), 28, min(80, height)}
		if d.options.Side == SheetLeft {
			d.handle.Bounds.X = max(0, width-32)
		} else {
			x += 24
		}
		innerWidth = max(0, innerWidth-24)
	}
	d.grip.Bounds = d.handle.Bounds
	headerHeight := d.headerHeight(innerWidth)
	d.header.Hidden = headerHeight > innerHeight || innerWidth <= 0
	d.header.Bounds = Rect{x, y, innerWidth, headerHeight}
	if !d.header.Hidden && headerHeight > 0 {
		y += headerHeight + 16
		innerHeight = max(0, innerHeight-headerHeight-16)
	}
	_, footerHeight := d.ui.intrinsic(d.footer, innerWidth, innerHeight)
	d.footer.Hidden = len(d.options.Footer) == 0 || footerHeight > innerHeight || innerWidth <= 0
	if !d.footer.Hidden {
		d.footer.Bounds = Rect{x, y + max(0, innerHeight-footerHeight), innerWidth, footerHeight}
		d.ui.layoutFlex(d.footer)
		innerHeight = max(0, innerHeight-footerHeight-16)
	}
	d.content.Hidden = innerWidth <= 2 || innerHeight <= 2
	d.content.Bounds = Rect{x, y, innerWidth, innerHeight}
	d.body.Flex.Width = Px(innerWidth)
	d.ui.layoutRoot(d.body, Rect{W: innerWidth, H: innerHeight}, false)
	d.ui.clampScroll(d.content)
}

func (d *Drawer) headerHeight(width float64) float64 {
	d.titleLines, d.descriptionLines = nil, nil
	if d.options.Title != "" {
		d.titleLines = componentTextLines(d.ui, d.options.Title, max(1, width), 18, 600)
	}
	if d.options.Description != "" {
		d.descriptionLines = componentTextLines(d.ui, d.options.Description, max(1, width), 14, 400)
	}
	height := float64(len(d.titleLines))*24 + float64(len(d.descriptionLines))*20
	if len(d.titleLines) > 0 && len(d.descriptionLines) > 0 {
		height += 6
	}
	return height
}

func (d *Drawer) paintHeader(r *Renderer, b Rect) {
	y := b.Y
	for _, line := range d.titleLines {
		r.Text(Rect{b.X, y, b.W, 24}, line, 18, 600, r.Theme.Foreground, false)
		y += 24
	}
	if d.options.Title != "" && d.options.Description != "" {
		y += 6
	}
	for _, line := range d.descriptionLines {
		r.Text(Rect{b.X, y, b.W, 20}, line, 14, 400, r.Theme.MutedForeground, false)
		y += 20
	}
}

func (d *Drawer) paintGrip(r *Renderer, b Rect) {
	length := min(48, b.W)
	grip := Rect{b.X + (b.W-length)/2, b.Y + (b.H-5)/2, length, 5}
	if !d.vertical() {
		length = min(48, b.H)
		grip = Rect{b.X + (b.W-5)/2, b.Y + (b.H-length)/2, 5, length}
	}
	if d.ui.skinPart(r, &PartPaint{Kind: PartDrawerGrip, Bounds: grip, Vertical: d.vertical()}) {
		return
	}
	r.Fill(grip, 3, r.Theme.MutedForeground)
}

func (d *Drawer) paint(r *Renderer, b Rect) {
	if !d.ui.skinSurface(r, &SurfacePaint{Kind: SurfaceScrim, Bounds: d.ui.Viewport}) {
		r.DialogOverlay(d.ui.Viewport)
	}
	if !d.ui.drawPanelSurface(r, d.root, b) {
		d.ui.drawPanel(r, d.root, b, func() {
			if !d.ui.skinSurface(r, &SurfacePaint{Kind: SurfaceDrawer, Bounds: b, Side: d.options.Side}) {
				r.modalPanelShadow(b, 12)
				r.Fill(b, r.Theme.Radius*1.2, r.Theme.Background)
				r.Border(b, r.Theme.Radius*1.2, 1, r.Theme.Border)
			}
		})
	}
	r.clip(b, r.Theme.Radius*1.2, func() { d.ui.drawTree(r, d.root.ID) })
}

func (d *Drawer) key(key Key, _ Modifiers) bool {
	if d.ui.focused != d.HandleID || d.ui.topOverlay() != d.root || d.ui.selectMenu != nil {
		return false
	}
	index := d.snap
	switch key {
	case KeyHome:
		index = 0
	case KeyEnd:
		index = len(d.options.SnapPoints) - 1
	case KeyUp, KeyDown:
		if !d.vertical() {
			return false
		}
		delta := 1
		if key == KeyUp {
			delta = -1
		}
		index += int(d.expansionSign()) * delta
	case KeyLeft, KeyRight:
		if d.vertical() {
			return false
		}
		delta := 1
		if key == KeyLeft {
			delta = -1
		}
		index += int(d.expansionSign()) * delta
	default:
		return false
	}
	d.ui.focusVisible = true
	_ = d.SetSnapPoint(max(0, min(len(d.options.SnapPoints)-1, index)))
	return true
}

func (d *Drawer) pointer(phase pointerPhase, x, y float64) bool {
	if d.ui.topOverlay() != d.root || d.ui.selectMenu != nil {
		return false
	}
	if d.dragging && d.ui.captured != d.HandleID {
		d.dragging = false
		d.fraction = d.options.SnapPoints[d.snap]
		_ = d.reflow()
	}
	if phase == pointerDown {
		if d.ui.hit(x, y) != d.handle || d.axisSize() <= 0 {
			return false
		}
		d.ui.CancelPointer()
		d.ui.setFocus(d.handle, false)
		d.ui.captured = d.HandleID
		d.dragging, d.animating = true, false
		d.dragCoordinate, d.dragFraction, d.dragAxis = d.coordinate(x, y), d.fraction, d.axisSize()
		return true
	}
	if !d.dragging {
		return false
	}
	delta := (d.coordinate(x, y) - d.dragCoordinate) * d.expansionSign() / max(1, d.dragAxis)
	d.fraction = max(0, min(d.options.SnapPoints[len(d.options.SnapPoints)-1], d.dragFraction+delta))
	if phase == pointerMove {
		_ = d.reflow()
		return true
	}
	d.dragging = false
	d.ui.captured = ""
	if d.fraction < d.options.SnapPoints[0]/2 {
		_ = d.Close()
		return true
	}
	index := 0
	for i, point := range d.options.SnapPoints {
		if math.Abs(point-d.fraction) < math.Abs(d.options.SnapPoints[index]-d.fraction) {
			index = i
		}
	}
	_ = d.SetSnapPoint(index)
	return true
}

func (d *Drawer) step() bool {
	if d.dragging && d.ui.captured != d.HandleID {
		d.dragging = false
		d.fraction = d.options.SnapPoints[d.snap]
		_ = d.reflow()
		return true
	}
	if !d.animating {
		return false
	}
	t := max(0, min(1, (d.ui.AnimationTime-d.animationStart)/d.options.AnimationDuration.Seconds()))
	eased := 1 - (1-t)*(1-t)*(1-t)
	d.fraction = d.animationFrom + (d.options.SnapPoints[d.snap]-d.animationFrom)*eased
	d.animating = t < 1
	_ = d.reflow()
	return true
}
