package gpudraw

import (
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// Thin SVG strokes in Chromium's CPU rasterizer use axis-projected hairline
// coverage. Ordinary round stroke geometry is visibly heavier on diagonals.
// This builder prepares small line segments once; coverage is evaluated by a
// GPU shader. It never rasterizes pixels or reads the render target on the CPU.
type hairSegment struct {
	points [4][2]float32
	cubic  bool
}
type iconHairline struct {
	paths          [][][2]float32
	segments       []hairSegment
	points         [][2]float32
	start, current [2]float32
}

func (p *iconHairline) finish(closed bool) {
	if len(p.segments) == 0 {
		return
	}
	if !closed {
		first, last := &p.segments[0], &p.segments[len(p.segments)-1]
		first.points[0] = extendHairCap(first.points[0], first.points[1])
		n := 1
		if last.cubic {
			n = 3
		}
		last.points[n] = extendHairCap(last.points[n], last.points[n-1])
	}
	p.points = [][2]float32{p.segments[0].points[0]}
	for _, s := range p.segments {
		if s.cubic {
			p.curve(s.points[0], s.points[1], s.points[2], s.points[3])
		} else {
			p.points = append(p.points, s.points[1])
		}
	}
	p.paths = append(p.paths, p.points)
	p.segments = nil
	p.points = nil
}
func extendHairCap(a, z [2]float32) [2]float32 {
	dx, dy := float64(a[0]-z[0]), float64(a[1]-z[1])
	length := math.Hypot(dx, dy)
	if length == 0 {
		return a
	}
	scale := math.Pi / 8 / length
	return [2]float32{a[0] + float32(dx*scale), a[1] + float32(dy*scale)}
}
func (p *iconHairline) MoveTo(x, y float32) {
	p.finish(false)
	p.start = [2]float32{x, y}
	p.current = p.start
}
func (p *iconHairline) LineTo(x, y float32) {
	end := [2]float32{x, y}
	p.segments = append(p.segments, hairSegment{points: [4][2]float32{p.current, end}})
	p.current = end
}
func (p *iconHairline) Close() { p.LineTo(p.start[0], p.start[1]); p.finish(true) }
func (p *iconHairline) QuadTo(x1, y1, x, y float32) {
	a := p.current
	p.CubicTo(a[0]+(x1-a[0])*2/3, a[1]+(y1-a[1])*2/3, x+(x1-x)*2/3, y+(y1-y)*2/3, x, y)
}
func (p *iconHairline) CubicTo(x1, y1, x2, y2, x, y float32) {
	end := [2]float32{x, y}
	p.segments = append(p.segments, hairSegment{points: [4][2]float32{p.current, {x1, y1}, {x2, y2}, end}, cubic: true})
	p.current = end
}

// Subdivision budget follows Skia's cubic hairline flatness bound; see
// SKIA-LICENSE and the source attribution in docs/icons.md.
func (p *iconHairline) curve(a, b, c, d [2]float32) {
	difference := float64(0)
	for axis := range 2 {
		difference = max(difference, math.Abs(float64(b[axis]-(2*a[axis]+d[axis])/3)), math.Abs(float64(c[axis]-(a[axis]+2*d[axis])/3)))
	}
	segments := 1
	for tolerance := .125; difference >= tolerance && segments < 512; tolerance *= 4 {
		segments *= 2
	}
	for i := 1; i <= segments; i++ {
		t := float32(i) / float32(segments)
		u := 1 - t
		point := [2]float32{}
		for axis := range 2 {
			point[axis] = u*u*u*a[axis] + 3*u*u*t*b[axis] + 3*u*t*t*c[axis] + t*t*t*d[axis]
		}
		p.points = append(p.points, point)
	}
}

func (b *Backend) strokeIconHairline(dst *gpu.Image, element lucide.Element, key iconKey) {
	if b.icons.hairline == nil {
		var err error
		b.icons.hairline, err = gpu.NewShader([]byte(iconHairlineShader))
		if err != nil {
			panic(err)
		}
	}
	var path iconHairline
	element.Trace(&path, float32(key.size/24), float32(key.fx), float32(key.fy))
	path.finish(false)
	var vertices []gpu.Vertex
	var indices []uint32
	alpha := float32(math.Floor(float64(key.alpha)*math.Floor(key.width*256)/256)) / 255
	for _, points := range path.paths {
		for i := 1; i < len(points); i++ {
			a, z := points[i-1], points[i]
			// Match the reference rasterizer's 1/64-pixel endpoint precision.
			for k := range 2 {
				a[k] = float32(math.Trunc(float64(a[k])*64)) / 64
				z[k] = float32(math.Trunc(float64(z[k])*64)) / 64
			}
			left, top, right, bottom := float32(math.Floor(float64(min(a[0], z[0])-1))), float32(math.Floor(float64(min(a[1], z[1])-1))), float32(math.Ceil(float64(max(a[0], z[0])+1))), float32(math.Ceil(float64(max(a[1], z[1])+1)))
			first := uint32(len(vertices))
			for _, xy := range [4][2]float32{{left, top}, {right, top}, {left, bottom}, {right, bottom}} {
				vertices = append(vertices, gpu.Vertex{DstX: xy[0], DstY: xy[1], ColorR: alpha, ColorG: alpha, ColorB: alpha, ColorA: alpha, Custom0: a[0], Custom1: a[1], Custom2: z[0], Custom3: z[1]})
			}
			indices = append(indices, first, first+1, first+2, first+1, first+3, first+2)
		}
	}
	dst.DrawTrianglesShader32(vertices, indices, b.icons.hairline, nil)
	b.shared.stats.DrawCalls++
}

const iconHairlineShader = `//kage:unit pixels
package main
func Fragment(position vec4, source vec2, color vec4, ends vec4) vec4 {
 p:=position.xy-imageDstOrigin()
 a,z:=ends.xy,ends.zw
 if abs(z.x-a.x)<abs(z.y-a.y) {p=p.yx;a=a.yx;z=z.yx}
 if a.x>z.x {a,z=z,a}
 if z.x-a.x<0.00001 {return vec4(0)}
 center:=a.y+(p.x-a.x)*(z.y-a.y)/(z.x-a.x)
 minor:=clamp(1-abs(p.y-center),0,1)
 major:=clamp(min(p.x+0.5,z.x)-max(p.x-0.5,a.x),0,1)
 coverage:=floor(minor*255)*major/255
 return color*coverage
}
`
