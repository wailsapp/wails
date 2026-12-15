package gpudraw

const surfaceShader = clipShader + roundedShadowShader + `
var SurfaceBox vec4
var SurfaceRadius float
var SurfaceStroke float
var PaintKind int
var PaintAxis vec4
var ImageBox vec4
var ImageSize vec2
var ImageTexels vec2
var ImageRepeat vec2
var ImageAlpha float
var StopCount int
var StopOffsets [8]float
var StopColors [8]vec4
var ShadowMode int
var ShadowBox vec4
var ShadowRadius float
var ShadowBlur float

// i is a whole texel. Dividing from its center keeps an exact multiple of the size off
// a rounding edge: on OpenGL i/size can land just under the whole number, and floor
// then leaves the image, where the texture holds whatever it holds.
func imageTexel(i vec2) vec4 {
	if ImageRepeat.x > 0 { i.x -= ImageSize.x*floor((i.x+0.5)/ImageSize.x) }
	if ImageRepeat.y > 0 { i.y -= ImageSize.y*floor((i.y+0.5)/ImageSize.y) }
	return imageSrc0UnsafeAt(imageSrc0Origin()+clamp(i,vec2(0),ImageSize-vec2(1))+vec2(0.5))
}

// Each tap wraps on its own: bilinear across a tile's seam reads the far edge.
func imageBilinear(t vec2) vec4 {
	base := floor(t-vec2(0.5))
	f := t-vec2(0.5)-base
	a := mix(imageTexel(base),imageTexel(base+vec2(1,0)),f.x)
	b := mix(imageTexel(base+vec2(0,1)),imageTexel(base+vec2(1,1)),f.x)
	return mix(a,b,f.y)
}

func imagePaint(p vec2) vec4 {
	t := (p-ImageBox.xy)*ImageTexels
	c := vec4(0)
	if max(ImageTexels.x,ImageTexels.y) > 1.001 {
		// Reduced textures leave up to two texels a pixel: four taps across the
		// pixel's footprint hold still where one would alias.
		s := ImageTexels/8
		c = imageBilinear(t+s*vec2(-1,-3))+imageBilinear(t+s*vec2(3,-1))+imageBilinear(t+s*vec2(1,3))+imageBilinear(t+s*vec2(-3,1))
		c /= 4
	} else {
		c = imageBilinear(t)
	}
	edge := clamp(min(p-ImageBox.xy,ImageBox.xy+ImageBox.zw-p)+vec2(0.5),vec2(0),vec2(1))
	if ImageRepeat.x > 0 { edge.x = 1 }
	if ImageRepeat.y > 0 { edge.y = 1 }
	return c*edge.x*edge.y*ImageAlpha
}

func paintAt(p vec2) vec4 {
	t := float(0)
	if PaintKind == 3 {
		return imagePaint(p)
	}
	if PaintKind == 1 {
		t = dot(p-SurfaceBox.xy-PaintAxis.xy,PaintAxis.zw)
	} else if PaintKind == 2 {
		t = length((p-SurfaceBox.xy-PaintAxis.xy)/PaintAxis.zw)
	}
	c := StopColors[0]
	for i := 1; i < 8; i++ {
		if i >= StopCount { break }
		lo, hi := StopOffsets[i-1], StopOffsets[i]
		if t >= hi { c = StopColors[i] } else if t >= lo && hi > lo {
			return mix(StopColors[i-1],StopColors[i],clamp((t-lo)/(hi-lo),0,1))
		}
	}
	return c
}

func Fragment(position vec4, local vec2, color vec4) vec4 {
	p := position.xy-imageDstOrigin()+TargetOrigin
	d := roundedDistance(p-SurfaceBox.xy-SurfaceBox.zw/2, SurfaceBox.zw/2, SurfaceRadius)
	coverage := clamp(0.5-d,0,1)
	if ShadowMode > 0 {
		sd := roundedDistance(p-ShadowBox.xy-ShadowBox.zw/2, ShadowBox.zw/2, ShadowRadius)
		shadow := clamp(0.5-sd,0,1)
		if ShadowBox.z <= 0 || ShadowBox.w <= 0 { shadow = 0 }
		if ShadowBlur > 0 && ShadowBox.z > 0 && ShadowBox.w > 0 {
			shadow = blurredShadow(p-ShadowBox.xy-ShadowBox.zw/2,ShadowBox.zw/2,ShadowRadius,max(ShadowBlur/2,0.5))
		}
		if ShadowMode == 1 { coverage = (1-coverage)*shadow } else { coverage *= 1-shadow }
	} else if SurfaceStroke > 0 {
		half := max(SurfaceBox.zw/2-vec2(SurfaceStroke),vec2(0))
		inner := roundedDistance(p-SurfaceBox.xy-SurfaceBox.zw/2,half,max(SurfaceRadius-SurfaceStroke,0))
		coverage *= clamp(0.5+inner,0,1)
	}
	return paintAt(p)*coverage*clipCoverage(p)
}
`
