package viewdoc

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

// styleProperties are the style names the renderer honours. Every name here needs
// a case in styleProblem and an effect in applyStyle or the surface and text code
// it calls.
var styleProperties = []string{"width", "height", "min-width", "min-height", "max-width", "max-height", "flex-basis",
	"padding", "padding-top", "padding-right", "padding-bottom", "padding-left",
	"margin", "margin-top", "margin-right", "margin-bottom", "margin-left", "gap", "row-gap", "column-gap",
	"align-self", "align-items", "justify-content", "flex-direction", "flex-wrap", "flex", "flex-grow", "flex-shrink",
	"opacity", "font-size", "font-weight", "background", "background-color", "background-size", "background-repeat", "background-position", "color",
	"border", "border-color", "border-width", "border-radius", "box-shadow", "text-align", "overflow"}

// overflowValues are what overflow can be. hidden and clip are the same: nothing scrolls
// but a scroll component.
var overflowValues = []string{"visible", "hidden", "clip"}

// StyleProperties lists the style names the renderer honours. The caller receives
// its own copy.
func StyleProperties() []string { return slices.Clone(styleProperties) }

// StyleValues lists what the style names with a fixed set of values can be.
func StyleValues() map[string][]string {
	return map[string][]string{
		"align-self": slices.Clone(alignValues), "align-items": slices.Clone(alignValues), "justify-content": slices.Clone(justifyValues),
		"font-weight": slices.Clone(weightValues), "overflow": slices.Clone(overflowValues),
	}
}

func parseLength(value string) (fluidui.Length, bool) {
	value = strings.TrimSpace(value)
	if value == "" || value == "auto" {
		return fluidui.Length{}, true
	}
	unit, factor := fluidui.PixelLength, 1.
	for _, suffix := range []string{"rem", "px", "%"} {
		if !strings.HasSuffix(value, suffix) {
			continue
		}
		value = strings.TrimSuffix(value, suffix)
		if suffix == "rem" {
			factor = 16
		}
		if suffix == "%" {
			unit = fluidui.PercentLength
		}
		break
	}
	n, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return fluidui.Length{}, false
	}
	return fluidui.Length{Value: n * factor, Unit: unit}, true
}

func cssPixels(value string, fallback float64) float64 {
	l, ok := parseLength(value)
	if !ok || l.Unit != fluidui.PixelLength {
		return fallback
	}
	return l.Value
}

func parseEdges(value string) fluidui.Edges {
	parts := strings.Fields(value)
	values := make([]float64, len(parts))
	for i, p := range parts {
		values[i] = cssPixels(p, 0)
	}
	switch len(values) {
	case 1:
		return fluidui.AllEdges(values[0])
	case 2:
		return fluidui.Edges{Top: values[0], Right: values[1], Bottom: values[0], Left: values[1]}
	case 3:
		return fluidui.Edges{Top: values[0], Right: values[1], Bottom: values[2], Left: values[1]}
	case 4:
		return fluidui.Edges{Top: values[0], Right: values[1], Bottom: values[2], Left: values[3]}
	}
	return fluidui.Edges{}
}

func flexAlign(value string) fluidui.FlexAlign {
	switch value {
	case "start", "flex-start":
		return fluidui.AlignStart
	case "end", "flex-end":
		return fluidui.AlignEnd
	case "center":
		return fluidui.AlignCenter
	case "stretch":
		return fluidui.AlignStretch
	case "baseline":
		return fluidui.AlignBaseline
	}
	return fluidui.AlignAuto
}

func flexJustify(value string) fluidui.FlexJustify {
	switch value {
	case "end", "flex-end":
		return fluidui.JustifyEnd
	case "center":
		return fluidui.JustifyCenter
	case "between", "space-between":
		return fluidui.SpaceBetween
	case "around", "space-around":
		return fluidui.SpaceAround
	case "evenly", "space-evenly":
		return fluidui.SpaceEvenly
	}
	return fluidui.JustifyStart
}

func (b *widgetCompiler) applyStyle(n *Node, w *fluidui.Widget, p Props) {
	lengths := b.applyDimensions(n, w, p)
	for _, key := range slices.Sorted(maps.Keys(n.Style)) {
		value := n.Style[key]
		if _, ok := lengths[key]; ok {
			continue
		}
		if message := styleProblem(n.Type, key, value); message != "" {
			b.issueOn(n, key, message)
		}
		if applySpacing(w.Flex, key, value) || applyFlexProperty(w.Flex, key, value) {
			continue
		}
		switch key {
		case "opacity":
			opacity := max(0, min(1, cssPixels(value, 1)))
			if w.Opacity != nil {
				opacity *= *w.Opacity
			}
			w.Opacity = &opacity
		case "font-size":
			w.Size = max(1, cssPixels(value, w.Size))
		case "font-weight":
			w.Weight = fontWeight(value)
		case "overflow":
			w.ClipContent = value == "hidden" || value == "clip"
		}
	}
	if hasSurfaceStyle(n.Style) {
		b.surface(n, w)
	}
	b.controlTheme(n, w)
	if n.Type == "text" || n.Type == "heading" || n.Type == "label" || n.Type == "code" {
		target := w
		if n.Type == "code" && p.flag("copyable") {
			target = b.textPart(w)
		}
		b.textPaint(n, target, p)
	}
}

// textPart finds the widget holding a copyable code node's text. Style applies to
// the node, so what it set moves across.
func (b *widgetCompiler) textPart(w *fluidui.Widget) *fluidui.Widget {
	for _, candidate := range b.widgets {
		if candidate.ID == w.ID+"::control" {
			if w.Size > 0 {
				candidate.Size = w.Size
			}
			if w.Weight > 0 {
				candidate.Weight = w.Weight
			}
			return candidate
		}
	}
	return w
}

func (b *widgetCompiler) applyDimensions(n *Node, w *fluidui.Widget, p Props) map[string]*fluidui.Length {
	f := w.Flex
	lengths := map[string]*fluidui.Length{"width": &f.Width, "height": &f.Height, "min-width": &f.MinWidth, "min-height": &f.MinHeight, "max-width": &f.MaxWidth, "max-height": &f.MaxHeight, "flex-basis": &f.Basis}
	for key, target := range lengths {
		value := n.Style[key]
		if value == "" && (key == "width" || key == "height") {
			value = p.str(key)
			// A default of auto keeps the size the component compiled with.
			if value == "auto" {
				continue
			}
		}
		if value == "" {
			continue
		}
		length, ok := parseLength(value)
		if !ok || length.Value < 0 {
			b.issueOn(n, key, lengthProblem(value))
			continue
		}
		*target = length
	}
	return lengths
}

func applySpacing(f *fluidui.FlexStyle, key, value string) bool {
	switch key {
	case "padding":
		f.Padding = parseEdges(value)
	case "margin":
		f.Margin = parseEdges(value)
		f.AutoMargin = autoMargins(value)
	case "margin-top":
		f.Margin.Top = cssPixels(value, 0)
	case "margin-right":
		f.Margin.Right = cssPixels(value, 0)
	case "margin-bottom":
		f.Margin.Bottom = cssPixels(value, 0)
	case "margin-left":
		f.Margin.Left = cssPixels(value, 0)
	case "padding-top":
		f.Padding.Top = max(0, cssPixels(value, 0))
	case "padding-right":
		f.Padding.Right = max(0, cssPixels(value, 0))
	case "padding-bottom":
		f.Padding.Bottom = max(0, cssPixels(value, 0))
	case "padding-left":
		f.Padding.Left = max(0, cssPixels(value, 0))
	case "gap":
		f.Gap = max(0, cssPixels(value, f.Gap))
	case "row-gap":
		f.RowGap = max(0, cssPixels(value, f.RowGap))
	case "column-gap":
		f.ColumnGap = max(0, cssPixels(value, f.ColumnGap))
	default:
		return false
	}
	return true
}

func applyFlexProperty(f *fluidui.FlexStyle, key, value string) bool {
	switch key {
	case "align-self":
		f.AlignSelf = flexAlign(value)
	case "align-items":
		f.AlignItems = flexAlign(value)
	case "justify-content":
		f.Justify = flexJustify(value)
	case "flex-direction":
		f.Direction = map[string]fluidui.FlexDirection{"row": fluidui.Row, "column": fluidui.Column, "row-reverse": fluidui.RowReverse, "column-reverse": fluidui.ColumnReverse}[value]
	case "flex-wrap":
		switch value {
		case "wrap":
			f.Wrap = fluidui.Wrap
		case "wrap-reverse":
			f.Wrap = fluidui.WrapReverse
		}
	case "flex":
		setFlex(f, value)
	case "flex-grow":
		f.Grow = max(0, cssPixels(value, 0))
	case "flex-shrink":
		f.Shrink = max(0, cssPixels(value, 1))
		f.NoShrink = f.Shrink == 0
	default:
		return false
	}
	return true
}

func autoMargins(value string) fluidui.AutoMargins {
	parts := strings.Fields(value)
	if len(parts) == 1 {
		parts = []string{parts[0], parts[0], parts[0], parts[0]}
	}
	if len(parts) == 2 {
		parts = []string{parts[0], parts[1], parts[0], parts[1]}
	}
	if len(parts) == 3 {
		parts = append(parts, parts[1])
	}
	var result fluidui.AutoMargins
	for i, part := range parts {
		if i < 4 && part == "auto" {
			result |= []fluidui.AutoMargins{fluidui.AutoTop, fluidui.AutoRight, fluidui.AutoBottom, fluidui.AutoLeft}[i]
		}
	}
	return result
}

func setFlex(f *fluidui.FlexStyle, value string) {
	if value == "none" {
		f.Grow = 0
		f.NoShrink = true
		return
	}
	if value == "auto" {
		f.Grow = 1
		f.NoShrink = false
		return
	}
	parts := strings.Fields(value)
	if len(parts) == 0 {
		return
	}
	f.Grow = max(0, cssPixels(parts[0], 0))
	f.NoShrink = false
	if len(parts) == 1 {
		f.Basis = fluidui.Px(0)
	}
	if len(parts) > 1 {
		f.Shrink = max(0, cssPixels(parts[1], 1))
		f.NoShrink = f.Shrink == 0
	}
	if len(parts) > 2 {
		f.Basis, _ = parseLength(parts[2])
	}
}

func hasSurfaceStyle(style map[string]string) bool {
	for _, key := range []string{"background", "background-color", "background-size", "background-repeat", "background-position", "border", "border-color", "border-width", "border-radius", "box-shadow"} {
		if style[key] != "" {
			return true
		}
	}
	return false
}

func (b *widgetCompiler) surface(n *Node, w *fluidui.Widget) {
	theme := b.theme()
	style := fluidui.SurfaceStyle{Radius: max(0, cssPixels(n.Style["border-radius"], 0))}
	if w.Variant == fluidui.Outline && (w.Kind == fluidui.FlexKind || w.Kind == fluidui.DialogKind || w.Kind == fluidui.SheetKind) {
		// A border's colour or width alone keeps the other as a panel has it.
		style.Border.Color, style.Border.Theme = theme.Border, fluidui.ColorBorder
		style.BorderWidth = 1
	}
	painted := b.background(n, &style.Fill)
	border := strings.Fields(n.Style["border"])
	applyBorderStyle(&style, n.Style, border, theme)
	if value := n.Style["box-shadow"]; value != "" && value != "none" {
		if shadows, ok := parseShadows(value, theme); ok {
			style.Shadows = shadows
		}
	}
	parts := surfaceParts(n.Style)
	if !painted {
		parts &^= fluidui.SurfaceFill
	}
	// No parts is a surface that replaces a panel whole, so a panel whose style came to
	// nothing has none: what is under a value that paints nothing still paints.
	if parts != 0 || w.Variant != fluidui.Outline {
		w.Surface, w.SurfaceParts = &style, parts
	}
}

// surfaceParts names the parts of a surface a node's style sets. On a panel, the skin
// keeps the others.
func surfaceParts(style map[string]string) fluidui.SurfaceParts {
	var parts fluidui.SurfaceParts
	for part, keys := range map[fluidui.SurfaceParts][]string{
		fluidui.SurfaceFill:   {"background", "background-color", "background-size", "background-repeat", "background-position"},
		fluidui.SurfaceBorder: {"border", "border-color", "border-width"},
		fluidui.SurfaceRadius: {"border-radius"},
		fluidui.SurfaceShadow: {"box-shadow"},
	} {
		for _, key := range keys {
			if style[key] != "" {
				parts |= part
			}
		}
	}
	return parts
}

// background fills in what the node's background properties say, and says whether they
// came to anything. An image that does not load is reported, and what is under it still
// paints. A value styleProblem has reported paints nothing.
func (b *widgetCompiler) background(n *Node, fill *fluidui.Paint) bool {
	painted := false
	parsed, err := ParseBackground(n.Style["background"])
	if err != nil {
		parsed = Background{}
	}
	ink := parsed.Color
	if ink == "" {
		ink = n.Style["background-color"]
	}
	if ink != "" {
		setPaintColor(fill, ink, b.theme())
		_, valid := parseColor(ink, b.theme()) // transparent is a colour
		painted = valid
	}
	if parsed.Gradient != nil {
		fill.Gradient = parsed.Gradient.paint()
		painted = true
	}
	if bitmap := b.imageAsset(n, "background", parsed.Image); bitmap != nil {
		fill.Image = imagePaint(bitmap, n.Style)
		painted = true
	}
	return painted
}

func applyBorderStyle(style *fluidui.SurfaceStyle, values map[string]string, border []string, theme fluidui.Theme) {
	if len(border) >= 3 {
		style.BorderWidth = max(0, cssPixels(border[0], 1))
		setPaintColor(&style.Border, strings.Join(border[2:], " "), theme)
	}
	if value := values["border-width"]; value != "" {
		style.BorderWidth = max(0, cssPixels(value, 0))
	}
	if value := values["border-color"]; value != "" {
		setPaintColor(&style.Border, value, theme)
	}
	if values["border"] == "none" {
		style.BorderWidth = 0
	}
}

func (b *widgetCompiler) controlTheme(n *Node, w *fluidui.Widget) {
	w.Recolor = nodeRecolor(n, w.Kind)
}

// nodeRecolor is what a node's colours change of the palette it and what it holds draw
// with, or nil if they change nothing. A theme token stays one, read as the widget
// draws, so it follows a change of theme, skin or appearance at once, wherever the
// value came from: the file, a row or a binding. A layout's background is its surface
// alone, and what it holds keeps the palette's.
func nodeRecolor(n *Node, kind fluidui.Kind) *fluidui.Recolor {
	background := n.Style["background"]
	if background == "" {
		background = n.Style["background-color"]
	}
	var recolor fluidui.Recolor
	if _, ok := parseColor(background, fluidui.Theme{}); background != "" && ok && kind != fluidui.FlexKind && kind != fluidui.CollapsibleKind && kind != fluidui.ScrollAreaKind {
		recolor.Fill = paintColor(background)
	}
	if foreground := n.Style["color"]; foreground != "" {
		if _, ok := parseColor(foreground, fluidui.Theme{}); ok {
			recolor.Ink = paintColor(foreground)
		}
	}
	if recolor == (fluidui.Recolor{}) {
		return nil
	}
	return &recolor
}

func parseShadows(value string, theme fluidui.Theme) ([]fluidui.BoxShadow, bool) {
	parts := splitOutside(value, ',')
	if len(parts) > 8 {
		return nil, false
	}
	var out []fluidui.BoxShadow
	for _, part := range parts {
		shadow, ok := parseShadow(part, theme)
		if !ok {
			return nil, false
		}
		out = append(out, shadow)
	}
	return out, true
}

func parseShadow(value string, theme fluidui.Theme) (fluidui.BoxShadow, bool) {
	shadow := fluidui.BoxShadow{Color: color.NRGBA{A: 38}}
	parts := strings.Fields(strings.TrimSpace(value))
	var lengths []float64
	for len(parts) > 0 {
		if parts[0] == "inset" {
			shadow.Inset = true
			parts = parts[1:]
			continue
		}
		length, ok := parseLength(parts[0])
		if !ok || length.Unit != fluidui.PixelLength {
			break
		}
		lengths = append(lengths, length.Value)
		parts = parts[1:]
	}
	if len(lengths) < 2 || len(lengths) > 4 {
		return shadow, false
	}
	shadow.X, shadow.Y = lengths[0], lengths[1]
	if len(lengths) > 2 {
		shadow.Blur = max(0, lengths[2])
	}
	if len(lengths) > 3 {
		shadow.Spread = lengths[3]
	}
	if len(parts) > 0 {
		value := strings.Join(parts, " ")
		var ok bool
		shadow.Color, ok = parseColor(value, theme)
		if !ok {
			return shadow, false
		}
		shadow.Theme, _ = themeToken(value) // drawn from the theme of the moment
	}
	return shadow, true
}

func (b *widgetCompiler) textPaint(n *Node, w *fluidui.Widget, p Props) {
	// Custom text uses the same GPU text renderer but adds wrapping, theme-aware
	// colour and alignment, which the base TextKind intentionally leaves minimal.
	w.Kind = fluidui.CustomKind
	if n.Style["height"] == "" {
		w.Flex.Height = fluidui.Length{}
	}
	insets := fluidui.Edges{}
	block := n.Type == "code" && p.flag("block")
	if block {
		insets = fluidui.AllEdges(12)
	}
	if n.Type == "code" && p.flag("copyable") {
		insets.Right += 28 // Clear of the copy button.
	}
	w.MeasureWrappedText(max(1, w.Size), w.Weight, fluidui.TextLineHeight(max(1, w.Size)), insets)
	var measuredWidth float64 = -1
	var measuredText string
	var lines []string
	view, id := b.options.UI, w.ID
	w.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
		// UI.AddWidgets copies definitions, and a binding sets the live widget.
		text := w.Text
		if view != nil {
			if live, ok := view.Lookup(id); ok {
				text = live.Text
			}
		}
		if block {
			r.Fill(bounds, r.Theme.Corner(fluidui.RadiusMD), r.Theme.Secondary)
		}
		bounds = fluidui.Rect{X: bounds.X + insets.Left, Y: bounds.Y + insets.Top, W: bounds.W - insets.Left - insets.Right, H: bounds.H - insets.Top - insets.Bottom}
		ink := r.Theme.Foreground
		if p.flag("muted") {
			ink = r.Theme.MutedForeground
		}
		if value := n.Style["color"]; value != "" {
			if _, ok := parseColor(value, r.Theme); ok {
				ink = r.Theme.Foreground // the node's Recolor has put its colour there
			}
		}
		align := n.Style["text-align"]
		if align == "" {
			align = p.str("align")
		}
		size, weight := max(1, w.Size), w.Weight
		if measuredWidth != bounds.W || measuredText != text {
			measuredWidth, measuredText = bounds.W, text
			lines = r.WrapText(text, bounds.W, size, weight)
		}
		for i, line := range lines {
			lineBounds := fluidui.Rect{X: bounds.X, Y: bounds.Y + float64(i)*fluidui.TextLineHeight(size), W: bounds.W, H: fluidui.TextLineHeight(size)}
			if lineBounds.Y+lineBounds.H > bounds.Y+bounds.H+.01 {
				break
			}
			if align == "right" {
				width, _ := r.Measure(line, size, weight)
				lineBounds.X += max(0, lineBounds.W-width)
				lineBounds.W = width
			}
			r.Text(lineBounds, line, size, weight, ink, align == "center")
		}
	}
	if n.Type == "code" {
		w.FontFamily = fluidui.MonospaceFont
		paint := w.Paint
		w.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
			r.WithFontFamily(fluidui.MonospaceFont, func() { paint(r, bounds) })
		}
	}
}

func parseColor(value string, theme fluidui.Theme) (color.NRGBA, bool) {
	value = strings.TrimSpace(strings.ToLower(value))
	if strings.HasPrefix(value, "var(") && strings.HasSuffix(value, ")") {
		token := strings.TrimSpace(strings.SplitN(value[4:len(value)-1], ",", 2)[0])
		return themeColor(token, theme)
	}
	if hex := namedColors[value]; hex != "" {
		value = hex
	}
	if strings.HasPrefix(value, "#") {
		return parseHexColor(value[1:])
	}
	if strings.HasPrefix(value, "oklch(") && strings.HasSuffix(value, ")") {
		return parseOKLCH(value)
	}
	if strings.HasPrefix(value, "rgb(") || strings.HasPrefix(value, "rgba(") {
		return parseRGBColor(value)
	}
	return color.NRGBA{}, false
}

var namedColors = map[string]string{"black": "#000000", "white": "#ffffff", "transparent": "#00000000", "red": "#ff0000", "blue": "#0000ff", "green": "#008000", "gray": "#808080"}

func themeColor(token string, theme fluidui.Theme) (color.NRGBA, bool) {
	named, ok := themeColors[token]
	if !ok {
		return color.NRGBA{}, false
	}
	return named.In(theme), true
}

func parseHexColor(hex string) (color.NRGBA, bool) {
	return fluidui.ParseHexColor(hex)
}

func parseRGBColor(value string) (color.NRGBA, bool) {
	start, end := strings.Index(value, "("), strings.LastIndex(value, ")")
	if end <= start {
		return color.NRGBA{}, false
	}
	parts := strings.FieldsFunc(value[start+1:end], func(r rune) bool { return r == ',' || r == ' ' || r == '/' })
	if len(parts) < 3 || len(parts) > 4 {
		return color.NRGBA{}, false
	}
	channels := [4]uint8{0, 0, 0, 255}
	for i, part := range parts {
		channel, ok := parseColorChannel(part, i == 3)
		if !ok {
			return color.NRGBA{}, false
		}
		channels[i] = channel
	}
	return color.NRGBA{R: channels[0], G: channels[1], B: channels[2], A: channels[3]}, true
}

// parseOKLCH reads oklch(L C H) or oklch(L C H / A). L is 0 to 1 or a percentage, and
// a colour outside sRGB is clipped, channel by channel.
func parseOKLCH(value string) (color.NRGBA, bool) {
	body := strings.TrimSuffix(strings.TrimPrefix(value, "oklch("), ")")
	alpha := 1.
	if before, after, found := strings.Cut(body, "/"); found {
		body = before
		number, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(after), "%"), 64)
		if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
			return color.NRGBA{}, false
		}
		if strings.HasSuffix(strings.TrimSpace(after), "%") {
			number /= 100
		}
		alpha = number
	}
	fields := strings.Fields(body)
	if len(fields) != 3 {
		return color.NRGBA{}, false
	}
	var parts [3]float64
	for i, field := range fields {
		number, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSuffix(field, "deg"), "%"), 64)
		if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
			return color.NRGBA{}, false
		}
		if i == 0 && strings.HasSuffix(field, "%") {
			number /= 100
		}
		parts[i] = number
	}
	hue := parts[2] * math.Pi / 180
	l, a, b := parts[0], parts[1]*math.Cos(hue), parts[1]*math.Sin(hue)
	cube := func(v float64) float64 { return v * v * v }
	long, medium, short := cube(l+.3963377774*a+.2158037573*b), cube(l-.1055613458*a-.0638541728*b), cube(l-.0894841775*a-1.2914855480*b)
	channel := func(linear float64) uint8 {
		linear = max(0, min(1, linear))
		encoded := 12.92 * linear
		if linear > .0031308 {
			encoded = 1.055*math.Pow(linear, 1/2.4) - .055
		}
		return uint8(math.Round(encoded * 255))
	}
	return color.NRGBA{
		R: channel(4.0767416621*long - 3.3077115913*medium + .2309699292*short),
		G: channel(-1.2684380046*long + 2.6097574011*medium - .3413193965*short),
		B: channel(-.0041960863*long - .7034186147*medium + 1.7076147010*short),
		A: uint8(math.Round(max(0, min(1, alpha)) * 255)),
	}, true
}

func parseColorChannel(value string, alpha bool) (uint8, bool) {
	n, err := strconv.ParseFloat(strings.TrimSuffix(value, "%"), 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, false
	}
	if strings.HasSuffix(value, "%") {
		n *= 2.55
	} else if alpha {
		n *= 255
	}
	return uint8(math.Round(max(0, min(255, n)))), true
}
