package fluidui

import "math"

// Every logo sample belongs to the same continuous flag surface. Its original
// position and colour remain stable while scrubbing or changing particle density.
func motionWailsPosition(f MotionField, index int, seconds float64) motionVector {
	sample := motionLogoPoint(index, f.Count)
	return motionFlagPosition(f, sample.x, sample.y, seconds)
}

// motionFlagPosition deforms a plane with x/y in [-1,1], y upwards. Callers
// provide normalised field settings. The left edge stays fixed; neighbouring
// positions follow smooth travelling waves whose amplitude grows towards the
// free edge. Twist changes spatial wavelength, never the 20-second period.
func motionFlagPosition(f MotionField, x, y, seconds float64) motionVector {
	phase := math.Mod(seconds, 20) * (2 * math.Pi / 20)
	across := clamp((x+1)/2, 0, 1)
	envelope := across * across * (3 - 2*across)
	wavelength := .7 + .35*f.Twist
	wave := 2*math.Pi*wavelength*across - phase*2 + y*.2
	ripple := 2*math.Pi*(wavelength+.7)*across - phase*3 - y*.25
	wind := envelope * f.Spread
	sin, cos := math.Sincos(wave)
	x -= wind * .04 * (1 - cos)
	y += wind*.08*sin - .035*envelope
	z := wind * (.24*sin + .055*math.Sin(ripple))
	return motionVector{x, y, z}
}
