// Package windowshader shares the window shaders with the Direct3D bytecode generator.
package windowshader

const Clip = `
//kage:unit pixels
package main

var TargetOrigin vec2
var ClipCount int
var ClipBoxes [16]vec4
var ClipParams [16]vec2
var ClipRowsX [16]vec3
var ClipRowsY [16]vec3
var ClipRowsW [16]vec3

func roundedDistance(p vec2, half vec2, radius float) float {
	q := abs(p) - half + vec2(radius)
	return length(max(q, vec2(0))) + min(max(q.x, q.y), 0) - radius
}

func clipCoverage(p vec2) float {
	coverage := float(1)
	for i := 0; i < 16; i++ {
		if i >= ClipCount { break }
		w:=dot(ClipRowsW[i],vec3(p,1))
		if w<=0 || w>1000000 {return 0}
		q := vec2(dot(ClipRowsX[i], vec3(p, 1)), dot(ClipRowsY[i], vec3(p, 1)))/w
		d := roundedDistance(q - ClipBoxes[i].xy, ClipBoxes[i].zw, ClipParams[i].x)
		c := clamp(0.5 - d, 0, 1)
		if ClipParams[i].y > 0 { c = 1-c }
		coverage *= c
	}
	return coverage
}
`

const Shape = Clip + `
func segmentDistance(p, a, b vec2) float {
	delta := b-a
	u := clamp(dot(p-a, delta)/max(dot(delta,delta), 0.000001), 0, 1)
	return length(p-a-u*delta)
}

func Fragment(position vec4, local vec2, color vec4, shape vec4) vec4 {
	tint := color
	coverage := float(1)
	if color.a < 0 {
		// Both capsules contribute to one coverage value and one alpha blend.
		d := min(segmentDistance(local,vec2(0),vec2(shape.x,0)), segmentDistance(local,vec2(shape.x,0),shape.yz))-shape.w
		tint.a = -color.a
		coverage = clamp(0.5-d,0,1)
	} else if shape.z >= 0 {
		d := roundedDistance(local, shape.xy, shape.z)
		coverage = clamp(0.5-d, 0, 1)
		if shape.w > 0 {
			innerHalf := max(shape.xy-vec2(shape.w), vec2(0))
			inner := roundedDistance(local, innerHalf, max(shape.z-shape.w, 0))
			coverage *= clamp(0.5+inner, 0, 1)
		} else if shape.w < 0 {
			// Smooth Gaussian-like falloff, evaluated entirely by the GPU.
			sigma := max(-shape.w, 0.5)
			coverage = 1 / (1+exp(1.702*d/sigma))
		}
	}
	return tint * coverage * clipCoverage(position.xy-imageDstOrigin()+TargetOrigin)
}
`

const Texture = Clip + `
func Fragment(position vec4, texel vec2, color vec4, sampling vec4) vec4 {
	if sampling.x > 0 {
		return imageSrc0At(floor(texel)+vec2(0.5)) * color * clipCoverage(position.xy-imageDstOrigin()+TargetOrigin)
	}
	// Explicit bilinear sampling also handles scaled live previews and ghosts.
	// Interpolate fractions near the source's local origin, so moving a glyph
	// in the atlas cannot discard fractional precision before sampling.
	p := sampling.yz - vec2(0.5)
	origin := floor(texel-sampling.yz+vec2(0.5))
	base := origin + floor(p) + vec2(0.5)
	f := fract(p)
	a := mix(imageSrc0At(base), imageSrc0At(base+vec2(1, 0)), f.x)
	b := mix(imageSrc0At(base+vec2(0, 1)), imageSrc0At(base+vec2(1, 1)), f.x)
	return mix(a, b, f.y) * color * clipCoverage(position.xy-imageDstOrigin()+TargetOrigin)
}
`

// A texture batch may contain shape vertices too: its bound source is used only
// by texture vertices. Their negative Custom0 distinguishes sampling from the
// nonnegative half-widths, segment lengths and polygon tags of shape vertices.
// -1 filters and -2 copies nearest; every shape parameter remains unchanged.
// Legacy shaders above remain independent pixel references for this path.
const MixedTexture = Clip + `
func segmentDistance(p, a, b vec2) float {
	delta := b-a
	u := clamp(dot(p-a, delta)/max(dot(delta,delta), 0.000001), 0, 1)
	return length(p-a-u*delta)
}

// smoothed thickens a glyph's coverage as macOS font smoothing does: k is the
// curve the backend chose for its size and colour, and 0 leaves it alone.
func smoothed(s vec4, k float) vec4 {
	if k <= 1 || s.a <= 0 {
		return s
	}
	return s * (pow(s.a, 1/k) / s.a)
}

func textureColor(texel vec2, color vec4, sampling vec4) vec4 {
	if sampling.x < -1.5 {
		return smoothed(imageSrc0At(floor(texel)+vec2(0.5)), sampling.w) * color
	}
	// Explicit bilinear sampling also handles scaled live previews and ghosts.
	// Interpolate fractions near the source's local origin, so moving a glyph
	// in the atlas cannot discard fractional precision before sampling.
	p := sampling.yz - vec2(0.5)
	origin := floor(texel-sampling.yz+vec2(0.5))
	base := origin + floor(p) + vec2(0.5)
	f := fract(p)
	a := mix(imageSrc0At(base), imageSrc0At(base+vec2(1, 0)), f.x)
	b := mix(imageSrc0At(base+vec2(0, 1)), imageSrc0At(base+vec2(1, 1)), f.x)
	return smoothed(mix(a, b, f.y), sampling.w) * color
}

func Fragment(position vec4, local vec2, color vec4, shape vec4) vec4 {
	if shape.x < 0 {
		return textureColor(local, color, shape) * clipCoverage(position.xy-imageDstOrigin()+TargetOrigin)
	}
	tint := color
	coverage := float(1)
	if color.a < 0 {
		// Both capsules contribute to one coverage value and one alpha blend.
		d := min(segmentDistance(local,vec2(0),vec2(shape.x,0)), segmentDistance(local,vec2(shape.x,0),shape.yz))-shape.w
		tint.a = -color.a
		coverage = clamp(0.5-d,0,1)
	} else if shape.z >= 0 {
		d := roundedDistance(local, shape.xy, shape.z)
		coverage = clamp(0.5-d, 0, 1)
		if shape.w > 0 {
			innerHalf := max(shape.xy-vec2(shape.w), vec2(0))
			inner := roundedDistance(local, innerHalf, max(shape.z-shape.w, 0))
			coverage *= clamp(0.5+inner, 0, 1)
		} else if shape.w < 0 {
			// Smooth Gaussian-like falloff, evaluated entirely by the GPU.
			sigma := max(-shape.w, 0.5)
			coverage = 1 / (1+exp(1.702*d/sigma))
		}
	}
	return tint * coverage * clipCoverage(position.xy-imageDstOrigin()+TargetOrigin)
}
`
