package fluidui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// svgScene is a document worked out for drawing: what it holds, in order, and what
// moves. It is made once for normal motion and once for reduced motion, since the
// style sheet can differ.
type svgScene struct {
	items []*svgItem
	// end is when the last animation stops changing: 0 for a still image, and
	// infinite for one that repeats for ever.
	end float64
}

type svgItemKind int

const (
	svgRaster svgItemKind = iota // shapes that do not move relative to each other
	svgTrace                     // a stroke whose dashes move
	svgSweep                     // a filled rectangle moving under a clip path
)

// svgItem is one thing to draw.
type svgItem struct {
	kind svgItemKind
	// chain is what moves or fades it, outermost first.
	chain []*svgDyn
	// opacity is what does not change.
	opacity float64
	// mask is a mask whose content can move: it is drawn as strips.
	mask *svgMaskUse

	// svgRaster
	fills    []svgFill
	blur     float64 // in root units
	sharpToo bool    // feMerge draws the unblurred picture over the blur
	offsetX  float64 // feOffset, in root units
	offsetY  float64
	clip     *svgClipUse // baked
	still    *svgMaskUse // a mask that does not move, baked

	// svgTrace
	trace svgTraceStroke

	// svgSweep
	sweep svgSweepRect

	// cached is its picture at the size last drawn, under svgDocument.mu.
	cached *svgRasterCache
}

// svgFill is a filled shape, in root coordinates.
type svgFill struct {
	path    VectorPath
	evenOdd bool
	paint   svgPaint
	opacity float64
	// box maps a gradient's objectBoundingBox units, and gradient units, to root
	// coordinates.
	box      VectorMatrix
	userCTM  VectorMatrix
	bboxRect Rect
}

type svgTraceStroke struct {
	path       VectorPath // root coordinates
	width      float64    // root units
	paint      svgPaint
	opacity    float64
	length     float64 // what the dash pattern measures the path as
	dash       []float64
	offset     string    // the static dashoffset
	offsetNode []*svgDyn // nodes whose animations set the dashoffset
	cap        string    // butt, round or square
	glow       float64   // a blur on it, drawn as a soft halo
}

type svgSweepRect struct {
	rect    Rect // in the rectangle's own coordinates
	ctm     VectorMatrix
	paint   svgPaint
	opacity float64
	clip    *svgClipUse
}

// svgDyn is an element whose animations move or fade what it contains.
type svgDyn struct {
	node       *svgNode
	animations []cssAnimation
	opacity    string // its opacity without animations
	transform  string // its CSS transform without animations, if it has one
	parent     VectorMatrix
	local      VectorMatrix
	origin     [2]float64
	moves      bool // its animations set transform
	fades      bool // its animations set opacity
}

// svgClipUse is a clip path applied to an element, in root coordinates.
type svgClipUse struct {
	paths []VectorPath
	odd   []bool
}

// svgMaskUse is a mask applied to an element.
type svgMaskUse struct {
	region Rect // in root coordinates, where the mask can show anything
	// A mask of rectangles across its whole region, which can move, is drawn as
	// strips along axis: 0 across, 1 down.
	strips bool
	axis   int
	rects  []svgMaskRect
	// Any other mask is still, and rasterized with what it masks.
	fills []svgFill
}

type svgMaskRect struct {
	rect    Rect
	ctm     VectorMatrix
	chain   []*svgDyn
	paint   svgPaint
	opacity float64
}

// svgContext is what an element inherits as the scene is made.
type svgContext struct {
	ctm      VectorMatrix
	style    cssDecls // inherited properties
	chain    []*svgDyn
	opacity  float64
	mask     *svgMaskUse
	clip     *svgClipUse
	clipAt   int // the length of chain when clip was set
	blur     float64
	sharpToo bool
	offsetX  float64
	offsetY  float64
}

var svgInherited = []string{"fill", "fill-opacity", "fill-rule", "stroke", "stroke-width", "stroke-opacity",
	"stroke-dasharray", "stroke-dashoffset", "stroke-linecap", "stroke-linejoin", "color", "visibility"}

var svgPresentation = []string{"fill", "fill-opacity", "fill-rule", "stroke", "stroke-width", "stroke-opacity",
	"stroke-dasharray", "stroke-dashoffset", "stroke-linecap", "stroke-linejoin", "color", "visibility",
	"opacity", "display", "mask", "clip-path", "filter", "transform-origin", "transform-box",
	"stop-color", "stop-opacity"}

// computed is an element's style: its presentation attributes, then the style
// sheet and its style attribute, over what it inherits.
func (d *svgDocument) computed(node *svgNode, inherited cssDecls, reduced bool) cssDecls {
	style := cssDecls{}
	for _, name := range svgInherited {
		if v, ok := inherited[name]; ok {
			style[name] = v
		}
	}
	for _, name := range svgPresentation {
		if v, ok := node.attrs[name]; ok {
			style[name] = v
		}
	}
	// The cascade has already settled shorthands against longhands.
	for name, value := range d.sheet.style(node.tag, node.id, node.classes, reduced, parseCSSDecls(node.attrs["style"])) {
		style[name] = value
	}
	for name, value := range style {
		if value == "inherit" {
			style[name] = inherited[name]
		}
	}
	return style
}

func (d *svgDocument) scene(reduced bool) (*svgScene, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	index := 0
	if reduced {
		index = 1
	}
	if d.scenes[index] != nil {
		return d.scenes[index], nil
	}
	s := &svgScene{}
	root := svgContext{ctm: svgIdentity, style: cssDecls{"fill": "black", "stroke": "none", "stroke-width": "1"}, opacity: 1}
	if err := d.walk(s, d.root, root, reduced); err != nil {
		return nil, err
	}
	d.scenes[index] = s
	return s, nil
}

func (d *svgDocument) walk(s *svgScene, node *svgNode, ctx svgContext, reduced bool) error {
	switch node.tag {
	case "defs", "clipPath", "mask", "linearGradient", "radialGradient", "filter", "style", "title",
		"desc", "metadata", "symbol", "pattern", "marker":
		return nil
	case "svg", "g", "a", "path", "rect", "circle", "ellipse", "line", "polyline", "polygon":
	case "text", "image", "use", "foreignObject", "switch":
		return fmt.Errorf("svg: <%s> is not supported", node.tag)
	default:
		return nil
	}
	style := d.computed(node, ctx.style, reduced)
	if style["display"] == "none" {
		return nil
	}
	own, err := d.ownTransform(node, style)
	if err != nil {
		return err
	}
	parent := ctx.ctm
	ctx.ctm = svgMultiply(ctx.ctm, own)
	ctx.style = style

	animations, err := d.sheet.animations(style)
	if err != nil {
		return fmt.Errorf("svg: %w", err)
	}
	var dyn *svgDyn
	for _, a := range animations {
		s.end = max(s.end, a.end())
		for _, frame := range a.frames {
			for name := range frame.decls {
				if name == "transform" || name == "opacity" {
					if dyn == nil {
						dyn = &svgDyn{node: node, animations: animations, opacity: style["opacity"], transform: style["transform"], parent: parent, local: own}
					}
					if name == "transform" {
						dyn.moves = true
					} else {
						dyn.fades = true
					}
				}
			}
		}
	}
	if dyn != nil && dyn.moves {
		if err := d.checkTransformAnimations(animations); err != nil {
			return err
		}
		dyn.origin, err = d.origin(node, style)
		if err != nil {
			return err
		}
	}
	if dyn != nil {
		ctx.chain = append(append([]*svgDyn(nil), ctx.chain...), dyn)
	}
	if dyn == nil || !dyn.fades {
		ctx.opacity *= svgOpacity(style["opacity"])
	}
	if ctx.opacity <= 0 && dyn == nil {
		return nil
	}

	if v := style["clip-path"]; v != "" && v != "none" {
		if ctx.clip != nil {
			return fmt.Errorf("svg: a clip path inside a clip path is not supported")
		}
		if ctx.clip, err = d.clipUse(svgURL(v), ctx.ctm); err != nil {
			return err
		}
		ctx.clipAt = len(ctx.chain)
	}
	if v := style["mask"]; v != "" && v != "none" {
		if ctx.mask != nil {
			return fmt.Errorf("svg: a mask inside a mask is not supported")
		}
		if ctx.mask, err = d.maskUse(s, svgURL(v), node, ctx.ctm, reduced); err != nil {
			return err
		}
	}
	if v := style["filter"]; v != "" && v != "none" {
		if err := d.applyFilter(&ctx, svgURL(v)); err != nil {
			return err
		}
	}

	if len(node.children) > 0 && (node.tag == "svg" || node.tag == "g" || node.tag == "a") {
		for _, child := range node.children {
			if err := d.walk(s, child, ctx, reduced); err != nil {
				return err
			}
		}
		return nil
	}
	if style["visibility"] == "hidden" || style["visibility"] == "collapse" {
		return nil
	}
	return d.shape(s, node, style, ctx)
}

// ownTransform is an element's transform: its CSS transform if it has one, or else
// its transform attribute.
func (d *svgDocument) ownTransform(node *svgNode, style cssDecls) (VectorMatrix, error) {
	source := node.attrs["transform"]
	if v, ok := style["transform"]; ok {
		source = v
	}
	list, err := parseSVGTransform(source)
	if err != nil {
		return svgIdentity, err
	}
	return svgTransformMatrix(list)
}

// checkTransformAnimations refuses animated transforms that cannot be drawn by
// moving and scaling a picture.
func (d *svgDocument) checkTransformAnimations(animations []cssAnimation) error {
	for _, a := range animations {
		for _, frame := range a.frames {
			v, ok := frame.decls["transform"]
			if !ok {
				continue
			}
			list, err := parseSVGTransform(v)
			if err != nil {
				return err
			}
			for _, f := range list {
				switch f.name {
				case "translate", "translateX", "translateY", "scale", "scaleX", "scaleY":
				default:
					return fmt.Errorf("svg: animating %s is not supported", f.name)
				}
			}
		}
	}
	return nil
}

// origin is where an element's transform is about, in its own coordinates.
func (d *svgDocument) origin(node *svgNode, style cssDecls) ([2]float64, error) {
	box := Rect{X: d.view.X, Y: d.view.Y, W: d.view.W, H: d.view.H}
	if strings.TrimSpace(style["transform-box"]) == "fill-box" {
		bounds, ok := d.bounds(node, svgIdentity)
		if !ok {
			return [2]float64{}, nil
		}
		box = bounds
	} else {
		box.X, box.Y = 0, 0
	}
	fields := strings.Fields(style["transform-origin"])
	at := func(i int, base, start float64) float64 {
		if i >= len(fields) {
			return start + base/2
		}
		switch fields[i] {
		case "left", "top":
			return start
		case "right", "bottom":
			return start + base
		case "center":
			return start + base/2
		}
		if strings.HasSuffix(fields[i], "%") {
			n, _ := svgLength(fields[i], base)
			return start + n
		}
		n, _ := svgLength(fields[i], base)
		return start + n
	}
	if len(fields) == 0 {
		if strings.TrimSpace(style["transform-box"]) == "fill-box" {
			return [2]float64{box.X, box.Y}, nil
		}
		return [2]float64{}, nil
	}
	if len(fields) == 1 {
		fields = append(fields, "center")
	}
	return [2]float64{at(0, box.W, box.X), at(1, box.H, box.Y)}, nil
}

// bounds is the box around an element's shapes, through m.
func (d *svgDocument) bounds(node *svgNode, m VectorMatrix) (Rect, bool) {
	var box Rect
	found := false
	add := func(r Rect) {
		if !found {
			box, found = r, true
			return
		}
		x0, y0 := min(box.X, r.X), min(box.Y, r.Y)
		x1, y1 := max(box.X+box.W, r.X+r.W), max(box.Y+box.H, r.Y+r.H)
		box = Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
	}
	var visit func(n *svgNode, m VectorMatrix, top bool)
	visit = func(n *svgNode, m VectorMatrix, top bool) {
		if !top {
			if list, err := parseSVGTransform(n.attrs["transform"]); err == nil {
				if own, err := svgTransformMatrix(list); err == nil {
					m = svgMultiply(m, own)
				}
			}
		}
		if path, err := svgShapePath(n); err == nil && len(path.loops) > 0 {
			add(svgPathBounds(path.Transform(m)))
		}
		for _, child := range n.children {
			visit(child, m, false)
		}
	}
	visit(node, m, true)
	return box, found
}

func svgPathBounds(p VectorPath) Rect {
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, loop := range p.loops {
		for _, point := range loop {
			x0, y0 = min(x0, point[0]), min(y0, point[1])
			x1, y1 = max(x1, point[0]), max(y1, point[1])
		}
	}
	if x0 > x1 {
		return Rect{}
	}
	return Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

func svgOpacity(v string) float64 {
	v = strings.TrimSpace(v)
	if v == "" {
		return 1
	}
	if p, ok := strings.CutSuffix(v, "%"); ok {
		n, err := strconv.ParseFloat(p, 64)
		if err != nil {
			return 1
		}
		return min(1, max(0, n/100))
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 1
	}
	return min(1, max(0, n))
}

// svgShapePath is a shape element's outline, in its own coordinates.
func svgShapePath(node *svgNode) (VectorPath, error) {
	a := node.attrs
	num := func(name string) float64 { return svgNumberOr(a[name], 0, 0) }
	switch node.tag {
	case "path":
		return ParseVectorPath(a["d"])
	case "rect":
		x, y, w, h := num("x"), num("y"), num("width"), num("height")
		if w <= 0 || h <= 0 {
			return VectorPath{}, nil
		}
		rx, ry := num("rx"), num("ry")
		if _, ok := a["ry"]; !ok {
			ry = rx
		}
		if _, ok := a["rx"]; !ok {
			rx = ry
		}
		rx, ry = min(rx, w/2), min(ry, h/2)
		if rx <= 0 || ry <= 0 {
			return ParseVectorPath(fmt.Sprintf("M%g %gh%gv%gh%gz", x, y, w, h, -w))
		}
		return ParseVectorPath(fmt.Sprintf("M%g %gh%ga%g %g 0 0 1 %g %gv%ga%g %g 0 0 1 %g %gh%ga%g %g 0 0 1 %g %gv%ga%g %g 0 0 1 %g %gz",
			x+rx, y, w-2*rx, rx, ry, rx, ry, h-2*ry, rx, ry, -rx, ry, -(w - 2*rx), rx, ry, -rx, -ry, -(h - 2*ry), rx, ry, rx, -ry))
	case "circle":
		r := num("r")
		if r <= 0 {
			return VectorPath{}, nil
		}
		cx, cy := num("cx"), num("cy")
		return ParseVectorPath(fmt.Sprintf("M%g %gA%g %g 0 1 1 %g %gA%g %g 0 1 1 %g %gz", cx-r, cy, r, r, cx+r, cy, r, r, cx-r, cy))
	case "ellipse":
		rx, ry := num("rx"), num("ry")
		if rx <= 0 || ry <= 0 {
			return VectorPath{}, nil
		}
		cx, cy := num("cx"), num("cy")
		return ParseVectorPath(fmt.Sprintf("M%g %gA%g %g 0 1 1 %g %gA%g %g 0 1 1 %g %gz", cx-rx, cy, rx, ry, cx+rx, cy, rx, ry, cx-rx, cy))
	case "line":
		return ParseVectorPath(fmt.Sprintf("M%g %gL%g %g", num("x1"), num("y1"), num("x2"), num("y2")))
	case "polyline", "polygon":
		fields := strings.FieldsFunc(a["points"], func(r rune) bool { return r == ',' || r == ' ' || r == '\t' || r == '\n' })
		if len(fields) < 4 {
			return VectorPath{}, nil
		}
		var data strings.Builder
		data.WriteString("M" + strings.Join(fields, " "))
		if node.tag == "polygon" {
			data.WriteString("z")
		}
		return ParseVectorPath(data.String())
	}
	return VectorPath{}, fmt.Errorf("not a shape")
}

// shape adds a shape element's fill and stroke.
func (d *svgDocument) shape(s *svgScene, node *svgNode, style cssDecls, ctx svgContext) error {
	local, err := svgShapePath(node)
	if err != nil {
		return fmt.Errorf("svg: <%s>: %w", node.tag, err)
	}
	if len(local.loops) == 0 {
		return nil
	}
	bbox := svgPathBounds(local)
	path := local.Transform(ctx.ctm)
	moved := ctx.clip != nil && svgMovesAfter(ctx.chain, ctx.clipAt)

	fill, err := parseSVGPaint(style["fill"], d.ids)
	if err != nil {
		return err
	}
	if !fill.none {
		f := svgFill{path: path, evenOdd: style["fill-rule"] == "evenodd", paint: fill, opacity: svgOpacity(style["fill-opacity"]), userCTM: ctx.ctm, bboxRect: bbox}
		if moved {
			if node.tag != "rect" {
				return fmt.Errorf("svg: only a rectangle can move under a clip path")
			}
			s.items = append(s.items, &svgItem{kind: svgSweep, chain: ctx.chain, opacity: ctx.opacity, mask: svgStripMask(ctx.mask),
				sweep: svgSweepRect{rect: bbox, ctm: ctx.ctm, paint: fill, opacity: f.opacity, clip: ctx.clip}})
		} else {
			s.addFill(f, ctx)
		}
	}

	stroke, err := parseSVGPaint(style["stroke"], d.ids)
	if err != nil {
		return err
	}
	width := svgNumberOr(style["stroke-width"], 1, 1)
	if stroke.none || width <= 0 {
		return nil
	}
	if moved {
		return fmt.Errorf("svg: a stroke cannot move under a clip path")
	}
	length := path.Length()
	if v, ok := node.attrs["pathLength"]; ok {
		if n, err := strconv.ParseFloat(v, 64); err == nil && n > 0 {
			length = n
		}
	}
	var dash []float64
	for _, field := range strings.FieldsFunc(style["stroke-dasharray"], func(r rune) bool { return r == ',' || r == ' ' }) {
		n, err := svgLength(field, 0)
		if err != nil || n < 0 {
			dash = nil
			break
		}
		dash = append(dash, n)
	}
	if len(dash)%2 == 1 {
		dash = append(dash, dash...)
	}
	var offsetNodes []*svgDyn
	for _, n := range ctx.chain {
		if svgAnimates(n.animations, "stroke-dashoffset") {
			offsetNodes = append(offsetNodes, n)
		}
	}
	ownAnimations, err := d.sheet.animations(style)
	if err != nil {
		return err
	}
	if svgAnimates(ownAnimations, "stroke-dashoffset") && (len(ctx.chain) == 0 || ctx.chain[len(ctx.chain)-1].node != node) {
		offsetNodes = append(offsetNodes, &svgDyn{node: node, animations: ownAnimations})
	}
	trace := svgTraceStroke{
		path: path, width: width * svgScaleOf(ctx.ctm), paint: stroke, opacity: svgOpacity(style["stroke-opacity"]),
		length: length, dash: dash, offset: style["stroke-dashoffset"], offsetNode: offsetNodes,
		cap: svgOr(strings.TrimSpace(style["stroke-linecap"]), "butt"), glow: ctx.blur,
	}
	if len(offsetNodes) == 0 {
		// A stroke that does not move is filled as its outline, with what it is under.
		for _, piece := range trace.pieces(svgNumberOr(trace.offset, 0, 0)) {
			f := svgFill{path: svgStrokeOutline(piece, trace.width, trace.cap),
				paint: stroke, opacity: trace.opacity, userCTM: ctx.ctm, bboxRect: bbox}
			s.addFill(f, ctx)
		}
		return nil
	}
	if stroke.gradient != nil {
		return fmt.Errorf("svg: a moving stroke with a gradient is not supported")
	}
	if ctx.clip != nil || ctx.mask != nil && !ctx.mask.strips {
		return fmt.Errorf("svg: a moving stroke can only be masked by moving rectangles")
	}
	s.items = append(s.items, &svgItem{kind: svgTrace, chain: ctx.chain, opacity: ctx.opacity, mask: svgStripMask(ctx.mask), trace: trace})
	return nil
}

// svgMovesAfter reports whether anything from chain[from:] moves.
func svgMovesAfter(chain []*svgDyn, from int) bool {
	for _, n := range chain[min(from, len(chain)):] {
		if n.moves {
			return true
		}
	}
	return false
}

func svgAnimates(animations []cssAnimation, property string) bool {
	for _, a := range animations {
		for _, frame := range a.frames {
			if _, ok := frame.decls[property]; ok {
				return true
			}
		}
	}
	return false
}

func svgStripMask(m *svgMaskUse) *svgMaskUse {
	if m != nil && m.strips {
		return m
	}
	return nil
}

// addFill adds a filled shape to the last item when it is drawn the same way, or
// starts an item for it.
func (s *svgScene) addFill(f svgFill, ctx svgContext) {
	if n := len(s.items); n > 0 {
		last := s.items[n-1]
		if last.kind == svgRaster && svgSameChain(last.chain, ctx.chain) && last.opacity == ctx.opacity &&
			last.clip == ctx.clip && last.blur == ctx.blur && last.sharpToo == ctx.sharpToo &&
			last.offsetX == ctx.offsetX && last.offsetY == ctx.offsetY && svgSameMask(last, ctx.mask) {
			last.fills = append(last.fills, f)
			return
		}
	}
	item := &svgItem{kind: svgRaster, chain: ctx.chain, opacity: ctx.opacity, fills: []svgFill{f}, clip: ctx.clip,
		blur: ctx.blur, sharpToo: ctx.sharpToo, offsetX: ctx.offsetX, offsetY: ctx.offsetY}
	if ctx.mask != nil {
		if ctx.mask.strips {
			item.mask = ctx.mask
		} else {
			item.still = ctx.mask
		}
	}
	s.items = append(s.items, item)
}

func svgSameMask(item *svgItem, mask *svgMaskUse) bool {
	if mask == nil {
		return item.mask == nil && item.still == nil
	}
	return item.mask == mask || item.still == mask
}

func svgSameChain(a, b []*svgDyn) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// clipUse reads a clip path for an element whose coordinates are ctm.
func (d *svgDocument) clipUse(id string, ctm VectorMatrix) (*svgClipUse, error) {
	node := d.ids[id]
	if node == nil || node.tag != "clipPath" {
		return nil, fmt.Errorf("svg: no clip path %q", id)
	}
	if node.attrs["clipPathUnits"] == "objectBoundingBox" {
		return nil, fmt.Errorf("svg: clip paths in objectBoundingBox units are not supported")
	}
	use := &svgClipUse{}
	for _, child := range node.children {
		path, err := svgShapePath(child)
		if err != nil {
			continue
		}
		m := ctm
		if list, err := parseSVGTransform(child.attrs["transform"]); err == nil {
			if own, err := svgTransformMatrix(list); err == nil {
				m = svgMultiply(ctm, own)
			}
		}
		rule := child.attrs["clip-rule"]
		use.paths = append(use.paths, path.Transform(m))
		use.odd = append(use.odd, rule == "evenodd")
	}
	return use, nil
}

// maskUse reads a mask for an element whose coordinates are ctm.
func (d *svgDocument) maskUse(s *svgScene, id string, owner *svgNode, ctm VectorMatrix, reduced bool) (*svgMaskUse, error) {
	node := d.ids[id]
	if node == nil || node.tag != "mask" {
		return nil, fmt.Errorf("svg: no mask %q", id)
	}
	if node.attrs["maskContentUnits"] == "objectBoundingBox" {
		return nil, fmt.Errorf("svg: mask content in objectBoundingBox units is not supported")
	}
	// The region the mask covers: by default 10% around the element's box.
	box, _ := d.bounds(owner, svgIdentity)
	var region Rect
	if node.attrs["maskUnits"] == "userSpaceOnUse" {
		region = Rect{X: svgNumberOr(node.attrs["x"], d.view.W, -.1*d.view.W), Y: svgNumberOr(node.attrs["y"], d.view.H, -.1*d.view.H),
			W: svgNumberOr(node.attrs["width"], d.view.W, 1.2*d.view.W), H: svgNumberOr(node.attrs["height"], d.view.H, 1.2*d.view.H)}
	} else {
		fraction := func(name string, fallback float64) float64 {
			v := node.attrs[name]
			if p, ok := strings.CutSuffix(v, "%"); ok {
				n, err := strconv.ParseFloat(p, 64)
				if err == nil {
					return n / 100
				}
			}
			if n, err := strconv.ParseFloat(v, 64); err == nil {
				return n
			}
			return fallback
		}
		region = Rect{X: box.X + fraction("x", -.1)*box.W, Y: box.Y + fraction("y", -.1)*box.H, W: fraction("width", 1.2) * box.W, H: fraction("height", 1.2) * box.H}
	}
	use := &svgMaskUse{region: svgPathBounds(svgRectPath(region).Transform(ctm))}

	// Read its content as a scene of its own.
	content := &svgScene{}
	inner := svgContext{ctm: ctm, style: cssDecls{"fill": "black", "stroke": "none", "stroke-width": "1"}, opacity: 1}
	for _, child := range node.children {
		if err := d.walk(content, child, inner, reduced); err != nil {
			return nil, err
		}
	}
	s.end = max(s.end, content.end)
	moving := false
	for _, item := range content.items {
		if len(item.chain) > 0 || item.kind != svgRaster {
			moving = true
		}
	}
	if !moving {
		for _, item := range content.items {
			if item.mask != nil || item.still != nil || item.clip != nil || item.blur > 0 {
				return nil, fmt.Errorf("svg: a mask's content can only be shapes")
			}
			for _, f := range item.fills {
				f.opacity *= item.opacity
				use.fills = append(use.fills, f)
			}
		}
		return use, nil
	}
	// Content that moves has to be rectangles that cross the whole region.
	use.strips = true
	use.axis = -1
	for _, child := range node.children {
		if child.tag != "rect" {
			return nil, fmt.Errorf("svg: a mask whose content moves can only hold rectangles")
		}
		style := d.computed(child, inner.style, reduced)
		paint, err := parseSVGPaint(style["fill"], d.ids)
		if err != nil {
			return nil, err
		}
		local, _ := svgShapePath(child)
		r := svgPathBounds(local)
		own, err := d.ownTransform(child, style)
		if err != nil {
			return nil, err
		}
		m := svgMultiply(ctm, own)
		var chain []*svgDyn
		animations, err := d.sheet.animations(style)
		if err != nil {
			return nil, err
		}
		if svgAnimates(animations, "transform") || svgAnimates(animations, "opacity") {
			if err := d.checkTransformAnimations(animations); err != nil {
				return nil, err
			}
			dyn := &svgDyn{node: child, animations: animations, opacity: style["opacity"], transform: style["transform"], parent: ctm, local: own,
				moves: svgAnimates(animations, "transform"), fades: svgAnimates(animations, "opacity")}
			chain = []*svgDyn{dyn}
		}
		// Which way it runs: a gradient across, or a rectangle that moves across.
		axis := 0
		if paint.gradient != nil {
			g, err := d.gradient(paint.gradient, VectorMatrix{r.W, 0, 0, r.H, r.X, r.Y}, m)
			if err == nil && math.Abs(g.Y2-g.Y1) > math.Abs(g.X2-g.X1) {
				axis = 1
			}
		}
		if use.axis >= 0 && axis != use.axis {
			return nil, fmt.Errorf("svg: a mask's moving rectangles have to run the same way")
		}
		use.axis = axis
		use.rects = append(use.rects, svgMaskRect{rect: r, ctm: m, chain: chain, paint: paint, opacity: svgOpacity(style["opacity"]) * svgOpacity(style["fill-opacity"])})
	}
	if use.axis < 0 {
		use.axis = 0
	}
	return use, nil
}

func svgRectPath(r Rect) VectorPath {
	return VectorPath{loops: [][][2]float64{{{r.X, r.Y}, {r.X + r.W, r.Y}, {r.X + r.W, r.Y + r.H}, {r.X, r.Y + r.H}}}, closed: []bool{true}}
}

// applyFilter reads a filter: blurs, an offset, and a merge that keeps the source.
func (d *svgDocument) applyFilter(ctx *svgContext, id string) error {
	node := d.ids[id]
	if node == nil || node.tag != "filter" {
		return fmt.Errorf("svg: no filter %q", id)
	}
	scale := svgScaleOf(ctx.ctm)
	for _, primitive := range node.children {
		switch primitive.tag {
		case "feGaussianBlur":
			fields := strings.Fields(strings.ReplaceAll(primitive.attrs["stdDeviation"], ",", " "))
			if len(fields) == 0 {
				continue
			}
			n, err := strconv.ParseFloat(fields[0], 64)
			if err != nil {
				return fmt.Errorf("svg: stdDeviation %q", primitive.attrs["stdDeviation"])
			}
			ctx.blur = math.Hypot(ctx.blur, n*scale)
		case "feOffset":
			ctx.offsetX += svgNumberOr(primitive.attrs["dx"], 0, 0) * scale
			ctx.offsetY += svgNumberOr(primitive.attrs["dy"], 0, 0) * scale
		case "feMerge":
			for _, merged := range primitive.children {
				if merged.attrs["in"] == "SourceGraphic" {
					ctx.sharpToo = true
				}
			}
		default:
			return fmt.Errorf("svg: filter %s is not supported", primitive.tag)
		}
	}
	return nil
}

// gradient resolves a linear gradient for a shape: box maps objectBoundingBox units
// to the shape's coordinates, and ctm those to root coordinates.
func (d *svgDocument) gradient(node *svgNode, box, ctm VectorMatrix) (VectorGradient, error) {
	// Attributes and stops come from the gradient, or the ones it refers to.
	attr := func(name string) (string, bool) {
		for n, depth := node, 0; n != nil && depth < 8; depth++ {
			if v, ok := n.attrs[name]; ok {
				return v, true
			}
			n = d.ids[strings.TrimPrefix(n.attrs["xlink:href"]+n.attrs["href"], "#")]
		}
		return "", false
	}
	var stopsFrom *svgNode
	for n, depth := node, 0; n != nil && depth < 8; depth++ {
		if len(n.children) > 0 {
			stopsFrom = n
			break
		}
		n = d.ids[strings.TrimPrefix(n.attrs["xlink:href"]+n.attrs["href"], "#")]
	}
	var g VectorGradient
	if stopsFrom != nil {
		for _, stop := range stopsFrom.children {
			if stop.tag != "stop" {
				continue
			}
			style := d.computed(stop, cssDecls{}, false)
			c, err := parseSVGColor(svgOr(style["stop-color"], "black"))
			if err != nil {
				return g, err
			}
			c.A = uint8(math.Round(float64(c.A) * svgOpacity(style["stop-opacity"])))
			offset := svgOpacity(svgOr(stop.attrs["offset"], "0"))
			if len(g.Stops) > 0 {
				offset = max(offset, g.Stops[len(g.Stops)-1].Offset)
			}
			g.Stops = append(g.Stops, VectorStop{Offset: offset, Color: c})
		}
	}
	units, _ := attr("gradientUnits")
	user := units == "userSpaceOnUse"
	coordinate := func(name string, fallback float64, base float64) float64 {
		v, ok := attr(name)
		if !ok {
			return fallback
		}
		if p, ok := strings.CutSuffix(v, "%"); ok {
			n, _ := strconv.ParseFloat(p, 64)
			if user {
				return n / 100 * base
			}
			return n / 100
		}
		n, _ := strconv.ParseFloat(v, 64)
		return n
	}
	g.X1, g.Y1 = coordinate("x1", 0, d.view.W), coordinate("y1", 0, d.view.H)
	g.X2, g.Y2 = coordinate("x2", 1, d.view.W), coordinate("y2", 0, d.view.H)
	if !user {
		if _, ok := attr("x2"); !ok {
			g.X2 = 1
		}
	} else if _, ok := attr("x2"); !ok {
		g.X2 = d.view.W
	}
	m := ctm
	if !user {
		m = svgMultiply(ctm, box)
	}
	if v, ok := attr("gradientTransform"); ok {
		list, err := parseSVGTransform(v)
		if err != nil {
			return g, err
		}
		own, err := svgTransformMatrix(list)
		if err != nil {
			return g, err
		}
		m = svgMultiply(m, own)
	}
	if units != "userSpaceOnUse" && box[0] == 0 && box[3] == 0 {
		return g, fmt.Errorf("svg: a gradient on a shape with no size")
	}
	// A gradient runs at right angles to the line between its ends, which a
	// transform that is not uniform can tilt: keep the ends' places, and draw it
	// across the line between them.
	return g.Transform(m), nil
}

func svgOr(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}
