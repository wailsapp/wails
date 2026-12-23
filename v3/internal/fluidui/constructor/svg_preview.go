package constructor

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// An SVG file previews as a picture of its shapes: paths, rectangles, circles,
// ellipses, lines and polygons, filled and stroked in flat colour, through groups and
// their transforms. Gradients, text, masks and filters are left out, which is enough
// for the icons and logos a project keeps.

const svgPreviewLongest = 512 // pixels on the picture's longer side

type svgStyle struct {
	fill, stroke         color.NRGBA
	fillNone, strokeNone bool
	strokeWidth          float64
	opacity              float64
	evenOdd              bool
	matrix               fluidui.VectorMatrix
}

// renderSVG draws an SVG document as a bitmap, and says its view's size.
func renderSVG(data []byte, ink color.NRGBA) (*fluidui.Bitmap, float64, float64, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = false
	base := svgStyle{fill: color.NRGBA{A: 255}, strokeNone: true, strokeWidth: 1, opacity: 1, matrix: fluidui.VectorMatrix{1, 0, 0, 1, 0, 0}}
	stack := []svgStyle{base}
	var layers []fluidui.VectorLayer
	var view fluidui.Rect
	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}
		switch t := token.(type) {
		case xml.StartElement:
			attrs := svgAttributes(t)
			style := applySVGStyle(stack[len(stack)-1], attrs, ink)
			stack = append(stack, style)
			switch t.Name.Local {
			case "svg":
				if view.W == 0 {
					view = svgView(attrs)
				}
			case "defs", "clipPath", "mask", "pattern", "symbol", "linearGradient", "radialGradient", "filter":
				// Not drawn where they are written.
				if err := decoder.Skip(); err != nil {
					return nil, 0, 0, err
				}
				stack = stack[:len(stack)-1]
				continue
			}
			data := svgShape(t.Name.Local, attrs)
			if data == "" {
				continue
			}
			path, err := fluidui.ParseVectorPath(withoutArcs(data))
			if err != nil {
				continue // a shape it cannot read is left out, not the whole picture
			}
			path = path.Transform(style.matrix)
			if !style.fillNone {
				layers = append(layers, fluidui.VectorLayer{Path: path, Color: faded(style.fill, style.opacity), EvenOdd: style.evenOdd})
			}
			if !style.strokeNone && style.strokeWidth > 0 {
				scale := math.Sqrt(math.Abs(style.matrix[0]*style.matrix[3] - style.matrix[1]*style.matrix[2]))
				if stroke, ok := strokeOutline(path, style.strokeWidth*max(scale, 1e-6)); ok {
					layers = append(layers, fluidui.VectorLayer{Path: stroke, Color: faded(style.stroke, style.opacity)})
				}
			}
		case xml.EndElement:
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	if view.W <= 0 || view.H <= 0 {
		return nil, 0, 0, fmt.Errorf("the SVG gives no size or viewBox")
	}
	scale := svgPreviewLongest / max(view.W, view.H)
	width, height := max(1, int(math.Round(view.W*scale))), max(1, int(math.Round(view.H*scale)))
	if len(layers) == 0 {
		return nil, 0, 0, fmt.Errorf("the SVG has no shapes this preview draws")
	}
	bitmap, err := fluidui.RasterizeVector(width, height, view, 0, layers...)
	return bitmap, view.W, view.H, err
}

func svgAttributes(t xml.StartElement) map[string]string {
	attrs := map[string]string{}
	for _, a := range t.Attr {
		attrs[a.Name.Local] = strings.TrimSpace(a.Value)
	}
	// style="fill: red; stroke-width: 2" says the same as attributes, and wins.
	for _, rule := range strings.Split(attrs["style"], ";") {
		if name, value, ok := strings.Cut(rule, ":"); ok {
			attrs[strings.TrimSpace(name)] = strings.TrimSpace(value)
		}
	}
	return attrs
}

func applySVGStyle(parent svgStyle, attrs map[string]string, ink color.NRGBA) svgStyle {
	style := parent
	if value, ok := attrs["fill"]; ok {
		style.fill, style.fillNone = svgColor(value, parent.fill, ink)
	}
	if value, ok := attrs["stroke"]; ok {
		style.stroke, style.strokeNone = svgColor(value, parent.stroke, ink)
	}
	if value, err := strconv.ParseFloat(strings.TrimSuffix(attrs["stroke-width"], "px"), 64); err == nil {
		style.strokeWidth = value
	}
	if value, err := strconv.ParseFloat(attrs["opacity"], 64); err == nil {
		style.opacity *= value
	}
	if value, err := strconv.ParseFloat(attrs["fill-opacity"], 64); err == nil && !style.fillNone {
		style.fill.A = uint8(float64(style.fill.A) * value)
	}
	if value, err := strconv.ParseFloat(attrs["stroke-opacity"], 64); err == nil && !style.strokeNone {
		style.stroke.A = uint8(float64(style.stroke.A) * value)
	}
	if rule, ok := attrs["fill-rule"]; ok {
		style.evenOdd = rule == "evenodd"
	}
	if transform, ok := attrs["transform"]; ok {
		style.matrix = multiply(parent.matrix, svgTransform(transform))
	}
	return style
}

func faded(c color.NRGBA, opacity float64) color.NRGBA {
	c.A = uint8(float64(c.A) * min(1, max(0, opacity)))
	return c
}

func svgView(attrs map[string]string) fluidui.Rect {
	if box := svgNumbers(attrs["viewBox"]); len(box) == 4 && box[2] > 0 && box[3] > 0 {
		return fluidui.Rect{X: box[0], Y: box[1], W: box[2], H: box[3]}
	}
	width, _ := strconv.ParseFloat(strings.TrimSuffix(attrs["width"], "px"), 64)
	height, _ := strconv.ParseFloat(strings.TrimSuffix(attrs["height"], "px"), 64)
	return fluidui.Rect{W: width, H: height}
}

// svgShape writes a basic shape as path data.
func svgShape(name string, attrs map[string]string) string {
	num := func(key string) float64 {
		value, _ := strconv.ParseFloat(strings.TrimSuffix(attrs[key], "px"), 64)
		return value
	}
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	ellipse := func(cx, cy, rx, ry float64) string {
		if rx <= 0 || ry <= 0 {
			return ""
		}
		return fmt.Sprintf("M%s %sA%s %s 0 1 0 %s %sA%s %s 0 1 0 %s %sZ", f(cx-rx), f(cy), f(rx), f(ry), f(cx+rx), f(cy), f(rx), f(ry), f(cx-rx), f(cy))
	}
	switch name {
	case "path":
		return attrs["d"]
	case "rect":
		x, y, w, h := num("x"), num("y"), num("width"), num("height")
		if w <= 0 || h <= 0 {
			return ""
		}
		rx, ry := num("rx"), num("ry")
		if rx == 0 {
			rx = ry
		}
		if ry == 0 {
			ry = rx
		}
		rx, ry = min(rx, w/2), min(ry, h/2)
		if rx <= 0 {
			return fmt.Sprintf("M%s %sH%sV%sH%sZ", f(x), f(y), f(x+w), f(y+h), f(x))
		}
		return fmt.Sprintf("M%s %sH%sA%s %s 0 0 1 %s %sV%sA%s %s 0 0 1 %s %sH%sA%s %s 0 0 1 %s %sV%sA%s %s 0 0 1 %s %sZ",
			f(x+rx), f(y), f(x+w-rx), f(rx), f(ry), f(x+w), f(y+ry), f(y+h-ry), f(rx), f(ry), f(x+w-rx), f(y+h), f(x+rx), f(rx), f(ry), f(x), f(y+h-ry), f(y+ry), f(rx), f(ry), f(x+rx), f(y))
	case "circle":
		return ellipse(num("cx"), num("cy"), num("r"), num("r"))
	case "ellipse":
		return ellipse(num("cx"), num("cy"), num("rx"), num("ry"))
	case "line":
		return fmt.Sprintf("M%s %sL%s %s", f(num("x1")), f(num("y1")), f(num("x2")), f(num("y2")))
	case "polyline", "polygon":
		points := svgNumbers(attrs["points"])
		if len(points) < 4 {
			return ""
		}
		var b strings.Builder
		for i := 0; i+1 < len(points); i += 2 {
			if i == 0 {
				b.WriteString("M")
			} else {
				b.WriteString("L")
			}
			b.WriteString(f(points[i]) + " " + f(points[i+1]))
		}
		if name == "polygon" {
			b.WriteString("Z")
		}
		return b.String()
	}
	return ""
}

func svgNumbers(text string) []float64 {
	var numbers []float64
	for _, field := range strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' || r == '\n' || r == '\r' }) {
		if value, err := strconv.ParseFloat(field, 64); err == nil {
			numbers = append(numbers, value)
		}
	}
	return numbers
}

func svgColor(value string, inherited, ink color.NRGBA) (color.NRGBA, bool) {
	value = strings.ToLower(strings.TrimSpace(value))
	switch {
	case value == "none" || value == "transparent":
		return color.NRGBA{}, true
	case value == "currentcolor":
		return ink, false
	case value == "inherit":
		return inherited, false
	case strings.HasPrefix(value, "url("):
		return color.NRGBA{R: 128, G: 128, B: 128, A: 255}, false // a gradient: shown as its shape
	case strings.HasPrefix(value, "#"):
		hex := value[1:]
		if len(hex) == 3 || len(hex) == 4 {
			var b strings.Builder
			for _, r := range hex {
				b.WriteRune(r)
				b.WriteRune(r)
			}
			hex = b.String()
		}
		if len(hex) == 6 {
			hex += "ff"
		}
		if n, err := strconv.ParseUint(hex, 16, 32); err == nil && len(hex) == 8 {
			return color.NRGBA{R: uint8(n >> 24), G: uint8(n >> 16), B: uint8(n >> 8), A: uint8(n)}, false
		}
	case strings.HasPrefix(value, "rgb"):
		inner := value[strings.Index(value, "(")+1 : max(strings.Index(value, "("), strings.LastIndex(value, ")"))]
		parts := svgNumbers(strings.ReplaceAll(inner, "%", ""))
		if len(parts) >= 3 {
			c := color.NRGBA{R: uint8(parts[0]), G: uint8(parts[1]), B: uint8(parts[2]), A: 255}
			if len(parts) >= 4 {
				c.A = uint8(min(1, parts[3]) * 255)
			}
			return c, false
		}
	}
	if c, ok := svgNamed[value]; ok {
		return c, false
	}
	return color.NRGBA{A: 255}, false
}

var svgNamed = map[string]color.NRGBA{
	"black": {A: 255}, "white": {R: 255, G: 255, B: 255, A: 255}, "red": {R: 255, A: 255}, "green": {G: 128, A: 255},
	"blue": {B: 255, A: 255}, "yellow": {R: 255, G: 255, A: 255}, "orange": {R: 255, G: 165, A: 255}, "purple": {R: 128, B: 128, A: 255},
	"gray": {R: 128, G: 128, B: 128, A: 255}, "grey": {R: 128, G: 128, B: 128, A: 255}, "silver": {R: 192, G: 192, B: 192, A: 255},
	"navy": {B: 128, A: 255}, "teal": {G: 128, B: 128, A: 255}, "maroon": {R: 128, A: 255}, "lime": {G: 255, A: 255},
	"aqua": {G: 255, B: 255, A: 255}, "cyan": {G: 255, B: 255, A: 255}, "fuchsia": {R: 255, B: 255, A: 255}, "magenta": {R: 255, B: 255, A: 255},
}

// svgTransform reads translate, scale, rotate, skewX, skewY and matrix, in order.
func svgTransform(text string) fluidui.VectorMatrix {
	m := fluidui.VectorMatrix{1, 0, 0, 1, 0, 0}
	for text = strings.TrimSpace(text); text != ""; {
		open, end := strings.Index(text, "("), strings.Index(text, ")")
		if open < 0 || end < open {
			break
		}
		name, args := strings.TrimSpace(strings.Trim(text[:open], ", ")), svgNumbers(text[open+1:end])
		text = strings.TrimSpace(text[end+1:])
		arg := func(i int, otherwise float64) float64 {
			if i < len(args) {
				return args[i]
			}
			return otherwise
		}
		var step fluidui.VectorMatrix
		switch name {
		case "translate":
			step = fluidui.VectorMatrix{1, 0, 0, 1, arg(0, 0), arg(1, 0)}
		case "scale":
			sx := arg(0, 1)
			step = fluidui.VectorMatrix{sx, 0, 0, arg(1, sx), 0, 0}
		case "rotate":
			a := arg(0, 0) * math.Pi / 180
			cx, cy := arg(1, 0), arg(2, 0)
			step = multiply(multiply(fluidui.VectorMatrix{1, 0, 0, 1, cx, cy}, fluidui.VectorMatrix{math.Cos(a), math.Sin(a), -math.Sin(a), math.Cos(a), 0, 0}), fluidui.VectorMatrix{1, 0, 0, 1, -cx, -cy})
		case "skewX":
			step = fluidui.VectorMatrix{1, 0, math.Tan(arg(0, 0) * math.Pi / 180), 1, 0, 0}
		case "skewY":
			step = fluidui.VectorMatrix{1, math.Tan(arg(0, 0) * math.Pi / 180), 0, 1, 0, 0}
		case "matrix":
			if len(args) == 6 {
				step = fluidui.VectorMatrix{args[0], args[1], args[2], args[3], args[4], args[5]}
			}
		default:
			continue
		}
		m = multiply(m, step)
	}
	return m
}

// multiply is a then b: the transform that does b first, as SVG nests them.
func multiply(a, b fluidui.VectorMatrix) fluidui.VectorMatrix {
	return fluidui.VectorMatrix{
		a[0]*b[0] + a[2]*b[1], a[1]*b[0] + a[3]*b[1],
		a[0]*b[2] + a[2]*b[3], a[1]*b[2] + a[3]*b[3],
		a[0]*b[4] + a[2]*b[5] + a[4], a[1]*b[4] + a[3]*b[5] + a[5],
	}
}

// strokeOutline is a line of width drawn along a path, as shapes to fill: a band for
// each straight piece and a disc at each corner, which a nonzero fill joins into one.
func strokeOutline(path fluidui.VectorPath, width float64) (fluidui.VectorPath, bool) {
	half := width / 2
	var b strings.Builder
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', 3, 64) }
	// Every piece runs the same way round, so where pieces overlap a nonzero fill adds
	// them up rather than cancelling one with the other.
	polygon := func(points [][2]float64) {
		area := 0.
		for i, p := range points {
			q := points[(i+1)%len(points)]
			area += p[0]*q[1] - q[0]*p[1]
		}
		if area < 0 {
			for i, j := 0, len(points)-1; i < j; i, j = i+1, j-1 {
				points[i], points[j] = points[j], points[i]
			}
		}
		for i, p := range points {
			if i == 0 {
				b.WriteString("M")
			} else {
				b.WriteString("L")
			}
			b.WriteString(f(p[0]) + " " + f(p[1]))
		}
		b.WriteString("Z")
	}
	disc := func(x, y float64) {
		points := make([][2]float64, 16)
		for i := range points {
			a := float64(i) * math.Pi / 8
			points[i] = [2]float64{x + half*math.Cos(a), y + half*math.Sin(a)}
		}
		polygon(points)
	}
	for _, stretch := range path.Portion(0, 1) {
		for i, point := range stretch {
			disc(point[0], point[1])
			if i == 0 {
				continue
			}
			from := stretch[i-1]
			dx, dy := point[0]-from[0], point[1]-from[1]
			length := math.Hypot(dx, dy)
			if length == 0 {
				continue
			}
			nx, ny := -dy/length*half, dx/length*half
			polygon([][2]float64{{from[0] + nx, from[1] + ny}, {point[0] + nx, point[1] + ny}, {point[0] - nx, point[1] - ny}, {from[0] - nx, from[1] - ny}})
		}
	}
	if b.Len() == 0 {
		return fluidui.VectorPath{}, false
	}
	outline, err := fluidui.ParseVectorPath(b.String())
	return outline, err == nil
}

// withoutArcs rewrites path data's arcs as cubic curves, which ParseVectorPath reads.
// Everything else is passed on as written, made absolute where an arc needs it.
func withoutArcs(data string) string {
	if !strings.ContainsAny(data, "Aa") {
		return data
	}
	tokens := pathTokens(data)
	var out strings.Builder
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	var x, y, startX, startY float64
	var command byte
	i := 0
	number := func() (float64, bool) {
		if i < len(tokens) && !tokens[i].command {
			i++
			return tokens[i-1].value, true
		}
		return 0, false
	}
	// Every other command is copied with its numbers made absolute, so the arcs know
	// where they start.
	for i < len(tokens) {
		if tokens[i].command {
			command = tokens[i].letter
			i++
		}
		relative := command >= 'a' && command <= 'z'
		upper := command &^ 0x20
		ox, oy := 0., 0.
		if relative {
			ox, oy = x, y
		}
		switch upper {
		case 'Z':
			out.WriteString("Z")
			x, y = startX, startY
			continue
		case 'M', 'L', 'T':
			px, ok1 := number()
			py, ok2 := number()
			if !ok1 || !ok2 {
				return data
			}
			x, y = ox+px, oy+py
			letter := string(upper)
			if upper == 'M' {
				startX, startY = x, y
				command = map[bool]byte{true: 'l', false: 'L'}[relative] // what follows an M is a line
			}
			out.WriteString(letter + f(x) + " " + f(y))
		case 'H':
			px, ok := number()
			if !ok {
				return data
			}
			x = ox + px
			out.WriteString("L" + f(x) + " " + f(y))
		case 'V':
			py, ok := number()
			if !ok {
				return data
			}
			y = oy + py
			out.WriteString("L" + f(x) + " " + f(y))
		case 'C', 'S', 'Q':
			count := map[byte]int{'C': 3, 'S': 2, 'Q': 2}[upper]
			out.WriteString(string(upper))
			for p := range count {
				px, ok1 := number()
				py, ok2 := number()
				if !ok1 || !ok2 {
					return data
				}
				if p > 0 {
					out.WriteString(" ")
				}
				out.WriteString(f(ox+px) + " " + f(oy+py))
				if p == count-1 {
					x, y = ox+px, oy+py
				}
			}
		case 'A':
			values := make([]float64, 7)
			for k := range values {
				v, ok := number()
				if !ok {
					return data
				}
				values[k] = v
			}
			ex, ey := ox+values[5], oy+values[6]
			for _, curve := range arcCurves(x, y, values[0], values[1], values[2], values[3] != 0, values[4] != 0, ex, ey) {
				out.WriteString("C" + f(curve[0]) + " " + f(curve[1]) + " " + f(curve[2]) + " " + f(curve[3]) + " " + f(curve[4]) + " " + f(curve[5]))
			}
			x, y = ex, ey
		default:
			return data
		}
	}
	return out.String()
}

type pathToken struct {
	command bool
	letter  byte
	value   float64
}

func pathTokens(data string) []pathToken {
	var tokens []pathToken
	for at := 0; at < len(data); {
		c := data[at]
		switch {
		case c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z':
			if c != 'e' && c != 'E' {
				tokens = append(tokens, pathToken{command: true, letter: c})
				at++
				continue
			}
			at++
		case c == '-' || c == '+' || c == '.' || c >= '0' && c <= '9':
			end := at + 1
			dot := c == '.'
			for end < len(data) {
				d := data[end]
				switch {
				case d >= '0' && d <= '9':
				case d == '.' && !dot:
					dot = true
				case (d == 'e' || d == 'E') && end+1 < len(data):
					end++
					if data[end] == '-' || data[end] == '+' {
						end++
					}
					continue
				default:
					goto done
				}
				end++
			}
		done:
			value, _ := strconv.ParseFloat(data[at:end], 64)
			tokens = append(tokens, pathToken{value: value})
			at = end
		default:
			at++
		}
	}
	return tokens
}

// arcCurves is an elliptical arc as cubic Béziers, each [c1x c1y c2x c2y x y], by the
// conversion SVG's implementation notes give.
func arcCurves(x1, y1, rx, ry, angle float64, large, sweep bool, x2, y2 float64) [][6]float64 {
	if rx == 0 || ry == 0 || x1 == x2 && y1 == y2 {
		return [][6]float64{{x1, y1, x2, y2, x2, y2}}
	}
	rx, ry = math.Abs(rx), math.Abs(ry)
	phi := angle * math.Pi / 180
	cos, sin := math.Cos(phi), math.Sin(phi)
	dx, dy := (x1-x2)/2, (y1-y2)/2
	px, py := cos*dx+sin*dy, -sin*dx+cos*dy
	if lambda := px*px/(rx*rx) + py*py/(ry*ry); lambda > 1 {
		rx, ry = rx*math.Sqrt(lambda), ry*math.Sqrt(lambda)
	}
	num := rx*rx*ry*ry - rx*rx*py*py - ry*ry*px*px
	den := rx*rx*py*py + ry*ry*px*px
	factor := math.Sqrt(max(0, num/den))
	if large == sweep {
		factor = -factor
	}
	cxp, cyp := factor*rx*py/ry, -factor*ry*px/rx
	cx, cy := cos*cxp-sin*cyp+(x1+x2)/2, sin*cxp+cos*cyp+(y1+y2)/2
	vector := func(ux, uy, vx, vy float64) float64 {
		a := math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy)
		return a
	}
	start := vector(1, 0, (px-cxp)/rx, (py-cyp)/ry)
	delta := vector((px-cxp)/rx, (py-cyp)/ry, (-px-cxp)/rx, (-py-cyp)/ry)
	if !sweep && delta > 0 {
		delta -= 2 * math.Pi
	} else if sweep && delta < 0 {
		delta += 2 * math.Pi
	}
	segments := int(math.Ceil(math.Abs(delta) / (math.Pi / 2)))
	step := delta / float64(segments)
	k := 4.0 / 3 * math.Tan(step/4)
	point := func(t float64) (float64, float64) {
		return cx + rx*math.Cos(t)*cos - ry*math.Sin(t)*sin, cy + rx*math.Cos(t)*sin + ry*math.Sin(t)*cos
	}
	derivative := func(t float64) (float64, float64) {
		return -rx*math.Sin(t)*cos - ry*math.Cos(t)*sin, -rx*math.Sin(t)*sin + ry*math.Cos(t)*cos
	}
	var curves [][6]float64
	t := start
	for range segments {
		ax, ay := point(t)
		bx, by := point(t + step)
		dax, day := derivative(t)
		dbx, dby := derivative(t + step)
		curves = append(curves, [6]float64{ax + k*dax, ay + k*day, bx - k*dbx, by - k*dby, bx, by})
		t += step
	}
	curves[len(curves)-1][4], curves[len(curves)-1][5] = x2, y2
	return curves
}
