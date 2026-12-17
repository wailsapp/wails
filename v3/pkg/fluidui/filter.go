package fluidui

import "math"

// Filter applies post-processing to a composed group. The zero value is
// neutral/disabled. Use the With methods to enable individual effects; an
// enabled filter supports exact zero values (for example brightness 0 or
// saturation 0 for a greyscale image).
type Filter struct {
	Enabled    bool
	Blur       float64 // logical pixels
	Brightness float64 // 1 = unchanged
	Saturation float64 // 1 = unchanged
	Contrast   float64 // 1 = unchanged
	Grayscale  float64 // 0..1
	Sepia      float64 // 0..1
	set        filterFields
}

type filterFields uint8

const (
	filterBrightness filterFields = 1 << iota
	filterSaturation
	filterContrast
)

// Normalize fills neutral values for non-finite fields and clamps bounded
// channels. A disabled filter normalises to the neutral value.
func (f Filter) Normalize() Filter {
	if !f.Enabled {
		return Filter{Brightness: 1, Saturation: 1, Contrast: 1}
	}
	if math.IsNaN(f.Blur) || math.IsInf(f.Blur, 0) || f.Blur < 0 {
		f.Blur = 0
	}
	f.Blur = math.Min(f.Blur, 64)
	if f.set&filterBrightness == 0 {
		f.Brightness = 1
	}
	if f.set&filterSaturation == 0 {
		f.Saturation = 1
	}
	if f.set&filterContrast == 0 {
		f.Contrast = 1
	}
	for _, v := range []*float64{&f.Brightness, &f.Saturation, &f.Contrast} {
		if math.IsNaN(*v) || math.IsInf(*v, 0) {
			*v = 1
		}
		*v = math.Max(0, math.Min(*v, 8))
	}
	for _, v := range []*float64{&f.Grayscale, &f.Sepia} {
		if math.IsNaN(*v) || math.IsInf(*v, 0) {
			*v = 0
		}
		*v = math.Max(0, math.Min(*v, 1))
	}
	return f
}

// Identity reports whether the filter leaves pixels unchanged.
func (f Filter) Identity() bool {
	if !f.Enabled {
		return true
	}
	f = f.Normalize()
	return f.Blur == 0 && f.Brightness == 1 && f.Saturation == 1 && f.Contrast == 1 &&
		f.Grayscale == 0 && f.Sepia == 0
}

// WithBlur enables the filter and sets a Gaussian-like blur radius.
func (f Filter) WithBlur(v float64) Filter { f.Enabled, f.Blur = true, v; return f }

// WithBrightness enables the filter and sets a channel multiplier.
func (f Filter) WithBrightness(v float64) Filter {
	f.Enabled, f.Brightness, f.set = true, v, f.set|filterBrightness
	return f
}

// WithSaturation enables the filter and sets the saturation mix.
func (f Filter) WithSaturation(v float64) Filter {
	f.Enabled, f.Saturation, f.set = true, v, f.set|filterSaturation
	return f
}

// WithContrast enables the filter and sets the contrast multiplier.
func (f Filter) WithContrast(v float64) Filter {
	f.Enabled, f.Contrast, f.set = true, v, f.set|filterContrast
	return f
}

// WithGrayscale enables the filter and mixes towards luminance.
func (f Filter) WithGrayscale(v float64) Filter { f.Enabled, f.Grayscale = true, v; return f }

// WithSepia enables the filter and mixes towards the sepia matrix.
func (f Filter) WithSepia(v float64) Filter { f.Enabled, f.Sepia = true, v; return f }
