package gpudraw

// This opt-in hook is supplied by gpu/internal/graphics (ParseFluidUIVertexDirective). All
// ordinary widget shaders continue to use the unmodified vertex function.
const motionShader = "//fluidui:vertex\n" + shapeShader + `
var MotionBounds vec4
var MotionParams vec4
var MotionCamera vec4

func flagPosition(seed vec2, phase float) vec3 {
	across := clamp((seed.x+1)/2, 0, 1)
	envelope := across*across*(3-2*across)
	wavelength := 0.7+0.35*MotionParams.z
	wave := 6.283185307179586*wavelength*across-phase*2+seed.y*0.2
	ripple := 6.283185307179586*(wavelength+0.7)*across-phase*3-seed.y*0.25
	wind := envelope*MotionParams.y
	return vec3(seed.x-wind*0.04*(1-cos(wave)), seed.y+wind*0.08*sin(wave)-0.035*envelope, wind*(0.24*sin(wave)+0.055*sin(ripple)))
}

func projectFlag(seed vec2, phase float) vec3 {
	p := flagPosition(seed, phase)
	x := p.x*MotionCamera.y+p.z*MotionCamera.x
	z := p.z*MotionCamera.y-p.x*MotionCamera.x
	y := p.y*MotionCamera.w-z*MotionCamera.z
	z = p.y*MotionCamera.z+z*MotionCamera.w
	perspective := 4.8/(4.8-z)
	scale := min(MotionBounds.z*0.43,MotionBounds.w*0.58)
	return vec3(MotionBounds.x+MotionBounds.z*0.5+x*scale*perspective, MotionBounds.y+MotionBounds.w*0.485-y*scale*perspective,z)
}

func trailVertex(seed, corner vec2, point vec2, radius float, color vec4) (vec2, vec2, vec4, vec4) {
	a := projectFlag(seed, MotionParams.x-0.44*0.3141592653589793).xy
	m := projectFlag(seed, MotionParams.x-0.22*0.3141592653589793).xy
	delta := m-a
	length := length(delta)
	// A stationary trail collapses to its round point without NaN coordinates.
	direction := vec2(1,0)
	if length > 0.000001 { direction = delta/length }
	end := point-a
	cx := dot(end,direction)
	cy := dot(end,vec2(-direction.y,direction.x))
	r := radius*1.35/2
	pad := r+1
	lo := vec2(min(0,cx)-pad,min(0,cy)-pad)
	hi := vec2(max(length,cx)+pad,max(0,cy)+pad)
	local := mix(lo,hi,(corner+vec2(1))/2)
	dst := a+vec2(local.x*direction.x-local.y*direction.y,local.x*direction.y+local.y*direction.x)
	tint := color*(51.0/255.0)
	tint.a = -tint.a
	return dst,local,tint,vec4(length,cx,cy,r)
}

func Vertex(dst, corner vec2, color, seed vec4) (vec2, vec2, vec4, vec4) {
	point := projectFlag(seed.xy,MotionParams.x)
	row := floor(seed.z/12)
	lane := seed.z-row*12
	pulse := 0.5+0.5*sin(row*0.15-MotionParams.x*2+lane*0.37)
	radius := (1.3+0.35*pulse)*MotionParams.w
	if seed.w == 2 { return trailVertex(seed.xy,corner,point.xy,radius,color) }
	if seed.w == 1 {
		if point.z <= -0.25 { return point.xy,vec2(0),vec4(0),vec4(0) }
		radius *= 2.8
		color *= 28.0/255.0
	}
	local := corner*(radius+1)
	return point.xy+local,local,color,vec4(radius,radius,radius,0)
}
`
