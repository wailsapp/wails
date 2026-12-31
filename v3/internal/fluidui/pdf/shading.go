package pdf

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

type pdfFunction struct {
	kind     int
	domain   []float64
	rangeOut []float64
	// sampled
	size    []int
	bps     int
	encode  []float64
	decode  []float64
	samples []float64
	order   int
	// exponential
	c0, c1 []float64
	n      float64
	// stitching
	functions []*pdfFunction
	bounds    []float64
	subEncode []float64
}

func (r *renderer) loadFunction(obj *Object) *pdfFunction {
	obj = r.doc.parser.resolve(obj)
	if obj == nil || obj.kind != objDict && obj.kind != objStream {
		return nil
	}
	p := r.doc.parser
	f := &pdfFunction{kind: int(p.number(obj.dict["FunctionType"], 0)), n: 1}
	f.domain = numberArrayN(p.resolve(obj.dict["Domain"]))
	if len(f.domain) == 0 {
		f.domain = []float64{0, 1}
	}
	f.rangeOut = numberArrayN(p.resolve(obj.dict["Range"]))
	switch f.kind {
	case 0, 1:
		f.size = intArray(p.resolve(obj.dict["Size"]))
		f.bps = int(p.number(obj.dict["BitsPerSample"], 8))
		f.order = int(p.number(obj.dict["Order"], 1))
		f.encode = numberArrayN(p.resolve(obj.dict["Encode"]))
		f.decode = numberArrayN(p.resolve(obj.dict["Decode"]))
		data, err := p.streamData(obj)
		if err != nil {
			return nil
		}
		samples, ok := decodeFunctionSamples(data, f.size, f.bps)
		if !ok {
			return nil
		}
		f.samples = samples
	case 2:
		f.c0 = numberArrayN(p.resolve(obj.dict["C0"]))
		f.c1 = numberArrayN(p.resolve(obj.dict["C1"]))
		if len(f.c0) == 0 {
			f.c0 = []float64{0}
		}
		if len(f.c1) == 0 {
			f.c1 = []float64{1}
		}
		f.n = p.number(obj.dict["N"], 1)
	case 3:
		f.bounds = numberArrayN(p.resolve(obj.dict["Bounds"]))
		f.subEncode = numberArrayN(p.resolve(obj.dict["Encode"]))
		if funcs := p.resolve(obj.dict["Functions"]); funcs != nil && funcs.kind == objArray {
			for _, item := range funcs.array {
				if sub := r.loadFunction(item); sub != nil {
					f.functions = append(f.functions, sub)
				}
			}
		}
	}
	return f
}

func intArray(o *Object) []int {
	values := numberArray(o)
	out := make([]int, len(values))
	for i, v := range values {
		out[i] = int(v)
	}
	return out
}

func decodeFunctionSamples(data []byte, size []int, bps int) ([]float64, bool) {
	if len(size) == 0 || bps <= 0 || bps > 16 {
		return nil, false
	}
	count := 1
	for _, s := range size {
		if s <= 0 || s > 1<<20 {
			return nil, false
		}
		count *= s
		if count > 1<<22 {
			return nil, false
		}
	}
	// The output component count is inferred from the data length; one
	// component is the common case for a shading parameter function.
	components := 1
	if bps < 8 {
		components = len(data) * 8 / (count * bps)
	} else {
		components = len(data) / (count * (bps / 8))
	}
	if components < 1 {
		components = 1
	}
	out := make([]float64, 0, count*components)
	maxv := float64((int(1) << uint(bps)) - 1)
	bit := 0
	for i := 0; i < count*components; i++ {
		v := 0
		if bps == 16 {
			off := i * 2
			if off+1 >= len(data) {
				return nil, false
			}
			v = int(data[off])<<8 | int(data[off+1])
		} else {
			off := bit / 8
			if off >= len(data) {
				return nil, false
			}
			shift := 8 - bps - bit%8
			v = int((data[off] >> uint(shift)) & byte((1<<bps)-1))
			bit += bps
		}
		out = append(out, float64(v)/maxv)
	}
	return out, true
}

func (f *pdfFunction) eval(t float64) []float64 {
	if f == nil {
		return nil
	}
	domain0, domain1 := 0.0, 1.0
	if len(f.domain) >= 2 {
		domain0, domain1 = f.domain[0], f.domain[1]
	}
	if domain1 == domain0 {
		t = domain0
	} else {
		if t < domain0 {
			t = domain0
		}
		if t > domain1 {
			t = domain1
		}
	}
	switch f.kind {
	case 2:
		x := math.Pow(clamp01((t-domain0)/(domain1-domain0)), f.n)
		n := len(f.c0)
		if len(f.c1) < n {
			n = len(f.c1)
		}
		out := make([]float64, n)
		for i := 0; i < n; i++ {
			out[i] = f.c0[i] + x*(f.c1[i]-f.c0[i])
		}
		return out
	case 0, 1:
		if len(f.size) == 0 || len(f.samples) == 0 {
			return nil
		}
		norm := (t - domain0) / (domain1 - domain0)
		if domain1 == domain0 {
			norm = 0
		}
		enc0, enc1 := 0.0, float64(f.size[0]-1)
		if len(f.encode) >= 2 {
			enc0, enc1 = f.encode[0], f.encode[1]
		}
		pos := enc0 + norm*(enc1-enc0)
		if pos < 0 {
			pos = 0
		}
		if pos > float64(f.size[0]-1) {
			pos = float64(f.size[0] - 1)
		}
		i0 := int(math.Floor(pos))
		i1 := i0 + 1
		if i1 >= f.size[0] {
			i1 = i0
		}
		frac := pos - float64(i0)
		// Function outputs are stored with the first input varying fastest.
		components := len(f.samples) / f.size[0]
		if components < 1 {
			return nil
		}
		out := make([]float64, components)
		for c := 0; c < components; c++ {
			a := f.samples[i0*components+c]
			b := f.samples[i1*components+c]
			v := a + frac*(b-a)
			if len(f.decode) >= 2*c+2 {
				v = f.decode[2*c] + v*(f.decode[2*c+1]-f.decode[2*c])
			} else if len(f.rangeOut) >= 2*c+2 {
				v = f.rangeOut[2*c] + v*(f.rangeOut[2*c+1]-f.rangeOut[2*c])
			}
			out[c] = v
		}
		return out
	case 3:
		if len(f.functions) == 0 {
			return nil
		}
		idx := 0
		for idx < len(f.bounds) && t >= f.bounds[idx] {
			idx++
		}
		if idx >= len(f.functions) {
			idx = len(f.functions) - 1
		}
		lo, hi := domain0, domain1
		if idx > 0 && idx-1 < len(f.bounds) {
			lo = f.bounds[idx-1]
		}
		if idx < len(f.bounds) {
			hi = f.bounds[idx]
		}
		subT := t
		if len(f.subEncode) >= 2*(idx+1) && hi > lo {
			subT = f.subEncode[2*idx] + (t-lo)/(hi-lo)*(f.subEncode[2*idx+1]-f.subEncode[2*idx])
		}
		return f.functions[idx].eval(subT)
	}
	return nil
}

func (r *renderer) applyShading(name string) {
	obj := r.shadings[name]
	if obj == nil {
		return
	}
	p := r.doc.parser
	obj = p.resolve(obj)
	if obj == nil || obj.kind != objDict && obj.kind != objStream {
		return
	}
	shadeType := int(p.number(obj.dict["ShadingType"], 0))
	cs := p.imageColorSpace(obj.dict["ColorSpace"])
	fn := r.loadFunction(obj.dict["Function"])
	if shadeType >= 4 {
		r.applyMeshShading(obj, shadeType, cs, fn)
		return
	}
	if shadeType != 2 && shadeType != 3 {
		return
	}
	coords := numberArrayN(p.resolve(obj.dict["Coords"]))
	if fn == nil {
		return
	}
	bounds := r.clip.Intersect(r.img.Bounds())
	if box := numberArrayN(p.resolve(obj.dict["BBox"])); len(box) == 4 {
		bx0, by0 := r.state.ctm.apply(box[0], box[1])
		bx1, by1 := r.state.ctm.apply(box[2], box[3])
		br := image.Rect(int(math.Floor(math.Min(bx0, bx1))), int(math.Floor(math.Min(by0, by1))), int(math.Ceil(math.Max(bx0, bx1))), int(math.Ceil(math.Max(by0, by1))))
		bounds = bounds.Intersect(br)
	}
	if bounds.Empty() {
		return
	}
	inv, ok := r.state.ctm.inverse()
	if !ok {
		return
	}
	bg := numberArrayN(p.resolve(obj.dict["Background"]))
	extend := numberArrayN(p.resolve(obj.dict["Extend"]))
	ext0 := len(extend) > 0 && extend[0] != 0
	ext1 := len(extend) > 1 && extend[1] != 0
	var x0, y0, x1, y1, r0, r1, dx, dy, denom float64
	switch shadeType {
	case 2:
		if len(coords) < 4 {
			return
		}
		x0, y0, x1, y1 = coords[0], coords[1], coords[2], coords[3]
		dx, dy = x1-x0, y1-y0
		denom = dx*dx + dy*dy
	case 3:
		if len(coords) < 6 {
			return
		}
		x0, y0, r0 = coords[0], coords[1], coords[2]
		x1, y1, r1 = coords[3], coords[4], coords[5]
	default:
		return
	}
	tmp := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			px := float64(x) + .5
			py := float64(y) + .5
			sx, sy := inv.apply(px, py)
			var t float64
			valid := true
			switch shadeType {
			case 2:
				if denom < 1e-12 {
					t = 0
				} else {
					t = ((sx-x0)*dx + (sy-y0)*dy) / denom
				}
				if t < 0 {
					if !ext0 {
						valid = false
					}
					t = 0
				}
				if t > 1 {
					if !ext1 {
						valid = false
					}
					t = 1
				}
			case 3:
				t, valid = radialParameter(sx, sy, x0, y0, r0, x1, y1, r1, ext0, ext1)
			}
			var c color.RGBA
			if !valid {
				if len(bg) > 0 {
					c = shadingColor(cs, bg)
				} else {
					continue
				}
			} else {
				comps := fn.eval(t)
				if len(comps) == 0 {
					continue
				}
				c = shadingColor(cs, comps)
			}
			tmp.SetRGBA(x-bounds.Min.X, y-bounds.Min.Y, c)
		}
	}
	clip := r.beginPaint(bounds)
	if clip.Empty() {
		r.endPaint(clip)
		return
	}
	draw.Draw(r.dst(), clip, tmp, image.Point{X: clip.Min.X - bounds.Min.X, Y: clip.Min.Y - bounds.Min.Y}, draw.Over)
	r.endPaint(clip)
}

func radialParameter(px, py, x0, y0, r0, x1, y1, r1 float64, ext0, ext1 bool) (float64, bool) {
	dx, dy, dr := x1-x0, y1-y0, r1-r0
	ox, oy := x0-px, y0-py
	a := dx*dx + dy*dy - dr*dr
	b := -2 * (ox*dx + oy*dy + r0*dr)
	c := ox*ox + oy*oy - r0*r0
	var roots []float64
	if math.Abs(a) < 1e-12 {
		if math.Abs(b) < 1e-12 {
			return 0, false
		}
		roots = append(roots, -c/b)
	} else {
		disc := b*b - 4*a*c
		if disc < 0 {
			return 0, false
		}
		sq := math.Sqrt(disc)
		roots = append(roots, (-b-sq)/(2*a), (-b+sq)/(2*a))
	}
	best := math.Inf(1)
	found := false
	for _, t := range roots {
		if math.IsNaN(t) || math.IsInf(t, 0) {
			continue
		}
		rr := r0 + t*dr
		if rr < 0 {
			continue
		}
		if t >= 0 && t <= 1 {
			if !found || t < best {
				best = t
				found = true
			}
		}
	}
	if found {
		return best, true
	}
	if len(roots) > 0 {
		t := roots[0]
		if t < 0 {
			if !ext0 {
				return 0, false
			}
			t = 0
		} else if t > 1 {
			if !ext1 {
				return 0, false
			}
			t = 1
		}
		return t, true
	}
	return 0, false
}

func shadingColor(cs colorSpaceInfo, comps []float64) color.RGBA {
	if len(comps) == 0 {
		return color.RGBA{0, 0, 0, 255}
	}
	toByte := func(v float64) uint8 { return uint8(clamp01(v) * 255) }
	if cs.kind == "indexed" {
		idx := int(math.Round(comps[0] * 255))
		if idx >= 0 && idx < len(cs.palette) {
			return cs.palette[idx]
		}
		return color.RGBA{0, 0, 0, 255}
	}
	switch cs.kind {
	case "gray":
		g := toByte(comps[0])
		return color.RGBA{g, g, g, 255}
	case "cmyk":
		if len(comps) >= 4 {
			c, m, y, k := clamp01(comps[0]), clamp01(comps[1]), clamp01(comps[2]), clamp01(comps[3])
			return color.RGBA{uint8((1 - c) * (1 - k) * 255), uint8((1 - m) * (1 - k) * 255), uint8((1 - y) * (1 - k) * 255), 255}
		}
	default:
		if len(comps) >= 3 {
			return color.RGBA{toByte(comps[0]), toByte(comps[1]), toByte(comps[2]), 255}
		}
	}
	return color.RGBA{0, 0, 0, 255}
}

func (m matrix) inverse() (matrix, bool) {
	det := m.a*m.d - m.b*m.c
	if math.Abs(det) < 1e-12 {
		return matrix{}, false
	}
	ia := m.d / det
	ib := -m.b / det
	ic := -m.c / det
	id := m.a / det
	ie := -(ia*m.e + ic*m.f)
	iff := -(ib*m.e + id*m.f)
	return matrix{ia, ib, ic, id, ie, iff}, true
}

type meshVertex struct {
	x, y float64
	c    color.RGBA
}

type meshReader struct {
	data []byte
	bit  int
}

func (m *meshReader) readBits(n int) (uint64, bool) {
	if n == 0 {
		return 0, true
	}
	if n > 32 || m.bit+n > len(m.data)*8 {
		return 0, false
	}
	var v uint64
	for i := 0; i < n; i++ {
		b := (m.data[m.bit/8] >> uint(7-m.bit%8)) & 1
		v = v<<1 | uint64(b)
		m.bit++
	}
	return v, true
}

func (m *meshReader) align()        { m.bit = (m.bit + 7) &^ 7 }
func (m *meshReader) hasData() bool { return m.bit < len(m.data)*8 }

func meshComponent(reader *meshReader, bits int, decode []float64, index int) (float64, bool) {
	raw, ok := reader.readBits(bits)
	if !ok {
		return 0, false
	}
	maxv := float64((uint64(1) << uint(bits)) - 1)
	if maxv <= 0 {
		return 0, false
	}
	lo, hi := 0.0, 1.0
	if len(decode) > 2*index+1 {
		lo, hi = decode[2*index], decode[2*index+1]
	}
	return float64(raw)/maxv*(hi-lo) + lo, true
}

func (r *renderer) applyMeshShading(obj *Object, shadeType int, cs colorSpaceInfo, fn *pdfFunction) {
	p := r.doc.parser
	data, err := p.streamData(obj)
	if err != nil || len(data) == 0 {
		return
	}
	bitsPerCoordinate := int(p.number(obj.dict["BitsPerCoordinate"], 0))
	bitsPerComponent := int(p.number(obj.dict["BitsPerComponent"], 8))
	decode := numberArrayN(p.resolve(obj.dict["Decode"]))
	if bitsPerCoordinate < 1 || bitsPerCoordinate > 32 || bitsPerComponent < 1 || bitsPerComponent > 16 || len(decode) < 4 {
		return
	}
	components := cs.components
	if fn != nil {
		components = 1
	}
	if components <= 0 {
		components = 3
	}
	reader := &meshReader{data: data}
	readVertex := func(withFlag bool) (meshVertex, int, bool) {
		flag := 0
		if withFlag {
			bitsPerFlag := int(p.number(obj.dict["BitsPerFlag"], 0))
			if bitsPerFlag < 1 || bitsPerFlag > 8 {
				return meshVertex{}, 0, false
			}
			raw, ok := reader.readBits(bitsPerFlag)
			if !ok {
				return meshVertex{}, 0, false
			}
			flag = int(raw)
		}
		x, ok := meshComponent(reader, bitsPerCoordinate, decode, 0)
		if !ok {
			return meshVertex{}, 0, false
		}
		y, ok := meshComponent(reader, bitsPerCoordinate, decode, 1)
		if !ok {
			return meshVertex{}, 0, false
		}
		comps := make([]float64, components)
		for i := 0; i < components; i++ {
			v, ok := meshComponent(reader, bitsPerComponent, decode, 2+i)
			if !ok {
				return meshVertex{}, 0, false
			}
			comps[i] = v
		}
		if fn != nil {
			out := fn.eval(comps[0])
			if len(out) == 0 {
				return meshVertex{}, 0, false
			}
			comps = out
		}
		dx, dy := r.state.ctm.apply(x, y)
		return meshVertex{x: dx, y: dy, c: shadingColor(cs, comps)}, flag, true
	}

	var tris [][3]meshVertex
	switch shadeType {
	case 4:
		var vertices []meshVertex
		var ps []int
		verticesLeft := 0
		for reader.hasData() {
			v, flag, ok := readVertex(true)
			if !ok {
				break
			}
			vi := len(vertices)
			vertices = append(vertices, v)
			if verticesLeft == 0 {
				switch flag {
				case 0:
					verticesLeft = 3
				case 1:
					if len(ps) < 2 {
						return
					}
					ps = append(ps, ps[len(ps)-2], ps[len(ps)-1])
					verticesLeft = 1
				case 2:
					if len(ps) < 3 {
						return
					}
					ps = append(ps, ps[len(ps)-3], ps[len(ps)-1])
					verticesLeft = 1
				default:
					return
				}
			}
			ps = append(ps, vi)
			verticesLeft--
			reader.align()
		}
		for i := 0; i+2 < len(ps); i += 3 {
			tris = append(tris, [3]meshVertex{vertices[ps[i]], vertices[ps[i+1]], vertices[ps[i+2]]})
		}
	case 5:
		verticesPerRow := int(p.number(obj.dict["VerticesPerRow"], 0))
		if verticesPerRow < 2 {
			return
		}
		var verts []meshVertex
		for reader.hasData() {
			v, _, ok := readVertex(false)
			if !ok {
				break
			}
			verts = append(verts, v)
		}
		rows := len(verts) / verticesPerRow
		for y := 0; y+1 < rows; y++ {
			for x := 0; x+1 < verticesPerRow; x++ {
				i := y*verticesPerRow + x
				a, b, c, d := verts[i], verts[i+1], verts[i+verticesPerRow], verts[i+verticesPerRow+1]
				tris = append(tris, [3]meshVertex{a, b, c}, [3]meshVertex{b, d, c})
			}
		}
	case 6, 7:
		var coords []drawPoint
		var colors []color.RGBA
		readCoord := func() (drawPoint, bool) {
			x, ok := meshComponent(reader, bitsPerCoordinate, decode, 0)
			if !ok {
				return drawPoint{}, false
			}
			y, ok := meshComponent(reader, bitsPerCoordinate, decode, 1)
			if !ok {
				return drawPoint{}, false
			}
			dx, dy := r.state.ctm.apply(x, y)
			return drawPoint{dx, dy}, true
		}
		readColor := func() (color.RGBA, bool) {
			comps := make([]float64, components)
			for i := 0; i < components; i++ {
				v, ok := meshComponent(reader, bitsPerComponent, decode, 2+i)
				if !ok {
					return color.RGBA{}, false
				}
				comps[i] = v
			}
			if fn != nil {
				out := fn.eval(comps[0])
				if len(out) == 0 {
					return color.RGBA{}, false
				}
				comps = out
			}
			return shadingColor(cs, comps), true
		}
		var ps [16]int
		var csIdx [4]int
		bitsPerFlag := int(p.number(obj.dict["BitsPerFlag"], 2))
		if bitsPerFlag < 1 || bitsPerFlag > 8 {
			return
		}
	patchLoop:
		for reader.hasData() {
			minBits := bitsPerFlag + 2*bitsPerCoordinate + bitsPerComponent
			if len(data)*8-reader.bit < minBits {
				break
			}
			rawFlag, ok := reader.readBits(bitsPerFlag)
			if !ok {
				break
			}
			flag := int(rawFlag)
			if flag < 0 || flag > 3 {
				break patchLoop
			}
			nCoords, nColors := 12, 4
			if shadeType == 7 {
				nCoords = 16
			}
			if flag != 0 {
				nCoords, nColors = 8, 2
				if shadeType == 7 {
					nCoords = 12
				}
			}
			pi := len(coords)
			ci := len(colors)
			for i := 0; i < nCoords; i++ {
				c, ok := readCoord()
				if !ok {
					break patchLoop
				}
				coords = append(coords, c)
			}
			for i := 0; i < nColors; i++ {
				c, ok := readColor()
				if !ok {
					break patchLoop
				}
				colors = append(colors, c)
			}
			switch flag {
			case 0:
				ps[12], ps[13], ps[14], ps[15] = pi+3, pi+4, pi+5, pi+6
				ps[8], ps[11] = pi+2, pi+7
				ps[4], ps[7] = pi+1, pi+8
				ps[0], ps[1], ps[2], ps[3] = pi, pi+11, pi+10, pi+9
				csIdx[2], csIdx[3] = ci+1, ci+2
				csIdx[0], csIdx[1] = ci, ci+3
				if shadeType == 7 {
					ps[9], ps[10] = pi+13, pi+14
					ps[5], ps[6] = pi+12, pi+15
				}
			case 1:
				t1, t2, t3, t4 := ps[12], ps[13], ps[14], ps[15]
				ps[12], ps[13], ps[14], ps[15] = t4, pi, pi+1, pi+2
				ps[8], ps[11] = t3, pi+3
				ps[4], ps[7] = t2, pi+4
				ps[0], ps[1], ps[2], ps[3] = t1, pi+7, pi+6, pi+5
				if shadeType == 7 {
					ps[9], ps[10] = pi+9, pi+10
					ps[5], ps[6] = pi+8, pi+11
				}
				c1, c2 := csIdx[2], csIdx[3]
				csIdx[2], csIdx[3] = c2, ci
				csIdx[0], csIdx[1] = c1, ci+1
			case 2:
				t1, t2 := ps[15], ps[11]
				ps[12], ps[13], ps[14], ps[15] = ps[3], pi, pi+1, pi+2
				ps[8], ps[11] = ps[7], pi+3
				ps[4], ps[7] = t2, pi+4
				ps[0], ps[1], ps[2], ps[3] = t1, pi+7, pi+6, pi+5
				if shadeType == 7 {
					ps[9], ps[10] = pi+9, pi+10
					ps[5], ps[6] = pi+8, pi+11
				}
				t1 = csIdx[3]
				csIdx[2], csIdx[3] = csIdx[1], ci
				csIdx[0], csIdx[1] = t1, ci+1
			case 3:
				ps[12], ps[13], ps[14], ps[15] = ps[0], pi, pi+1, pi+2
				ps[8], ps[11] = ps[1], pi+3
				ps[4], ps[7] = ps[2], pi+4
				ps[0], ps[1], ps[2], ps[3] = ps[3], pi+7, pi+6, pi+5
				if shadeType == 7 {
					ps[9], ps[10] = pi+9, pi+10
					ps[5], ps[6] = pi+8, pi+11
				}
				csIdx[2], csIdx[3] = csIdx[0], ci
				csIdx[0], csIdx[1] = csIdx[1], ci+1
			}
			if shadeType == 6 {
				// Derive the four inner control points of the Coons patch.
				setInner := func(index int, a, d, b1, b2, c1, c2, e1, e2 int) {
					ax, ay := coords[a].x, coords[a].y
					dx, dy := coords[d].x, coords[d].y
					b1x, b1y := coords[b1].x, coords[b1].y
					b2x, b2y := coords[b2].x, coords[b2].y
					c1x, c1y := coords[c1].x, coords[c1].y
					c2x, c2y := coords[c2].x, coords[c2].y
					e1x, e1y := coords[e1].x, coords[e1].y
					e2x, e2y := coords[e2].x, coords[e2].y
					coords = append(coords, drawPoint{
						(-4*ax - dx + 6*(b1x+b2x) - 2*(c1x+c2x) + 3*(e1x+e2x)) / 9,
						(-4*ay - dy + 6*(b1y+b2y) - 2*(c1y+c2y) + 3*(e1y+e2y)) / 9,
					})
					ps[index] = len(coords) - 1
				}
				setInner(5, ps[0], ps[15], ps[4], ps[1], ps[12], ps[3], ps[13], ps[7])
				setInner(6, ps[3], ps[12], ps[2], ps[7], ps[0], ps[15], ps[4], ps[14])
				setInner(9, ps[12], ps[3], ps[8], ps[13], ps[0], ps[15], ps[11], ps[1])
				setInner(10, ps[15], ps[0], ps[11], ps[14], ps[12], ps[3], ps[2], ps[8])
			}
			tris = appendPatchTriangles(tris, coords, colors, ps, csIdx, 8)
		}
	}
	if len(tris) == 0 {
		return
	}
	r.drawMeshTriangles(tris)
}

// appendPatchTriangles evaluates a 4x4 Bezier control mesh on a regular grid
// and emits two triangles per cell. This covers both Coons (type 6) and
// tensor-product (type 7) patches once their 16 control points are arranged.
func appendPatchTriangles(tris [][3]meshVertex, coords []drawPoint, colors []color.RGBA, ps [16]int, cs [4]int, steps int) [][3]meshVertex {
	if steps < 2 {
		steps = 2
	}
	if len(coords) < 16 || len(colors) < 4 {
		return tris
	}
	verts := make([]meshVertex, 0, (steps+1)*(steps+1))
	for row := 0; row <= steps; row++ {
		v := float64(row) / float64(steps)
		bv := bezierBasis(v)
		cl := lerpColor(colors[cs[0]], colors[cs[2]], v)
		cr := lerpColor(colors[cs[1]], colors[cs[3]], v)
		for col := 0; col <= steps; col++ {
			u := float64(col) / float64(steps)
			bu := bezierBasis(u)
			var x, y float64
			for i := 0; i < 4; i++ {
				for j := 0; j < 4; j++ {
					m := bv[i] * bu[j]
					p := coords[ps[i*4+j]]
					x += p.x * m
					y += p.y * m
				}
			}
			verts = append(verts, meshVertex{x: x, y: y, c: lerpColor(cl, cr, u)})
		}
	}
	rowLen := steps + 1
	for row := 0; row < steps; row++ {
		for col := 0; col < steps; col++ {
			i := row*rowLen + col
			a, b, c, d := verts[i], verts[i+1], verts[i+rowLen], verts[i+rowLen+1]
			tris = append(tris, [3]meshVertex{a, b, c}, [3]meshVertex{b, d, c})
		}
	}
	return tris
}

func bezierBasis(t float64) [4]float64 {
	mt := 1 - t
	return [4]float64{mt * mt * mt, 3 * t * mt * mt, 3 * t * t * mt, t * t * t}
}

func lerpColor(a, b color.RGBA, t float64) color.RGBA {
	lerp := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t + .5) }
	return color.RGBA{lerp(a.R, b.R), lerp(a.G, b.G), lerp(a.B, b.B), 255}
}

func (r *renderer) drawMeshTriangles(tris [][3]meshVertex) {
	bounds := r.img.Bounds()
	tmp := image.NewRGBA(bounds)
	minX, minY := float64(bounds.Max.X), float64(bounds.Max.Y)
	maxX, maxY := float64(bounds.Min.X), float64(bounds.Min.Y)
	for _, tri := range tris {
		for _, v := range tri {
			if v.x < minX {
				minX = v.x
			}
			if v.y < minY {
				minY = v.y
			}
			if v.x > maxX {
				maxX = v.x
			}
			if v.y > maxY {
				maxY = v.y
			}
		}
		drawMeshTriangle(tmp, tri[0], tri[1], tri[2])
	}
	box := image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY))).Intersect(bounds)
	box = box.Intersect(r.clip)
	if box.Empty() {
		return
	}
	clip := r.beginPaint(box)
	if clip.Empty() {
		r.endPaint(clip)
		return
	}
	draw.Draw(r.dst(), clip, tmp, clip.Min, draw.Over)
	r.endPaint(clip)
}

func drawMeshTriangle(dst *image.RGBA, a, b, c meshVertex) {
	minX := int(math.Floor(math.Min(a.x, math.Min(b.x, c.x))))
	maxX := int(math.Ceil(math.Max(a.x, math.Max(b.x, c.x))))
	minY := int(math.Floor(math.Min(a.y, math.Min(b.y, c.y))))
	maxY := int(math.Ceil(math.Max(a.y, math.Max(b.y, c.y))))
	minX = max(minX, dst.Bounds().Min.X)
	minY = max(minY, dst.Bounds().Min.Y)
	maxX = min(maxX, dst.Bounds().Max.X)
	maxY = min(maxY, dst.Bounds().Max.Y)
	area := (b.x-a.x)*(c.y-a.y) - (b.y-a.y)*(c.x-a.x)
	if math.Abs(area) < 1e-9 {
		return
	}
	ar, ag, ab := int(a.c.R), int(a.c.G), int(a.c.B)
	br, bg, bb := int(b.c.R)-ar, int(b.c.G)-ag, int(b.c.B)-ab
	cr, cg, cb := int(c.c.R)-ar, int(c.c.G)-ag, int(c.c.B)-ab
	for y := minY; y < maxY; y++ {
		py := float64(y) + .5
		for x := minX; x < maxX; x++ {
			px := float64(x) + .5
			w0 := ((b.x-px)*(c.y-py) - (b.y-py)*(c.x-px)) / area
			w1 := ((c.x-px)*(a.y-py) - (c.y-py)*(a.x-px)) / area
			w2 := 1 - w0 - w1
			if w0 < -1e-6 || w1 < -1e-6 || w2 < -1e-6 {
				continue
			}
			dst.SetRGBA(x, y, color.RGBA{
				uint8(clamp01((float64(ar)+float64(br)*w1+float64(cr)*w2)/255) * 255),
				uint8(clamp01((float64(ag)+float64(bg)*w1+float64(cg)*w2)/255) * 255),
				uint8(clamp01((float64(ab)+float64(bb)*w1+float64(cb)*w2)/255) * 255),
				255,
			})
		}
	}
}
