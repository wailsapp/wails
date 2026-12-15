package fluidui

import (
	"encoding/binary"
	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"image/color"
)

// The original Wails artwork is copied verbatim from
// v3/internal/setupwizard/frontend/src/assets/wails-logo-white-text.svg.
// Its lettering is white paths, not font substitution or reconstructed text.
var motionLogoSVG = assets.WailsLogoSVG

// Generated from the actual SVG's opaque filled interiors. Each seven-byte
// record is little-endian int16 x/y followed by the original SVG's RGB color.
// Coordinates are centered, y upwards, normalized by the longest viewBox side.
//
//go:generate python3 ../../internal/fluidui/scripts/generate-motion-logo.py
var motionLogoPoints = assets.WailsLogoPoints

type motionLogoSample struct {
	x, y  float64
	color color.NRGBA
}

// motionLogoPoint preserves particle positions as the requested count changes:
// every density uses a prefix of the same spatially distributed sample set.
func motionLogoPoint(index, count int) motionLogoSample {
	count = max(1, min(count, len(motionLogoPoints)/7))
	index %= count
	if index < 0 {
		index += count
	}
	p := motionLogoPoints[index*7 : index*7+7]
	return motionLogoSample{
		x:     float64(int16(binary.LittleEndian.Uint16(p))) / 32767,
		y:     float64(int16(binary.LittleEndian.Uint16(p[2:]))) / 32767,
		color: color.NRGBA{R: p[4], G: p[5], B: p[6], A: 255},
	}
}
