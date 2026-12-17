package pdf

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"io"
	"math"

	"golang.org/x/image/ccitt"
	"golang.org/x/image/math/f64"
)

func (r *renderer) drawImage(obj *Object) {
	p := r.doc.parser
	w := int(p.number(obj.dict["Width"], 0))
	h := int(p.number(obj.dict["Height"], 0))
	if w <= 0 || h <= 0 || w > 8192 || h > 8192 {
		return
	}
	data, err := p.streamData(obj)
	if err != nil {
		return
	}
	if p.boolValue(obj.dict["ImageMask"], false) {
		if img := r.inlineMaskImage(data, w, h, obj.dict); img != nil {
			r.paintImage(img)
		}
		return
	}
	filters := p.filterNames(obj.dict["Filter"])
	parms := p.filterParms(obj.dict["DecodeParms"])
	cs := p.imageColorSpace(obj.dict["ColorSpace"])
	bpc := int(p.number(obj.dict["BitsPerComponent"], 8))
	img := decodeImageStream(data, w, h, filters, parms, cs, bpc, p, obj)
	if img == nil {
		return
	}
	r.paintImage(img)
}

func (r *renderer) drawInlineImage(dict map[string]*Object, data []byte) {
	p := r.doc.parser
	for full, short := range map[string]string{
		"Width": "W", "Height": "H",
		"Filter": "F", "DecodeParms": "DP", "BitsPerComponent": "BPC",
		"ImageMask": "IM", "Decode": "D", "Intent": "Int",
	} {
		if dict[full] == nil {
			dict[full] = dict[short]
		}
	}
	obj := &Object{kind: objStream, dict: dict, raw: data, decrypted: true}
	w := int(p.number(dict["Width"], 0))
	h := int(p.number(dict["Height"], 0))
	if w <= 0 || h <= 0 || w > 8192 || h > 8192 {
		return
	}
	filters := p.filterNames(dict["Filter"])
	parms := p.filterParms(dict["DecodeParms"])
	csObj := dict["ColorSpace"]
	if csObj == nil {
		csObj = dict["CS"]
	}
	cs := p.imageColorSpace(csObj)
	bpc := int(p.number(dict["BitsPerComponent"], 8))
	decoded, err := p.decodeStream(obj)
	if err != nil {
		return
	}
	if p.boolValue(dict["ImageMask"], false) {
		if img := r.inlineMaskImage(decoded, w, h, dict); img != nil {
			r.paintImage(img)
		}
		return
	}
	img := decodeImageStream(decoded, w, h, filters, parms, cs, bpc, p, obj)
	if img == nil {
		return
	}
	r.paintImage(img)
}

func (r *renderer) inlineMaskImage(data []byte, w, h int, dict map[string]*Object) image.Image {
	stride := (w + 7) / 8
	if len(data) < stride*h {
		return nil
	}
	decode := numberArrayN(r.doc.parser.resolve(dict["Decode"]))
	invert := len(decode) >= 2 && decode[0] > decode[1]
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	ink := r.state.fill
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			bit := (data[y*stride+x/8] >> uint(7-x%8)) & 1
			paint := bit != 0
			if invert {
				paint = !paint
			}
			if paint {
				img.SetRGBA(x, y, color.RGBA{R: ink.R, G: ink.G, B: ink.B, A: ink.A})
			}
		}
	}
	return img
}

func (r *renderer) paintImage(img image.Image) {
	x0, y0 := r.state.ctm.apply(0, 0)
	x1, y1 := r.state.ctm.apply(1, 0)
	x2, y2 := r.state.ctm.apply(0, 1)
	x3, y3 := r.state.ctm.apply(1, 1)
	minX, maxX := math.Min(math.Min(x0, x1), math.Min(x2, x3)), math.Max(math.Max(x0, x1), math.Max(x2, x3))
	minY, maxY := math.Min(math.Min(y0, y1), math.Min(y2, y3)), math.Max(math.Max(y0, y1), math.Max(y2, y3))
	target := image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY))).Intersect(r.img.Bounds())
	clip := r.clip.Intersect(target)
	if clip.Empty() {
		return
	}
	// Map source pixels through the image's unit square and the current CTM,
	// so rotated and sheared image placements are not painted axis-aligned.
	srcBounds := img.Bounds()
	dx, dy := float64(srcBounds.Dx()), float64(srcBounds.Dy())
	if dx <= 0 || dy <= 0 {
		return
	}
	tmp := image.NewRGBA(image.Rect(0, 0, target.Dx(), target.Dy()))
	aff := f64.Aff3{
		r.state.ctm.a / dx, -r.state.ctm.c / dy, r.state.ctm.e + r.state.ctm.c - float64(target.Min.X),
		r.state.ctm.b / dx, -r.state.ctm.d / dy, r.state.ctm.f + r.state.ctm.d - float64(target.Min.Y),
	}
	drawAffineImage(tmp, aff, img, srcBounds)
	bounds := r.beginPaint(clip)
	if bounds.Empty() {
		r.endPaint(bounds)
		return
	}
	draw.Draw(r.dst(), bounds, tmp, image.Point{X: bounds.Min.X - target.Min.X, Y: bounds.Min.Y - target.Min.Y}, draw.Over)
	r.endPaint(bounds)
}

func decodeImageStream(data []byte, w, h int, filters []string, parms []*Object, cs colorSpaceInfo, bpc int, p *parser, obj *Object) image.Image {
	if len(filters) == 0 {
		return samplesToImage(data, w, h, cs, bpc, p, obj)
	}
	for i, filter := range filters {
		var parm *Object
		if i < len(parms) {
			parm = parms[i]
		}
		switch filter {
		case "DCTDecode", "DCT":
			img, err := jpeg.Decode(bytes.NewReader(data))
			if err != nil {
				return nil
			}
			return img
		case "JPXDecode":
			if img := decodeJPX(data); img != nil {
				return img
			}
			return nil
		case "JBIG2Decode":
			if img := decodeJBIG2(data, w, h, parm, p); img != nil {
				return img
			}
			return nil
		case "CCITTFaxDecode", "CCF":
			return decodeCCITT(data, w, h, parm, p)
		}
	}
	return samplesToImage(data, w, h, cs, bpc, p, obj)
}

func decodeCCITT(data []byte, w, h int, parm *Object, p *parser) image.Image {
	columns := int(p.number(p.dictValue(parm, "Columns"), float64(w)))
	rows := int(p.number(p.dictValue(parm, "Rows"), float64(h)))
	if columns <= 0 {
		columns = w
	}
	if rows <= 0 {
		rows = h
	}
	if columns > 1<<20 || rows > 1<<20 {
		return nil
	}
	k := int(p.number(p.dictValue(parm, "K"), 0))
	subFormat := ccitt.Group3
	if k < 0 {
		subFormat = ccitt.Group4
	}
	opts := &ccitt.Options{
		Align:  p.boolValue(p.dictValue(parm, "EncodedByteAlign"), false),
		Invert: p.boolValue(p.dictValue(parm, "BlackIs1"), false),
	}
	raw, err := io.ReadAll(io.LimitReader(ccitt.NewReader(bytes.NewReader(data), ccitt.MSB, subFormat, columns, rows, opts), int64(rows*((columns+7)/8)+1)))
	if err != nil {
		return nil
	}
	stride := (columns + 7) / 8
	if len(raw) < stride*rows {
		return nil
	}
	img := image.NewRGBA(image.Rect(0, 0, columns, rows))
	for y := 0; y < rows; y++ {
		row := raw[y*stride:]
		for x := 0; x < columns; x++ {
			bit := (row[x/8] >> uint(7-x%8)) & 1
			v := uint8(0)
			if bit != 0 {
				v = 255
			}
			img.SetRGBA(x, y, color.RGBA{v, v, v, 255})
		}
	}
	return img
}

type colorSpaceInfo struct {
	kind       string // grey, rgb, cmyk, indexed
	components int
	palette    []color.RGBA
	base       *colorSpaceInfo
}

func (p *parser) imageColorSpace(obj *Object) colorSpaceInfo {
	obj = p.resolve(obj)
	if obj == nil {
		return colorSpaceInfo{kind: "rgb", components: 3}
	}
	if obj.kind == objName {
		switch obj.name {
		case "DeviceGray", "G", "CalGray":
			return colorSpaceInfo{kind: "gray", components: 1}
		case "DeviceCMYK", "CMYK":
			return colorSpaceInfo{kind: "cmyk", components: 4}
		default:
			return colorSpaceInfo{kind: "rgb", components: 3}
		}
	}
	if obj.kind != objArray || len(obj.array) == 0 {
		return colorSpaceInfo{kind: "rgb", components: 3}
	}
	family := p.name(obj.array[0], "")
	switch family {
	case "DeviceGray", "CalGray":
		return colorSpaceInfo{kind: "gray", components: 1}
	case "DeviceRGB", "CalRGB":
		return colorSpaceInfo{kind: "rgb", components: 3}
	case "DeviceCMYK":
		return colorSpaceInfo{kind: "cmyk", components: 4}
	case "ICCBased":
		if len(obj.array) > 1 {
			stream := p.resolve(obj.array[1])
			if stream != nil && stream.kind == objStream {
				switch int(p.number(stream.dict["N"], 3)) {
				case 1:
					return colorSpaceInfo{kind: "gray", components: 1}
				case 4:
					return colorSpaceInfo{kind: "cmyk", components: 4}
				}
			}
		}
		return colorSpaceInfo{kind: "rgb", components: 3}
	case "Indexed", "I":
		info := colorSpaceInfo{kind: "indexed", components: 1}
		if len(obj.array) >= 4 {
			base := p.imageColorSpace(obj.array[1])
			info.base = &base
			hival := int(p.number(obj.array[2], 0))
			if hival < 0 || hival > 4096 {
				hival = 255
			}
			lookup := p.resolve(obj.array[3])
			var table []byte
			if lookup != nil && lookup.kind == objString {
				table = lookup.data
			} else if lookup != nil && lookup.kind == objStream {
				table, _ = p.streamData(lookup)
			}
			components := 3
			if info.base != nil {
				components = info.base.components
			}
			if components <= 0 {
				components = 3
			}
			if len(table) >= (hival+1)*components {
				info.palette = make([]color.RGBA, hival+1)
				for i := 0; i <= hival; i++ {
					info.palette[i] = baseColorAt(*info.base, table[i*components:(i+1)*components])
				}
			}
		}
		return info
	case "Separation":
		return colorSpaceInfo{kind: "gray", components: 1}
	case "DeviceN":
		n := 1
		if len(obj.array) > 1 {
			if names := p.resolve(obj.array[1]); names != nil && names.kind == objArray {
				n = len(names.array)
			}
		}
		if n == 4 {
			return colorSpaceInfo{kind: "cmyk", components: 4}
		}
		if n == 3 {
			return colorSpaceInfo{kind: "rgb", components: 3}
		}
		return colorSpaceInfo{kind: "gray", components: 1}
	case "Pattern":
		return colorSpaceInfo{kind: "rgb", components: 3}
	}
	return colorSpaceInfo{kind: "rgb", components: 3}
}

func baseColorAt(base colorSpaceInfo, v []byte) color.RGBA {
	switch base.kind {
	case "gray":
		g := v[0]
		return color.RGBA{g, g, g, 255}
	case "cmyk":
		c, m, y, k := v[0], v[1], v[2], v[3]
		return color.RGBA{uint8((255 - c) * (255 - k) / 255), uint8((255 - m) * (255 - k) / 255), uint8((255 - y) * (255 - k) / 255), 255}
	default:
		return color.RGBA{v[0], v[1], v[2], 255}
	}
}

func samplesToImage(data []byte, w, h int, cs colorSpaceInfo, bpc int, p *parser, obj *Object) image.Image {
	components := cs.components
	if components <= 0 {
		components = 3
	}
	if bpc != 1 && bpc != 2 && bpc != 4 && bpc != 8 && bpc != 16 {
		return nil
	}
	decode := numberArrayN(p.resolve(obj.dict["Decode"]))
	invert := len(decode) >= 2 && decode[0] > decode[1]
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	rowBytes := (w*components*bpc + 7) / 8
	if len(data) < rowBytes*h {
		return nil
	}
	maxInt := (1 << bpc) - 1
	maxv := float64(maxInt)
	sampleAt := func(row []byte, index int) int {
		if bpc == 16 {
			off := index * 2
			if off+1 >= len(row) {
				return 0
			}
			return int(row[off])<<8 | int(row[off+1])
		}
		bit := index * bpc
		if bit/8 >= len(row) {
			return 0
		}
		shift := 8 - bpc - bit%8
		return int((row[bit/8] >> uint(shift)) & byte(maxInt))
	}
	for y := 0; y < h; y++ {
		row := data[y*rowBytes : (y+1)*rowBytes]
		for x := 0; x < w; x++ {
			var c color.RGBA
			if cs.kind == "indexed" {
				idx := sampleAt(row, x)
				if idx >= 0 && idx < len(cs.palette) {
					c = cs.palette[idx]
				} else {
					c = color.RGBA{0, 0, 0, 255}
				}
				img.SetRGBA(x, y, c)
				continue
			}
			switch components {
			case 1:
				v := sampleAt(row, x)
				g := uint8(float64(v) / maxv * 255)
				if invert {
					g = 255 - g
				}
				c = color.RGBA{g, g, g, 255}
			case 3:
				r := sampleAt(row, x*3)
				g := sampleAt(row, x*3+1)
				b := sampleAt(row, x*3+2)
				rr := uint8(float64(r) / maxv * 255)
				gg := uint8(float64(g) / maxv * 255)
				bb := uint8(float64(b) / maxv * 255)
				if invert {
					rr, gg, bb = 255-rr, 255-gg, 255-bb
				}
				c = color.RGBA{rr, gg, bb, 255}
			case 4:
				cc := sampleAt(row, x*4)
				m := sampleAt(row, x*4+1)
				yy := sampleAt(row, x*4+2)
				k := sampleAt(row, x*4+3)
				c = color.RGBA{
					uint8((maxv - float64(cc)) * (maxv - float64(k)) / maxv),
					uint8((maxv - float64(m)) * (maxv - float64(k)) / maxv),
					uint8((maxv - float64(yy)) * (maxv - float64(k)) / maxv),
					255,
				}
			default:
				v := sampleAt(row, x*components)
				g := uint8(float64(v) / maxv * 255)
				c = color.RGBA{g, g, g, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

// drawAffineImage maps source pixels into dst through aff. It is used instead of
// a generic transformer so negative determinant (PDF's Y-up image space) and
// integer-bound images behave uniformly.
func drawAffineImage(dst *image.RGBA, aff f64.Aff3, src image.Image, sr image.Rectangle) {
	det := aff[0]*aff[4] - aff[1]*aff[3]
	if math.Abs(det) < 1e-12 {
		return
	}
	i00 := aff[4] / det
	i01 := -aff[1] / det
	i02 := (aff[1]*aff[5] - aff[4]*aff[2]) / det
	i10 := -aff[3] / det
	i11 := aff[0] / det
	i12 := (aff[3]*aff[2] - aff[0]*aff[5]) / det
	b := dst.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			px, py := float64(x)+.5, float64(y)+.5
			sx := i00*px + i01*py + i02
			sy := i10*px + i11*py + i12
			if sx < float64(sr.Min.X) || sy < float64(sr.Min.Y) || sx >= float64(sr.Max.X) || sy >= float64(sr.Max.Y) {
				continue
			}
			c := sampleBilinear(src, sx-.5, sy-.5, sr)
			if c.A != 0 {
				dst.SetRGBA(x, y, color.RGBAModel.Convert(c).(color.RGBA))
			}
		}
	}
}

func sampleBilinear(src image.Image, x, y float64, sr image.Rectangle) color.NRGBA {
	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	tx := x - float64(x0)
	ty := y - float64(y0)
	at := func(px, py int) color.NRGBA {
		if px < sr.Min.X {
			px = sr.Min.X
		}
		if py < sr.Min.Y {
			py = sr.Min.Y
		}
		if px >= sr.Max.X {
			px = sr.Max.X - 1
		}
		if py >= sr.Max.Y {
			py = sr.Max.Y - 1
		}
		return color.NRGBAModel.Convert(src.At(px, py)).(color.NRGBA)
	}
	c00, c10 := at(x0, y0), at(x0+1, y0)
	c01, c11 := at(x0, y0+1), at(x0+1, y0+1)
	blend := func(a, b float64, t float64) float64 { return a*(1-t) + b*t }
	row := func(a, b, c, d uint8) float64 {
		return blend(blend(float64(a), float64(b), tx), blend(float64(c), float64(d), tx), ty)
	}
	return color.NRGBA{
		R: uint8(row(c00.R, c10.R, c01.R, c11.R)),
		G: uint8(row(c00.G, c10.G, c01.G, c11.G)),
		B: uint8(row(c00.B, c10.B, c01.B, c11.B)),
		A: uint8(row(c00.A, c10.A, c01.A, c11.A)),
	}
}
