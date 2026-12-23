package gpudraw

// All passes sample clamped, explicit bilinear pixels. Source image origins can
// move in Ebitengine's atlas and are deliberately resolved in the shader.
const glassSamplingShader = `
func glassSample0(p, size vec2) vec4 {
	p = clamp(p-vec2(0.5), vec2(0), max(size-vec2(1), vec2(0)))
	base := floor(p)+vec2(0.5)+imageSrc0Origin()
	f := fract(p)
	a := mix(imageSrc0At(base), imageSrc0At(base+vec2(1,0)), f.x)
	b := mix(imageSrc0At(base+vec2(0,1)), imageSrc0At(base+vec2(1,1)), f.x)
	return mix(a,b,f.y)
}
`

const glassDownsampleShader = `//kage:unit pixels
package main
var SampleSize vec2
var Downsample float
` + glassSamplingShader + `
func Fragment(position vec4, texel vec2, color vec4) vec4 {
	p := (position.xy-imageDstOrigin())*Downsample
	d := Downsample*0.25
	return (glassSample0(p+vec2(-d,-d),SampleSize)+glassSample0(p+vec2(d,-d),SampleSize)+glassSample0(p+vec2(-d,d),SampleSize)+glassSample0(p+vec2(d,d),SampleSize))*0.25
}
`

const glassBlurShader = `//kage:unit pixels
package main
var SampleSize vec2
var BlurDirection vec2
` + glassSamplingShader + `
func Fragment(position vec4, texel vec2, color vec4) vec4 {
	p := position.xy-imageDstOrigin()
	result := glassSample0(p, SampleSize)*0.2270270270
	weights := [4]float{0.1945945946, 0.1216216216, 0.0540540541, 0.0162162162}
	for i := 0; i < 4; i++ {
		d := BlurDirection*float(i+1)
		result += (glassSample0(p+d,SampleSize)+glassSample0(p-d,SampleSize))*weights[i]
	}
	return result
}
`

const glassMaterialShader = clipShader + glassSamplingShader + `
var GlassCount int
var GlassBoxes [8]vec4
var GlassRadii [8]float
var GlassMerge float
var GlassScale float
var GlassClear bool
var GlassFrost float
var GlassMagnify float
var GlassTint vec4
var GlassSaturation float
var GlassOptics vec2 // Optical thickness and curved-edge width, in logical pixels.
var GlassInteraction vec4
var Snapshot vec4
var BlurSize vec2
var Downsample float

func glassSampleBlur(p vec2) vec4 {
	p = clamp(p/Downsample-vec2(0.5),vec2(0),max(BlurSize-vec2(1),vec2(0)))
	base := floor(p)+vec2(0.5)+imageSrc0Origin()
	f := fract(p)
	a := mix(imageSrc1AtFromSrc0Pos(base),imageSrc1AtFromSrc0Pos(base+vec2(1,0)),f.x)
	b := mix(imageSrc1AtFromSrc0Pos(base+vec2(0,1)),imageSrc1AtFromSrc0Pos(base+vec2(1,1)),f.x)
	return mix(a,b,f.y)
}

// Distance and its analytic outward normal. Blending normals by the smooth-min
// interpolation weight keeps refraction continuous while two lobes join.
func glassRoundedField(p, half vec2, radius float) vec3 {
	q := abs(p)-half+vec2(radius)
	v := max(q,vec2(0))
	normal := vec2(0,1)
	if q.x > q.y { normal = vec2(1,0) }
	if dot(v,v) > 0.000001 { normal = normalize(v) }
	normal *= sign(p)
	return vec3(length(v)+min(max(q.x,q.y),0)-radius,normal)
}

func glassField(p vec2) (vec3,vec2) {
	center := GlassBoxes[0].xy
	field := glassRoundedField(p-GlassBoxes[0].xy,GlassBoxes[0].zw,GlassRadii[0])
	for i := 1; i < 8; i++ {
		if i >= GlassCount { break }
		next := glassRoundedField(p-GlassBoxes[i].xy,GlassBoxes[i].zw,GlassRadii[i])
		if GlassMerge > 0 {
			h := clamp(0.5+0.5*(field.x-next.x)/GlassMerge,0,1)
			field = mix(field,next,h)-vec3(GlassMerge*h*(1-h),0,0)
			center = mix(center,GlassBoxes[i].xy,h)
		} else if next.x < field.x { field = next; center = GlassBoxes[i].xy }
	}
	return field,center
}

func Fragment(position vec4, texel vec2, color vec4) vec4 {
	p := position.xy-imageDstOrigin()+TargetOrigin
	field, lensCenter := glassField(p)
	distance := field.x
	coverage := clamp(0.5-distance,0,1)
	clip := clipCoverage(p)
	if clip <= 0 { return vec4(0) }
	// The shadow is outside the material, so it cannot be blurred back into its
	// own snapshot or attenuate the refracted interior a second time.
	thicknessScale := GlassOptics.x/11
	bevelScale := GlassOptics.y/9
	shadowField, _ := glassField(p-vec2(0,3*thicknessScale*GlassScale))
	shadowDistance := shadowField.x
	shadow := exp(-max(shadowDistance,0)/(4*thicknessScale*GlassScale))*0.14*(1-coverage)
	if coverage <= 0 { return vec4(0,0,0,shadow*clip) }
	normal := field.yz/max(length(field.yz),0.00001)
	depth := max(-distance,0)/GlassScale
	// The rim is a curve that ends: past it the glass is flat and bends nothing. A curve
	// that never quite ends meets its other side along the middle, and tears there.
	curve := clamp(1-depth/GlassOptics.y,0,1)
	edge := curve*curve*(3-2*curve)
	bend := (GlassOptics.x+GlassInteraction.w*3)*edge*GlassScale
	local := p-Snapshot.xy
	// A shallow convex body magnifies the scene throughout the material;
	// the thicker rim adds a stronger, smoothly decaying lens displacement.
	refracted := local-(p-lensCenter)*GlassMagnify-normal*bend
	sharp := glassSample0(refracted,Snapshot.zw)
	blurred := glassSampleBlur(refracted)
	lift := float(0.075)
	if GlassClear { lift = 0.025 }
	base := mix(sharp,blurred,GlassFrost*(1-edge*0.65))
	// Only the curved rim disperses the channels; the body stays color-neutral.
	dispersion := normal*edge*0.65*GlassScale
	red := glassSample0(refracted+dispersion,Snapshot.zw).r
	blue := glassSample0(refracted-dispersion,Snapshot.zw).b
	base.r = mix(base.r,red,edge*0.5)
	base.b = mix(base.b,blue,edge*0.5)
	alpha := base.a+(1-base.a)*max(lift,GlassTint.a)
	rgb := base.rgb/max(base.a,0.00001)
	luma := dot(rgb,vec3(0.213,0.715,0.072))
	// CSS saturate() uses this luminance interpolation on unpremultiplied
	// channels. Tint and highlights follow it; the original alpha stays intact.
	rgb = mix(vec3(luma),rgb,GlassSaturation)
	rgb = mix(rgb,vec3(1),lift*(1-luma*0.65))
	rgb = mix(rgb,GlassTint.rgb,GlassTint.a)
	light := normalize(vec2(-0.45,-0.85)+GlassInteraction.xy*GlassInteraction.z*0.75)
	highlight := pow(max(dot(normal,light),0),3)
	rim := exp(-depth/(1.25*bevelScale))*(0.15+highlight*0.45)
	inner := exp(-depth/(6*bevelScale))*highlight*(0.035+GlassInteraction.z*0.045+GlassInteraction.w*0.07)
	rgb = mix(rgb,vec3(1),clamp(rim+inner,0,0.85))
	rgb *= 1-exp(-depth/(2.5*bevelScale))*(1-highlight)*0.10
	return vec4(clamp(rgb,vec3(0),vec3(1))*alpha,alpha)*coverage*clip + vec4(0,0,0,shadow*clip)
}
`
