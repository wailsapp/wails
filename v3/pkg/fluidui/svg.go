package fluidui

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"image/color"
	"io"
	"math"
	"strconv"
	"strings"
	"sync"
)

// An image can be an SVG, still or animated. It is read once into a document, and
// drawn by rasterising what does not move once for each size it is shown at, then
// compositing that each frame with what moves: opacity, translation and scale from
// CSS animations, strokes traced along their length, and wipes through a mask or a
// clip path. That keeps an animation to a few bitmaps and strokes a frame.
//
// What is read: svg, g, path, rect, circle, ellipse, line, polyline and polygon;
// linearGradient; clipPath; mask; filter with feGaussianBlur, feOffset and feMerge;
// presentation attributes and style attributes; and a <style> with classes, ids,
// @keyframes and a prefers-reduced-motion block. currentColor is the image's ink:
// the theme's foreground. Anything that would be drawn wrongly, such as a radial
// gradient or a rotating animation, is an error rather than a wrong picture.

// svgNode is one element.
type svgNode struct {
	tag, id  string
	classes  []string
	attrs    map[string]string
	parent   *svgNode
	children []*svgNode
	text     string
}

// svgDocument is a parsed SVG.
type svgDocument struct {
	view          Rect // the viewBox
	width, height float64
	root          *svgNode
	ids           map[string]*svgNode
	sheet         cssSheet

	mu     sync.Mutex
	scenes [2]*svgScene // as drawn normally, and with motion reduced
}

// DecodeSVG reads an SVG into a bitmap that draws as a vector at any size, and
// plays its CSS animations when an image shows it. Its Size is the SVG's width and
// height, or its viewBox's. Its Pixels are its finished picture at that size.
func DecodeSVG(data []byte) (*Bitmap, error) {
	doc, err := parseSVG(data)
	if err != nil {
		return nil, err
	}
	for _, reduced := range []bool{false, true} {
		if _, err := doc.scene(reduced); err != nil {
			return nil, err
		}
	}
	width, height := int(math.Ceil(doc.width)), int(math.Ceil(doc.height))
	if width <= 0 || height <= 0 || width > maxMarkdownImageSide || height > maxMarkdownImageSide ||
		int64(width)*int64(height) > maxMarkdownImagePixels {
		return nil, fmt.Errorf("svg: a size of %vx%v is more than 16 megapixels or 16384 pixels a side", doc.width, doc.height)
	}
	still, err := doc.rasterize(width, height, color.NRGBA{A: 255})
	if err != nil {
		return nil, err
	}
	still.svg = doc
	return still, nil
}

// isSVG reports whether data looks like an SVG document.
func isSVG(data []byte) bool {
	head := data[:min(len(data), 1024)]
	return bytes.Contains(head, []byte("<svg"))
}

func parseSVG(data []byte) (*svgDocument, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = false
	decoder.Entity = xml.HTMLEntity
	doc := &svgDocument{ids: map[string]*svgNode{}}
	var stack []*svgNode
	var styles strings.Builder
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("svg: %w", err)
		}
		switch t := token.(type) {
		case xml.StartElement:
			node := &svgNode{tag: t.Name.Local, attrs: map[string]string{}}
			for _, attr := range t.Attr {
				name := attr.Name.Local
				if attr.Name.Space == "xlink" || strings.HasSuffix(attr.Name.Space, "xlink") {
					name = "xlink:" + name
				}
				node.attrs[name] = attr.Value
			}
			node.id = node.attrs["id"]
			node.classes = strings.Fields(node.attrs["class"])
			if node.id != "" {
				doc.ids[node.id] = node
			}
			if len(stack) > 0 {
				node.parent = stack[len(stack)-1]
				node.parent.children = append(node.parent.children, node)
			} else if doc.root == nil {
				doc.root = node
			}
			stack = append(stack, node)
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			if len(stack) > 0 && stack[len(stack)-1].tag == "style" {
				styles.Write(t)
			}
		}
	}
	if doc.root == nil || doc.root.tag != "svg" {
		return nil, fmt.Errorf("svg: no <svg> element")
	}
	sheet, err := parseCSS(styles.String())
	if err != nil {
		return nil, fmt.Errorf("svg: style: %w", err)
	}
	doc.sheet = sheet
	if err := doc.measure(); err != nil {
		return nil, err
	}
	return doc, nil
}

// measure finds the document's viewBox and natural size.
func (d *svgDocument) measure() error {
	length := func(name string) float64 {
		v, err := svgLength(d.root.attrs[name], 0)
		if err != nil || strings.HasSuffix(d.root.attrs[name], "%") {
			return 0
		}
		return v
	}
	width, height := length("width"), length("height")
	if box := strings.Fields(strings.ReplaceAll(d.root.attrs["viewBox"], ",", " ")); len(box) == 4 {
		var n [4]float64
		for i, field := range box {
			v, err := strconv.ParseFloat(field, 64)
			if err != nil {
				return fmt.Errorf("svg: viewBox %q", d.root.attrs["viewBox"])
			}
			n[i] = v
		}
		d.view = Rect{X: n[0], Y: n[1], W: n[2], H: n[3]}
	} else {
		if width <= 0 || height <= 0 {
			return fmt.Errorf("svg: no viewBox and no size")
		}
		d.view = Rect{W: width, H: height}
	}
	if d.view.W <= 0 || d.view.H <= 0 {
		return fmt.Errorf("svg: an empty viewBox")
	}
	switch {
	case width > 0 && height > 0:
	case width > 0:
		height = width * d.view.H / d.view.W
	case height > 0:
		width = height * d.view.W / d.view.H
	default:
		width, height = d.view.W, d.view.H
	}
	d.width, d.height = width, height
	return nil
}

// svgLength reads a length in user units: a number, px, or a percentage of base.
func svgLength(v string, base float64) (float64, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, fmt.Errorf("an empty length")
	}
	if p, ok := strings.CutSuffix(v, "%"); ok {
		n, err := strconv.ParseFloat(p, 64)
		return n / 100 * base, err
	}
	v = strings.TrimSuffix(v, "px")
	return strconv.ParseFloat(v, 64)
}

// svgNumberOr reads an attribute as a length, or gives fallback.
func svgNumberOr(v string, base, fallback float64) float64 {
	if n, err := svgLength(v, base); err == nil {
		return n
	}
	return fallback
}

// --- Paint values ---

// svgPaint is a fill or a stroke.
type svgPaint struct {
	none     bool
	current  bool // currentColor: the image's ink
	color    color.NRGBA
	gradient *svgNode
}

func parseSVGPaint(v string, ids map[string]*svgNode) (svgPaint, error) {
	v = strings.TrimSpace(v)
	switch {
	case v == "" || v == "none" || v == "transparent":
		return svgPaint{none: true}, nil
	case strings.EqualFold(v, "currentColor"):
		return svgPaint{current: true}, nil
	case strings.HasPrefix(v, "url("):
		id := svgURL(v)
		node := ids[id]
		if node == nil {
			// A missing paint server falls back to what follows it, or to none.
			if _, rest, ok := strings.Cut(v, ")"); ok && strings.TrimSpace(rest) != "" {
				return parseSVGPaint(rest, ids)
			}
			return svgPaint{none: true}, nil
		}
		if node.tag != "linearGradient" {
			return svgPaint{}, fmt.Errorf("svg: %s paint is not supported", node.tag)
		}
		return svgPaint{gradient: node}, nil
	}
	c, err := parseSVGColor(v)
	return svgPaint{color: c}, err
}

// svgURL reads the id in url(#id).
func svgURL(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "url(")
	if end := strings.IndexByte(v, ')'); end >= 0 {
		v = v[:end]
	}
	v = strings.Trim(strings.TrimSpace(v), `"'`)
	return strings.TrimPrefix(v, "#")
}

var svgNamedColors = map[string]color.NRGBA{
	"black": {0, 0, 0, 255}, "white": {255, 255, 255, 255}, "red": {255, 0, 0, 255},
	"green": {0, 128, 0, 255}, "blue": {0, 0, 255, 255}, "yellow": {255, 255, 0, 255},
	"orange": {255, 165, 0, 255}, "purple": {128, 0, 128, 255}, "gray": {128, 128, 128, 255},
	"grey": {128, 128, 128, 255}, "silver": {192, 192, 192, 255}, "maroon": {128, 0, 0, 255},
	"navy": {0, 0, 128, 255}, "teal": {0, 128, 128, 255}, "lime": {0, 255, 0, 255},
	"aqua": {0, 255, 255, 255}, "cyan": {0, 255, 255, 255}, "fuchsia": {255, 0, 255, 255},
	"magenta": {255, 0, 255, 255}, "olive": {128, 128, 0, 255}, "transparent": {},
}

func parseSVGColor(v string) (color.NRGBA, error) {
	v = strings.ToLower(strings.TrimSpace(v))
	if c, ok := svgNamedColors[v]; ok {
		return c, nil
	}
	if hex, ok := strings.CutPrefix(v, "#"); ok {
		if len(hex) == 3 || len(hex) == 4 {
			var long strings.Builder
			for _, c := range hex {
				long.WriteRune(c)
				long.WriteRune(c)
			}
			hex = long.String()
		}
		if len(hex) == 6 {
			hex += "ff"
		}
		n, err := strconv.ParseUint(hex, 16, 32)
		if err != nil || len(hex) != 8 {
			return color.NRGBA{}, fmt.Errorf("svg: color %q", v)
		}
		return color.NRGBA{uint8(n >> 24), uint8(n >> 16), uint8(n >> 8), uint8(n)}, nil
	}
	if args, ok := strings.CutPrefix(v, "rgba("); ok {
		v = "rgb(" + args
	}
	if args, ok := strings.CutPrefix(v, "rgb("); ok {
		parts := strings.FieldsFunc(strings.TrimSuffix(args, ")"), func(r rune) bool { return r == ',' || r == ' ' || r == '/' })
		if len(parts) == 3 || len(parts) == 4 {
			var c [4]float64
			c[3] = 1
			for i, part := range parts {
				n, err := strconv.ParseFloat(strings.TrimSuffix(part, "%"), 64)
				if err != nil {
					return color.NRGBA{}, fmt.Errorf("svg: color %q", v)
				}
				switch {
				case strings.HasSuffix(part, "%") && i < 3:
					n *= 2.55
				case strings.HasSuffix(part, "%"):
					n /= 100
				}
				c[i] = n
			}
			to := func(n float64) uint8 { return uint8(math.Round(min(255, max(0, n)))) }
			return color.NRGBA{to(c[0]), to(c[1]), to(c[2]), to(c[3] * 255)}, nil
		}
	}
	return color.NRGBA{}, fmt.Errorf("svg: color %q", v)
}

// --- Transforms ---

func svgMultiply(a, b VectorMatrix) VectorMatrix {
	return VectorMatrix{
		a[0]*b[0] + a[2]*b[1], a[1]*b[0] + a[3]*b[1],
		a[0]*b[2] + a[2]*b[3], a[1]*b[2] + a[3]*b[3],
		a[0]*b[4] + a[2]*b[5] + a[4], a[1]*b[4] + a[3]*b[5] + a[5],
	}
}

func svgInvert(m VectorMatrix) VectorMatrix {
	det := m[0]*m[3] - m[1]*m[2]
	if det == 0 {
		return svgIdentity
	}
	return VectorMatrix{
		m[3] / det, -m[1] / det, -m[2] / det, m[0] / det,
		(m[2]*m[5] - m[3]*m[4]) / det, (m[1]*m[4] - m[0]*m[5]) / det,
	}
}

var svgIdentity = VectorMatrix{1, 0, 0, 1, 0, 0}

func svgApply(m VectorMatrix, x, y float64) (float64, float64) {
	return m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5]
}

// svgScaleOf is how much m enlarges a length, on average.
func svgScaleOf(m VectorMatrix) float64 {
	return math.Sqrt(math.Abs(m[0]*m[3] - m[1]*m[2]))
}

// svgTransformFunction is one function of a transform list.
type svgTransformFunction struct {
	name string
	args []float64
}

// parseSVGTransform reads an SVG transform attribute or a CSS transform: matrix,
// translate, translateX, translateY, scale, scaleX, scaleY, rotate, skewX and skewY.
// CSS units px and deg are allowed.
func parseSVGTransform(v string) ([]svgTransformFunction, error) {
	var list []svgTransformFunction
	v = strings.TrimSpace(v)
	if v == "" || v == "none" {
		return nil, nil
	}
	for len(strings.TrimSpace(v)) > 0 {
		v = strings.TrimLeft(v, " \t\n,")
		open := strings.IndexByte(v, '(')
		end := strings.IndexByte(v, ')')
		if open < 0 || end < open {
			return nil, fmt.Errorf("svg: transform %q", v)
		}
		name := strings.TrimSpace(v[:open])
		var args []float64
		for _, field := range strings.FieldsFunc(v[open+1:end], func(r rune) bool { return r == ',' || r == ' ' || r == '\t' || r == '\n' }) {
			field = strings.TrimSuffix(strings.TrimSuffix(field, "px"), "deg")
			n, err := strconv.ParseFloat(field, 64)
			if err != nil {
				return nil, fmt.Errorf("svg: transform %q", v)
			}
			args = append(args, n)
		}
		list = append(list, svgTransformFunction{name, args})
		v = v[end+1:]
	}
	return list, nil
}

func svgTransformMatrix(list []svgTransformFunction) (VectorMatrix, error) {
	m := svgIdentity
	for _, f := range list {
		arg := func(i int, fallback float64) float64 {
			if i < len(f.args) {
				return f.args[i]
			}
			return fallback
		}
		var step VectorMatrix
		switch f.name {
		case "matrix":
			if len(f.args) != 6 {
				return m, fmt.Errorf("svg: matrix needs six numbers")
			}
			copy(step[:], f.args)
		case "translate":
			step = VectorMatrix{1, 0, 0, 1, arg(0, 0), arg(1, 0)}
		case "translateX":
			step = VectorMatrix{1, 0, 0, 1, arg(0, 0), 0}
		case "translateY":
			step = VectorMatrix{1, 0, 0, 1, 0, arg(0, 0)}
		case "scale":
			sx := arg(0, 1)
			step = VectorMatrix{sx, 0, 0, arg(1, sx), 0, 0}
		case "scaleX":
			step = VectorMatrix{arg(0, 1), 0, 0, 1, 0, 0}
		case "scaleY":
			step = VectorMatrix{1, 0, 0, arg(0, 1), 0, 0}
		case "rotate":
			a := arg(0, 0) * math.Pi / 180
			cx, cy := arg(1, 0), arg(2, 0)
			step = svgMultiply(VectorMatrix{1, 0, 0, 1, cx, cy},
				svgMultiply(VectorMatrix{math.Cos(a), math.Sin(a), -math.Sin(a), math.Cos(a), 0, 0}, VectorMatrix{1, 0, 0, 1, -cx, -cy}))
		case "skewX":
			step = VectorMatrix{1, 0, math.Tan(arg(0, 0) * math.Pi / 180), 1, 0, 0}
		case "skewY":
			step = VectorMatrix{1, math.Tan(arg(0, 0) * math.Pi / 180), 0, 1, 0, 0}
		default:
			return m, fmt.Errorf("svg: transform %s is not supported", f.name)
		}
		m = svgMultiply(m, step)
	}
	return m, nil
}

// mixTransforms interpolates two transform lists with the same functions, as CSS does.
// Lists that differ jump halfway.
func mixTransforms(from, to string, f float64) string {
	a, errA := parseSVGTransform(from)
	b, errB := parseSVGTransform(to)
	if errA != nil || errB != nil {
		return pickHalf(from, to, f)
	}
	// none stands for the identity of the other list.
	if len(a) == 0 {
		a = identityLike(b)
	}
	if len(b) == 0 {
		b = identityLike(a)
	}
	if len(a) != len(b) {
		return pickHalf(from, to, f)
	}
	var out strings.Builder
	for i := range a {
		if a[i].name != b[i].name {
			return pickHalf(from, to, f)
		}
		out.WriteString(a[i].name + "(")
		n := max(len(a[i].args), len(b[i].args))
		for j := range n {
			fallback := 0.
			if strings.HasPrefix(a[i].name, "scale") {
				fallback = 1
			}
			x, y := fallback, fallback
			if j < len(a[i].args) {
				x = a[i].args[j]
			} else if a[i].name == "scale" && len(a[i].args) == 1 {
				x = a[i].args[0]
			}
			if j < len(b[i].args) {
				y = b[i].args[j]
			} else if b[i].name == "scale" && len(b[i].args) == 1 {
				y = b[i].args[0]
			}
			if j > 0 {
				out.WriteByte(' ')
			}
			out.WriteString(strconv.FormatFloat(x+(y-x)*f, 'g', -1, 64))
		}
		out.WriteString(") ")
	}
	return out.String()
}

func identityLike(list []svgTransformFunction) []svgTransformFunction {
	out := make([]svgTransformFunction, len(list))
	for i, f := range list {
		args := make([]float64, len(f.args))
		if strings.HasPrefix(f.name, "scale") {
			for j := range args {
				args[j] = 1
			}
		}
		if f.name == "matrix" {
			args = []float64{1, 0, 0, 1, 0, 0}
		}
		out[i] = svgTransformFunction{f.name, args}
	}
	return out
}

func pickHalf(from, to string, f float64) string {
	if f < .5 {
		return from
	}
	return to
}

// mixNumbers interpolates numbers, keeping any unit of the first.
func mixNumbers(from, to string, f float64) string {
	a, errA := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(from), "px"), 64)
	b, errB := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(to), "px"), 64)
	if errA != nil || errB != nil {
		return pickHalf(from, to, f)
	}
	return strconv.FormatFloat(a+(b-a)*f, 'g', -1, 64)
}
