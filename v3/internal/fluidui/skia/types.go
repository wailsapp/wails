package skia

// Profile selects a browser's native font and raster conventions. The zero
// value preserves the original Linux/Fontations reference renderer.
type Profile string

const (
	ChromiumLinux   Profile = "chromium-linux"
	ChromiumMacOS   Profile = "chromium-macos"
	ChromiumWindows Profile = "chromium-windows"
)

type Color struct{ R, G, B, A float32 }
type Box struct{ X, Y, W, H float64 }

const (
	ParticleTrail = 1 << iota
	ParticleGlow
)

// Particle mirrors wails_particle in particles_bridge.h. Doubles preserve the
// existing renderer's coordinate/radius arithmetic before native float rounding.
type Particle struct {
	X, Y, Radius    float64
	Trail, TrailEnd [2]float64
	Color, Flags    uint32
}
