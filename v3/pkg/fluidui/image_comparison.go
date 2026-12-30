package fluidui

import (
	"fmt"
	"image/color"
	"math"
	"strings"
)

// ImageComparisonImage is one side of an image comparison. Bitmap is an
// application-owned immutable asset. Label names the side and defaults to
// "Before" or "After" according to its position.
//
// Loading and Error describe application-owned loading state. Loading takes
// precedence over Bitmap; a non-empty Error takes precedence over both. When a
// side is not ready, the available image is shown whole and the divider is
// disabled rather than comparing an image with a placeholder.
type ImageComparisonImage struct {
	Bitmap  *Bitmap
	Label   string
	Loading bool
	Error   string
}

// ImageComparisonProps configures a retained before/after image comparison.
// Before and After are drawn with identical geometry and the selected ImageFit.
//
// Position is the percentage of the comparison shown by Before, clamped to
// [0, 100]. The zero value starts at 0 (only the After image is shown); use 50
// for an even split. It can be changed with the pointer, arrow keys, Home, End,
// the returned controller, or accessibility increment/decrement. Step defaults
// to 1 percentage point.
//
// Fit defaults to ImageCover. Height defaults to 220 logical pixels. Label is
// the accessible name of the group and prefixes the divider's name. The divider
// is a real slider, so its accessible node exposes the 0..100 range and a
// formatted value such as "40% Before / 60% After".
//
// OnChange runs on the UI goroutine whenever Position changes.
type ImageComparisonProps struct {
	Label    string
	Before   ImageComparisonImage
	After    ImageComparisonImage
	Position float64
	Step     float64
	Fit      ImageFit
	Height   float64
	OnChange func(float64)
}

// ImageComparison is a retained, focusable image comparison. Element mounts it.
// Change it through its methods on the UI goroutine.
//
// Pointer: press or drag anywhere in the image to move the divider. Capture is
// retained when the pointer leaves the component and ends on release, cancel,
// focus loss, or removal. Keyboard: focus the divider and use Left/Down,
// Right/Up, Home or End. Assistive technologies receive the same range and
// increment/decrement actions as a native slider.
//
// Geometry is derived from current bounds on every paint and input event, so
// the split tracks resize without cached coordinates. The generated slider ID is
// "<id>::divider"; the side labels are painted rather than separate widgets.
type ImageComparison struct {
	element Element
	root    *Widget
	divider *Widget

	before, after ImageComparisonImage
	position      float64
	step          float64
	fit           ImageFit
	label         string
	onChange      func(float64)
	dragging      bool
}

// NewImageComparison composes two aligned bitmap views behind one slider-backed
// divider. Both images are clipped to the same destination rectangle, so they
// remain registered when the component or its images have different aspect
// ratios. A missing, loading or failed side shows the available image whole and
// disables the divider.
// Use Into to reach its *ImageComparison.
func NewImageComparison(props ImageComparisonProps) Element {
	return idNewImageComparison(placeholderID(), props)
}

// idNewImageComparison is NewImageComparison with the ID it is given.
func idNewImageComparison(id string, props ImageComparisonProps) Element {
	c := &ImageComparison{
		before:   normalizeComparisonImage(props.Before, "Before"),
		after:    normalizeComparisonImage(props.After, "After"),
		fit:      normalizeComparisonFit(props.Fit),
		label:    comparisonLabel(props.Label),
		onChange: props.OnChange,
	}
	c.step = normalizeComparisonStep(props.Step)
	c.position = normalizeComparisonPosition(props.Position, c.step)

	divider := idSlider(id+"::divider").Position(c.position).Step(c.step).OnChange(c.setFromSlider).Range(0, 100)
	cursor := CursorEWResize
	divider.Widget.Flex = &FlexStyle{
		Position: Absolute, Left: Px(0), Right: Px(0), Top: Px(0), Bottom: Px(0),
	}
	divider.Widget.CursorOverride = &cursor
	divider.Widget.OnPointer = c.pointer
	divider.Widget.OnKey = c.key
	divider.Widget.PaintControl = c.paintDivider
	divider.Widget.Accessibility = &AccessibilityOptions{
		FormatValue: c.formatValue,
		Description: "Drag or use the Left and Right arrow keys. Home shows only the Before image; End shows only the After image.",
	}

	height := props.Height
	if height <= 0 || !finiteComparison(height) {
		height = 220
	}
	root := idNewFlex(id, FlexStyle{
		Direction: Column,
		Width:     Percent(100),
		Height:    Px(height),
		MinWidth:  Px(120),
		NoShrink:  true,
	}, Element{Widget: divider.Widget})
	root.Widget.Paint = c.paint
	root.Widget.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup}

	c.root, c.divider, c.element = root.Widget, divider.Widget, root
	c.sync()
	return mounted(root, c, nil, nil)
}

// Position returns the current Before percentage in [0, 100].
func (c *ImageComparison) Position() float64 { return c.position }

// SetPosition moves the divider, snapping to Step and clamping to [0, 100]. It
// reports whether the position changed and calls OnChange on the UI goroutine.
func (c *ImageComparison) SetPosition(position float64) bool {
	return c.setPosition(position, true)
}

// SetImages replaces both sources and their loading or failure state. A ready
// pair re-enables the divider. Passing a source with a nil bitmap, Loading set,
// or Error set keeps the comparison in its unavailable presentation.
func (c *ImageComparison) SetImages(before, after ImageComparisonImage) {
	c.before = normalizeComparisonImage(before, "Before")
	c.after = normalizeComparisonImage(after, "After")
	if !c.ready() {
		c.dragging = false
	}
	c.sync()
}

// Root returns the retained comparison group.
func (c *ImageComparison) Root() *Widget { return c.root }

func (c *ImageComparison) setFromSlider(value float64) { c.setPosition(value, true) }

func (c *ImageComparison) setPosition(position float64, notify bool) bool {
	position = normalizeComparisonPosition(position, c.step)
	if position == c.position {
		return false
	}
	c.position = position
	if c.divider != nil {
		c.divider.Value = position
	}
	c.syncDescription()
	if notify && c.onChange != nil {
		c.onChange(position)
	}
	return true
}

func (c *ImageComparison) sync() {
	if c.divider != nil {
		c.divider.Value = c.position
		c.divider.Disabled = !c.ready()
	}
	c.syncDescription()
}

func (c *ImageComparison) syncDescription() {
	if c.root == nil || c.root.Accessibility == nil {
		return
	}
	label := c.label
	c.root.Accessibility.Label = &label
	c.root.Accessibility.Description = c.description()
	if c.divider == nil || c.divider.Accessibility == nil {
		return
	}
	dividerLabel := label + " divider"
	c.divider.Accessibility.Label = &dividerLabel
}

func (c *ImageComparison) description() string {
	before, after := c.before.Label, c.after.Label
	if c.ready() {
		return fmt.Sprintf("%d%% %s and %d%% %s. Drag the divider or use the arrow keys, Home or End.",
			int(math.Round(c.position)), before, int(math.Round(100-c.position)), after)
	}
	var states []string
	if state := c.before.status(); state != "" {
		states = append(states, before+": "+state)
	}
	if state := c.after.status(); state != "" {
		states = append(states, after+": "+state)
	}
	if len(states) == 0 {
		return "Image comparison unavailable."
	}
	return strings.Join(states, ". ") + ". The divider is unavailable until both images are ready."
}

func (c *ImageComparison) formatValue(value float64) string {
	value = max(0, min(100, value))
	return fmt.Sprintf("%d%% %s / %d%% %s", int(math.Round(value)), c.before.Label, int(math.Round(100-value)), c.after.Label)
}

func (c *ImageComparison) ready() bool {
	return comparisonImageReady(c.before) && comparisonImageReady(c.after)
}

func (c *ImageComparison) fraction() float64 { return c.position / 100 }

func (c *ImageComparison) key(key Key, _ Modifiers) bool {
	switch key {
	case KeyHome:
		c.setPosition(0, true)
		return true
	case KeyEnd:
		c.setPosition(100, true)
		return true
	}
	return false
}

func (c *ImageComparison) pointer(event PointerEvent) bool {
	if !c.ready() {
		c.dragging = false
		return false
	}
	switch event.Phase {
	case PointerPress:
		c.dragging = true
		c.pointerPosition(event)
		return true
	case PointerMove:
		if !c.dragging {
			return false
		}
		c.pointerPosition(event)
		return true
	case PointerRelease:
		if c.dragging {
			c.pointerPosition(event)
		}
		c.dragging = false
		return true
	case PointerCancel:
		c.dragging = false
		return true
	}
	return false
}

func (c *ImageComparison) pointerPosition(event PointerEvent) {
	if event.Bounds.W <= 0 {
		return
	}
	c.setPosition(event.X/event.Bounds.W*100, true)
}

func (c *ImageComparison) paint(r *Renderer, bounds Rect) {
	radius := 8.
	r.Fill(bounds, radius, mixInk(r.Theme.Background, r.Theme.Card, .2))

	if c.ready() {
		split := bounds.X + bounds.W*c.fraction()
		if err := r.DrawBitmapClipped(bounds, Rect{X: bounds.X, Y: bounds.Y, W: split - bounds.X, H: bounds.H}, c.before.Bitmap, c.fit, radius); err != nil {
			panic(err)
		}
		if err := r.DrawBitmapClipped(bounds, Rect{X: split, Y: bounds.Y, W: bounds.X + bounds.W - split, H: bounds.H}, c.after.Bitmap, c.fit, radius); err != nil {
			panic(err)
		}
	} else if image := c.availableImage(); image != nil {
		if err := r.DrawBitmap(bounds, image, c.fit, radius); err != nil {
			panic(err)
		}
	} else if c.before.Loading || c.after.Loading {
		r.Skeleton(bounds, radius)
	} else {
		r.Fill(bounds, radius, mixInk(r.Theme.Muted, r.Theme.Background, .35))
	}
	r.Border(bounds, radius, 1, mixInk(r.Theme.Border, r.Theme.Background, .25))
}

func (c *ImageComparison) availableImage() *Bitmap {
	if comparisonImageReady(c.before) {
		return c.before.Bitmap
	}
	if comparisonImageReady(c.after) {
		return c.after.Bitmap
	}
	return nil
}

func (c *ImageComparison) paintDivider(r *Renderer, w *Widget, state ControlState) bool {
	bounds := w.Bounds
	if c.ready() {
		x := bounds.X + bounds.W*c.fraction()
		r.Fill(Rect{X: x - 1, Y: bounds.Y, W: 2, H: bounds.H}, 0, color.NRGBA{A: 150})
		r.Fill(Rect{X: x - .5, Y: bounds.Y, W: 1, H: bounds.H}, 0, mixInk(r.Theme.Primary, RGB(0xffffff), .65))

		size := 32.
		if bounds.W < 160 || bounds.H < 120 {
			size = 26
		}
		handleX := min(max(x, bounds.X+size/2), bounds.X+bounds.W-size/2)
		handle := Rect{X: handleX - size/2, Y: bounds.Y + bounds.H/2 - size/2, W: size, H: size}
		fill := mixInk(r.Theme.Card, r.Theme.Background, .18)
		if state.Hovered || state.Pressed {
			fill = mixInk(fill, r.Theme.Ring, .18)
		}
		r.paintControlBody(handle, fill, mixInk(r.Theme.Border, r.Theme.Foreground, .18), size/2, !state.Pressed)
		drawComparisonArrows(r, handle, r.Theme.Foreground)
		if state.Focused {
			r.Border(handle.Inset(-3), size/2+3, 2, r.Theme.Ring)
		}
	}
	c.paintOverlay(r, bounds)
	return true
}

func (c *ImageComparison) paintOverlay(r *Renderer, bounds Rect) {
	const chipHeight = 24.
	padding := 10.
	maxWidth := max(0, (bounds.W-3*padding)/2)
	if maxWidth >= 48 {
		c.paintChip(r, Rect{X: bounds.X + padding, Y: bounds.Y + padding, W: min(maxWidth, comparisonChipWidth(r, c.before.Label)), H: chipHeight}, c.before.Label, false)
		right := min(maxWidth, comparisonChipWidth(r, c.after.Label))
		c.paintChip(r, Rect{X: bounds.X + bounds.W - padding - right, Y: bounds.Y + padding, W: right, H: chipHeight}, c.after.Label, true)
	}
	if c.ready() {
		return
	}
	status := c.statusText()
	if status == "" {
		return
	}
	width := min(max(0, bounds.W-32), comparisonChipWidth(r, status))
	if width < 48 {
		return
	}
	chip := Rect{X: bounds.X + (bounds.W-width)/2, Y: bounds.Y + (bounds.H-chipHeight)/2, W: width, H: chipHeight}
	r.Fill(chip, chipHeight/2, mixInk(r.Theme.Background, r.Theme.Card, .35))
	r.Border(chip, chipHeight/2, 1, r.Theme.Border)
	r.Text(chip.Inset(10), fitText(r, status, chip.W-20, 11, 600), 11, 600, r.Theme.Foreground, true)
}

func (c *ImageComparison) paintChip(r *Renderer, bounds Rect, text string, right bool) {
	r.Fill(bounds, 5, color.NRGBA{R: 0, G: 0, B: 0, A: 95})
	r.Border(bounds, 5, 1, color.NRGBA{R: 255, G: 255, B: 255, A: 24})
	ink := RGB(0xffffff)
	if !right {
		ink = mixInk(r.Theme.PrimaryForeground, RGB(0xffffff), .5)
	}
	r.Text(bounds.Inset(8), fitText(r, text, bounds.W-16, 11, 600), 11, 600, ink, false)
}

func (c *ImageComparison) statusText() string {
	var states []string
	if state := c.before.status(); state != "" {
		states = append(states, c.before.Label+": "+state)
	}
	if state := c.after.status(); state != "" {
		states = append(states, c.after.Label+": "+state)
	}
	if len(states) == 0 {
		return "Image comparison unavailable"
	}
	return strings.Join(states, " · ")
}

func comparisonChipWidth(r *Renderer, text string) float64 {
	width, _ := r.Measure(text, 11, 600)
	return width + 20
}

func drawComparisonArrows(r *Renderer, bounds Rect, ink color.Color) {
	cx, cy := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
	step := bounds.W / 4
	for _, direction := range []float64{-1, 1} {
		x := cx + direction*step
		r.Polygon([][2]float64{{x - direction*3, cy - 4}, {x + direction*3, cy}, {x - direction*3, cy + 4}}, ink)
	}
}

func comparisonImageReady(image ImageComparisonImage) bool {
	return image.Bitmap != nil && !image.Loading && image.Error == ""
}

func (image ImageComparisonImage) status() string {
	switch {
	case image.Loading:
		return "Loading"
	case image.Error != "":
		return image.Error
	case image.Bitmap == nil:
		return "Image unavailable"
	default:
		return ""
	}
}

func normalizeComparisonImage(image ImageComparisonImage, fallback string) ImageComparisonImage {
	if image.Label == "" {
		image.Label = fallback
	}
	return image
}

func normalizeComparisonFit(fit ImageFit) ImageFit {
	switch fit {
	case ImageFill, ImageContain, ImageCover, ImageNone, ImageScaleDown:
		return fit
	default:
		return ImageCover
	}
}

func normalizeComparisonStep(step float64) float64 {
	if step <= 0 || !finiteComparison(step) {
		return 1
	}
	return min(step, 100)
}

func normalizeComparisonPosition(position, step float64) float64 {
	if !finiteComparison(position) {
		position = 0
	}
	position = min(100, max(0, position))
	if position == 0 || position == 100 {
		return position
	}
	if step > 0 {
		position = math.Round(position/step) * step
	}
	return min(100, max(0, position))
}

func comparisonLabel(label string) string {
	if strings.TrimSpace(label) == "" {
		return "Image comparison"
	}
	return label
}

func finiteComparison(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
