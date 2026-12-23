package gpudraw

// Rounded-box Gaussian integration is kept separate from paint/border dispatch,
// like the shared sampling helpers used by the glass shaders.
const roundedShadowShader = `
// Normal CDF (Abramowitz-Stegun 7.1.26). Unlike a distance falloff,
// integrating the box preserves finite shadow mass for small or thin shapes.
func normalCDF(x float) float {
	z := abs(x)*0.7071067811865476
	t := 1/(1+0.3275911*z)
	v := (((((1.061405429*t-1.453152027)*t)+1.421413741)*t-0.284496736)*t+0.254829592)*t*exp(-z*z)
	return 0.5+sign(x)*(0.5-0.5*v)
}

func shadowSpan(lo, hi, p, sigma float) float {
	return normalCDF((hi-p)/sigma)-normalCDF((lo-p)/sigma)
}

// Eight-point Gaussian quadrature on a circular cap, restricted to the
// contributing six-sigma interval. The rectangular middle is analytic.
func shadowCap(p, half vec2, radius, sigma, side float) float {
	lo := max(half.y-radius,side*p.y-3.5*sigma)
	hi := min(half.y,side*p.y+3.5*sigma)
	if lo >= hi { return 0 }
	nodes := [8]float{-0.9602898565,-0.7966664774,-0.5255324099,-0.1834346425,0.1834346425,0.5255324099,0.7966664774,0.9602898565}
	weights := [8]float{0.1012285363,0.2223810345,0.3137066459,0.3626837834,0.3626837834,0.3137066459,0.2223810345,0.1012285363}
	result := float(0)
	for i := 0; i < 8; i++ {
		y := (lo+hi)/2+nodes[i]*(hi-lo)/2
		dy := y-(half.y-radius)
		x := half.x-radius+sqrt(max(0,radius*radius-dy*dy))
		d := (side*y-p.y)/sigma
		result += weights[i]*shadowSpan(-x,x,p.x,sigma)*exp(-0.5*d*d)
	}
	return result*(hi-lo)*0.5/(sigma*2.5066282746)
}

func blurredShadow(p, half vec2, radius, sigma float) float {
	if radius <= 0 || abs(p.x) < half.x-radius-3.5*sigma {
		return shadowSpan(-half.x,half.x,p.x,sigma)*shadowSpan(-half.y,half.y,p.y,sigma)
	}
	middle := shadowSpan(-half.x,half.x,p.x,sigma)*shadowSpan(-half.y+radius,half.y-radius,p.y,sigma)
	return clamp(middle+shadowCap(p,half,radius,sigma,1)+shadowCap(p,half,radius,sigma,-1),0,1)
}

`
