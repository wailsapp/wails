package gpudraw

const compositionShader = compositionShaderBody + identityTransitionShader

const identityTransitionShader = `
func Transition(uv vec2, progress float, params vec4, clr vec4) vec4 { return clr }
`

const compositionShaderBody = clipShader + `
var ProjectiveEnabled float
var ProjectiveRowsX vec3
var ProjectiveRowsY vec3
var ProjectiveRowsW vec3
var CaptureExtent vec2
var CaptureOrigin vec2
var FadeBox vec4
var FadeWidths vec4
var GroupAlpha float
var WipeShape float
var WipeProgress float
var WipeSoftness float
var WipeAngle float
var WipeDiagonal float
var WipeBox vec4
var WipeOrigin vec4
var FilterParams vec4
var FilterMisc vec4
var TransitionMode float
var TransitionProgress float
var TransitionAmount float
var TransitionSoftness float
var TransitionParams vec4

func groupSample(texel vec2) vec4 {
	q := texel-vec2(0.5)
	base,f := floor(q)+vec2(0.5),fract(q)
	a := mix(imageSrc0At(base),imageSrc0At(base+vec2(1,0)),f.x)
	b := mix(imageSrc0At(base+vec2(0,1)),imageSrc0At(base+vec2(1,1)),f.x)
	return mix(a,b,f.y)
}

func filteredSample(texel vec2) vec4 {
	clr := groupSample(texel)
	if FilterParams.x > 0.25 {
		r := FilterParams.x
		// 3x3 tent kernel: center 4, cardinal 2, diagonal 1.
		clr = groupSample(texel)*4
		clr += (groupSample(texel+vec2(r,0))+groupSample(texel-vec2(r,0))+groupSample(texel+vec2(0,r))+groupSample(texel-vec2(0,r)))*2
		d := r*0.7071
		clr += groupSample(texel+vec2(d,d))+groupSample(texel+vec2(d,-d))+groupSample(texel+vec2(-d,d))+groupSample(texel+vec2(-d,-d))
		clr /= 16
	}
	a := clr.a
	invA := 1.0/max(a, 0.0001)
	rgb := clr.rgb*invA
	rgb = (rgb-vec3(0.5))*FilterParams.w+vec3(0.5)
	rgb *= FilterParams.y
	luma := dot(rgb, vec3(0.2126,0.7152,0.0722))
	rgb = mix(vec3(luma), rgb, FilterParams.z)
	rgb = mix(rgb, vec3(luma), FilterMisc.x)
	sepia := vec3(
		dot(rgb, vec3(0.393,0.769,0.189)),
		dot(rgb, vec3(0.349,0.686,0.168)),
		dot(rgb, vec3(0.272,0.534,0.131)))
	rgb = mix(rgb, sepia, FilterMisc.y)
	rgb = clamp(rgb, vec3(0), vec3(1))
	return vec4(rgb*a, a)
}

func wipeCoverage(p vec2) float {
	if WipeShape < 0.0 { return 1.0 }
	if WipeProgress <= 0.0001 { return 0.0 }
	if WipeProgress >= 0.9999 { return 1.0 }
	soft := max(WipeSoftness*WipeDiagonal, 0.5)
	if WipeShape < 0.5 {
		// Linear/rectangular wipe: project onto the direction and reveal
		// everything below the moving edge.
		dir := vec2(cos(WipeAngle), sin(WipeAngle))
		extent := abs(dir.x)*WipeBox.z + abs(dir.y)*WipeBox.w
		d := dot(p-WipeBox.xy, dir)
		edge := WipeProgress*extent
		return 1.0-smoothstep(edge-soft, edge+soft, d)
	}
	if WipeShape < 1.5 {
		// Circular reveal from the normalized origin.
		maxDist := max(
			max(distance(WipeOrigin.xy, WipeBox.xy), distance(WipeOrigin.xy, WipeBox.xy+vec2(WipeBox.z,0))),
			max(distance(WipeOrigin.xy, WipeBox.xy+vec2(0,WipeBox.w)), distance(WipeOrigin.xy, WipeBox.xy+WipeBox.zw)))
		radius := WipeProgress*maxDist
		return 1.0-smoothstep(radius-soft, radius+soft, distance(p, WipeOrigin.xy))
	}
	// Clock wipe: a rotating edge around the origin.
	delta := atan2(p.y-WipeOrigin.y, p.x-WipeOrigin.x)-WipeAngle
	delta = mod(delta, 6.28318530718)
	edge := WipeProgress*6.28318530718
	angular := soft/max(WipeDiagonal, 1.0)
	return 1.0-smoothstep(edge-angular, edge+angular, delta)
}

func transitionSample(texel vec2, p vec2) vec4 {
 uv := (p-WipeBox.xy)/max(WipeBox.zw,vec2(1))
 progress := clamp(TransitionProgress,0.0,1.0)
 if progress>=1.0 {return filteredSample(texel)}
 if progress<=0.0 {return vec4(0)}
 sample := texel
 coverage := float(1)
 if TransitionMode>0.5 && TransitionMode<1.5 {
  cell := floor(uv*max(WipeBox.zw/4.0,vec2(1)))
  noise := fract(sin(dot(cell,vec2(12.9898,78.233)))*43758.5453)
  soft := max(TransitionSoftness,0.001)
  coverage = 1.0-smoothstep(progress-soft,progress+soft,noise)
 } else if TransitionMode>1.5 && TransitionMode<2.5 {
  block := max(1.0,TransitionAmount*(1.0-progress))
  sample = imageSrc0Origin()+(floor((texel-imageSrc0Origin())/block)+vec2(0.5))*block
  coverage = progress
 } else if TransitionMode>2.5 {
  delta := uv-vec2(0.5)
  radius := length(delta)
  direction := delta/max(radius,0.001)
  displacement := sin(radius*30.0-progress*10.0)*TransitionAmount*(1.0-progress)
  sample += direction*displacement
  coverage = progress
 }
 return Transition(uv,progress,TransitionParams,filteredSample(sample))*coverage
}

func Fragment(position vec4, texel vec2, color vec4) vec4 {
	sampleTexel:=texel
	if ProjectiveEnabled>0 {
		screen:=vec3(position.xy-imageDstOrigin()+TargetOrigin,1)
		w:=dot(ProjectiveRowsW,screen)
		if w<=0 || w>1000000 { return vec4(0) }
		mapped:=vec2(dot(ProjectiveRowsX,screen),dot(ProjectiveRowsY,screen))/w-CaptureOrigin
		if mapped.x<0 || mapped.y<0 || mapped.x>=CaptureExtent.x || mapped.y>=CaptureExtent.y {return vec4(0)}
		sampleTexel=imageSrc0Origin()+mapped
	}
	p := sampleTexel-imageSrc0Origin()+CaptureOrigin
	edges := vec4(p.y-FadeBox.y,FadeBox.x+FadeBox.z-p.x,FadeBox.y+FadeBox.w-p.y,p.x-FadeBox.x)
	mask := float(1)
	for i := 0; i < 4; i++ {
		if FadeWidths[i] > 0 { mask *= clamp(edges[i]/FadeWidths[i],0,1) }
	}
	return transitionSample(sampleTexel,p)*mask*wipeCoverage(p)*GroupAlpha*clipCoverage(position.xy-imageDstOrigin()+TargetOrigin)
}
`
