package viewdoc

import (
	"errors"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Background is a parsed background value. It keeps colours, angles and positions as
// they were written, so that an editor can change one part and String gives back the
// rest unchanged. Nothing here depends on a theme or a project: compiling a view looks
// up the colours and loads the image.
//
// The layers paint as they do in CSS: Color at the bottom, Gradient over it and Image
// over both.
type Background struct {
	Image    string // the file or data inside url(...)
	Gradient *BackgroundGradient
	Color    string
}

// BackgroundGradient is a parsed linear-gradient(...) or radial-gradient(...).
type BackgroundGradient struct {
	Radial bool
	// Direction is what comes before the first stop, as written: "135deg" or
	// "to right" for a linear gradient, "circle at 25% 75%" for a radial one. Empty
	// is CSS's default for the kind: to bottom, or an ellipse from the centre.
	Direction string
	Stops     []BackgroundStop
}

// BackgroundStop is a colour in a gradient. Position is a percentage as written, such
// as "25%", and empty leaves it to be spaced evenly.
type BackgroundStop struct {
	Color    string
	Position string
}

const backgroundExample = `use a color, linear-gradient(...), radial-gradient(...) or url(...), such as "linear-gradient(135deg, #1e3a8a, var(--w-accent))"`

// ParseBackground reads a background value: a colour, a gradient, url(file), or those
// in layers, as in "#102030 url(paper.png)" or "url(leaf.png), linear-gradient(to
// right, #000, #fff)". An empty value is an empty Background. The error is written for
// the person who wrote the value. Fit and repeat are the separate properties
// background-size and background-repeat.
func ParseBackground(value string) (Background, error) {
	var out Background
	layers := splitOutside(value, ',')
	if strings.TrimSpace(value) == "" {
		return out, nil
	}
	for _, layer := range layers {
		if strings.TrimSpace(layer) == "" {
			return Background{}, fmt.Errorf("%q has an empty layer; %s", value, backgroundExample)
		}
	}
	for i, layer := range layers {
		for _, part := range fieldsOutside(layer) {
			if err := out.addLayer(value, part, i == len(layers)-1); err != nil {
				return Background{}, err
			}
		}
	}
	return out, nil
}

func (b *Background) addLayer(whole, part string, last bool) error {
	lower := strings.ToLower(part)
	switch {
	case strings.HasPrefix(lower, "url("):
		source, err := parseURL(part)
		if err != nil {
			return err
		}
		if b.Image != "" {
			return fmt.Errorf("%q has two images; a background holds one", whole)
		}
		if b.Gradient != nil {
			return fmt.Errorf("%q puts a gradient over an image; an image paints on top, so write url(...) first", whole)
		}
		b.Image = source
	case strings.HasPrefix(lower, "linear-gradient("), strings.HasPrefix(lower, "radial-gradient("):
		gradient, err := parseGradient(part)
		if err != nil {
			return err
		}
		if b.Gradient != nil {
			return fmt.Errorf("%q has two gradients; a background holds one", whole)
		}
		b.Gradient = gradient
	case strings.Contains(lower, "gradient("):
		return fmt.Errorf("%q is not a gradient the renderer can draw; use linear-gradient(...) or radial-gradient(...)", part)
	default:
		if _, ok := parseColor(part, fluidui.Theme{}); !ok {
			return fmt.Errorf(`%q is not a background; %s, and set fit and repeat with background-size and background-repeat`, part, backgroundExample)
		}
		if b.Color != "" {
			return fmt.Errorf("%q has two colors; a background holds one", whole)
		}
		if !last {
			return fmt.Errorf("%q has a color above another layer; a color goes in the last layer", whole)
		}
		b.Color = part
	}
	return nil
}

func parseURL(part string) (string, error) {
	if !strings.HasSuffix(part, ")") {
		return "", fmt.Errorf(`%q is not an image; use a value such as "url(paper.png)"`, part)
	}
	source := strings.TrimSpace(part[len("url(") : len(part)-1])
	if len(source) >= 2 && (source[0] == '"' || source[0] == '\'') && source[len(source)-1] == source[0] {
		source = source[1 : len(source)-1]
	}
	if source == "" {
		return "", fmt.Errorf(`%q names no image; use a value such as "url(paper.png)"`, part)
	}
	return source, nil
}

func parseGradient(part string) (*BackgroundGradient, error) {
	open := strings.Index(part, "(")
	if !strings.HasSuffix(part, ")") {
		return nil, fmt.Errorf(`%q is not closed; use a value such as "linear-gradient(to right, #000000, #ffffff)"`, part)
	}
	radial := strings.EqualFold(part[:open], "radial-gradient")
	arguments := splitOutside(part[open+1:len(part)-1], ',')
	out := &BackgroundGradient{Radial: radial}
	first := strings.TrimSpace(arguments[0])
	if radial && isRadialShape(first) || !radial && isLinearDirection(first) {
		if err := checkDirection(radial, first); err != nil {
			return nil, err
		}
		out.Direction = strings.Join(strings.Fields(first), " ")
		arguments = arguments[1:]
	}
	if len(arguments) < 2 || len(arguments) > 8 {
		return nil, fmt.Errorf(`%q needs two to eight colors; use a value such as "linear-gradient(to right, #000000, #ffffff)"`, part)
	}
	for _, argument := range arguments {
		stop, err := parseStop(argument)
		if err != nil {
			return nil, err
		}
		out.Stops = append(out.Stops, stop)
	}
	return out, nil
}

func isLinearDirection(value string) bool {
	if strings.HasPrefix(value, "to ") {
		return true
	}
	_, unit := angleUnit(value)
	return unit
}

func isRadialShape(value string) bool {
	word, _, _ := strings.Cut(value, " ")
	return slices.Contains([]string{"circle", "ellipse", "at", "closest-side", "closest-corner", "farthest-side", "farthest-corner"}, word)
}

func checkDirection(radial bool, value string) error {
	if !radial {
		if strings.HasPrefix(value, "to ") {
			if _, ok := sideAxis(value); !ok {
				return fmt.Errorf(`%q is not a direction; use a value such as "to right", "to top left" or "45deg"`, value)
			}
			return nil
		}
		if _, ok := parseAngle(value); !ok {
			return fmt.Errorf(`%q is not an angle; use a value such as "45deg" or ".25turn"`, value)
		}
		return nil
	}
	_, _, err := radialShape(value)
	return err
}

func parseStop(value string) (BackgroundStop, error) {
	parts := fieldsOutside(value)
	if len(parts) == 0 || len(parts) > 2 {
		return BackgroundStop{}, fmt.Errorf(`%q is not a stop; use a color and a percentage, such as "#ff0000 25%%"`, strings.TrimSpace(value))
	}
	if problem := colorProblem(parts[0]); problem != "" {
		return BackgroundStop{}, errors.New(problem)
	}
	stop := BackgroundStop{Color: parts[0]}
	if len(parts) == 2 {
		if _, ok := parseStopPosition(parts[1]); !ok {
			return BackgroundStop{}, fmt.Errorf(`%q is not a stop position; use a percentage from 0%% to 100%%, such as "25%%"`, parts[1])
		}
		stop.Position = parts[1]
	}
	return stop, nil
}

func parseStopPosition(value string) (float64, bool) {
	number, ok := strings.CutSuffix(value, "%")
	if !ok {
		return 0, false
	}
	n, err := strconv.ParseFloat(number, 64)
	if err != nil || n < 0 || n > 100 {
		return 0, false
	}
	return n / 100, true
}

// angleUnit reports the turn fraction per unit of a CSS angle, and whether value has
// one of the units.
func angleUnit(value string) (float64, bool) {
	for _, unit := range []struct {
		suffix string
		degree float64
	}{{"deg", 1}, {"grad", .9}, {"rad", 180 / math.Pi}, {"turn", 360}} {
		if strings.HasSuffix(value, unit.suffix) {
			return unit.degree, true
		}
	}
	return 0, false
}

func parseAngle(value string) (float64, bool) {
	degree, ok := angleUnit(value)
	if !ok {
		return 0, false
	}
	number := strings.TrimRight(value, "abcdefghijklmnopqrstuvwxyz")
	n, err := strconv.ParseFloat(number, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, false
	}
	return n * degree, true
}

// sideAxis is where a to-side or to-corner gradient runs in normalised box
// coordinates. A corner is CSS's magic corner: normalised, the stops stay square to
// the diagonal, which is what puts the middle stop through the other two corners.
func sideAxis(value string) ([4]float64, bool) {
	sides := strings.Fields(strings.TrimPrefix(value, "to "))
	if len(sides) == 0 || len(sides) > 2 {
		return [4]float64{}, false
	}
	axis := [4]float64{.5, .5, .5, .5}
	across, down := false, false
	for _, side := range sides {
		switch side {
		case "left":
			axis[0], axis[2] = 1, 0
			across = true
		case "right":
			axis[0], axis[2] = 0, 1
			across = true
		case "top":
			axis[1], axis[3] = 1, 0
			down = true
		case "bottom":
			axis[1], axis[3] = 0, 1
			down = true
		default:
			return [4]float64{}, false
		}
	}
	if len(sides) == 2 && !(across && down) {
		return [4]float64{}, false
	}
	return axis, true
}

// radialShape reads what comes before a radial gradient's stops: whether it is a
// circle, and its centre.
func radialShape(value string) (circle bool, center [2]float64, err error) {
	center = [2]float64{.5, .5}
	shape, position, positioned := strings.Cut(" "+value+" ", " at ")
	for _, word := range strings.Fields(shape) {
		switch word {
		case "circle":
			circle = true
		case "ellipse", "farthest-corner":
		default:
			return false, center, fmt.Errorf(`%q is not a shape the renderer can draw; use circle or ellipse, with "at" and a position, such as "circle at 25%% 75%%"`, value)
		}
	}
	if positioned {
		x, y, ok := parsePosition(position)
		if !ok {
			return false, center, fmt.Errorf(`%q is not a position; use percentages or keywords, such as "at 25%% 75%%" or "at top left"`, strings.TrimSpace(position))
		}
		center = [2]float64{x, y}
	}
	return circle, center, nil
}

// parsePosition reads a CSS position: one or two percentages or keywords, x before y
// unless keywords say otherwise. A missing second value is centred, as it is in CSS.
func parsePosition(value string) (x, y float64, ok bool) {
	parts := strings.Fields(value)
	if len(parts) == 0 || len(parts) > 2 {
		return 0, 0, false
	}
	horizontal := func(word string) bool { return word == "left" || word == "right" }
	vertical := func(word string) bool { return word == "top" || word == "bottom" }
	if len(parts) == 1 {
		if vertical(parts[0]) {
			parts = []string{"center", parts[0]}
		} else {
			parts = append(parts, "center")
		}
	}
	if vertical(parts[0]) || horizontal(parts[1]) {
		parts[0], parts[1] = parts[1], parts[0]
	}
	if vertical(parts[0]) || horizontal(parts[1]) {
		return 0, 0, false
	}
	x, xok := positionValue(parts[0])
	y, yok := positionValue(parts[1])
	return x, y, xok && yok
}

func positionValue(word string) (float64, bool) {
	switch word {
	case "left", "top":
		return 0, true
	case "center":
		return .5, true
	case "right", "bottom":
		return 1, true
	}
	return parseStopPosition(word)
}

// String writes the value back: what ParseBackground read, with its spacing tidied
// and url quoted only where it has to be. ParseBackground reads the result.
func (b Background) String() string {
	var last []string
	if b.Color != "" {
		last = append(last, b.Color)
	}
	if b.Gradient != nil {
		last = append(last, b.Gradient.String())
	} else if b.Image != "" {
		last = append(last, formatURL(b.Image))
		return strings.Join(last, " ")
	}
	text := strings.Join(last, " ")
	if b.Image != "" {
		return formatURL(b.Image) + ", " + text
	}
	return text
}

func formatURL(source string) string {
	if strings.ContainsAny(source, " ()'\"") && !strings.HasPrefix(source, "data:") {
		return `url("` + source + `")`
	}
	return "url(" + source + ")"
}

// String writes the gradient as CSS.
func (g *BackgroundGradient) String() string {
	parts := make([]string, 0, len(g.Stops)+1)
	if g.Direction != "" {
		parts = append(parts, g.Direction)
	}
	for _, stop := range g.Stops {
		text := stop.Color
		if stop.Position != "" {
			text += " " + stop.Position
		}
		parts = append(parts, text)
	}
	name := "linear-gradient("
	if g.Radial {
		name = "radial-gradient("
	}
	return name + strings.Join(parts, ", ") + ")"
}

// BackgroundPaint is what a parsed background draws, apart from its image, which a
// view loads through its project's resolver: theme colours stay theme colours.
func BackgroundPaint(parsed Background) fluidui.Paint {
	var paint fluidui.Paint
	if parsed.Color != "" {
		setPaintColor(&paint, parsed.Color, fluidui.Theme{})
	}
	if parsed.Gradient != nil {
		paint.Gradient = parsed.Gradient.paint()
	}
	return paint
}

// paint is the gradient as the toolkit draws it.
func (g *BackgroundGradient) paint() *fluidui.Gradient {
	colors := make([]color.Color, len(g.Stops))
	for i, stop := range g.Stops {
		colors[i] = paintColor(stop.Color)
		if stop.Position != "" {
			offset, _ := parseStopPosition(stop.Position)
			colors[i] = fluidui.Stop(offset, colors[i])
		}
	}
	if g.Radial {
		return radialPaint(g.Direction, colors)
	}
	angle := 180.
	if g.Direction != "" {
		if strings.HasPrefix(g.Direction, "to ") {
			axis, _ := sideAxis(g.Direction)
			gradient := fluidui.LinearFill(0, colors...).Gradient
			gradient.Kind, gradient.X0, gradient.Y0, gradient.X1, gradient.Y1 = fluidui.LinearGradient, axis[0], axis[1], axis[2], axis[3]
			return gradient
		}
		angle, _ = parseAngle(g.Direction)
	}
	return fluidui.LinearFill(angle, colors...).Gradient
}

func radialPaint(direction string, colors []color.Color) *fluidui.Gradient {
	circle, center, _ := radialShape(direction)
	gradient := fluidui.RadialFill(colors...).Gradient
	gradient.X0, gradient.Y0 = center[0], center[1]
	if circle {
		gradient.Kind, gradient.X1, gradient.Y1 = fluidui.CircleGradient, 1, 0
		return gradient
	}
	// farthest-corner keeps farthest-side's proportions, and reaches the corner at √2.
	gradient.X1 = max(center[0], 1-center[0]) * math.Sqrt2
	gradient.Y1 = max(center[1], 1-center[1]) * math.Sqrt2
	return gradient
}

// themeColors are the view tokens that follow the theme. They are named for what
// they colour: three backgrounds, two inks, and the accent, border and danger
// colours. --w-muted is an ink, the quieter text colour, as a text's muted property
// draws it, and --w-muted-foreground says so in the theme's own words; the muted
// background, the theme's Muted, is --w-surface-2.
var themeColors = map[string]fluidui.ThemeColor{"--w-bg": fluidui.ColorBackground, "--w-surface": fluidui.ColorCard, "--w-surface-2": fluidui.ColorMuted,
	"--w-text": fluidui.ColorForeground, "--w-muted": fluidui.ColorMutedForeground, "--w-muted-foreground": fluidui.ColorMutedForeground,
	"--w-accent": fluidui.ColorPrimary, "--w-border": fluidui.ColorBorder, "--w-danger": fluidui.ColorDestructive}

// ColorToken is a theme colour a view can use in any colour: Token as it is written,
// Use what it colours, and Theme the colour of the theme it is.
type ColorToken struct {
	Token string `json:"token"`
	Use   string `json:"use"`
	Theme string `json:"theme"`
}

// colorTokens are themeColors in the order a person reads them, with what each is for.
var colorTokens = []ColorToken{
	{"var(--w-bg)", "background: the page", "background"},
	{"var(--w-surface)", "background: a card or panel", "card"},
	{"var(--w-surface-2)", "background: a quieter panel, the muted background", "muted"},
	{"var(--w-text)", "text", "foreground"},
	{"var(--w-muted)", "text: the quieter text a text's muted property draws; not a background", "mutedForeground"},
	{"var(--w-muted-foreground)", "text: the same as var(--w-muted)", "mutedForeground"},
	{"var(--w-accent)", "the brand colour: filled buttons, selection and focus", "primary"},
	{"var(--w-border)", "borders and rules", "border"},
	{"var(--w-danger)", "errors and what cannot be undone", "destructive"},
}

// ColorTokens lists the theme colours a view can use in any colour. Each follows a
// change of theme, skin or appearance at once, from the file, a row or a binding.
func ColorTokens() []ColorToken { return slices.Clone(colorTokens) }

// colorProblem says why a value is not a colour, naming the tokens when it asks for
// one that is not there.
func colorProblem(value string) string {
	if _, ok := parseColor(value, fluidui.Theme{}); ok {
		return ""
	}
	if lower := strings.ToLower(strings.TrimSpace(value)); strings.HasPrefix(lower, "var(") {
		names := make([]string, len(colorTokens))
		for i, token := range colorTokens {
			names[i] = token.Token
		}
		return fmt.Sprintf("%q is not a theme colour; use %s", value, strings.Join(names, ", "))
	}
	return fmt.Sprintf("%q is not a colour; use #rrggbb, rgb(...), a colour name or var(--w-accent)", value)
}

// mutedBackgroundNote says what to use where a background asks for --w-muted, the
// muted text colour, which is a background that does not stand apart from its text.
func mutedBackgroundNote(key, value string) string {
	if key != "background" && key != "background-color" {
		return ""
	}
	for rest := strings.ToLower(value); ; {
		_, after, found := strings.Cut(rest, "var(")
		if !found {
			return ""
		}
		token, _, _ := strings.Cut(after, ")")
		if token, _, _ = strings.Cut(token, ","); strings.TrimSpace(token) == "--w-muted" {
			return "var(--w-muted) is the muted text colour; for a muted background use var(--w-surface-2)"
		}
		rest = after
	}
}

// themeToken finds the theme colour a var(...) value names.
func themeToken(value string) (fluidui.ThemeColor, bool) {
	value = strings.TrimSpace(strings.ToLower(value))
	if !strings.HasPrefix(value, "var(") || !strings.HasSuffix(value, ")") {
		return 0, false
	}
	token, _, _ := strings.Cut(value[4:len(value)-1], ",")
	theme, ok := themeColors[strings.TrimSpace(token)]
	return theme, ok
}

// paintColor is a value as a paint holds it: a theme colour stays one, so that it
// follows the theme. The value has been validated.
func paintColor(value string) color.Color {
	if theme, ok := themeToken(value); ok {
		return theme
	}
	ink, _ := parseColor(value, fluidui.Theme{})
	return ink
}

// setPaintColor gives a paint a colour, in place of the one it had. A theme colour is
// held as one and drawn from the theme of the moment, with its value in theme in Color
// for what reads the compiled widget.
func setPaintColor(p *fluidui.Paint, value string, theme fluidui.Theme) {
	ink, ok := parseColor(value, theme)
	if !ok {
		return
	}
	p.Color, p.Theme = ink, 0
	if token, themed := themeToken(value); themed {
		p.Theme = token
	}
}

// imagePaint reads the properties beside a background that say how its image sits.
// They start where CSS does: at natural size, from the top left, repeating.
func imagePaint(bitmap *fluidui.Bitmap, style map[string]string) *fluidui.ImagePaint {
	image := &fluidui.ImagePaint{Bitmap: bitmap, Fit: fluidui.ImageNone, Repeat: fluidui.Repeat}
	switch normalWords(style["background-size"]) {
	case "cover":
		image.Fit = fluidui.ImageCover
	case "contain":
		image.Fit = fluidui.ImageContain
	case "100% 100%":
		image.Fit = fluidui.ImageFill
	}
	switch style["background-repeat"] {
	case "no-repeat":
		image.Repeat = fluidui.NoRepeat
	case "repeat-x":
		image.Repeat = fluidui.RepeatX
	case "repeat-y":
		image.Repeat = fluidui.RepeatY
	}
	if value := style["background-position"]; value != "" {
		image.X, image.Y, _ = parsePosition(value)
	}
	return image
}

func normalWords(value string) string { return strings.Join(strings.Fields(value), " ") }

// backgroundProblem also reports a gradient or image on a control. A control paints
// its own fill over its surface, so it would be accepted and never seen.
func backgroundProblem(typeName, value string) string {
	parsed, err := ParseBackground(value)
	if err != nil {
		return err.Error()
	}
	if (parsed.Gradient != nil || parsed.Image != "") && paintsOverBackground(typeName) {
		return fmt.Sprintf("%q is not a colour; a %s fills itself and takes a colour, so put a gradient or image on a container around it", value, typeName)
	}
	return ""
}

// FillsItself reports a component whose background can only be a colour, because it
// paints all of itself: a gradient or image is for the container around it.
func FillsItself(typeName string) bool { return paintsOverBackground(typeName) }

func paintsOverBackground(typeName string) bool {
	spec, known := componentByType[typeName]
	if !known || spec.Container {
		return false
	}
	return !slices.Contains([]string{"text", "heading", "label", "code", "image"}, typeName)
}

func backgroundSizeProblem(value string) string {
	if slices.Contains([]string{"auto", "auto auto", "cover", "contain", "100% 100%"}, normalWords(value)) {
		return ""
	}
	return fmt.Sprintf(`%q is not a background size; use auto, cover, contain or "100%% 100%%"`, value)
}

func backgroundPositionProblem(value string) string {
	if _, _, ok := parsePosition(value); !ok {
		return fmt.Sprintf(`%q is not a position; use percentages or keywords, such as "50%% 25%%" or "top left"`, value)
	}
	return ""
}

// splitOutside splits value at sep, leaving what is inside parentheses or quotes whole.
func splitOutside(value string, sep rune) []string {
	var parts []string
	start, depth := 0, 0
	quote := rune(0)
	for i, ch := range value {
		switch {
		case quote != 0:
			if ch == quote {
				quote = 0
			}
		case ch == '"' || ch == '\'':
			quote = ch
		case ch == '(':
			depth++
		case ch == ')':
			depth--
		case ch == sep && depth == 0:
			parts = append(parts, value[start:i])
			start = i + len(string(ch))
		}
	}
	return append(parts, value[start:])
}

// fieldsOutside splits value at spaces, leaving what is inside parentheses or quotes
// whole.
func fieldsOutside(value string) []string {
	var parts []string
	for _, part := range splitOutside(strings.Join(strings.Fields(value), " "), ' ') {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return parts
}
